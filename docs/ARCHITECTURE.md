# Architecture

This document describes how AWS CLI Guard behaves today: decision flow, on-disk state, install layout, and control-plane commands. For product intent see [DESIGN.md](DESIGN.md); for user-facing install and limitations see [README.md](../README.md). Contributor-only pitfalls are in [FINDINGS.md](FINDINGS.md).

## Overview

Two binaries ship from this repository:

- **`aws`** ([cmd/aws/main.go](../cmd/aws/main.go)) — PATH wrapper that enforces policy, then replaces itself with the real AWS CLI on Unix.
- **`aws-guard`** ([cmd/aws-guard/main.go](../cmd/aws-guard/main.go)) — control plane for policy, grants, install, and operator switches.

A third entry mode exists: when `argv[0]` is `aws-cli-guard-update-check`, the wrapper runs the detached update helper and exits without touching AWS.

On Linux and macOS, an allowed command ends in `syscall.Exec` of the resolved real CLI. The wrapper never returns success on that path, so the parent observes the CLI's exit code. Wrapper cancellations exit **3** — reserved so they never collide with AWS CLI codes.

## Package map

Packages live under `internal/`. Arrows are typical call direction (not every import).

| Package | Role |
| --- | --- |
| **agent** | Stdin class + built-in environment-marker recognition → **environ** |
| **awsconfig** | Parse shared/credentials INI without secrets → **environ** |
| **cache** | Cache dir, `cli-version.json`, `updates.json` → **paths**, **decode**, **files**, **cliversion** |
| **cli** | `aws-guard` dispatch → policy, grants, settings, install, sessions, … |
| **cliversion** | Compare `aws-cli/X.Y.Z` to floor and ceiling |
| **decode** | Strict versioned TOML/JSON loaders |
| **diagnose** | Secret-safe corrupt-file hints → **output** |
| **environ** | Lookup in `[]string` environment slices |
| **executor** | Find real `aws`, CLI version gate, exec → **cache**, **gate** |
| **files** | `0700`/`0600`, locks, atomic writes, no symlinks on guard paths |
| **gate** | Wrapper decision path → **policy**, **grants**, **agent**, **update** |
| **grants** | `grants.json` fingerprints and TTL grants → **awsconfig** |
| **install** | Install, upgrade, shell hooks, manifest → **paths**, **files** |
| **invocation** | Global option table, login detection, export commands |
| **output** | `aws-cli-guard:` stderr prefixes, exit 3 cancel |
| **paths** | Config, state, cache, install prefix resolution |
| **policy** | `config.toml` load, evaluate, migrate |
| **session** | Session ID (`getsid`), controlling TTY → **sessions** |
| **sessions** | Append-only `sessions.json` |
| **settings** | `settings.toml` |
| **subject** | Resolve profile subject from argv/env → **invocation** |
| **terminal** | Confirm phrases on `/dev/tty` |
| **update** | Auto-update cache, detached check, in-place replace |
| **verbose** | Tight vs verbose decision logging |
| **version** | Release stamp embedded at link time |

```mermaid
flowchart TB
    cmdAws[cmd/aws] --> executor
    executor --> cliversion
    executor --> gate
    gate --> invocation
    gate --> policy
    gate --> grants
    gate --> agent
    gate --> sessions
    gate --> update
    executor --> execReal[syscall.Exec real aws]
```

## The `aws` decision path

### Before `gate.Decide`

1. **Update-check argv** — if invoked as `aws-cli-guard-update-check`, run helper only.
2. **Log level** — `AWS_CLI_GUARD_LOG` must be `tight` or `verbose` when set; otherwise cancel.
3. **Find real AWS** — walk `PATH` or honor `AWS_CLI_GUARD_REAL_AWS`; skip every wrapper copy; refuse if override points at a wrapper.
4. **CLI version** (Unix) — probe or read `cli-version.json` keyed by session id and binary identity. Below floor **2.9.0** or unreadable: warn and **skip policy**. Between floor and verified ceiling **2.44.11**: run policy. Above ceiling: warn once per session, still run policy.
5. **`gate.Decide`** when policy applies — refusal exits **3**.
6. **`ExecRealAWS`** — failure to start cancels with **3**.

