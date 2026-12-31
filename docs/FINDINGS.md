# Findings log

This file is for **contributors**: non-obvious discoveries that changed code or policy. Operators and end users should rely on [README.md](../README.md), [DESIGN.md](DESIGN.md), and [ARCHITECTURE.md](ARCHITECTURE.md). Routine design choices belong in ARCHITECTURE, not here.

Entries are append-only. If behavior changes, add a note under the original entry rather than rewriting history.

## F-01: Environment variables could redirect policy and grants

Date: 2026-11-01

Found: Early designs allowed `AWS_CLI_GUARD_*_DIR`, `XDG_*`, and symlinked `HOME/.aws` layouts to relocate guard config, state, and cache.

Why it mattered: A process that controls environment could point the wrapper at attacker-controlled policy while the user believes defaults apply.

What we do now: Paths come from the user database home with `HOME` fallback only. `XDG_*` is ignored. `AWS_CLI_GUARD_*_DIR` compiles only under `awsguard_testpaths`.

Where: [internal/paths](../internal/paths/)

## F-02: CGO-free os/user reads only /etc/passwd

Date: 2026-11-01

Found: Without CGO, `os/user.Current()` does not see LDAP/SSSD nss entries.

Why it mattered: Corporate laptops could resolve a different home from `HOME` than from the user database, shifting guard paths unexpectedly.

What we do now: Accept `HOME` fallback without canceling; document as a bypass in README and [DESIGN.md](DESIGN.md).

Where: [internal/paths/home.go](../internal/paths/home.go)

## F-03: Two wrapper copies on PATH recurse forever

Date: 2026-11-01

Found: Each wrapper skipped only itself on `PATH`, so two builds handed off to each other indefinitely.

Why it mattered: Dogfood plus installed wrapper broke every command.

What we do now: Skip candidates that share file identity or the same Go `buildinfo` main package as the running wrapper. No re-entry env marker — that would break nested `aws` from `credential_process`.

Where: [internal/executor/find.go](../internal/executor/find.go)

## F-04: encoding/json silently keeps the last duplicate key

Date: 2026-10-28

Found: Standard library JSON unmarshaling does not reject duplicate object keys.

Why it mattered: `grants.json` could contain two `profile` keys; the silent winner could hide an attack.

What we do now: Pre-scan JSON objects with a custom duplicate-key detector before decode.

Where: [internal/decode/json_scan.go](../internal/decode/json_scan.go)

## F-05: go-toml Error() can quote file contents

Date: 2026-10-28

Found: Pelletier go-toml error strings may include snippets of the parsed document.

Why it mattered: Policy files can hold sensitive account labels; errors must stay secret-safe.

What we do now: Copy only `Key()` and `Position()` into wrapper errors.

Where: [internal/decode/toml.go](../internal/decode/toml.go)

## F-06: Go panics print argument values

Date: 2026-11-01

Found: Stack traces and panic values include function parameters.

Why it mattered: Passing access keys or tokens into helpers could leak in crash output.

What we do now: Keep secrets out of parameters; redact verbose stacks.

Where: [DESIGN.md](DESIGN.md) secret-handling themes; [internal/output](../internal/output/)

## F-07: Version 1 grant fingerprints ignored credential chains

Date: 2026-11-02

Found: Fingerprints without `source_profile`, `credential_source`, and `sso_session` chains could match the wrong grant.

Why it mattered: A grant for a development hop profile could approve production after config edits.

What we do now: Grants schema v2 requires `chain`; migrate rewrites v1 files.

Where: [internal/grants](../internal/grants/)

## F-08: Unknown global options shift command detection

Date: 2026-11-16

Found: Globals with values added in AWS CLI 2.32–2.40 (`--cli-error-format`, `--output off`, `--help`, `aws login`, `login_session`) change how argv is classified.

Why it mattered: `configure get` and login flows could be misidentified, skipping or misapplying policy.

