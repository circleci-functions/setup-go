# setup-go

Installs a Go toolchain, or uses the one your image already has, puts it on
`PATH` for the rest of the job, and caches what your build downloads and
compiles.

Use this function instead of the `circleci/go` orb.

```yaml
version: 2.1

functions:
  setup-go: github.com/circleci-functions/setup-go@v0.6.0

jobs:
  build:
    docker:
      - image: cimg/base:stable
    steps:
      - checkout
      - setup-go:
          with:
            version: "1.24"
            checksum: '{{ checksum "go.sum" }}'
      - run: go build ./...
      - run: go test ./...
```

Later steps pick up `go` automatically, in whatever shell they run — there is
nothing to source or export yourself.

`circleci function add setup-go` writes the `functions:` entry for you, pinned
to the latest release. Each [flag](#flags) is a `with:` key, named without its
leading `--`.

## How it gets onto PATH

A step inherits its environment from the job, not from the step before it, so
setup-go cannot just prepend to `PATH`. It links `go` and `gofmt` into a
directory `PATH` already holds, which reaches every later process whatever
shell it runs in.

The directory is chosen by preference — `$GOPATH/bin`, `~/.local/bin`,
`~/bin`, `/usr/local/bin` — and if none of those is on `PATH` ahead of an
existing toolchain, that toolchain is taken over instead, so the link never
lands somewhere another tool owns. setup-go then asks the `go` that `PATH`
resolves for its `GOROOT`, and fails unless it is the one just installed.

When an existing binary is replaced, it is kept as `<name>.pathlink-old` in
the same directory. If the link directory is not writable, setup-go falls back
to `sudo -n ln`; on macOS system directories, sudo is skipped.

Nothing is written to `$BASH_ENV`. If a job needs the toolchain's location
rather than just `go`, read the [`path` output](#outputs).

## Choosing a version

Without `--version` or `--version-file`, setup-go uses the Go your image
already has, so a job on `cimg/go:1.26` keeps Go 1.26 and still gets the
[caches](#caching). Only when `PATH` has no usable `go` does it install the
newest stable release:

```yaml
- setup-go:
    with:
      checksum: '{{ checksum "go.sum" }}'
```

Pass either flag to install a specific Go, even over one the image ships.
`--detect-only` uses the image's Go too, but fails rather than installing one
when there is none.

`--version` takes a spec, not just an exact release:

| Spec | Resolves to |
|------|-------------|
| `stable` | Newest stable release |
| `latest` | Newest release, including unstable |
| `1.24` | Newest stable `go1.24.x` |
| `1.24.3` | Exact `go1.24.3` |

To keep the toolchain in step with your module, point at the file that already
declares it:

```yaml
- setup-go:
    with:
      version-file: go.mod
```

It takes the higher of the file's `go` directive and its `toolchain` line,
which is the toolchain a later `go` command would switch to under the default
`GOTOOLCHAIN=auto`, so no later step downloads one of its own. setup-go does
not set `GOTOOLCHAIN`.

| Line | Resolves to |
|------|-------------|
| `toolchain go1.24.3` | Exact `go1.24.3` |
| `go 1.24` or `go 1.24.0` | Newest stable `go1.24.x` |
| `go 1.24.3` | Newest stable `go1.24.x`, at least `go1.24.3` |
| `go 1.25rc1` | Newest stable `go1.25.x`, or the newest `go1.25` prerelease if there is none yet |

The `go` directive is a minimum, not a build target, so setup-go takes the
newest patch that meets it. It never moves to a newer minor. Before Go 1.21 the
directive wasn't enforced, so an old module can declare a Go too old to build
it: if `--version-file` installs a Go that can't build your module, pass
`--version` instead.

## Caching

Caching is on by default. setup-go restores the Go module cache and build cache
before your steps run, and saves them once the job is done — so nothing in
between needs a cache step of its own, and a job that fails, is cancelled or
times out still keeps what it downloaded and compiled.

Pass `--checksum` so the caches refresh when your dependencies change.
CircleCI expands `{{ checksum "go.sum" }}` before setup-go runs, in a `with:`
value and in a `run` command alike:

```yaml
- setup-go:
    with:
      checksum: '{{ checksum "go.sum" }}'
```

When the checksum changes, the module and build caches start from the newest
entry saved in the current 72-hour window, so only what changed is downloaded
or compiled again. Both rotate every 72 hours, which keeps them from growing
without limit.

Add `--golangci-lint-cache` if the job also runs golangci-lint:

```yaml
- setup-go:
    with:
      golangci-lint-cache: true
      checksum: '{{ checksum "go.sum" }}'
```

It caches the directory golangci-lint uses: `$GOLANGCI_LINT_CACHE` if set, and
otherwise `golangci-lint` under the user cache directory (`$XDG_CACHE_HOME` or
`~/.cache` on Linux, `~/Library/Caches` on macOS, `%LocalAppData%` on Windows).
`GOLANGCI_LINT_CACHE=off` turns it off. Set `GOLANGCI_LINT_CACHE` on the job,
not on a later step, so setup-go sees the same value golangci-lint does.

Turn a single cache off with `--build-cache=false`, or all of them with
`--cache=false`. Cache problems never fail the job.

Because the build cache is restored, `go test` can print `ok <package> (cached)`
instead of running a package's tests again. Go replays an earlier result when
nothing the tests depend on has changed: the code, its dependencies, and the
files and environment variables the tests read. With `-json` or `-v`, which
gotestsum uses, the replay still lists every test, so test reports stay
complete. To run the tests every time, pass `-count=1`:

```yaml
- run: go test -count=1 ./...
```

Compiling still uses the build cache, so this costs only the test run itself.

The installed toolchain is cached too, so a fresh executor usually skips the
download entirely.

## Test results

setup-go doesn't write test results itself. To see them in CircleCI, run the
tests through [gotestsum](https://github.com/gotestyourself/gotestsum), which
writes JUnit XML, and store the file it writes:

```yaml
- run: go run gotest.tools/gotestsum@v1.13.0 --junitfile test-results/junit.xml -- ./...
- store_test_results:
    path: test-results
```

If your module declares gotestsum as a tool, with
`go get -tool gotest.tools/gotestsum`, run `go tool gotestsum` instead, so
go.mod pins its version. Either way there is nothing to install: Go is already
on `PATH`, and the module and build caches keep gotestsum from being
downloaded and built again on every run.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--version` | (empty) | Version spec: `stable`, `latest`, `1.24`, `1.24.3`. Without it or `--version-file`, the `go` already on `PATH` is used, and `stable` is installed only if there is none |
| `--version-file` | (empty) | Path to a `go.mod` or `go.work` file; installs the newest patch its `go` directive allows or, if higher, its `toolchain` line. Overrides `--version`. |
| `--detect-only` | false | Use the `go` already on `PATH` instead of installing one, and fail if there is none. `--version` and `--version-file` are ignored |
| `--install-dir` | `~/.cache/setup-go` | Where toolchains are installed |
| `--api-url` | (go.dev) | Base URL to fetch Go from instead of go.dev, e.g. a mirror. It must serve go.dev's JSON release list (`?mode=json&include=all`) and the archives it names, both from that one base URL |
| `--cache` | true | Set to `false` to disable all caching |
| `--go-mod-cache` | true | Cache the Go module cache (`GOMODCACHE`) |
| `--build-cache` | true | Cache the Go build cache (`GOCACHE`) |
| `--golangci-lint-cache` | false | Cache golangci-lint's cache directory |
| `--key` | (empty) | Cache key component, for keeping caches separate — e.g. per module in a monorepo |
| `--checksum` | (empty) | Refresh the caches when this changes — usually `{{ checksum "go.sum" }}` |

## Outputs

Give the step an `id` and later steps can read what it set up with
`${{ steps.<id>.outputs.<name> }}`, in a `with:` value, a `run` command, or a
cache key.

| Output | Type | Description |
|--------|------|-------------|
| `version` | string | The exact Go version that was installed or used, such as `1.24.3`, without the `go` prefix. Asking for `stable` or `1.24` tells you what you asked for; this tells you what you got |
| `path` | string | The toolchain's root directory, its `GOROOT` |

Both are set after a successful install, and with `--detect-only` from the Go
already on `PATH`.

The resolved version is useful in a cache key, since `stable` changes over
time:

```yaml
- setup-go:
    id: go
    with:
      version: stable
- restore_cache:
    keys:
      - deps-${{ steps.go.outputs.version }}-{{ checksum "go.sum" }}
```

## Platform support

Linux, macOS and Windows, on amd64 and arm64.

On Linux it runs on Alpine (musl) without modification, and installs `gcc` and
`musl-dev` there so `CGO_ENABLED=1` builds work.

Windows steps pick the toolchain up in any shell — bash, cmd or PowerShell —
via small forwarding shims rather than symlinks.

Anything `go install` builds is reachable by name too, provided `$GOPATH/bin`
is on `PATH` or does not exist yet: setup-go points a missing one at a
directory that is. One that already exists off `PATH` is left alone, and said
so in the output.
