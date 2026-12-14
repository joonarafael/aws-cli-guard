package executor_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrapperLoginSessionMismatchDoesNotExec(t *testing.T) {
	t.Parallel()

	root := moduleRoot(t)
	work := t.TempDir()

	writeEnforcePolicy(t, work, promptProfilePolicy())
	writeEnforceGrants(t, work, version2LoginProfileGrantJSON())
	wrapper := build(t, root, filepath.Join(work, "aws"), "./cmd/aws")
	fake := build(t, root, filepath.Join(work, "fake-aws"), "./internal/executor/testdata/fakeaws")
	record := filepath.Join(work, "record.json")

	cmd := exec.CommandContext(
		t.Context(),
		wrapper,
		"sts",
		"get-caller-identity",
		"--profile",
		enforceProfile,
		cancellationSecretArg,
	)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr
	cmd.Env = enforceEnv(t, work, fake, record)
	writeLoginSessionConfig(t, work)

	err := cmd.Run()
	assertExitCode(t, err)
	assertCancellationStderr(t, stderr.String())

	if !strings.Contains(stderr.String(), "aws-guard allow "+enforceProfile) {
		t.Fatalf("stderr = %q", stderr.String())
	}

	if strings.Contains(stderr.String(), "unusable") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	_, statErr := os.Stat(record)
	if statErr == nil {
		t.Fatal("fake AWS must not run when login_session mismatches")
	}
}

func writeLoginSessionConfig(t *testing.T, work string) {
	t.Helper()

	body := "[profile " + enforceProfile + "]\n" +
		"login_session = arn:aws:iam::123456789012:user/alice\n"
	path := filepath.Join(work, "home", "empty-config")

	err := os.WriteFile(path, []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func version2LoginProfileGrantJSON() string {
	return `{
  "version": 2,
  "grants": [
    {
      "profile": "` + enforceProfile + `",
      "expires": "` + enforceGrantExpiry + `",
      "source": {
        "account_id": "",
        "role_arn": "",
        "sso_account_id": "",
        "sso_role_name": "",
        "credential_process": false,
        "source_profile": "",
        "credential_source": "",
        "sso_session": "",
        "sso_start_url": "",
        "sso_region": "",
        "external_id": "",
        "chain": []
      }
    }
  ]
}`
}