### Inside `gate.Decide`

1. Reconcile verbose level from env + settings (after settings load).
2. **Parse invocation** — global options and command token ([internal/invocation](../internal/invocation)).
3. **Recognized login and logout** — `aws sso login`, and `aws login` whose other arguments are known globals, `--remote`, or `--redirect-port` with an integer, hand off immediately. `aws sso logout` whose other arguments are known globals, and `aws logout` whose other arguments are known globals or `--all`, hand off the same way. Settings, policy, and grants are not loaded. Any other `aws login` or `aws logout` shape cancels with exit 3 before those files are loaded, and the message does not include argv. `aws signup` stays on the guarded path.
4. **Update form** — when the parsed command is `update` and the argv is not `aws update` plus known globals only, cancel with exit 3 before policy load. The message does not include argv. `--skip-signature-verification` is not a global, so that argv cancels here. A failed parse stays on the existing cancellation path.
5. **Signature skip** — a recognized form cancels before policy load when `AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION` is `true` in any letter case. The message does not include the value. At the verified ceiling that spelling is the only one the CLI treats as skipping installer signature verification.
6. **Policy file present** — missing `config.toml` cancels with init guidance.
7. **Subject** — resolve named profile, environment credentials, or unresolved. Warn on the `default` profile. A recognized `aws update` skips that warning.
8. **Load** `settings.toml`, `config.toml`, `grants.json` — corrupt or unsupported versions cancel (**3**).
9. **Caller context** — classify stdin; if `environment_markers` is on, scan catalog env vars; invalid stdin class cancels.
10. **Session off** — unless caller is a recognized agent, honor `sessions.json` `off` for this session id + terminal binding → warn and allow (still runs the wrapper release-check path).
11. **Agent profile rules** — for recognized agents, evaluate `[agents]` actions before ordinary profile rules. A `deny` for the resolved profile still refuses a recognized `aws update`.
12. **CLI update** — a recognized `aws update` with a resolved subject uses `[cli_update]`. `allow` execs without a profile grant. `prompt` and `deny` cancel. An unresolved subject cancels.
13. **Credential export** — `configure export-credentials` and qualifying `configure get` use `[credential_export]`.
14. **Profile + grant** — evaluate profile action; for `prompt`, require matching grant fingerprint and non-expired TTL.
15. **Wrapper release check** — non-blocking read of `updates.json`; may spawn detached `Setsid` helper when auto-update is on. This is the wrapper's own release check in [internal/update](../internal/update).
16. **Allow** — return to executor for exec.

```mermaid
flowchart TD
    start([aws argv]) --> logLevel
    logLevel --> findReal[Find real AWS]
    findReal --> cliVer[CLI version gate Unix]
    cliVer -->|below floor| execSkip[Exec no policy]
    cliVer -->|supported/newer| decide[gate.Decide]
    decide --> login{recognized login?}
    login -->|yes| allowLogin[allow]
    login -->|no| logout{recognized logout?}
    logout -->|yes| allowLogout[allow]
    logout -->|no| updateForm{update form?}
    updateForm -->|cancel| cancel[exit 3]
    updateForm -->|continue| loadState[settings policy grants]
    loadState --> agentCtx[stdin and markers]
    agentCtx --> sessOff{session off?}
    sessOff -->|yes not agent| allowOff[allow]
    sessOff -->|no| rules[agent cli_update export profile grant]
    rules -->|deny| cancel
    rules -->|allow| updates[wrapper release check]
    updates --> exec[Exec real AWS]
    allowLogin --> exec
    allowLogout --> exec
    allowOff --> exec
```

## Policy evaluation

### Subjects

