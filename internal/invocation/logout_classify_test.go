package invocation_test

import (
	"aws-cli-guard/internal/invocation"
	"fmt"
	"testing"
)

func TestClassifyLogout(t *testing.T) {
	t.Parallel()

	for _, testCase := range classifyLogoutCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := invocation.ClassifyLogout(testCase.args)
			if got != testCase.want {
				t.Fatalf("ClassifyLogout() = %s, want %s",
					logoutDispositionName(got), logoutDispositionName(testCase.want))
			}
		})
	}
}

type classifyLogoutCase struct {
	name string
	args []string
	want invocation.LogoutDisposition
}

func classifyLogoutCases() []classifyLogoutCase {
	cases := classifyLogoutHandoffCases()
	cases = append(cases, classifyLogoutHandoffOptionCases()...)
	cases = append(cases, classifyLogoutAmbiguousCases()...)
	cases = append(cases, classifyLogoutAmbiguousOptionCases()...)

	return append(cases, classifyLogoutOrdinaryCases()...)
}

func classifyLogoutHandoffCases() []classifyLogoutCase {
	handoff := invocation.LogoutHandoff

	return []classifyLogoutCase{
		{name: nameSSOLogout, args: []string{awsBin, ssoCmd, logoutOp}, want: handoff},
		{name: "bare logout", args: []string{awsBin, logoutOp}, want: handoff},
		{name: nameLogoutAll, args: []string{awsBin, logoutOp, optAll}, want: handoff},
		{name: "all before logout", args: []string{awsBin, optAll, logoutOp}, want: handoff},
		{
			name: "logout all repeated",
			args: []string{awsBin, logoutOp, optAll, optAll},
			want: handoff,
		},
		{name: nameHelpFlag, args: []string{awsBin, logoutOp, optHelp}, want: handoff},
		{
			name: "sso logout help",
			args: []string{awsBin, ssoCmd, logoutOp, optHelp},
			want: handoff,
		},
	}
}

func classifyLogoutHandoffOptionCases() []classifyLogoutCase {
	handoff := invocation.LogoutHandoff

	return []classifyLogoutCase{
		{
			name: "profile before sso logout",
			args: []string{awsBin, profileOpt, profileNameProd, ssoCmd, logoutOp},
			want: handoff,
		},
		{
			name: "profile between sso and logout",
			args: []string{awsBin, ssoCmd, profileOpt, profileNameProd, logoutOp},
			want: handoff,
		},
		{
			name: "profile after sso logout",
			args: []string{awsBin, ssoCmd, logoutOp, profileOpt, profileNameProd},
			want: handoff,
		},
		{
			name: "sso logout endpoint",
			args: []string{awsBin, ssoCmd, logoutOp, optEndpointURL, "https://example.invalid"},
			want: handoff,
		},
		{
			name: "logout endpoint equals",
			args: []string{awsBin, optEndpointURL + "=https://example.invalid", logoutOp},
			want: handoff,
		},
		{
			name: "logout no verify ssl",
			args: []string{awsBin, "--no-verify-ssl", logoutOp, optAll},
			want: handoff,
		},
		{
			name: "abbreviated profile",
			args: []string{awsBin, "--pro", profileNameProd, logoutOp},
			want: handoff,
		},
		{
			name: "globals around logout",
			args: []string{
				awsBin,
				"--debug",
				logoutOp,
				optAll,
				"--no-cli-pager",
				optOutput, wordOff,
			},
			want: handoff,
		},
	}
}

func logoutDispositionName(disposition invocation.LogoutDisposition) string {
	switch disposition {
	case invocation.LogoutOrdinary:
		return dispOrdinary
	case invocation.LogoutHandoff:
		return "handoff"
	case invocation.LogoutAmbiguous:
		return dispAmbiguous
	default:
		return fmt.Sprintf("disposition(%d)", int(disposition))
	}
}
