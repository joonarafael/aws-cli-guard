# Isolation deployments

AWS CLI Guard runs as the user who invoked it. Isolation can stop that user from changing policy, grants, session-off state, settings, the cache, the install, and shell startup. It cannot make the wrapper the only way to reach credentials that same user can already read. A credential file or cache the wrapper can read is one the caller can read too. Hiding those files from the agent hides them from the wrapper running inside the same boundary.

The project does not hand credentials across that boundary. A setgid wrapper, or a helper that runs `aws` as another user with `sudo -u`, would do that. The agent still chooses the arguments and the environment. `AWS_CONFIG_FILE` can name a config the agent wrote, and a `credential_process` in that config runs as the other user. An allowed profile can pass `file://` parameters and local `s3 cp` paths that read and write that user's files.

Two deployments match the wrapper as it is today. A separate AWS identity keeps the human's credentials out of the agent's reach. A shared-credential deployment keeps the guard's own files out of the agent's write reach, and the credential bypasses stay open.

## Separate AWS identity

Give the agent its own permission set, role, or account. Run it where the human's AWS files are absent. That includes `~/.aws/credentials` and the CLI caches under `~/.aws`, such as `sso/cache` and `cli/cache`, and any path named by `AWS_CONFIG_FILE` or `AWS_SHARED_CREDENTIALS_FILE`.

IAM is the boundary. The wrapper can still sit on `PATH` inside that identity and apply policy to the agent's own profiles. Absolute path, another `PATH`, an SDK, a missing or spoofed agent marker, and a non-interactive start still skip or defeat the wrapper for those profiles. They do not reach the human's profiles when those files are absent.

The wrapper does not treat a uid or an OS account as an agent. Stricter rules for a recognized agent still depend on the opt-in marker signals in [ARCHITECTURE.md](ARCHITECTURE.md).

## Shared credentials

Use this deployment when the agent runs with the human's credentials. Those credentials stay readable, so an absolute path, another `PATH`, an SDK, and a direct read of the credential files still bypass the wrapper. What this deployment closes is edits to the guard itself.