- **Named profile** — from `--profile`, config default, or implied by command.
- **`default`** — explicit or implicit default profile. Each guarded use warns on stderr. A recognized `aws update` skips that warning.
- **Environment credentials** — access key env vars without a profile name.
- **Unresolved** — cannot determine subject; fail closed.

### Precedence (simplified)

Login and logout handoff bypass all policy. An unrecognized `aws login` or `aws logout` shape cancels before policy load. An unrecognized `aws update` shape cancels before policy load. The signature-skip environment value `true` cancels a recognized `aws update` before policy load. Session off bypasses policy for non-agents, including a recognized `aws update`. Recognized agents consult `[agents]` before `[cli_update]` and before normal profile rules. A recognized `aws update` with a resolved subject uses `[cli_update]` in place of the profile grant. `prompt` on `[cli_update]` does not consult grants. Credential-export commands use `[credential_export]` before profile rules. Grants satisfy profile `prompt` only when fingerprint matches.

### Credential export commands

Treated as printing access keys:

- `aws configure export-credentials`
- `aws configure get` with no args, one arg that names a secret field, or more than one arg

Policy key: `[credential_export] action` defaulting to restrictive in generated policy.

### CLI update

`aws update` replaces the installed AWS CLI by downloading and running AWS's install script. It is not an AWS API call.

A recognized form is the command `update` plus known global options only, in any position. `--help` is one of those globals. Any other argument, including a positional such as `help` and the command option `--skip-signature-verification`, cancels with exit 3 before policy load. The message does not include argv. A failed parse keeps the existing cancellation path.

On a recognized form, `AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION` cancels before policy load when its value is `true` in any letter case. At the verified ceiling, that is the only value the CLI treats as skipping installer signature verification. `1` and `yes` do not. The check does not print the value. Session off does not bypass this cancel.

A recognized form then follows the normal load path. There is no default-profile warning, because the command does not use that profile. `[cli_update] action = "allow"` execs the real CLI and does not require a profile grant. `prompt` and `deny` both cancel. A grant does not satisfy `prompt`. An unresolved subject cancels. A recognized agent whose rule for the resolved profile is `deny` still loses before `[cli_update]`.

`aws help update` is the help command, so it stays on the profile path.

The updater download at this ceiling builds its own HTTP session, so CLI TLS globals such as `--no-verify-ssl` do not change that download. Those globals stay on the recognized-form allowlist. Raising the ceiling has to recheck the download and `ensure_boolean`.

Policy key: `[cli_update] action`, `prompt` in generated policy. On versions 1–4 the section is absent and the effective action is `prompt`. A `[cli_update]` key on those versions is invalid.

## Grants

Grants live in `grants.json` under the state directory. Each record has profile name, expiry, and a **source fingerprint** derived from AWS config/credentials files (account ids, role ARNs, SSO fields, login session, chains).

### Chain resolution

When resolving `source_profile`, `credential_source`, or `sso_session`, the walker follows at most **eight** hops, detects cycles, and includes `[sso-session]` metadata in fingerprints. Versions 1 and 2 load for compatibility. New writes use version 3, which requires `chain` and `login_session` on the source and on every hop. An empty `login_session` means the profile has no such key. Versions 1 and 2 reject the key. A loaded older grant treats the value as empty, so a profile or hop whose `login_session` is set stops matching until the user allows it again.

### Match statuses

Grant check returns whether a grant exists, is expired, mismatched on source, or unreadable. Only a current fingerprint match satisfies `prompt`.

## Reading AWS config files

`internal/awsconfig` parses INI aligned with botocore conventions. Secret values are not copied into errors. `AWS_CONFIG_FILE` and `AWS_SHARED_CREDENTIALS_FILE` are honored via the invocation environment slice.

## Global-option parser

`internal/invocation/globals.go` implements AWS CLI global options supported through verified ceiling **2.44.11**, including additions such as `--cli-error-format`, `--output off`, `--help`, and login-related globals. Unknown globals that take values can shift how command and operation are detected — see [FINDINGS.md](FINDINGS.md). `--remote` and `--redirect-port` are `aws login` command options, not globals. The login recognizer accepts them only for that command. `--all` is an `aws logout` command option, not a global. The logout recognizer accepts it only for top-level `aws logout`. `--redirect-port` takes an integer, so that value is not a subcommand.

