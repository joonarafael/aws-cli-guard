package invocation_test

import (
	"aws-cli-guard/internal/invocation"
	"fmt"
	"testing"
)

func TestClassifyLogin(t *testing.T) {
	t.Parallel()

	for _, testCase := range classifyLoginCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := invocation.ClassifyLogin(testCase.args)
			if got != testCase.want {
				t.Fatalf("ClassifyLogin() = %s, want %s",
					loginDispositionName(got), loginDispositionName(testCase.want))
			}
		})
	}
}

type classifyLoginCase struct {
	name string
	args []string
	want invocation.LoginDisposition
}

func classifyLoginCases() []classifyLoginCase {
	cases := classifyLoginHandoffCases()
	cases = append(cases, classifyLoginHandoffOptionCases()...)
	cases = append(cases, classifyLoginHandoffTailCases()...)
	cases = append(cases, classifyLoginAmbiguousCases()...)
	cases = append(cases, classifyLoginAmbiguousOptionCases()...)
	cases = append(cases, classifyLoginOrdinaryCases()...)

	return append(cases, classifyLoginOrdinaryParseCases()...)
}

func classifyLoginHandoffCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "bare login",
			args: []string{awsBin, loginOp},
			want: invocation.LoginHandoff,
		},
		{
			name: "remote",
			args: []string{awsBin, loginOp, optRemote},
			want: invocation.LoginHandoff,
		},
		{
			name: "remote repeated",
			args: []string{awsBin, loginOp, optRemote, optRemote},
			want: invocation.LoginHandoff,
		},
		{
			name: "redirect port separate",
			args: []string{awsBin, loginOp, optRedirectPort, "8400"},
			want: invocation.LoginHandoff,
		},
		{
			name: "redirect port equals",
			args: []string{awsBin, loginOp, "--redirect-port=8400"},
			want: invocation.LoginHandoff,
		},
		{
			name: "port zero",
			args: []string{awsBin, loginOp, optRedirectPort, "0"},
			want: invocation.LoginHandoff,
		},
		{
			name: "port above range",
			args: []string{awsBin, loginOp, optRedirectPort, "65536"},
			want: invocation.LoginHandoff,
		},
		{
			name: "negative port",
			args: []string{awsBin, loginOp, optRedirectPort, "-1"},
			want: invocation.LoginHandoff,
		},
	}
}

func classifyLoginHandoffOptionCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "profile before login",
			args: []string{awsBin, profileOpt, profileNameProd, loginOp},
			want: invocation.LoginHandoff,
		},
		{
			name: "profile after login",
			args: []string{awsBin, loginOp, profileOpt, profileNameProd},
			want: invocation.LoginHandoff,
		},
		{
			name: "globals and login options",
			args: []string{
				awsBin,
				"--endpoint-url", "https://example.invalid",
				optOutput, "off",
				optCLIErrorFormat, "yaml",
				loginOp,
				"--region", "us-east-1",
				optHelp,
				optRemote,
				optRedirectPort, "8400",
			},
			want: invocation.LoginHandoff,
		},
		{
			name: "abbreviated profile",
			args: []string{awsBin, "--pro", profileNameProd, loginOp},
			want: invocation.LoginHandoff,
		},
		{
			name: "remote before command",
			args: []string{awsBin, optRemote, loginOp},
			want: invocation.LoginHandoff,
		},
		{
			name: "equals port before command",
			args: []string{awsBin, "--redirect-port=8400", loginOp},
			want: invocation.LoginHandoff,
		},
		{
			name: "separate port before command",
			args: []string{awsBin, optRedirectPort, "8400", loginOp, optRemote},
			want: invocation.LoginHandoff,
		},
	}
}

func classifyLoginAmbiguousCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "positional help",
			args: []string{awsBin, loginOp, helpWord},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "extra word",
			args: []string{awsBin, loginOp, "leftover"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "missing port",
			args: []string{awsBin, loginOp, optRedirectPort},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "empty port",
			args: []string{awsBin, loginOp, "--redirect-port="},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "non integer port",
			args: []string{awsBin, loginOp, optRedirectPort, "not-an-integer-token"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "remote equals",
			args: []string{awsBin, loginOp, "--remote=true"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "unknown option",
			args: []string{awsBin, loginOp, "--foo"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "abbreviated redirect",
			args: []string{awsBin, loginOp, "--redirect-p", "8400"},
			want: invocation.LoginAmbiguous,
		},
	}
}

func loginDispositionName(disposition invocation.LoginDisposition) string {
	switch disposition {
	case invocation.LoginOrdinary:
		return "ordinary"
	case invocation.LoginHandoff:
		return "handoff"
	case invocation.LoginAmbiguous:
		return "ambiguous"
	default:
		return fmt.Sprintf("disposition(%d)", int(disposition))
	}
}
