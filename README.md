![AWS CLI Guard banner](docs/assets/banner-picture.png)

# AWS CLI Guard

AWS CLI Guard is a local wrapper around AWS CLI v2 that sits earlier on `PATH` and asks for approval before commands run under a guarded profile. You choose **allow**, **prompt**, or **deny** per profile, grant temporary access from your terminal, and optionally apply stricter rules when a coding agent is recognized.

It is meant to reduce accidental misuse—not to replace IAM, SSO, or organizational controls. The wrapper does not evaluate what a profile is permitted to do in AWS; it only enforces your local policy. See [Limitations](#limitations) for what it does not block.

## Quick start

Prerequisites: Linux or macOS, with `curl`, `minisign`, `sha256sum` or `shasum`, and AWS CLI v2 on `PATH`. `install.sh` exits 3 when one of those tools is missing.

Binaries for Linux and macOS (`amd64` and `arm64`) ship on [GitHub Releases](https://github.com/joonarafael/aws-cli-guard/releases). Pin a version and run one line (bash); the example uses **0.4.1**—substitute a newer tag when you install:

```bash
VERSION=0.4.1; curl -fsSL "https://github.com/joonarafael/aws-cli-guard/releases/download/v${VERSION}/install.sh" | sh -s -- --version "$VERSION" && export PATH="$HOME/.local/share/aws-cli-guard:$PATH" && aws-guard shell bash && aws-guard init
```

For zsh, use `aws-guard shell zsh` instead of `aws-guard shell bash`. Re-running the install line upgrades binaries in place. A second `aws-guard init` leaves existing policy and settings unchanged and exits successfully. Run `aws-guard help` to list every control-plane command. `aws-guard <command> --help` or `aws-guard <command> -h` prints that command's row from the same list.

## Limitations

AWS CLI Guard is a PATH-based local wrapper. It makes accidental misuse less likely; it does not guarantee that every process on the machine reaches AWS only through it.

- Invoking the real AWS CLI through an absolute path, a different installation, or a different executable name never hits the wrapper. Another `PATH` does the same.
- A process that does not inherit the wrapper's `PATH`, or a change to `PATH` or the environment, skips it.
- SDKs, other applications, and a credential provider used directly never go through the wrapper.
- Credentials already stored by the CLI or another tool can be read and reused outside it.
- Agent detection is best-effort. Omitting or spoofing its signals defeats it, and a missing signal does not prove the caller is a person.
- A process that can change the installation, `PATH`, or local files can step around the wrapper.
- An AWS CLI older than 2.9.0, or one whose version cannot be read, is handed through after a warning, with no policy.
- This build hands through `aws sso login`, including with `--profile` or `--sso-session`, and `aws login` when the other arguments are known globals, `--remote`, or `--redirect-port`. It also hands through `aws sso logout` when the other arguments are known globals, and `aws logout` when they are known globals or `--all`. Those forms use no policy and no grant. Any other `aws login` or `aws logout` shape cancels. `aws signup` follows the normal guarded path. A later command that uses a profile is still subject to policy.
- Recognized `aws update` is the command plus known globals only. It follows `[cli_update]`. Init sets that action to `prompt`, so the command is refused until the action is `allow`. A profile grant does not approve it. Any other `aws update` shape cancels. So does `--skip-signature-verification`. So does `AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION` set to `true` in any letter case.

For the current terminal session only, `aws-guard off` (with confirmation on the controlling terminal) and `aws-guard on` turn policy off and on. A new terminal starts with policy on. A recognized AI agent still follows policy when detection is on. Writing `sessions.json` under the state directory is a same-user bypass, like editing policy or grants locally. Persistent installation-wide disable is separate (see [Architecture](docs/ARCHITECTURE.md#install-upgrade-and-persistent-disable)). For actual authorization, AWS-side controls remain authoritative.

How to give an agent its own identity, or how to keep guard files outside an agent's write reach when it shares your credentials, is in [Isolation deployments](docs/ISOLATION.md).

## When the wrapper stops a command

A cancellation means AWS CLI Guard stopped the command. The wrapper exits with status **3** and writes the reason to stderr. Every one of those lines starts with `aws-cli-guard: error:` and says the command was not executed. Warnings that leave the command running start with `aws-cli-guard: warning:`.

Status 3 is reserved for this. The real AWS CLI keeps its own codes, including 0, 1, 2, 130, 252, 253, 254, and 255. After an allowed command, the wrapper is gone and the exit code is the CLI's code. The CLI's own output is not prefixed.

The supported AWS CLI is 2.9.0 through the verified ceiling (2.44.11 in this release). An older CLI is run as-is after a warning, with no policy applied ([Limitations](#limitations)). Recognized `aws sso login`, `aws login`, `aws sso logout`, and `aws logout` are handed through without policy ([Limitations](#limitations)). Behavior is documented in [Architecture](docs/ARCHITECTURE.md).

Logging is tight by default: an allowed command adds no extra stderr. Set `AWS_CLI_GUARD_LOG=verbose` for one invocation, or set `level = "verbose"` under `[logging]` in `settings.toml`, to print a troubleshooting decision block on stderr.

## Install

### From a GitHub release

Download `install.sh` for a **pinned** version from [GitHub Releases](https://github.com/joonarafael/aws-cli-guard/releases) (do not rely on a floating `latest` URL). You need **curl**, **minisign**, and **sha256sum** or **shasum** on `PATH`.

```bash
curl -fsSLO "https://github.com/joonarafael/aws-cli-guard/releases/download/vX.Y.Z/install.sh"
sh install.sh --version X.Y.Z
```

`install.sh` downloads the platform archive, `checksums.txt`, and `checksums.txt.minisig`, verifies the minisign signature on `checksums.txt`, then checks the archive SHA-256 from that file. To verify checksums yourself before running the script:

```bash
minisign -Vm checksums.txt -P "$(sed -n '2p' path/to/minisign.pub)"
```

The pinned public key in `install.sh` matches [internal/update/minisign.pub](internal/update/minisign.pub). Compare `install.sh` to the git tag if you need assurance about the script itself.

`install.sh` accepts optional `--prefix` and `--base-url`. Default prefix: `~/.local/share/aws-cli-guard`.

### PATH and shell startup

Put the install prefix **before** the real AWS CLI on `PATH`. After install, run `aws-guard shell bash` or `aws-guard shell zsh` so new terminals pick up the wrapper and Tab completion for `aws-guard` automatically (marked block in `.bashrc` or `.zshrc`). Re-run the same command after an upgrade to refresh the block. Open a new terminal or reload the startup file so completion registers. Remove the block with `aws-guard shell bash --remove` or `aws-guard shell zsh --remove`. Tab completion covers `aws-guard` subcommands, flags, and profile names from your AWS config (and grant profiles for `revoke`); it does not complete AWS CLI service commands—use the AWS CLI’s `aws_completer` for that. Run `aws-guard init` once to create policy files.

### Install layout and disable

`aws-guard install` (or a second run of `install.sh` on an existing prefix) writes or upgrades the wrapper, control plane, persistent-disable script, and manifest under the prefix. Use `aws-guard disable` and `aws-guard enable`, or `aws-cli-guard-disable` in the install directory, to turn policy off or on for the whole installation without uninstalling. A fresh install refuses to overwrite unexpected files in the prefix; upgrades replace the shipped binaries in place.

## After install: approve profiles before commands run

After `aws-guard init`, every profile in `config.toml` defaults to `prompt`, including `default`. Commands such as `aws --version`, `aws help`, `aws configure`, and `aws configure sso` use the `default` profile when you do not pass `--profile`, so they are blocked until you allow that profile or create a grant. `aws sso login`, `aws login`, `aws sso logout`, and `aws logout` are handed through without a grant. `aws update` follows `[cli_update]`, which init sets to `prompt`, until that action is `allow`.

To proceed:

- Grant temporary access: `aws-guard allow <profile> --ttl 8h` (confirm on the controlling terminal).
- Allow a profile permanently in `~/.config/aws-cli-guard/config.toml`, for example `[profiles.dev]` with `action = "allow"`. You can set `approval_ttl` under `[defaults]` for grants created without `--ttl`. Quote profile names that contain dots.
- Inspect policy with `aws-guard policy explain <profile>` and grants with `aws-guard grants list`.
- Turn policy off for this terminal only with `aws-guard off` (with confirmation).

The `default` profile warning appears on stderr before each guarded command that resolves to `default`.

## Upgrade

When the install prefix already holds a valid installation, a second install upgrades in place:

```bash
sh install.sh --version X.Y.Z
# or, with the same prefix on PATH:
aws-guard install
```

You can also run `aws-guard upgrade` explicitly (`aws-guard upgrade [--prefix dir]`). Upgrade recopies the running `aws-guard` build into the prefix. It refreshes `aws`, `aws-guard`, the disable stub, and the manifest. It does not change the recorded real AWS CLI path.

`aws-guard update [--prefix dir] [--version X.Y.Z]` downloads and installs a newer published release from GitHub (minisign plus SHA-256, same order as `install.sh`). It requires a release-stamped running binary (`X.Y.Z`); a local `dev` or other non-release build stops with reinstall instructions for pinned `install.sh` and does not download. After a successful replace it runs the same migrate logic as upgrade.

After a successful replace, upgrade and update run `aws-guard migrate` on your policy and grants files in `~/.config/aws-cli-guard` and `~/.local/state/aws-cli-guard` (or your user-database paths).

If migrate fails after upgrade, stderr prints diagnosis plus recovery steps: use a `*.migrated.*` sibling if one was created, fix the file and run `aws-guard migrate`, use `aws-guard recover policy` or `aws-guard recover grants` on a terminal for corrupt files, or move the config, state, and cache directories aside and run `aws-guard init` to start over. Moving config also moves `settings.toml`; you can move that file back. A broken install prefix can be moved aside and reinstalled without deleting policy.

## Uninstall

Run `aws-guard uninstall [--prefix dir] [--purge]`. The command asks you to type `uninstall` on the terminal before it removes anything. It deletes the install prefix (or only its shipped files when the directory is shared), removes marked Bash or zsh startup blocks for that prefix, and leaves policy, grants, settings, sessions, and cache in place unless you also pass `--purge` and confirm with `purge`. The real AWS CLI is never modified. Open a new terminal afterward.

`--purge` is the only way this command deletes `~/.config/aws-cli-guard`, `~/.local/state/aws-cli-guard`, and `~/.cache/aws-cli-guard` (or your user-database paths).

If the command refuses, use this manual fallback:

1. If the installation is persistently disabled, run `aws-guard enable` first. Uninstall and `aws-guard shell --remove` refuse while the disabled layout is present.
2. If startup integration is a marked block uninstall will not edit, delete the lines from `# aws-cli-guard begin` through `# aws-cli-guard end` by hand in `.bashrc` or `.zshrc`, or use another shell's rc file as needed.
3. For a shared `--prefix`, remove only `aws`, `aws-guard`, `aws-cli-guard-disable`, `aws-cli-guard-manifest`, and partial or incoming artifacts the installer or disable script may leave.
4. Open a new terminal and run `command -v aws`. You should see the real AWS CLI.

## Documentation

- [Design](docs/DESIGN.md) — what the tool is for and how it is meant to behave
- [Architecture](docs/ARCHITECTURE.md) — behavior, on-disk formats, and operator commands
- [Isolation deployments](docs/ISOLATION.md) — a separate agent identity, or guard files kept outside an agent's write reach
- [Security](SECURITY.md) — how to report vulnerabilities
- [Contributing](CONTRIBUTING.md) — build from source, test, release, and send pull requests
- [Findings](docs/FINDINGS.md) — implementation pitfalls (mainly for contributors)
- [Coding style](docs/CODING_STYLE.md) — repository conventions

AI-assisted development notes are in [AGENTS.md](AGENTS.md).
