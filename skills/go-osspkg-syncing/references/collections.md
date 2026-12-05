# Concurrent collections

Import the root package as `syncing`:

```go
import (
	"fmt"

	"go.osspkg.com/syncing"
)
```

## Map

`Map[K, V]` requires a comparable key type. The constructor argument is an
initial capacity hint. Each method is synchronized individually.

```go
func mapExample() {
	cache := syncing.NewMap[string, int](16)
	cache.Set("jobs", 3)

	if count, ok := cache.Get("jobs"); ok {
		fmt.Println(count)
	}

	if count, ok := cache.Extract("jobs"); ok {
		// Extract reads and deletes the key under the same lock.
		fmt.Println(count)
	}

	cache.Set("one", 1)
	cache.Set("two", 2)
	for key, value := range cache.Yield() {
		fmt.Println(key, value)
	}
}
```

`Del` removes a key, `Size` reports the current number of entries, `Keys`
returns a copy of the current keys, and `Reset` removes all entries. `Yield`
captures the keys when called, then reads each value during iteration. Keys
added after `Yield` is called are not included; keys deleted before they are
visited are skipped.

Do not treat multiple calls such as `Get` followed by `Set` as one atomic
operation. Add a higher-level lock or use a single atomic operation when the
application invariant spans calls.

## Slice

`Slice[V]` starts empty; the constructor argument is an initial capacity hint.
`Append` adds multiple values and `Push` adds one value. `Pop` removes the last
value and reports whether an element existed.

```go
func sliceExample() {
	items := syncing.NewSlice[string](8)
	items.Append("first", "second")
	items.Push("third")

	if value, ok := items.Pop(); ok {
		fmt.Println(value) // "third"
	}
}
```

`All` returns a copy. `Extract` returns a copy and empties the collection.
`Index` returns `(zero, false)` for a negative or out-of-range index. `Splice`
clamps its start and delete count to the current slice bounds.

`SetChecked` writes an existing index or extends the slice with zero values.
It returns `false` for negative indexes and indexes beyond the implementation's
allocation limit. The current implementation caps extensions at 1 Mi elements
or 64 MiB, whichever is smaller; verify the consuming module version before
depending on those exact limits. `Set` has the same behavior but discards the
success result.

```go
func setAndIterate() {
	items := syncing.NewSlice[string](0)
	if !items.SetChecked(5, "sixth") {
		// The requested index was rejected.
	}

	for value := range items.Yield() {
		fmt.Println(value)
	}
}
```

`Yield` snapshots the initial length, then reads each index as it iterates.
Values appended after iteration starts are excluded; positions no longer
present when visited are skipped. Use `All` when a stable copy is needed.