Guard paths come from the home of the uid that runs `aws`. The lookup uses the user database. When it fails, or the home is empty or not absolute, `HOME` is used with no warning, and a caller who sets `HOME` chooses the tree. [ARCHITECTURE.md](ARCHITECTURE.md#paths) records that fallback, including LDAP/SSSD accounts on the CGO-free build. An account that resolves through the user database keeps its guard files under that home when `HOME` points somewhere else.

A container that mounts the human's `~/.aws` into a different home loads policy from the home of the uid inside that environment. When the agent can write that `config.toml`, the agent chooses the policy that guards the human's credentials. Mount the guard paths that process will read, or leave the human's credentials unmounted.

### Files the agent must not write

Protect these paths from the agent. The defaults use the user-database home. `aws-guard install --prefix` can place the install elsewhere. Protect the prefix you used.

| Kind | Default location |
| --- | --- |
| Config | `~/.config/aws-cli-guard/` (`config.toml`, `settings.toml`) |
| State | `~/.local/state/aws-cli-guard/` (`grants.json`, `sessions.json`) |
| Cache | `~/.cache/aws-cli-guard/` (`cli-version.json`, `updates.json`) |
| Install prefix | `~/.local/share/aws-cli-guard` |
| Shell startup | `~/.bashrc` and `~/.zshrc`, and any later file that sets `PATH` for the shells you run |

`chmod` does not protect a file from its owner. The agent must not own these files, and must not be able to write any directory above them. A writable parent is enough to rename the guard directory aside and put another in its place. A read-only mount holds the files in place for as long as the mount exists, including when the agent is the owner underneath. Another owner holds them when the agent cannot write a parent directory.

The live `aws` path reads policy and grants without a write lock. An allowed profile still runs, and a `prompt` profile still cancels with status 3, when those files are read-only. A missing or unreadable `config.toml` cancels. Settings, grants, and sessions may be absent. A failed cache write does not cancel the command, so a read-only cache still lets an allowed command run.

`cli-version.json` is trusted on the next command. An entry that records the real CLI as older than the supported floor, or as unreadable, runs that CLI with no policy. `updates.json` can print a notice or start the signed update helper. Keep the cache with the other guard paths so the agent cannot write either file.

Writing commands need a view that can write: `aws-guard init`, `allow`, `revoke`, `off`, `on`, `migrate`, `recover`, `install`, `update`, `upgrade`, `shell`, `disable`, and `enable`. Run those as a user who can write the files. Leave the agent's view read-only.

### Permissions

New guard files are `0600` and new guard directories are `0700`. When a command reads a guard file whose mode has a group, other, or execute bit, it prints `aws-cli-guard: warning:` and names the file. The command still runs. Owner-read `0400` and owner `0600` do not warn. Another user can read the file only when a group or other read bit is set, so a policy the agent can read and does not own warns on every command that reads it.

A read-only mount is what keeps a directory mode in place. When the caller owns a directory, a later write through the wrapper runs `chmod` and sets that directory to `0700`. The cache write is the one the live `aws` path attempts. The error is ignored, which is why a read-only cache does not cancel the command, and why an agent who owns the cache directory can restore `0700` and write `cli-version.json`.

### Shell startup

`aws-guard shell bash` appends its `PATH` block to the end of `~/.bashrc`. `aws-guard shell zsh` appends it to `~/.zshrc`. The block runs only when that file is read and execution reaches the end. Stock Debian and Ubuntu `.bashrc` returns immediately when the shell is not interactive, so the block does not run. `bash -c` does not source `.bashrc`. A login shell such as `bash -lc` sources `.bashrc` through the stock Debian and Ubuntu `.profile`, which then returns before the block. Only an interactive zsh reads `.zshrc`. Services and timers read neither file, and a desktop application reads them only when it starts an interactive shell.

A read-only copy of those files does not put the wrapper on `PATH` for those processes. Set the install prefix ahead of the real AWS CLI in the image, the service definition, or the environment that starts the process. Whether Bash and zsh should gain a startup file that non-interactive shells read is a separate decision ([non-interactive startup](https://github.com/joonarafael/aws-cli-guard/issues/100)).

An agent who can write a startup file that runs after the block can replace `PATH`. Protect those files with the guard paths.

## Bypasses by deployment

Open means the agent can still use that bypass. Closed means the deployment stops it. In the separate-identity row, each bypass stays open for the agent's own identity and stays closed for the human's credentials and guard files, because those files are not available.

| Deployment | Absolute path or another `PATH` | SDKs and direct credential reads | Editing guard files or the install | Spoofed or missing agent markers | Started outside an interactive shell |
| --- | --- | --- | --- | --- | --- |
| Same user, no isolation | Open | Open | Open | Open | Open |
| Separate identity | Open for the agent's own CLI | Open for the agent's own credentials | Open for the agent's own guard files | Open for the agent's own wrapper | Open for the agent's own CLI |
| Shared credentials, guard paths not writable | Open | Open | Closed | Open | Open |

In the shared deployment, a read-only `.bashrc` or `.zshrc` leaves the last column open. An image or a service unit that sets `PATH` closes it for processes that inherit that environment. It leaves the absolute-path and SDK columns open.

## Sandboxes

A sandbox that cannot read the human's credential files is the separate-identity deployment, and processes inside it have no AWS access through those files. A sandbox that can read the credentials and cannot write the guard paths is the shared-credential deployment. Some tools can run a single `aws` outside the sandbox. The wrapper is then the route to the credentials when that exemption cannot also run an absolute path or a command that changes `PATH`. The match depends on the tool and the version. This guide does not record per-tool matches ([sandbox recipes](https://github.com/joonarafael/aws-cli-guard/issues/99)).

## Out of scope

This guide does not add a credential broker or a local credential server. It does not add a setgid wrapper or a `sudo -u` helper. It does not recognize agents by OS account ([OS-account detection](https://github.com/joonarafael/aws-cli-guard/issues/98)).

Wrapper behavior stays in [ARCHITECTURE.md](ARCHITECTURE.md). The everyday bypass list stays in the [README limitations](../README.md#limitations).