What we do now: Parser table through ceiling 2.44.11. Recognized `aws login` hands off. Grants schema v3 stores `login_session` on the source and on each chain hop.

Follow-up (2026-12-12): Recognized `aws login` hands off. An unrecognized `aws login` shape cancels. `login_session` fingerprints are unchanged. See F-25.

Follow-up (2026-12-14): Versions 1 and 2 still load and reject a `login_session` key. A loaded older grant treats the value as empty, so a profile or chain hop with `login_session` set stops matching until `aws-guard allow`. Migrate rewrites versions 1 and 2 to version 3 and stores an empty `login_session`, leaving the rest of each stored fingerprint unchanged.

Where: [internal/invocation/globals.go](../internal/invocation/globals.go), [internal/grants](../internal/grants/)

## F-09: Darwin terminal check on /dev/null returns ENODEV

Date: 2026-11-05

Found: `TIOCGETA` on `/dev/null` is `ENODEV`, not `ENOTTY`.

Why it mattered: Stdin classification thought `/dev/null` was a TTY.

What we do now: Treat `ENODEV` like non-tty for classification.

Where: [internal/agent/classify_unix.go](../internal/agent/classify_unix.go)

## F-10: macOS stat fields and Fsync durability differ

Date: 2026-11-02

Found: Linux `syscall.Stat_t` fields and `Fsync` semantics differ from Darwin; naive `syscall.Fsync` is not durable on macOS.

Why it mattered: CLI version cache keys and partial files could be wrong or torn after crash.

What we do now: Platform stat shims; `os.File.Sync` for writes (uses `F_FULLFSYNC` on macOS).

Where: [internal/executor/stat_linux.go](../internal/executor/stat_linux.go), [internal/executor/stat_darwin.go](../internal/executor/stat_darwin.go), [internal/files/write_unix.go](../internal/files/write_unix.go)

## F-11: Kernel session IDs are reused across terminals

Date: 2026-11-08

Found: `getsid` alone does not identify a physical terminal session across disconnect/reconnect.

Why it mattered: Session-off records could leak across terminals sharing a session id.

What we do now: Bind `off` records to controlling tty device identity; macOS uses `fcntl(F_GETPATH)`.

Where: [internal/session](../internal/session/), [internal/sessions](../internal/sessions/)

## F-12: CLAUDECODE is set in ordinary IDE terminals

Date: 2026-11-08

Found: `CLAUDECODE` appears in human IDE shells; `CLAUDE_CODE_CHILD_SESSION` is inherited into screen and background launchers.

Why it mattered: False positives would block legitimate human use or miss agents depending on choice.

What we do now: Catalog excludes `CLAUDECODE`; documents child-session marker with pinned vendor version.

Where: [internal/agent/markers_catalog.go](../internal/agent/markers_catalog.go)

## F-13: rename replaces existing install files

Date: 2026-11-14

Found: Using rename without exclusive create could replace an existing wrapper mid-install.

Why it mattered: Partial upgrades could leave an inconsistent prefix.

What we do now: Installer uses `O_CREAT|O_EXCL` for new install files.

Where: [internal/install](../internal/install/)

## F-14: Upgrading could truncate the running binary

Date: 2026-11-14

Found: Replacing `aws` in the install prefix while executing from that file truncates the mapped executable.

Why it mattered: In-place upgrade from the installed wrapper could self-corrupt.

What we do now: Same-file check refuses unsafe replace paths.

Where: [internal/install](../internal/install/), [internal/update](../internal/update/)

## F-15: Wrapper cannot network after exec or export env to shell

Date: 2026-11-14

Found: After `exec`, no wrapper code runs; before `exec`, network stalls the user command. Child `aws-guard off` cannot export state to the parent shell.

Why it mattered: Auto-update and session state need side channels.

What we do now: Detached `Setsid` update helper; per-session cache files; session-off persisted in `sessions.json` only.

Where: [internal/update](../internal/update/), [internal/cache](../internal/cache/)

