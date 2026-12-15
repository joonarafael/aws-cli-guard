package complete_test

import (
	"aws-cli-guard/internal/complete"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func completionEnv(line string, point int) []string {
	return []string{
		complete.EnvKey + "=" + complete.EnvValue,
		"COMP_LINE=" + line,
		"COMP_POINT=" + strconv.Itoa(point),
	}
}

func TestRunTopLevelCommands(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	complete.Run(completionEnv("aws-guard ", 10), &out)

	got := out.String()
	if !strings.Contains(got, "allow\n") || !strings.Contains(got, "update\n") {
		t.Fatalf("stdout = %q", got)
	}
}

func TestRunUpdateFlags(t *testing.T) {
	t.Parallel()

	for _, testCase := range updateCompletionCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			complete.Run(completionEnv(testCase.line, len(testCase.line)), &out)

			if out.String() != testCase.want {
				t.Fatalf("stdout = %q, want %q", out.String(), testCase.want)
			}
		})
	}
}

func TestRunPolicyExplainProfiles(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	configPath := filepath.Join(home, "config")

	configBody := "[profile safe]\nregion = us-east-1\n"

	err := os.WriteFile(configPath, []byte(configBody), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	env := completionEnv("aws-guard policy explain ", len("aws-guard policy explain "))
	env = append(env,
		"HOME="+home,
		"AWS_CONFIG_FILE="+configPath,
		"AWS_SHARED_CREDENTIALS_FILE="+filepath.Join(home, "credentials"),
	)

	var out bytes.Buffer

	complete.Run(env, &out)

	if !strings.Contains(out.String(), "safe\n") {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestRunRevokeGrantProfiles(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	stateDir := filepath.Join(home, "state")

	err := os.MkdirAll(stateDir, 0o700)
	if err != nil {
		t.Fatal(err)
	}

	grantsBody := `{
  "version": 1,
  "grants": [
    {
      "profile": "g1",
      "expires": "2099-01-01T00:00:00Z",
      "source": {
        "account_id": "123456789012",
        "role_arn": "arn:aws:iam::123456789012:role/Admin",
        "sso_account_id": "",
        "sso_role_name": "",
        "credential_process": false
      }
    }
  ]
}
`
	grantsPath := filepath.Join(stateDir, "grants.json")

	err = os.WriteFile(grantsPath, []byte(grantsBody), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	env := completionEnv("aws-guard revoke ", len("aws-guard revoke "))
	env = append(env, "AWS_CLI_GUARD_STATE_DIR="+stateDir)

	var out bytes.Buffer

	complete.Run(env, &out)

	got := out.String()
	if !strings.Contains(got, "g1\n") || !strings.Contains(got, "--all\n") {
		t.Fatalf("stdout = %q", got)
	}
}

func TestRunAllowTTLMenu(t *testing.T) {
	t.Parallel()

	line := "aws-guard allow prod --ttl "
	env := completionEnv(line, len(line))

	var out bytes.Buffer

	complete.Run(env, &out)

	got := out.String()
	if !strings.Contains(got, "8h\n") {
		t.Fatalf("stdout = %q", got)
	}
}

func TestRunOmitsUnsafeProfileNames(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	configPath := filepath.Join(home, "config")

	configBody := "[profile bad name]\nregion = us-east-1\n[profile ok]\nregion = us-east-1\n"

	err := os.WriteFile(configPath, []byte(configBody), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	env := completionEnv("aws-guard allow ", len("aws-guard allow "))
	env = append(env,
		"HOME="+home,
		"AWS_CONFIG_FILE="+configPath,
		"AWS_SHARED_CREDENTIALS_FILE="+filepath.Join(home, "credentials"),
	)

	var out bytes.Buffer

	complete.Run(env, &out)

	got := out.String()
	if strings.Contains(got, "bad") {
		t.Fatalf("stdout = %q", got)
	}

	if !strings.Contains(got, "ok\n") {
		t.Fatalf("stdout = %q", got)
	}
}

type updateCompletionCase struct {
	name string
	line string
	want string
}

func updateCompletionCases() []updateCompletionCase {
	return []updateCompletionCase{
		{
			name: "flags",
			line: "aws-guard update ",
			want: "--help\n--prefix\n--version\n-h\n",
		},
		{
			name: "prefix value",
			line: "aws-guard update --prefix ",
			want: "",
		},
		{
			name: "version prefix",
			line: "aws-guard update --prefix /tmp --ver",
			want: "--version\n",
		},
		{
			name: "version flag",
			line: "aws-guard update --prefix /tmp ",
			want: "--version\n",
		},
		{
			name: "version value",
			line: "aws-guard update --version ",
			want: "",
		},
		{
			name: "done",
			line: "aws-guard update --prefix /tmp --version 1.2.3 ",
			want: "",
		},
	}
}

func TestRunUnreadableConfigExitsQuietly(t *testing.T) {
	t.Parallel()

	env := completionEnv("aws-guard allow ", len("aws-guard allow "))
	env = append(env, "AWS_CLI_GUARD_CONFIG_DIR=/nonexistent/dir")

	var out bytes.Buffer

	complete.Run(env, &out)

	if out.Len() != 0 {
		t.Fatalf("stdout = %q", out.String())
	}
}
