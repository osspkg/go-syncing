# Circuit breaker

Import the subpackage with its declared Go package name:

```go
import (
	"context"
	"errors"
	"fmt"
	"time"

	circuitbreaker "go.osspkg.com/syncing/circuit-breaker"
)
```

## Configure and execute

`Config` sets the maximum number of concurrent callbacks, the consecutive
failure threshold, and the timeout. Values below the minimum are normalized to
one concurrent call, one failure, and one millisecond.

`Execute` passes the callback a context with the configured timeout. Pass that
context to downstream calls and make the callback honor cancellation; Go
cannot stop a callback that ignores its context. The same timeout controls how
long the breaker remains open before it admits a half-open probe.
The breaker can be shared across goroutines; an external mutex around
`Execute` would prevent its configured parallelism from being used.

```go
func newDependencyBreaker() *circuitbreaker.CircuitBreaker {
	return circuitbreaker.New(circuitbreaker.Config{
		MaxParallel: 8,
		Threshold:   3,
		Timeout:     2 * time.Second,
	})
}

func callWithBreaker(ctx context.Context, breaker *circuitbreaker.CircuitBreaker) error {
	return breaker.Execute(ctx, func(ctx context.Context) error {
		return nil // stand in for a context-aware dependency call
	})
}
```

Construct the breaker once and share it among calls to the same dependency so
the failure count and parallel-call limit are shared.

## State and errors

- The breaker starts closed and counts consecutive callback errors. A
  successful closed-state call resets the failure count.
- At the threshold, the breaker opens. Calls that reach the state check before
  the timeout elapses return `ErrCircuitOpen` without invoking the callback.
- After the timeout, only one half-open probe is admitted. A successful probe
  closes the breaker; a failed probe reopens it and starts the timeout again.
- If the context expires while waiting for a parallel slot, `Execute` returns
  its context error. A callback's returned context error is passed through.
- A callback panic is recorded as a failure and re-panicked; recover it at the
  application boundary if the process should continue.

Use `errors.Is` to distinguish the open-circuit sentinel from callback errors:

```go
func classifyBreakerError(err error) error {
	if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		return errors.New("dependency temporarily unavailable")
	}
	if err != nil {
		return fmt.Errorf("call dependency: %w", err)
	}
	return nil
}
```

