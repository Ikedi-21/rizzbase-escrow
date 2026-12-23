# Continuous integration

The intended GitHub Actions workflow is below. It is documented here rather than committed under `.github/workflows/` because the GitHub App used for branch pushes does not hold workflow-write permission; the repository owner can add the file directly, after which this note can be removed.

```yaml
name: CI

on:
  push:
  pull_request:

permissions:
  contents: read

jobs:
  go:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.26"
      - name: Format check
        run: test -z "$(gofmt -l .)"
      - name: Vet
        run: go vet ./...
      - name: Test
        run: go test ./...
```

Until then, run the same checks locally:

```bash
gofmt -l .
go vet ./...
go test ./...
```