## On-disk state

### Paths

Guard-owned paths derive from the user database home (`os/user.Current()`). When lookup fails or home is empty/non-absolute, **`HOME`** is used without warning — an accepted bypass for LDAP/SSOD accounts without CGO.

**`XDG_*` is not used.** Production builds ignore `AWS_CLI_GUARD_*_DIR`; those overrides compile only with `awsguard_testpaths` for tests and dogfood scratch dirs.

| Kind | Default location |
| --- | --- |
| Config | `~/.config/aws-cli-guard/config.toml` |
| State | `~/.local/state/aws-cli-guard/grants.json`, `sessions.json` |
| Cache | `~/.cache/aws-cli-guard/cli-version.json`, `updates.json` |
| Install prefix | `~/.local/share/aws-cli-guard` (override with `aws-guard install --prefix`) |

Deployments that keep these paths outside an agent's write reach are described in [ISOLATION.md](ISOLATION.md).

### File guarantees

Writes use private permissions, refuse symlinks on target paths, advisory locks where needed, and atomic replace via partial files. Recovery and migrate copy aside with `.partial.` / `.migrated.` suffix patterns before rewriting.

### Lifecycle

- **Strict decode** — unknown JSON keys, duplicate JSON keys, unknown TOML keys, and wrong `version` cancel loads.
- **Recover** — operator command moves corrupt bytes aside and writes safe defaults.
- **Migrate** — explicit rewrite to newest supported schema; live `aws` never migrates.

## File formats

### `config.toml` (policy)

| Version | Adds |
| --- | --- |
| 1 | `[defaults]`, `[profiles]`, `[credential_export]` |
| 2 | `[environment]` action |
| 3 | `[agents.detection] environment_markers` |
| 4 | `[agents]` default and per-profile actions when markers on |
| 5 | `[cli_update]` action |

`aws-guard init` and `aws-guard recover policy` write **version 5**, the schema `aws-guard migrate` treats as current. That default sets `[defaults]`, `[environment]`, `[credential_export]`, and `[cli_update]` to `prompt` and does not include `[agents]`. Versions 1–4 still load. A `[cli_update]` key on versions 1–4 is invalid. When the section is absent, the effective action is `prompt`. Migrate rewrites versions 1–4 to version 5, adds `[cli_update]` as `prompt`, and leaves a version 5 file unchanged. It does not enable agent detection.

### `grants.json`

| Version | Adds |
| --- | --- |
| 1 | Fingerprint without required `chain` |
| 2 | Required `source.chain` hop list |
| 3 | Required `login_session` on `source` and each hop |

New grants use version 3.

### `settings.toml` (schema 1)

- `[identity].verify` — only `false` allowed today (`true` rejected).
- `[logging].level` — `tight` or `verbose`.
- `[updates].auto` — `true`/`false`; absent section means user was not asked yet (init may prompt).

### `sessions.json` (schema 1)

Records: `session_id`, `effect` (`off`/`on`), `token`, `at`, optional `tty` binding (`path`, `dev`, `ino`, `rdev`). `off` requires terminal binding.

### `cli-version.json` (schema 1)

Per-session cache of CLI version probe vs floor/ceiling.

### `updates.json` (schema 1)

Last check result and user notice state for auto-update.

## Control plane commands