## F-16: syscall.Exec breaks in-process integration tests

Date: 2026-11-01

Found: The wrapper process disappears on allow, so `go test` cannot assert exec in-process.

Why it mattered: Untagged tests could touch the developer's real policy paths.

What we do now: Subprocess tests with `awsguard_testpaths` and fakeaws; document in [CONTRIBUTING.md](../CONTRIBUTING.md).

Where: [internal/executor/testenv_test.go](../internal/executor/testenv_test.go)

## F-17: govulncheck crashes or moves with Go pin

Date: 2026-11-14

Found: Pinned `govulncheck` against newer toolchains can crash; stdlib findings shift when Go version changes.

Why it mattered: Blocking CI on flaky scanner output hid real regressions.

What we do now: Report findings in job summary and PR comment; job does not fail on vulncheck alone.

Where: [scripts/ci/govulncheck-report.sh](../scripts/ci/govulncheck-report.sh)

## F-18: AWS CLI v1 and v2 tags share one repository

Date: 2026-11-16

Found: `aws/aws-cli` carries both `1.*` and `2.*` tags. Tag lists from `git ls-remote` are not semver-ordered. Patch releases can add global options (for example `2.39.6` added `--help`).

Why it mattered: A naive "latest tag" scan or a comment on every weekly run would miss v2 releases or spam the tracker when only the version string moved.

What we do now: Filter `2.*`, sort numerically, and diff `awscli/data/cli.json` global options on every ahead-of-ceiling release—not only on minor bumps.

Where: [scripts/ci/aws-cli-ceiling-watch.sh](../scripts/ci/aws-cli-ceiling-watch.sh)

## F-19: A development terminal changes the test suite

Date: 2026-11-18

Found: CI has no controlling terminal. `cli.Run` for `init` then fails to open `/dev/tty` and stays headless. Session-off matching does the same and falls through to the lstat hook. In a terminal both opens succeed: init reads a line from the developer, and session-off compares the live device with the fixture.

Why it mattered: `make check` sat in `internal/cli` until the 10-minute package timeout. With a terminal attached, session-off tests failed instead of hanging.

What we do now: Headless init tests call `Dispatch` with no line reader, and a pty subprocess checks that path still exits. Session-off unit tests inject `ControllingTTY`. The Linux wrapper test binds the record to the live controlling terminal when the process has one.

Where: [internal/cli/init_test.go](../internal/cli/init_test.go), [internal/session/apply.go](../internal/session/apply.go)

## F-20: Checksums alone do not authenticate release assets

Date: 2026-11-21

Found: `checksums.txt` ships from the same GitHub release URL as the tar archives. SHA-256 there detects corruption and casual tampering after download, not a publisher substitute or workflow compromise that rebuilds matching hashes.

Why it mattered: Treating checksum-only verification as publisher authentication would overstate what install and auto-update guarantee.

What we do now: Maintainers sign `checksums.txt` offline or via the **Sign Release Checksums** workflow (**Production** environment, out-of-band SHA-256 input, separate from the build workflow). `install.sh` and the update helper verify that signature (pinned public key) before SHA-256 checks. The draft **Release** workflow does not hold the signing secret.

Where: [install.sh](../install.sh), [internal/update/minisign.go](../internal/update/minisign.go), [internal/update/minisign.pub](../internal/update/minisign.pub)

## F-21: Single quotes around `$PATH` drop the rest of the path

Date: 2026-12-11

Found: The shell startup block and the post-install export hint wrapped the whole assignment in single quotes: `export PATH='prefix:$PATH'`.

Why it mattered: Bash and zsh do not expand `$PATH` inside single quotes. The next shell's `PATH` was the prefix plus a literal `$PATH` entry, so ordinary commands disappeared.

What we do now: Quote the prefix alone and write `"$PATH"` so the shell expands it at startup. Re-running `aws-guard shell` replaces a marked block that still uses the old line. An apostrophe in a prefix is escaped as `'\''`; newlines and apostrophes are still rejected before the file is written.

