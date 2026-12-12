package invocation_test

import (
	"aws-cli-guard/internal/invocation"
	"testing"
)

func TestUpdateSkipsVerification(t *testing.T) {
	t.Parallel()

	const key = "AWS_CLI_INSTALL_SKIP_SIGNATURE_VERIFICATION"

	cases := []struct {
		name string
		env  []string
		want bool
	}{
		{name: "unset", env: nil, want: false},
		{name: "empty", env: []string{key + "="}, want: false},
		{name: "true", env: []string{key + "=true"}, want: true},
		{name: "upper", env: []string{key + "=TRUE"}, want: true},
		{name: "mixed", env: []string{key + "=True"}, want: true},
		{name: "padded", env: []string{key + "=true "}, want: false},
		{name: "one", env: []string{key + "=1"}, want: false},
		{name: "yes", env: []string{key + "=yes"}, want: false},
		{name: "false", env: []string{key + "=false"}, want: false},
		{
			name: "first wins",
			env:  []string{key + "=false", key + "=true"},
			want: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := invocation.UpdateSkipsVerification(testCase.env)
			if got != testCase.want {
				t.Fatalf("UpdateSkipsVerification() = %v, want %v", got, testCase.want)
			}
		})
	}
}
