package cli_test

import (
	"aws-cli-guard/internal/cli"
	"aws-cli-guard/internal/output"
	"bytes"
	"strings"
	"testing"
)

const (
	commandHelpLong    = "--help"
	commandHelpShort   = "-h"
	commandHelpProfile = "not-a-real-profile"
)

type commandHelpReject struct {
	name   string
	args   []string
	usage  string
	hidden string
}

func TestCommandHelpPrintsTableRow(t *testing.T) {
	t.Parallel()

	var listOut, listErr bytes.Buffer

	status := cli.Run([]string{progName, "help"}, nil, &listOut, &listErr)
	if status != 0 {
		t.Fatalf("status = %d, want 0", status)
	}

	if listErr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", listErr.String())
	}

	list := listOut.String()

	for _, name := range cli.HelpTableCommandNames() {
		for _, flag := range []string{commandHelpLong, commandHelpShort} {
			t.Run(name+" "+flag, func(t *testing.T) {
				t.Parallel()

				var stdout, stderr bytes.Buffer

				got := cli.Run([]string{progName, name, flag}, nil, &stdout, &stderr)
				if got != 0 {
					t.Fatalf("status = %d, want 0; stderr = %q", got, stderr.String())
				}

				if stderr.Len() != 0 {
					t.Fatalf("stderr = %q, want empty", stderr.String())
				}

				assertCommandHelpRow(t, name, list, stdout.String())
			})
		}
	}
}

func TestCommandHelpDoesNotReplaceInvocation(t *testing.T) {
	t.Parallel()

	for _, testCase := range commandHelpRejectCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer

			status := cli.Run(testCase.args, nil, &stdout, &stderr)
			if status != output.CancelStatus {
				t.Fatalf("status = %d, want %d", status, output.CancelStatus)
			}

			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}

			want := "aws-cli-guard: error: " + testCase.usage
			if !strings.Contains(stderr.String(), want) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), want)
			}

			if testCase.hidden != "" && strings.Contains(stderr.String(), testCase.hidden) {
				t.Fatalf("stderr echoed %q: %q", testCase.hidden, stderr.String())
			}
		})
	}
}

func commandHelpRejectCases() []commandHelpReject {
	return []commandHelpReject{
		{
			name:   "flag after profile",
			args:   []string{progName, allowSubcommand, commandHelpProfile, commandHelpLong},
			usage:  allowUsage,
			hidden: commandHelpProfile,
		},
		{
			name:   "flag then extra arg",
			args:   []string{progName, allowSubcommand, commandHelpLong, cliExtraArg},
			usage:  allowUsage,
			hidden: "",
		},
		{
			name:   "policy subcommand flag",
			args:   []string{progName, policySubcommand, policyListSubcommand, commandHelpLong},
			usage:  "usage: aws-guard policy list|explain <profile>",
			hidden: "",
		},
		{
			name:   "shell subcommand short flag",
			args:   []string{progName, shellSubcommand, shellBash, commandHelpShort},
			usage:  "usage: aws-guard shell bash|zsh [--prefix dir] [--remove]",
			hidden: "",
		},
		{
			name:   "recover target flag",
			args:   []string{progName, recoverSubcommand, recoverPolicy, commandHelpLong},
			usage:  "usage: aws-guard recover policy|grants|settings|cache|sessions",
			hidden: "",
		},
		{
			name:   "unknown command",
			args:   []string{progName, unknownCommand, commandHelpLong},
			usage:  "usage: aws-guard <command>",
			hidden: unknownCommand,
		},
		{
			name:   "flag with value",
			args:   []string{progName, migrateSubcommand, commandHelpLong + "=1"},
			usage:  "usage: aws-guard migrate",
			hidden: "",
		},
	}
}

func assertCommandHelpRow(t *testing.T, name, list, stdout string) {
	t.Helper()

	if strings.Count(list, stdout) != 1 {
		t.Fatalf("stdout is not one help-table row: %q", stdout)
	}

	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("stdout lines = %d, want 2: %q", len(lines), stdout)
	}

	fields := strings.Fields(lines[0])
	if len(fields) == 0 || fields[0] != name {
		t.Fatalf("synopsis = %q, want command %s", lines[0], name)
	}

	if !strings.HasPrefix(lines[0], "  ") || strings.HasPrefix(lines[0], "   ") {
		t.Fatalf("synopsis indentation = %q", lines[0])
	}

	if !strings.HasPrefix(lines[1], "    ") || strings.HasPrefix(lines[1], "     ") {
		t.Fatalf("description indentation = %q", lines[1])
	}
}
