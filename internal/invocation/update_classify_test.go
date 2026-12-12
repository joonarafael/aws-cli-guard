package invocation_test

import (
	"aws-cli-guard/internal/invocation"
	"testing"
)

const updateCmd = "update"

func TestClassifyUpdate(t *testing.T) {
	t.Parallel()

	for _, testCase := range classifyUpdateCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := invocation.ClassifyUpdate(testCase.args)
			if got != testCase.want {
				t.Fatalf("ClassifyUpdate() = %s, want %s",
					updateDispositionName(got), updateDispositionName(testCase.want))
			}
		})
	}
}

type classifyUpdateCase struct {
	name string
	args []string
	want invocation.UpdateDisposition
}

func classifyUpdateCases() []classifyUpdateCase {
	cases := classifyUpdateRecognizedCases()
	cases = append(cases, classifyUpdateAmbiguousCases()...)

	return append(cases, classifyUpdateOrdinaryCases()...)
}

func classifyUpdateRecognizedCases() []classifyUpdateCase {
	recognized := invocation.UpdateRecognized

	return []classifyUpdateCase{
		{name: "bare", args: []string{awsBin, updateCmd}, want: recognized},
		{name: "help flag", args: []string{awsBin, updateCmd, optHelp}, want: recognized},
		{
			name: "profile after",
			args: []string{awsBin, updateCmd, profileOpt, profileNameProd},
			want: recognized,
		},
		{
			name: "globals around command",
			args: []string{awsBin, "--debug", updateCmd, "--no-cli-pager"},
			want: recognized,
		},
		{
			name: "no verify ssl",
			args: []string{awsBin, "--no-verify-ssl", updateCmd},
			want: recognized,
		},
		{
			name: "endpoint url equals",
			args: []string{awsBin, "--endpoint-url=https://example.com", updateCmd},
			want: recognized,
		},
		{
			name: "unique profile prefix",
			args: []string{awsBin, "--prof", profileNameProd, updateCmd},
			want: recognized,
		},
	}
}

func classifyUpdateAmbiguousCases() []classifyUpdateCase {
	ambiguous := invocation.UpdateAmbiguous

	return []classifyUpdateCase{
		{
			name: "positional help",
			args: []string{awsBin, updateCmd, helpWord},
			want: ambiguous,
		},
		{
			name: "skip flag",
			args: []string{awsBin, updateCmd, "--skip-signature-verification"},
			want: ambiguous,
		},
		{name: "unknown option", args: []string{awsBin, updateCmd, "--foo"}, want: ambiguous},
		{
			name: "unknown option before command",
			args: []string{awsBin, "--bogus", updateCmd},
			want: ambiguous,
		},
		{name: "end of options", args: []string{awsBin, "--", updateCmd}, want: ambiguous},
		{name: "repeated command", args: []string{awsBin, updateCmd, updateCmd}, want: ambiguous},
		{name: "short option", args: []string{awsBin, updateCmd, "-x"}, want: ambiguous},
	}
}

func classifyUpdateOrdinaryCases() []classifyUpdateCase {
	ordinary := invocation.UpdateOrdinary

	return []classifyUpdateCase{
		{name: "help command", args: []string{awsBin, helpWord, updateCmd}, want: ordinary},
		{name: "s3", args: []string{awsBin, "s3", "ls"}, want: ordinary},
		{name: "wrong case", args: []string{awsBin, "UPDATE"}, want: ordinary},
		{
			name: "bundle value is the command word",
			args: []string{awsBin, "--ca-bundle", updateCmd, "s3"},
			want: ordinary,
		},
		{
			name: "invalid output",
			args: []string{awsBin, updateCmd, optOutput, "not-a-choice"},
			want: ordinary,
		},
		{
			name: "empty profile",
			args: []string{awsBin, profileOpt + "=", updateCmd},
			want: ordinary,
		},
		{name: "through sso", args: []string{awsBin, ssoCmd, loginOp}, want: ordinary},
	}
}

func updateDispositionName(disposition invocation.UpdateDisposition) string {
	switch disposition {
	case invocation.UpdateOrdinary:
		return "ordinary"
	case invocation.UpdateRecognized:
		return "recognized"
	case invocation.UpdateAmbiguous:
		return "ambiguous"
	default:
		return "unknown"
	}
}