Where: [internal/install/shell_edit.go](../internal/install/shell_edit.go)

## F-22: dash echo breaks JSON for jq

Date: 2026-12-11

Found: On Debian and Ubuntu, `/bin/sh` is dash, and dash `echo` interprets `\n` as a newline. `jq` 1.7 rejects raw U+0000–U+001F characters inside JSON strings.

Why it mattered: The ceiling watch passed `gh issue list --json` through `echo` into `jq`. The job exited 5 and left the watch issue on a stale tag.

What we do now: Write that JSON with `printf '%s\n'`.

Where: [scripts/ci/aws-cli-ceiling-watch.sh](../scripts/ci/aws-cli-ceiling-watch.sh)

## F-23: Init wrote a policy schema the same release migrates

Date: 2026-12-11

Found: `aws-guard init` and `aws-guard recover policy` wrote `config.toml` at schema version 2. Migrate treats anything older than version 4 as stale, and upgrade runs migrate on a same-version reinstall.

Why it mattered: Installing twice, or recovering policy and then upgrading, rewrote a file this binary had just created and left a `config.toml.migrated.*` copy. Enforcement did not change.

What we do now: Init and recover write version 4, the migrate target, with the same three `prompt` sections and no agent keys. The write version and the migrate target are the same constant. Versions 1–3 still migrate, still copy aside, and still do not enable agent detection.

Note (2026-12-12): Init and recover now write version 5. Version 4 is no longer the migrate target. See F-26.

Where: [internal/policy/default.go](../internal/policy/default.go), [internal/policy/load.go](../internal/policy/load.go)

## F-24: Minisign 2 writes SLH-DSA keys the tests cannot verify

Date: 2026-12-12

Found: Minisign 2.0, which Homebrew installs as `minisign`, generates SLH-DSA keys by default. Signatures go to `.minisig2`. The public-key algorithm tag is `SL`.

Why it mattered: `make test` on the macOS runner failed. `aead.dev/minisign` rejected the key (`invalid public key algorithm 19539`), and the install tests looked for `checksums.txt.minisig`, which that CLI no longer writes.

What we do now: The macOS CI job installs pinned minisign 0.12, which still creates Ed25519 keys and `.minisig` files. Linux CI keeps the distro package. Release verification stays on Ed25519.

Note (2026-12-31): Minisign 2.0.1 accepts `-E` on `-G` and then creates an Ed25519 key. Signing with that key needs no flag, writes `.minisig`, and `-E` together with `-s` is an error. The test helpers and the signing script's self-test pass `-E` only when `minisign -h` lists it, because 0.x rejects it.

Where: [.github/workflows/ci.yml](../.github/workflows/ci.yml), [internal/install/minisign_helpers_test.go](../internal/install/minisign_helpers_test.go), [internal/update/minisign_helpers_test.go](../internal/update/minisign_helpers_test.go), [scripts/ci/release-sign-checksums.sh](../scripts/ci/release-sign-checksums.sh)

## F-25: aws login --redirect-port occupies the operation slot

Date: 2026-12-12

Found: `aws login` is a top-level command. Its `--redirect-port` option takes an integer and is not a global. The global parser stores that integer in the operation field. On `aws sso login`, value options come after the word `login`, so the operation stays `login`.

Why it mattered: A handoff that requires an empty operation misses `aws login --redirect-port 8080`. A handoff of every argv whose first positional is `login` skips policy when an unknown value-taking option sits in front of `login` and the real CLI parses a different command.

What we do now: Hand off `aws sso login` as before. Hand off `aws login` when every other argument is a known global, `--remote`, or `--redirect-port` with an integer value, in any position. Any other `aws login` shape cancels with exit 3 before policy load, and the message does not include argv. Hand off `aws sso logout` when every other argument is a known global, and `aws logout` when every other argument is a known global or `--all`. Any other `aws logout` shape cancels the same way. `aws signup` stays on the guarded path. The CLI still checks that the port is between 1 and 65535.

