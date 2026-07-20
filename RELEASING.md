# Releasing

`qeet-pay-go` is a Go module: there is **no package registry to publish to**. A
release is just an annotated, semver git tag. Once the tag is pushed, the module
proxy (`proxy.golang.org`) and docs site (`pkg.go.dev`) pick it up automatically
the first time anyone runs `go get github.com/qeetgroup/qeet-pay-go@vX.Y.Z`.

## Cut a release

1. Make sure `main` is green and the tree is clean:

   ```bash
   go build ./...
   go test -race -count=1 ./...
   go vet ./...
   ```

2. Bump the version constant so the SDK reports the right version in its
   `User-Agent` — edit `SDKVersion` in
   [`internal/version/version.go`](internal/version/version.go) to match the tag
   you are about to cut (without the leading `v`).

3. Update [`CHANGELOG.md`](CHANGELOG.md).

4. Tag and push (the tag **is** the release):

   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```

   Pushing a `v*` tag triggers [`.github/workflows/release.yml`](.github/workflows/release.yml),
   which re-runs build/test/vet and creates a GitHub Release with generated notes.

## Versioning rules

- Follow [Semantic Versioning](https://semver.org/). Tags are **required** to
  have a `v` prefix (`v0.1.0`, not `0.1.0`).
- Pre-1.0 (`v0.x`), minor bumps may include breaking changes.
- **v2+**: a major version `>= 2` needs a matching module-path suffix
  (`github.com/qeetgroup/qeet-pay-go/v2`) per the Go modules spec. Not relevant
  until then.

## Verify

```bash
go install github.com/qeetgroup/qeet-pay-go@v0.1.0   # resolves via the proxy
```

It can take a few minutes for `pkg.go.dev` to index a new tag.
