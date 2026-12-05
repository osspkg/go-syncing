# Coordination helpers

Import the root package as `syncing`:

```go
import (
	"context"
	"fmt"
	"time"

	"go.osspkg.com/syncing"
)
```

## Control: bounded concurrency

`Control` is a context-aware semaphore. `Acquire` blocks until a slot is
available or the context is canceled. Release exactly once after a successful
acquire.

```go
func newJobControl() syncing.Control {
	return syncing.NewControl(4)
}

func run(ctx context.Context, control syncing.Control) bool {
	if !control.Acquire(ctx) {
		return false
	}
	defer control.Release()

	fmt.Println("processing one job")
	return true
}
```

Create the control once and share it among the workers it should limit. The
capacity is clamped to at least one. A failed acquire did not reserve a slot
and must not be followed by `Release`.

## Funnel: serialize by key

`Funnel[T]` serializes callbacks that use the same key. Calls with distinct
keys can proceed concurrently. The callback runs while its key is locked and
the lock is released even if the callback panics; it is not reentrant for the
same key.

```go
func newAccountFunnel() syncing.Funnel[string] {
	return syncing.NewFunnel[string]()
}

func updateAccount(funnel syncing.Funnel[string]) {
	funnel.Valve("account:42", func() {
		fmt.Println("update account 42")
	})
}
```

Create one funnel and share it across callers that need same-key
serialization.

## Group: run and stop work

`NewGroup` derives a cancelable context from its parent. `Background` starts a
tracked goroutine; `Run` executes a tracked callback synchronously. `Wait`
waits without canceling. `Cancel` cancels the shared context and then waits.

```go
func waitForWorker(parentCtx context.Context) {
	group := syncing.NewGroup(parentCtx)
	group.Background("worker", func(ctx context.Context) {
		<-ctx.Done()
	})

	group.Cancel() // signal workers, then wait for them
}
```

Call `OnPanic` to receive recovered callback panics. Use `Add`/`Done` when
tracking work that is managed outside `Background` and `Run`; every positive
`Add` must be balanced by `Done`.

## Limiter: paced token access

`NewLimiter(ctx, count, interval)` starts background refill work controlled by
`ctx`. `Tap(requestCtx)` waits for a token and returns `true` when acquired, or
`false` when either context is canceled. Cancel the constructor context to stop
the refill loop; there is no separate stop method. The constructor clamps
`count` to at least one and `interval` to at least one millisecond.

```go
func newServiceLimiter(serviceCtx context.Context) syncing.Limiter {
	return syncing.NewLimiter(serviceCtx, 5, time.Second)
}

func runRequest(requestCtx context.Context, limiter syncing.Limiter) {
	if !limiter.Tap(requestCtx) {
		return
	}
	fmt.Println("send request")
}
```

Create one limiter with the service-lifetime context and share it between
requests. Pass a request-scoped context to `Tap` when one caller should stop
waiting without stopping the shared limiter.

## Lock, XLock, and Switch

`Lock` runs a callback under a write lock; `RLock` runs it under a read lock.
`XLock[V]` has the same locking behavior and returns the callback's `(V,
error)`. Callbacks run while the lock is held, so do not re-enter the same lock
from its callback.

```go
func readConfig(lock syncing.XLock[string]) (string, error) {
	return lock.RLock(func() (string, error) {
		return "ready", nil
	})
}
```

Create the shared lock with `syncing.NewXLock[string]()` and pass that same
instance to readers and writers of the protected state.

`Switch` is an atomic boolean state. `On` and `Off` return whether they changed
the state; `IsOn` and `IsOff` read it.

