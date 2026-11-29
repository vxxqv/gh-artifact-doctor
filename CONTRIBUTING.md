# Contributing

Report a reproducible diagnosis that surprised you. Include the extension version, command, expected artifact name and the actual and expected results. A public run URL or minimal synthetic snapshot is usually enough. Check [Security](SECURITY.md) for private security reports.

Build and test with Go 1.24 or later.

```sh
go test ./...
go vet ./...
go run ./cmd/gh-artifact-doctor --fixture examples/rational-route --expect github-pages
```

The saved case is expected to report `duplicates`, which yields a nonzero exit. Keep fixtures small and remove any private repository details before adding them. Include a regression check when changing the evidence collected or the diagnosis reported. Document intentional changes to exit codes or report fields in the same pull request.
