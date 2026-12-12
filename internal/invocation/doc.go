// Package invocation parses AWS CLI 2.9.0–2.43.7 top-level global options from argv.
//
// Parse sets PrintsAccessKeys for the fixed set of commands that print access keys.
// IsLogin recognizes aws sso login. ClassifyLogin also recognizes aws login
// with --remote and --redirect-port, and reports an unrecognized aws login shape.
// Neither runs the AWS CLI.
// Raising the verified ceiling in internal/cliversion requires rechecking the option
// table and these login forms. --remote and --redirect-port are command options,
// so they do not appear in the cli.json global-option diff.
package invocation
