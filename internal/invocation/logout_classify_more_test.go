package invocation_test

import "aws-cli-guard/internal/invocation"

func classifyLogoutAmbiguousCases() []classifyLogoutCase {
	ambiguous := invocation.LogoutAmbiguous

	return []classifyLogoutCase{
		{
			name: "sso logout extra",
			args: []string{awsBin, ssoCmd, logoutOp, wordLeftover},
			want: ambiguous,
		},
		{
			name: "sso logout all",
			args: []string{awsBin, ssoCmd, logoutOp, optAll},
			want: ambiguous,
		},
		{
			name: "all before sso logout",
			args: []string{awsBin, optAll, ssoCmd, logoutOp},
			want: ambiguous,
		},
		{
			name: "sso logout unknown option",
			args: []string{awsBin, ssoCmd, logoutOp, optFoo},
			want: ambiguous,
		},
		{
			name: "logout extra",
			args: []string{awsBin, logoutOp, wordLeftover},
			want: ambiguous,
		},
		{
			name: "logout positional help",
			args: []string{awsBin, logoutOp, helpWord},
			want: ambiguous,
		},
		{
			name: "logout all equals",
			args: []string{awsBin, logoutOp, "--all=true"},
			want: ambiguous,
		},
		{
			name: "logout unknown option",
			args: []string{awsBin, logoutOp, optFoo},
			want: ambiguous,
		},
	}
}

func classifyLogoutAmbiguousOptionCases() []classifyLogoutCase {
	ambiguous := invocation.LogoutAmbiguous

	return []classifyLogoutCase{
		{
			name: "abbreviated all",
			args: []string{awsBin, logoutOp, "--al"},
			want: ambiguous,
		},
		{
			name: nameEndOptions,
			args: []string{awsBin, "--", logoutOp},
			want: ambiguous,
		},
		{
			name: nameShortOpt,
			args: []string{awsBin, logoutOp, "-x"},
			want: ambiguous,
		},
		{
			name: "repeated logout",
			args: []string{awsBin, logoutOp, logoutOp},
			want: ambiguous,
		},
		{
			name: "logout then sso",
			args: []string{awsBin, logoutOp, ssoCmd},
			want: ambiguous,
		},
		{
			name: "unknown option before logout",
			args: []string{awsBin, "--bogus", logoutOp},
			want: ambiguous,
		},
		{
			name: "sso session on logout",
			args: []string{awsBin, logoutOp, optSSOSession, sessionNameDev},
			want: ambiguous,
		},
		{
			name: "device code on sso logout",
			args: []string{awsBin, ssoCmd, logoutOp, "--use-device-code"},
			want: ambiguous,
		},
	}
}

func classifyLogoutOrdinaryCases() []classifyLogoutCase {
	ordinary := invocation.LogoutOrdinary

	return []classifyLogoutCase{
		{name: wordSignup, args: []string{awsBin, wordSignup}, want: ordinary},
		{name: nameSSOLogin, args: []string{awsBin, ssoCmd, loginOp}, want: ordinary},
		{name: "s3", args: []string{awsBin, "s3", "ls"}, want: ordinary},
		{name: nameWrongCase, args: []string{awsBin, "LOGOUT"}, want: ordinary},
		{name: nameHelpCmd, args: []string{awsBin, helpWord, logoutOp}, want: ordinary},
		{
			name: "bundle value is the command word",
			args: []string{awsBin, "--ca-bundle", logoutOp, "s3"},
			want: ordinary,
		},
		{
			name: "unknown value before logout",
			args: []string{awsBin, "--bogus-opt", "somevalue", logoutOp},
			want: ordinary,
		},
		{
			name: "sso then sso",
			args: []string{awsBin, ssoCmd, ssoCmd, logoutOp},
			want: ordinary,
		},
		{
			name: nameEmptyProf,
			args: []string{awsBin, profileOpt + "=", logoutOp},
			want: ordinary,
		},
		{
			name: "invalid output",
			args: []string{awsBin, logoutOp, optOutput, "not-a-choice"},
			want: ordinary,
		},
	}
}
