package collector

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spacecode-art/cloudguard/internal/inventory"
)

type fake struct {
	name string
	fn   func(context.Context) ([]inventory.Resource, error)
}

func (f fake) Name() string { return f.name }

func (f fake) Collect(ctx context.Context) ([]inventory.Resource, error) { return f.fn(ctx) }

func found(ids ...string) func(context.Context) ([]inventory.Resource, error) {
	return func(context.Context) ([]inventory.Resource, error) {
		res := make([]inventory.Resource, len(ids))
		for i, id := range ids {
			res[i] = inventory.Resource{ResourceID: id}
		}
		return res, nil
	}
}

func ids(r Result) []string {
	out := make([]string, len(r.Resources))
	for i, res := range r.Resources {
		out[i] = res.ResourceID
	}
	return out
}

func TestRunKeepsCollectorOrder(t *testing.T) {
	quickDone := make(chan struct{})
	// "slow" is first in the list but cannot finish until "quick" has, so the
	// completion order is the reverse of the list order.
	slow := fake{"slow", func(ctx context.Context) ([]inventory.Resource, error) {
		select {
		case <-quickDone:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return found("a")(ctx)
	}}
	quick := fake{"quick", func(ctx context.Context) ([]inventory.Resource, error) {
		defer close(quickDone)
		return found("b")(ctx)
	}}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	got := Run(ctx, []Collector{slow, quick}, 2)

	if want := []string{"a", "b"}; !slices.Equal(ids(got), want) {
		t.Errorf("resources = %v, want %v", ids(got), want)
	}
	if len(got.Failures) != 0 || got.Status() != inventory.StatusComplete {
		t.Errorf("failures = %v, status = %q, want none and complete", got.Failures, got.Status())
	}
}

func TestRunKeepsEverythingFoundWhenOneCollectorFails(t *testing.T) {
	denied := errors.New("access denied")
	collectors := []Collector{
		fake{"s3", found("bucket-1")},
		fake{"iam", func(context.Context) ([]inventory.Resource, error) {
			return []inventory.Resource{{ResourceID: "role-1"}}, denied
		}},
		fake{"ec2", found("sg-1")},
	}

	got := Run(t.Context(), collectors, 2)

	if want := []string{"bucket-1", "role-1", "sg-1"}; !slices.Equal(ids(got), want) {
		t.Errorf("resources = %v, want %v", ids(got), want)
	}
	if len(got.Failures) != 1 || got.Failures[0].Collector != "iam" || !errors.Is(got.Failures[0].Err, denied) {
		t.Errorf("failures = %+v, want one failure for iam wrapping the cause", got.Failures)
	}
	if got.Status() != inventory.StatusPartial {
		t.Errorf("status = %q, want partial", got.Status())
	}
}

func TestRunBoundsConcurrency(t *testing.T) {
	const workers = 2
	var running atomic.Int32
	var exceeded atomic.Bool
	started := make(chan struct{}, 5)
	release := make(chan struct{})

	blocking := func(ctx context.Context) ([]inventory.Resource, error) {
		if running.Add(1) > workers {
			exceeded.Store(true)
		}
		defer running.Add(-1)
		started <- struct{}{}
		select {
		case <-release:
			return nil, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	collectors := make([]Collector, 5)
	for i := range collectors {
		collectors[i] = fake{"blocking", blocking}
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan Result, 1)
	go func() { done <- Run(ctx, collectors, workers) }()

	// Two collectors blocked at the same time proves they ran concurrently.
	for range workers {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("pool did not run two collectors at once")
		}
	}
	// This wait can only miss a bug, never fail a correct pool.
	select {
	case <-started:
		t.Fatal("a third collector started while two were running")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	got := <-done
	if len(got.Failures) != 0 {
		t.Errorf("unexpected failures: %+v", got.Failures)
	}
	if exceeded.Load() {
		t.Errorf("more than %d collectors ran at once", workers)
	}
}

func TestRunDoesNotStartCollectorsAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	var calls atomic.Int32
	counting := fake{"counting", func(context.Context) ([]inventory.Resource, error) {
		calls.Add(1)
		return nil, nil
	}}

	got := Run(ctx, []Collector{counting, counting, counting}, 2)

	if n := calls.Load(); n != 0 {
		t.Errorf("%d collectors ran after cancellation, want 0", n)
	}
	if len(got.Failures) != 3 || !errors.Is(got.Failures[0].Err, context.Canceled) {
		t.Errorf("failures = %+v, want 3 wrapping context.Canceled", got.Failures)
	}
	if got.Status() != inventory.StatusPartial {
		t.Errorf("status = %q, want partial", got.Status())
	}
}

func TestRunTurnsPanicIntoFailure(t *testing.T) {
	collectors := []Collector{
		fake{"bad", func(context.Context) ([]inventory.Resource, error) {
			panic("nil pointer in parser")
		}},
		fake{"good", found("ok")},
	}

	got := Run(t.Context(), collectors, 2)

	if want := []string{"ok"}; !slices.Equal(ids(got), want) {
		t.Errorf("resources = %v, want %v", ids(got), want)
	}
	if len(got.Failures) != 1 || got.Failures[0].Collector != "bad" ||
		!strings.Contains(got.Failures[0].Err.Error(), "nil pointer in parser") {
		t.Errorf("failures = %+v, want one failure for bad carrying the panic message", got.Failures)
	}
}

func TestRunTreatsZeroWorkersAsOne(t *testing.T) {
	done := make(chan Result, 1)
	go func() {
		done <- Run(t.Context(), []Collector{fake{"a", found("a")}, fake{"b", found("b")}}, 0)
	}()

	select {
	case got := <-done:
		if want := []string{"a", "b"}; !slices.Equal(ids(got), want) {
			t.Errorf("resources = %v, want %v", ids(got), want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run hung with zero workers")
	}
}

func TestRunWithNoCollectorsIsComplete(t *testing.T) {
	got := Run(t.Context(), nil, 4)

	if got.Resources == nil || len(got.Resources) != 0 {
		t.Errorf("resources = %#v, want an empty non-nil slice", got.Resources)
	}
	if got.Status() != inventory.StatusComplete {
		t.Errorf("status = %q, want complete", got.Status())
	}
}