| Command | Terminal | Reads | Writes |
| --- | --- | --- | --- |
| `init` | Optional TTY for update prompt | settings, cache | `config.toml`, `settings.toml` |
| `allow` | Confirm profile on TTY | policy, awsconfig, grants | `grants.json` |
| `revoke` | No | grants | `grants.json` |
| `policy list` | No | policy | — |
| `policy explain` | No | policy, awsconfig | — |
| `config validate` | No | policy | — |
| `grants list` | No | grants | — |
| `recover …` | Confirm per target | respective store | aside + reset |
| `migrate` | No | policy, grants | bump schema versions |
| `install` | No | release bundle | prefix + manifest |
| `upgrade` | No | manifest, policy | recopy running binaries into prefix, migrate |
| `update` | No | manifest, policy, GitHub release | verify archive, replace binaries, migrate; non-release running stamp exits 3 |
| `uninstall` | Confirm `uninstall`; optional `purge` | manifest, startup files | prefix allowlist; optional config, state, cache |
| `off` | TTY confirm + controlling TTY | session | `sessions.json` |
| `on` | No | session | `sessions.json` |
| `disable` / `enable` | disable script uses TTY | manifest | swap `aws` via script |
| `shell bash\|zsh` | No | home | startup file block |
| `help`, `version` | No | embedded version | — |

`init` creates missing `config.toml` and `settings.toml`, leaves existing regular files unchanged, and exits successfully on repeat when both are already present. It still prompts on a terminal for `[updates].auto` when that answer is absent; headless runs leave automatic updates off. Policy validation is `aws-guard config validate`; confirmed policy reset is `aws-guard recover policy`.

`policy explain <profile>` prints the ordinary rule for that profile name. `action` and `basis` are that rule. `precedence` repeats the basis name. `grant` is `required` when the ordinary action is `prompt`, and `not used` otherwise. Optional `approval_ttl` is unchanged. `credential_export` and `cli_update` stay file-level actions. `cli_update` prints the effective action, which is `prompt` when the section is absent. Explain does not read `grants.json` and does not classify the current process. Identity lines come from the AWS config fingerprint when that read succeeds.

When `[agents.detection]` was present on load, explain prints `environment_markers` as `true` or `false`. When a recognized caller would use an `[agents]` rule for this profile, explain also prints `agent_action`, `agent_basis`, `agent_precedence`, and `agent_grant`. `agent_precedence` repeats that agent basis name. `agent_grant` follows `agent_action` the same way `grant` follows `action`. A loaded policy includes `[agents]` actions only when `environment_markers` is true, so those agent lines appear together with `environment_markers: true`.

`aws-guard <command> --help` and `aws-guard <command> -h` print that command's help-table row on stdout and exit 0 when the flag is the only argument after the command name. Any other usage error still exits 3.

## Agent detection

Three policy switches under `[agents.detection]` (see schema version 3+). Built-in catalog today:

| Variable | Evidence |
| --- | --- |
| `CURSOR_AGENT` | Observed on Cursor 3.29.9 |
| `CLAUDE_CODE_CHILD_SESSION` | Vendor-documented for Claude Code v2.1.172+; ordinary IDE terminals do not set it |

`CLAUDECODE` is intentionally excluded because human IDE shells set it.

Test builds with `awsguard_testpaths` also honor `AWS_CLI_GUARD_TEST_AGENT`.

Recognition sets caller context to **recognized agent**; only then do `[agents]` profile actions apply. Session off is **not** honored for recognized agents when detection is on.

## Session off

`aws-guard off` appends an `off` record keyed by session id (`getsid`) and bound to the controlling terminal device. `aws-guard on` clears effect for the session.

macOS resolves tty device path via `fcntl(F_GETPATH)` where needed. New terminals may reuse kernel session ids, so binding uses tty identity, not session id alone.

Recognized agents ignore session off when agent rules are active — policy still applies.

## Install, upgrade, and persistent disable

### Prefix layout

Default prefix: `~/.local/share/aws-cli-guard`. Reserved sibling names include `aws`, `aws-guard`, `aws-cli-guard-disable`, `aws.aside`, `aws-cli-guard-disabled`, `aws.incoming`, `real_aws` reference in manifest, and `aws-cli-guard-manifest`.

### Manifest (seven lines)

`version=`, `aws=`, `aws_guard=`, `real_aws=`, `disable_script=`, `aside=`, `marker=` — absolute paths, fixed order.

Install uses **exclusive create** (`O_CREAT|O_EXCL`) so a partial install cannot clobber an existing file.

