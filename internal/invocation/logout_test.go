package invocation_test

import (
	"aws-cli-guard/internal/invocation"
	"testing"
)

func TestIsLogout(t *testing.T) {
	t.Parallel()

	for _, testCase := range isLogoutCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := invocation.Parse(testCase.args)
			if got.IsLogout() != testCase.wantLogout {
				t.Fatalf("IsLogout() = %v, want %v (OK=%v cmd=%q op=%q)",
					got.IsLogout(), testCase.wantLogout, got.OK, got.Command, got.Operation)
			}
		})
	}
}

type isLogoutCase struct {
	name       string
	args       []string
	wantLogout bool
}

func isLogoutCases() []isLogoutCase {
	return []isLogoutCase{
		{
			name:       nameSSOLogout,
			args:       []string{awsBin, ssoCmd, logoutOp},
			wantLogout: true,
		},
		{
			name:       "bare logout",
			args:       []string{awsBin, logoutOp},
			wantLogout: true,
		},
		{
			name:       nameLogoutAll,
			args:       []string{awsBin, logoutOp, optAll},
			wantLogout: true,
		},
		{
			name:       "sso logout unknown option",
			args:       []string{awsBin, ssoCmd, logoutOp, optFoo},
			wantLogout: true,
		},
		{
			name:       nameSSOLogin,
			args:       []string{awsBin, ssoCmd, loginOp},
			wantLogout: false,
		},
		{
			name:       wordSignup,
			args:       []string{awsBin, wordSignup},
			wantLogout: false,
		},
		{
			name:       "empty profile fails parse",
			args:       []string{awsBin, optEmptyProfile, logoutOp},
			wantLogout: false,
		},
	}
}
