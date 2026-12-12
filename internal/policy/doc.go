// Package policy loads and validates the user policy file (config.toml).
//
// Callers pass an environment slice; this package does not read os.Environ.
// Load reads through paths.ConfigFile and files.ReadRegular, then decodes
// strictly with internal/decode. Evaluate maps a loaded policy and a credential
// subject to allow, prompt, or deny for profile policy. Version 3 adds optional
// [agents.detection] for the environment-markers switch. Version 4 adds optional
// agent action keys; EvaluateForCaller applies them to recognized named profiles.
// Version 5 adds [cli_update]. Versions 1–4 still load. A [cli_update] key on
// those versions is invalid, and a missing section behaves as prompt.
// EvaluateExport applies [credential_export]. EvaluateCLIUpdate applies
// [cli_update] for a recognized aws update; prompt does not consult grants.
// EvaluateGrant applies grant checking for profile prompt. The aws wrapper calls
// Load, Evaluate, EvaluateExport, EvaluateCLIUpdate, and EvaluateGrant through
// internal/gate. Recover moves a broken policy file aside and writes the init
// default. That default is the current schema and does not enable agent detection.
// Corruption builds the corrupt-file note that gate prints after output.Cancel;
// it does not write stderr itself.
package policy