### Persistent disable

`aws-cli-guard-disable` (POSIX `sh`) swaps wrapper → `aws.aside`, installs stand-in `aws` that execs manifest `real_aws`, and writes a marker file. `enable` restores from aside. Confirms phrase on `/dev/tty`. Refuses symlinks on swap targets.

`aws-guard disable`/`enable` invoke the same script logic via the installed copy.

### Shell startup

`aws-guard shell bash|zsh` inserts a marked block into `.bashrc` or `.zshrc`: a `PATH` export, a zsh-only `bashcompinit` guard when `complete` is not already a builtin, a function that sets `AWS_CLI_GUARD_COMPLETE=1` and runs the installed `aws-guard`, and `complete -C` naming that function. The `complete -C` argument contains no `=`. zsh's `bashcompinit` passes that argument to `compdef`, which reads an argument containing `=` as `command=service` (F-28). The export single-quotes the install prefix and double-quotes `$PATH`, so a new shell keeps its existing path with the prefix first. Running the command again replaces a marked block whose interior differs, including a legacy three-line `PATH`-only block, one that left `$PATH` inside single quotes, or a completion block that embedded the environment assignment in `complete -C`. Non-interactive Bash on stock Debian and Ubuntu returns before a block at the end of `.bashrc`. Non-interactive zsh does not read `.zshrc`. [ISOLATION.md](ISOLATION.md) describes what that means for agents.

When the shell invokes the completer, it runs `aws-guard` with `AWS_CLI_GUARD_COMPLETE=1`. Dispatch handles that before normal subcommand parsing: it reads `COMP_LINE` and `COMP_POINT`, prints candidates on stdout, and exits 0. That path is read-only (no grants, policy writes, or confirmations) and is not a policy bypass for real commands.

### Uninstall

`aws-guard uninstall` removes one install prefix and startup blocks that match that prefix. Preflight reads the manifest and startup files; it refuses while persistent disable artifacts are present, when installed `aws` or `aws-guard` are not wrappers this binary can verify, or when manifest `real_aws` would be removed. It unlinks only reserved prefix names plus `.partial.*` crash siblings; the manifest is removed last so a rerun can finish. A shared prefix directory stays when other files remain. Startup editing removes a marked block whose first interior line is the current export for this prefix or the legacy single-quoted `$PATH` form (F-21), and whose remaining interior lines are either absent (legacy `PATH`-only block), exactly the completion lines this binary writes, or exactly the pre-F-28 lines that embedded the environment assignment in `complete -C`. Any other marked shape exits 3 without writes. With `--purge`, a second confirmation deletes only recognized files under config, state, and cache (including `.partial.`, `.corrupt.`, and `.migrated.` siblings). Partial prefix removal exits 3 and skips purge.

## Releases and auto-update

Tag `v*` triggers the draft **Release** workflow building four platform archives, `checksums.txt`, and `install.sh`. That workflow does not sign anything.

A separate **Sign Release Checksums** workflow (`workflow_dispatch`, GitHub Environment **Production** with required reviewers) may sign the draft's `checksums.txt`: the operator supplies the file's SHA-256 after verifying it out-of-band, a reviewer approves the environment, the job re-downloads `checksums.txt` from the draft, rejects a digest mismatch, signs with `MINISIGN_SECRET_KEY` (not available to the build job), checks the signature against [internal/update/minisign.pub](../internal/update/minisign.pub), and uploads `checksums.txt.minisig`. Maintainers may still sign offline and upload the signature by hand.

Release verification order (install script and auto-update helper):

1. Download the platform archive, `checksums.txt`, and `checksums.txt.minisig`.
2. Verify the minisign signature on the exact `checksums.txt` bytes against the public key in [internal/update/minisign.pub](../internal/update/minisign.pub) (also pinned in [install.sh](../install.sh)). The trusted comment must name `file:checksums.txt`.
3. Verify the archive SHA-256 line in `checksums.txt`, then unpack.

