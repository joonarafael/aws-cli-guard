// Package complete implements read-only shell tab completion for aws-guard.
//
// When AWS_CLI_GUARD_COMPLETE is set, Dispatch runs this package instead of
// control-plane commands. It reads COMP_LINE and COMP_POINT, prints matching
// candidates on stdout, and never writes policy or emits aws-cli-guard messages.
package complete
