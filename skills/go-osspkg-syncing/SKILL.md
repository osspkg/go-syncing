---
name: go-osspkg-syncing
description: Use when implementing or reviewing Go code that uses go.osspkg.com/syncing collections, coordination helpers, or its circuit-breaker package.
---

# go.osspkg.com/syncing

Use this skill when choosing or applying APIs from `go.osspkg.com/syncing`.
Check the consuming project's resolved module version before relying on an API
detail; the examples describe the current library contract captured in these
references.

## References

- For concurrent generic maps and slices, read [collection examples](references/collections.md).
- For semaphores, keyed serialization, groups, rate limiting, locks, and switches, read [coordination examples](references/coordination.md).
- For breaker state, timeouts, and callback errors, read [circuit-breaker examples](references/circuit-breaker.md).

Read only the reference relevant to the API being changed. All Markdown links
in this skill must be relative and resolve within this skill folder.

## API selection

- The root package import is `go.osspkg.com/syncing`.
- The breaker package import is `go.osspkg.com/syncing/circuit-breaker` and its Go package name is `circuitbreaker`.
- Prefer the narrowest helper that expresses the required coordination. Do not combine individually synchronized collection methods as if the sequence were atomic.
- Share one `Control`, `Funnel`, `Limiter`, or `CircuitBreaker` instance among the operations it must coordinate; creating one per call does not provide a shared limit or lock.
- Pair each successful `Control.Acquire` with exactly one `Release`; do not release after a failed acquire.
- Pass contexts with the intended lifetime to `Group` and `Limiter`; cancellation controls worker shutdown and limiter background refill.

