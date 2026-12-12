package invocation_test

import "aws-cli-guard/internal/invocation"

func classifyLoginHandoffTailCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "sso login redirect port",
			args: []string{awsBin, ssoCmd, loginOp, optRedirectPort, "34535"},
			want: invocation.LoginHandoff,
		},
		{
			name: "sso login device code",
			args: []string{awsBin, ssoCmd, loginOp, "--use-device-code"},
			want: invocation.LoginHandoff,
		},
		{
			name: "help flag",
			args: []string{awsBin, loginOp, optHelp},
			want: invocation.LoginHandoff,
		},
	}
}

func classifyLoginAmbiguousOptionCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "abbreviated remote",
			args: []string{awsBin, loginOp, "--rem"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "repeated command",
			args: []string{awsBin, loginOp, loginOp},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "port then extra",
			args: []string{awsBin, loginOp, optRedirectPort, "8400", "leftover"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "end of options",
			args: []string{awsBin, "--", loginOp},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "short option",
			args: []string{awsBin, loginOp, "-x"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "sso session on login",
			args: []string{awsBin, loginOp, "--sso-session", "dev"},
			want: invocation.LoginAmbiguous,
		},
		{
			name: "second port not integer",
			args: []string{awsBin, loginOp, optRedirectPort, "8400", optRedirectPort, "abc"},
			want: invocation.LoginAmbiguous,
		},
	}
}

func classifyLoginOrdinaryCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "logout",
			args: []string{awsBin, logoutOp},
			want: invocation.LoginOrdinary,
		},
		{
			name: "logout all",
			args: []string{awsBin, logoutOp, "--all"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "signup",
			args: []string{awsBin, "signup"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "wrong case",
			args: []string{awsBin, "LOGIN"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "prefix of login",
			args: []string{awsBin, "logi"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "sso logout",
			args: []string{awsBin, ssoCmd, logoutOp},
			want: invocation.LoginOrdinary,
		},
		{
			name: "help command",
			args: []string{awsBin, helpWord, loginOp},
			want: invocation.LoginOrdinary,
		},
	}
}

func classifyLoginOrdinaryParseCases() []classifyLoginCase {
	return []classifyLoginCase{
		{
			name: "empty profile",
			args: []string{awsBin, profileOpt + "=", loginOp},
			want: invocation.LoginOrdinary,
		},
		{
			name: "invalid error format",
			args: []string{awsBin, loginOp, optCLIErrorFormat, "bogus"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "s3 ls",
			args: []string{awsBin, "s3", "ls"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "remote on s3",
			args: []string{awsBin, optRemote, "s3", "ls"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "redirect port on s3",
			args: []string{awsBin, optRedirectPort, "8400", "s3", "ls"},
			want: invocation.LoginOrdinary,
		},
		{
			name: "non integer port before other command",
			args: []string{awsBin, optRedirectPort, "abc", loginOp},
			want: invocation.LoginOrdinary,
		},
	}
}
