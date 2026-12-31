# Contributing

How to build AWS CLI Guard from source, run tests, cut releases, and send pull requests. End-user install and day-to-day use are in [README.md](README.md).

## Develop

### Prerequisites

- **Go** — same major version as the `go` line in [go.mod](go.mod). Linux and macOS are supported development hosts.
- **C compiler** — required for `make test` (race detector, `CGO_ENABLED=1`). `make build` uses `CGO_ENABLED=0`.
- **minisign** — required for `make test` (release install and auto-update verification tests). 0.x and 2.x both work; with 2.x the tests create Ed25519 keys using `-E` ([FINDINGS.md](docs/FINDINGS.md) F-24). Linux CI uses the distro package. The macOS job installs pinned 0.12.
- **No AWS account** — tests use a fake AWS executable.

Windows is not a supported development or runtime target; `make vet` and `make lint` still type-check `!unix` stubs.

### Day-to-day workflow

```bash
make help
make check    # Go lint, file cap, Markdown lint, vet, race-enabled tests
make build    # bin/aws and bin/aws-guard
make lint-fix
make md-fmt
make md-lint
```

`golangci-lint` is pinned in [go.mod](go.mod) as a `go tool` dependency.

Markdown uses [rumdl](https://github.com/rvben/rumdl), pinned by `RUMDL_VERSION` in the [Makefile](Makefile). The first `make md-lint` or `make md-fmt` downloads it into `.cache/rumdl` with SHA-256 verification.

Run `make check` before pushing. CI runs that gate on Linux, and `make test` plus `make build` on macOS ([.github/workflows/ci.yml](.github/workflows/ci.yml)). Release tags run `make check` before assets ([.github/workflows/release.yml](.github/workflows/release.yml)).

### Dogfooding without installing

```bash
export PATH="$PWD/bin:$PATH"
command -v aws
aws-guard init
aws --version
```

`make build` also stages `bin/aws-cli-guard-disable` for local install testing.

### Installing from a local build

```bash
make build
aws-guard install
# or: aws-guard install --prefix /path/to/dir
```

Default prefix: `~/.local/share/aws-cli-guard`. A second install refuses while files remain. Use `aws-guard shell bash` or `aws-guard shell zsh` for persistent `PATH`, then `aws-guard init` when needed.

Release assets locally:

```bash
make dist VERSION=X.Y.Z
```

Push tag `vX.Y.Z` to create a **draft** GitHub Release; publish manually after verification. Delete a failed draft before re-tagging. Bump `VERSION=` in [README.md](README.md) Quick start when publishing.

Every guarded command, including `aws --version`, goes through policy. The wrapper checks CLI **2.9.0** floor and **2.44.11** verified ceiling ([docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)).

Scratch directories without touching live files:

```bash
CGO_ENABLED=0 go build -tags=awsguard_testpaths -o bin/aws ./cmd/aws
CGO_ENABLED=0 go build -tags=awsguard_testpaths -o bin/aws-guard ./cmd/aws-guard
export AWS_CLI_GUARD_CONFIG_DIR=/path/to/scratch/config
export AWS_CLI_GUARD_STATE_DIR=/path/to/scratch/state
export AWS_CLI_GUARD_CACHE_DIR=/path/to/scratch/cache
export PATH="$PWD/bin:$PATH"
aws-guard init
```

### When the real CLI is not on PATH

```bash
export AWS_CLI_GUARD_REAL_AWS=/usr/local/bin/aws
export PATH="$PWD/bin:$PATH"
```

Integration tests always set `AWS_CLI_GUARD_REAL_AWS`.

### Tests and build tags

`make test` runs with `-tags=awsguard_testpaths`, then runs `go test ./internal/paths` and `./internal/agent` **without** the tag.

Do not run `go test ./...` without the tag: subprocess tests could read your real home directory.

`cli.Run` wires the init update prompt and confirmations to `/dev/tty`. Headless init tests call `Dispatch` and omit the line reader. In a terminal, `cli.Run` for `init` waits until the package timeout.

Session-off unit tests inject `session.ControllingTTY`. Otherwise a development terminal is the session device, and the lstat fallback those tests stub never runs.

### Platform checks

- **Linux** — `ubuntu-24.04` runs `make check`, the build, and the scanners.
- **macOS** — `macos-15` (arm64) runs `make test` and `make build`.

### Integration tests

Subprocess tests in [internal/executor](internal/executor/) compile fakeaws and `./cmd/aws`. Cancellations exit **3** with `aws-cli-guard: error:` on the first lines.

### CI scope

Linux job: `make check`, build, gitleaks, actionlint, ShellCheck, govulncheck report. **govulncheck does not fail the job** — findings land in the job summary and a sticky PR comment ([FINDINGS.md](docs/FINDINGS.md) F-17).

The macOS job runs `make test` and `make build` only. Gitleaks, actionlint, ShellCheck, and govulncheck stay on the Linux job.

The [AWS CLI Ceiling Watch](.github/workflows/aws-cli-ceiling-watch.yml) workflow runs weekly (Mondays 06:17 UTC) and on manual dispatch. It compares the newest AWS CLI v2 tag with the verified ceiling in [internal/cliversion/version.go](internal/cliversion/version.go). When the release is newer, it keeps a single open issue with label `aws-cli-ceiling`, assigns `joonarafael`, and updates the title and body each run. It comments, mentioning joonarafael, when the newest tag changes or when global options in `awscli/data/cli.json` change. When the newest tag matches the ceiling, any open watch issue closes automatically. GitHub may disable scheduled workflows after 60 days without activity in a public repository.

Verbose troubleshooting: `AWS_CLI_GUARD_LOG=verbose` or `level = "verbose"` in `settings.toml`.

## Maintain

Dependabot opens weekly version-update pull requests for Go modules and GitHub Actions ([.github/dependabot.yml](.github/dependabot.yml)). A new release waits three days before it is proposed. Updates in the same ecosystem share one pull request. Security updates ignore that schedule and cooldown. Pins that live only in the Makefile or workflow `env` blocks, such as rumdl, actionlint, and ShellCheck, still need a manual bump.

### Bump golangci-lint

```bash
go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@vX.Y.Z
go mod tidy
```

Align `GOLANGCI_LINT_VERSION` in the [Makefile](Makefile) and [scripts/lint/golangci-config.sh](scripts/lint/golangci-config.sh).

### Bump rumdl

Update `RUMDL_VERSION` in the [Makefile](Makefile).

### Bump Go

Update `go.mod`, `GO_VERSION` in [ci.yml](.github/workflows/ci.yml) and [release.yml](.github/workflows/release.yml), and `run.go` in [.golangci.yml](.golangci.yml).

### Raise the AWS CLI verified ceiling

1. Read AWS CLI changelog since the current ceiling.
2. Start from the open `aws-cli-ceiling` issue; it lists global-option changes in `awscli/data/cli.json`.
3. Update [internal/invocation/globals.go](internal/invocation/globals.go), the login forms in [internal/invocation/login.go](internal/invocation/login.go), the `aws update` form in [internal/invocation/update.go](internal/invocation/update.go) and [internal/invocation/update_form.go](internal/invocation/update_form.go), the signature-skip check in [internal/invocation/update_env.go](internal/invocation/update_env.go), and constants in [internal/cliversion/version.go](internal/cliversion/version.go). `--remote` and `--redirect-port` are `aws login` command options. `--skip-signature-verification` is an `aws update` command option. The `cli.json` global diff does not list them. Recheck botocore `ensure_boolean` for `AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION`, and recheck that the updater download still ignores CLI TLS globals.
4. Add tests.
5. Update ceiling in [README.md](README.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), and this file when it names the ceiling (for example the 2.44.11 note under CI scope).
6. Add a [FINDINGS.md](docs/FINDINGS.md) entry when behavior shifts.
7. Reference the watch issue with `Fixes #N` in the pull request.

### Cut a release

1. Push tag `vX.Y.Z` and wait for the draft **Release** workflow to finish.
2. Download that draft's `checksums.txt` and record its SHA-256, for example `sha256sum checksums.txt`.
3. Sign `checksums.txt` using either path below, then publish only after verification.

#### Sign Release Checksums workflow (recommended)

The [.github/workflows/release-sign.yml](.github/workflows/release-sign.yml) job runs only on `workflow_dispatch`. It does not build assets; the tag **Release** workflow still creates the draft.

1. Actions → **Sign Release Checksums** → Run workflow.
2. Set **tag** to the draft tag (for example `v1.2.3`) and **checksums_sha256** to the digest you computed locally.
3. Approve the **Production** environment after confirming the SHA-256 matches the draft `checksums.txt` you fetched out-of-band.
4. The job downloads that file from the draft, rejects a digest mismatch, signs, verifies against [internal/update/minisign.pub](internal/update/minisign.pub), and uploads `checksums.txt.minisig`.

#### Fully offline

1. `minisign -Sm checksums.txt -s <secret-key-path>`.
2. Upload `checksums.txt.minisig` to the draft release.

#### Finish

1. Verify: `minisign -Vm checksums.txt -P "$(sed -n '2p' internal/update/minisign.pub)"`.
2. Publish the release manually on GitHub.
3. Delete failed drafts before re-tagging. A rebuilt `checksums.txt` needs a new signature.
4. Bump README Quick start `VERSION=`.

The tag **Release** workflow never signs assets. The **Sign Release Checksums** workflow signs only after a human-supplied SHA-256 check and **Production** environment approval; it does not run in the same job as the build. Only the public key in [internal/update/minisign.pub](internal/update/minisign.pub) is in the repository.

## Contribute

- Open a GitHub **issue** before large features; planned work lives in issues, not in docs.
- Never paste credentials or AWS config in issues or PRs.
- Keep pull requests small; target **master**.
- Fill in [.github/pull_request_template.md](.github/pull_request_template.md).
- Behavior and contracts → [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). Intent changes → [docs/DESIGN.md](docs/DESIGN.md). Pitfalls → [docs/FINDINGS.md](docs/FINDINGS.md).
- Follow [docs/CODING_STYLE.md](docs/CODING_STYLE.md) and report security issues per [SECURITY.md](SECURITY.md).

Working agreements for AI agents are in [AGENTS.md](AGENTS.md).

## Project history

The original ADRs, roadmap, and long-form design document are preserved at git tag **`adr-archive`** on commit `a032c80`.
