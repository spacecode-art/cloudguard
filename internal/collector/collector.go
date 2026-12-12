// Package collector runs resource collectors concurrently and combines what
// they find. It knows nothing about AWS: each service gets its own Collector
// in a later change, and tests use fakes.
package collector

import (
	"context"
	"fmt"
	"sync"

	"github.com/spacecode-art/cloudguard/internal/inventory"
)

// Collector discovers one kind of resource, for example S3 buckets.
type Collector interface {
	// Name identifies the collector in failure reports.
	Name() string
	// Collect returns what it found. On error it may still return the
	// resources found before the error; Run keeps them.
	Collect(ctx context.Context) ([]inventory.Resource, error)
}

// Failure records a collector that did not finish.
type Failure struct {
	Collector string
	Err       error
}

// Result is the combined outcome of one Run.
type Result struct {
	Resources []inventory.Resource
	Failures  []Failure
}

// Status is partial if any collector failed. A scan that missed something
// must never be reported as complete.
func (r Result) Status() inventory.Status {
	if len(r.Failures) > 0 {
		return inventory.StatusPartial
	}
	return inventory.StatusComplete
}

type outcome struct {
	resources []inventory.Resource
	err       error
}

// Run executes every collector, at most workers at a time, and waits for all
// of them. A failing collector never stops the others. Resources and failures
// come back in the order of the collectors slice, not in the order they
// finished, so the same scan produces the same output. A workers value below
// one is treated as one.
func Run(ctx context.Context, collectors []Collector, workers int) Result {
	workers = max(workers, 1)

	// Each worker writes only to its own index, and nothing reads the slice
	// until wg.Wait returns, so no lock is needed.
	outcomes := make([]outcome, len(collectors))

	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(workers, len(collectors)) {
		wg.Go(func() {
			for i := range jobs {
				res, err := runOne(ctx, collectors[i])
				outcomes[i] = outcome{resources: res, err: err}
			}
		})
	}
	for i := range collectors {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	result := Result{Resources: []inventory.Resource{}}
	for i, o := range outcomes {
		result.Resources = append(result.Resources, o.resources...)
		if o.err != nil {
			result.Failures = append(result.Failures, Failure{Collector: collectors[i].Name(), Err: o.err})
		}
	}
	return result
}

// runOne skips the collector if ctx is already cancelled, and turns a panic
// into an error so one buggy collector cannot take down the whole scan.
func runOne(ctx context.Context, c Collector) (res []inventory.Resource, err error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	defer func() {
		if p := recover(); p != nil {
			res, err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	return c.Collect(ctx)
}
