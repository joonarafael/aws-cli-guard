package invocation

import (
	"aws-cli-guard/internal/environ"
	"strings"
)

// updateSkipVerificationEnv is the AWS CLI variable that skips installer
// signature verification for aws update. botocore ensure_boolean, at the
// verified ceiling, treats only the case-insensitive string true as true.
// 1 and yes do not skip verification. Values are not trimmed.
const updateSkipVerificationEnv = "AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION"

// UpdateSkipsVerification reports whether env would make a recognized aws update
// skip installer signature verification. The value is not copied into the result.
func UpdateSkipsVerification(env []string) bool {
	value, ok := environ.Lookup(updateSkipVerificationEnv, env)
	if !ok {
		return false
	}

	return strings.EqualFold(value, "true")
}