`aws-guard update [--prefix dir] [--version X.Y.Z]` downloads a newer published release when the running binary's stamp is `X.Y.Z`. A `dev` or other non-release stamp exits 3 before any network or prefix change and stderr points at pinned `install.sh`. The prefix manifest `version=` line is the floor when it is also `X.Y.Z`; otherwise the running stamp is the floor. Explicit older versions exit 3; equal versions exit 0 without downloading. The command follows the verification order above, never changes manifest `real_aws`, strips AWS credential environment variables before HTTP, holds `updates.json` locked for cache writes, and ignores `[updates] auto` (it does not spawn the detached helper). `aws-guard upgrade` recopies the local running binaries instead of contacting GitHub.

Auto-update (when enabled in settings):

- Live `aws` only reads cache and may spawn detached helper — no network in the hot path.
- Helper follows the verification order above, replaces install prefix binaries, runs migrate when needed.
- Helper never writes `real_aws` in the manifest.

Fixed GitHub org/repo URLs and the release public key are compiled into the updater; notices surface through cache state in `updates.json`.

## Output, exit status, and logging

| Prefix | Meaning |
| --- | --- |
| `aws-cli-guard: error:` | Cancellation; exit **3** |
| `aws-cli-guard: warning:` | Command still runs |
| other `aws-cli-guard:` detail | Diagnosis, profile, grant hints |

Verbose mode prints a decision block (policy load paths, subject, grant status). Secrets and raw env values are redacted.

## Platform support

Supported: Linux and macOS on `amd64` and `arm64`. Windows builds compile `!unix` stubs; the wrapper does not exec there.

CI runs `make test` and `make build` on `macos-15` (arm64). The Linux job still runs `make check` and the scanners.

## How tests are built

- **`make test`** uses `-tags=awsguard_testpaths` and re-tests `internal/paths` and `internal/agent` without the tag.
- Integration tests spawn `./cmd/aws` as a subprocess with [fakeaws](../internal/executor/testdata/fakeaws) as real CLI — `syscall.Exec` cannot be asserted in-process.
- Race detector enabled (`CGO_ENABLED=1`) for tests; release build stays `CGO_ENABLED=0`.

Never run an untagged `go test ./...` against your real home directory.

## Policy file sections (version 5)

`[defaults]` sets default `action` and `approval_ttl` for profiles without overrides.

`[profiles.<name>]` sets `action` per profile. Profile names with dots must be quoted in TOML.

`[environment]` applies when the subject is environment credentials (access key env vars).

`[credential_export]` applies to configure export/get commands that would print keys.

`[cli_update]` applies to a recognized `aws update`. `allow` runs it without a profile grant. `prompt` and `deny` refuse. `prompt` does not use a grant.

`[agents.detection]` holds `environment_markers` (boolean). When false or absent, built-in markers are not consulted.

`[agents]` holds `default` and `[agents.profiles.<name>]` actions. Valid only when `environment_markers` is true and at least one agent action exists.

Unknown keys at a given schema version fail validation with a field path in the error.

## Recover and migrate

`aws-guard recover <target>` moves the live file aside (`*.recover.*` pattern) and writes init-safe defaults after terminal confirmation. Targets: `policy`, `grants`, `settings`, `cache` (rebuild directory), `sessions`.

`aws-guard migrate` copies aside (`*.migrated.*`) then rewrites policy versions 1–4 to version 5 and grants versions 1 and 2 to version 3 when needed. The policy rewrite adds `[cli_update]` as `prompt`. The grants rewrite stores an empty `login_session` and leaves the rest of each stored fingerprint unchanged. It does not enable agent detection or add agent keys the user never set. A policy file this binary just created is already version 5, so migrate does not copy it aside. The live `aws` path never calls migrate.

## Verbose decision block

When logging is verbose, stderr may include: effective paths (user-database vs `HOME` fallback), loaded schema versions, stdin class, agent recognition result, grant fingerprint status, and the rule that refused. Values that could contain secrets are omitted or redacted.
