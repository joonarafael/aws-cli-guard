// Package gate decides whether the aws wrapper may hand off to the real AWS CLI.
//
// Decide honors AWS_CLI_GUARD_LOG and settings.toml [logging] level for verbose
// decision-path lines on stderr. It recognizes login and logout and returns before
// loading settings, policy, or grants. An unrecognized aws login or aws logout
// shape, an unrecognized aws update shape, and a recognized aws update that skips
// installer signature verification, also return before those loads. Otherwise it
// loads settings, policy, and grants, classifies stdin, applies
// optional environment-marker recognition, agent profile rules for recognized callers,
// [cli_update] for a recognized aws update, credential-export and profile rules, and
// writes secret-safe cancellation output to stderr when execution is refused.
package gate
