# Agent instructions

## Repository map

- The repository is the Go 1.26 module `go.osspkg.com/syncing`.
- The root directory contains package `syncing`; `circuit-breaker/` contains the `circuitbreaker` package.
- Generic collections are implemented in `map.go` and `slice.go`.

## Commands

- Run `go test ./...` from the repository root to test both Go packages.
- CI runs `make ci` as configured in `.github/workflows/ci.yml`.
- `make ci` invokes the Makefile's `pre-commit` target, including `install`, `license`, `lint`, `tests`, and `build`.
- The `install` target installs `goppy@latest` and runs `goppy setup-lib`; inspect any resulting workspace changes before keeping them.
- `make lint` and `make build` invoke `goppy lint` and `goppy build --arch=amd64` respectively.

## Change guidance

- Keep test assertions in the Go standard library; the module currently has no Go module dependencies.
- Format Go changes with `gofmt`. The configured lint formatters also include `goimports`.
