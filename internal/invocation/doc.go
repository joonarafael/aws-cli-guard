// Package invocation parses AWS CLI 2.9.0–2.44.11 top-level global options from argv.
//
// Parse sets PrintsAccessKeys for the fixed set of commands that print access keys.
// IsLogin recognizes aws sso login. ClassifyLogin also recognizes aws login
// with --remote and --redirect-port, and reports an unrecognized aws login shape.
// ClassifyLogout recognizes aws sso logout when every other argument is a known
// global, and aws logout when every other argument is a known global or --all.
// Any other logout shape is unrecognized. ClassifyUpdate recognizes aws update
// when every other argument is a known global, and reports any other aws update
// shape. UpdateSkipsVerification reports the
// AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION values that skip installer signature
// checks at this ceiling: only the case-insensitive string true.
// These classifiers do not run the AWS CLI.
// Raising the verified ceiling in internal/cliversion requires rechecking the option
// table, these login and logout forms, the aws update form, and that boolean.
// --remote and --redirect-port are aws login command options. --all is an aws logout
// command option. --skip-signature-verification is an aws update command option.
// Those options do not appear in the cli.json global diff. Recheck that the updater
// download still ignores CLI TLS globals.
package invocation