Where: [internal/invocation/login.go](../internal/invocation/login.go), [internal/invocation/login_form.go](../internal/invocation/login_form.go), [internal/invocation/logout.go](../internal/invocation/logout.go), [internal/invocation/logout_form.go](../internal/invocation/logout_form.go)

## F-26: aws update is a local installer, and its skip check is a boolean string

Date: 2026-12-12

Found: `aws update`, present since AWS CLI 2.36.0, downloads and runs the official install script. It is not an AWS API call. The wrapper treated a bare `aws update` as the implicit `default` profile. `[credential_export]` only adds a refusal. It does not replace the profile grant. botocore `ensure_boolean`, which the CLI uses for `AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION` at ceiling 2.43.7, is true only for the case-insensitive string `true`. `1` and `yes` do not skip verification, and the value is not trimmed. The updater download builds its own HTTP session, so `--no-verify-ssl` does not change that download.

Why it mattered: Allowing the command through the default profile would also allow every other default-profile command. Copying the export gate would still require a default-profile grant when `[cli_update]` is `allow`. Treating every non-empty environment value as a skip would refuse values the CLI ignores. Treating only the exact spelling `true` would miss `TRUE`.

What we do now: Schema version 5 adds `[cli_update]`, default `prompt`. `prompt` and `deny` refuse, and a grant does not satisfy `prompt`. `allow` runs a recognized `aws update` without a profile grant. Unrecognized shapes cancel before policy load. The environment value cancels only when it matches `true` in any case. Versions 1–4 still load. The section is rejected on those versions, and a missing section behaves as `prompt`.

Where: [internal/policy](../internal/policy/), [internal/invocation/update.go](../internal/invocation/update.go), [internal/invocation/update_form.go](../internal/invocation/update_form.go), [internal/invocation/update_env.go](../internal/invocation/update_env.go), [internal/gate](../internal/gate/)

## F-27: A non-release running stamp must stop foreground update

Date: 2026-12-15

Found: `cache.VersionNewer` parses non-numeric version parts as zero, so stamp `dev` compares as `0.0.0` and every real release looks newer.

Why it mattered: `aws-guard update` could treat a development build as infinitely old and download or downgrade an installation when `--version` was set.

What we do now: Foreground update runs only when the running stamp matches `^[0-9]+\\.[0-9]+\\.[0-9]+$`. Any other stamp exits 3 before network or prefix changes and stderr points at pinned `install.sh`.

Where: [internal/cli/update.go](../internal/cli/update.go), [internal/update/apply_unix.go](../internal/update/apply_unix.go), [internal/cache/updates_validate.go](../internal/cache/updates_validate.go)

## F-28: zsh compdef rejects a complete -C argument that contains =

Date: 2026-12-17

Found: `aws-guard shell` registered completion with `complete -C` and an argument of `AWS_CLI_GUARD_COMPLETE=1` plus the installed `aws-guard` path. zsh loads `complete` from `bashcompinit` and passes those arguments to `compdef`. When the first `compdef` argument contains `=`, every argument is read as `command=service`.

Why it mattered: A new zsh printed two `compdef` errors and did not register Tab completion for `aws-guard`. Bash's builtin `complete` accepted the same line. Dropping the old line from uninstall recognition would make `aws-guard uninstall` exit 3 for a startup block this binary used to write.

What we do now: The block defines a function that sets `AWS_CLI_GUARD_COMPLETE=1` and runs the installed `aws-guard`. `complete -C` names that function, so the argument has no `=`. Re-running `aws-guard shell` replaces a marked block that still embeds the assignment. Uninstall removes that older block as well as the current one. A hand-edited completion line inside the markers still exits 3.

Where: [internal/install/shell_complete.go](../internal/install/shell_complete.go), [internal/install/shell_edit.go](../internal/install/shell_edit.go)
