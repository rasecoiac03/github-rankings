# Contributing

## Setup

Go 1.27 or newer. From the repository root:

```bash
make build
make test
make vet
```

`make lint` needs [golangci-lint](https://golangci-lint.run/) v2.16.0, the version CI uses. `make fmt` runs `gofmt`.

## Checks

CI runs `go test ./...`, `go vet ./...`, and golangci-lint. Run the same commands before opening a pull request.

The README example is checked by `internal/output/readme_test.go`. If you change that table, keep the fixture and the phrase `not a live GitHub query`.

## Pull requests

Keep a change to one concern. Do not mix a behavior change with a documentation rewrite. Describe what changed and how you tested it.

Do not commit tokens, `.env` files, or output from a private organization.
