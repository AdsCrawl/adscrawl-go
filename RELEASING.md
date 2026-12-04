# Publishing the Go module

Module path: `github.com/AdsCrawl/adscrawl-go`. Public documentation: `https://pkg.go.dev/github.com/AdsCrawl/adscrawl-go`.

Go modules are published from a public Git repository and a semantic version tag. There is no npm- or PyPI-style upload and no publishing token. Keep `go.mod` at the root of the `AdsCrawl/adscrawl-go` repository.

1. Update `CHANGELOG.md` and any version string in `client.go`.
2. Run `go mod tidy`, `go test ./...`, and `go vet ./...`.
3. Commit, then create a new version tag on that commit: `git tag v0.2.0`.
4. Push the commit and tag: `git push origin main v0.2.0`.
5. The tag workflow checks the module and requests indexing from the Go proxy. Verify with `GOPROXY=https://proxy.golang.org go list -m github.com/AdsCrawl/adscrawl-go@v0.2.0` outside this repository.
6. Check `https://pkg.go.dev/github.com/AdsCrawl/adscrawl-go@v0.2.0` and install from a clean module with `go get github.com/AdsCrawl/adscrawl-go@v0.2.0`.

**Never move or overwrite a published Go version tag.** Go's checksum database authenticates the first published content. Publish a new version for every change.

See the [official Go publishing guide](https://go.dev/doc/modules/publishing).
