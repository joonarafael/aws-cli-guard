package gate_test

import (
	"aws-cli-guard/internal/gate"
	"aws-cli-guard/internal/session"
	"bytes"
	"os"
	"strings"
	"testing"
)

//nolint:paralleltest // LstatCharDeviceStats hook.
func TestDecideSessionOffAllowsRecognizedUpdate(t *testing.T) {
	env := gateEnv(t)
	writeGatePolicy(t, env, cliUpdatePolicy("prompt", "deny"))
	writeGateSessions(t, env, gateSessionOffJSON(session.ID()))
	hideControllingTTY(t)

	prev := session.LstatCharDeviceStats
	session.LstatCharDeviceStats = func(path string) (session.CharDeviceStat, error) {
		if path != gateSessionTTYPath {
			return session.CharDeviceStat{}, os.ErrNotExist
		}

		return session.CharDeviceStat{
			Dev:  gateSessionDev,
			Ino:  gateSessionIno,
			Rdev: gateSessionRdev,
		}, nil
	}

	t.Cleanup(func() {
		session.LstatCharDeviceStats = prev
	})

	var stderr bytes.Buffer

	permitted := gate.Decide([]string{gateProgName, updateCommand}, env, "", &stderr)
	if !permitted {
		t.Fatalf("Decide = false, stderr = %q", stderr.String())
	}

	out := stderr.String()
	if !strings.Contains(out, session.SessionOffWarning) {
		t.Fatalf("stderr = %q", out)
	}

	assertNoUpdateWarning(t, out)

	if strings.Contains(out, "aws-cli-guard: error:") {
		t.Fatalf("session off cancelled update: %q", out)
	}
}

func TestDecideSessionOffDoesNotAllowSkipEnv(t *testing.T) {
	t.Parallel()

	env := append(gateEnv(t), updateSkipEnv+"=true")
	writeGatePolicy(t, env, cliUpdatePolicy("allow", "allow"))
	writeGateSessions(t, env, gateSessionOffJSON(session.ID()))

	stderr := decideUpdate(t, env, []string{gateProgName, updateCommand})

	assertGateCancel(t, stderr)
	assertContains(t, stderr, updateSkipReason)
}
