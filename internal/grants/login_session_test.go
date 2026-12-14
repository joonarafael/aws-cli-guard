package grants_test

import (
	"aws-cli-guard/internal/grants"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

const (
	fixtureLoginSession      = "arn:aws:iam::123456789012:user/alice"
	fixtureLoginSessionOther = "arn:aws:iam::999999999999:user/bob"
	loginGrantExpiry         = "2099-01-01T00:00:00Z"
	loginProfile             = "signin"
)

func TestFingerprintReadsLoginSession(t *testing.T) {
	t.Parallel()

	env := homeEnv(t)
	writeAWSConfig(t, env, loginProfileConfig(loginProfile, fixtureLoginSession), "")

	got, err := grants.Fingerprint(env, loginProfile)
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}

	if got.LoginSession != fixtureLoginSession {
		t.Fatalf("LoginSession = %q", got.LoginSession)
	}
}

func TestCurrentLoginSessionChangeMismatches(t *testing.T) {
	t.Parallel()

	env := homeEnv(t)
	writeAWSConfig(t, env, loginProfileConfig(loginProfile, fixtureLoginSession), "")

	current, err := grants.Fingerprint(env, loginProfile)
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	same := []grants.Grant{{
		Profile: loginProfile,
		Expires: now.Add(time.Hour),
		Source:  current,
	}}

	if !grants.Current(same, loginProfile, now, current) {
		t.Fatal("expected equal login_session to match")
	}

	stored := current
	stored.LoginSession = fixtureLoginSessionOther
	changed := []grants.Grant{{
		Profile: loginProfile,
		Expires: now.Add(time.Hour),
		Source:  stored,
	}}

	if grants.Current(changed, loginProfile, now, current) {
		t.Fatal("expected changed login_session to mismatch")
	}
}

func TestCurrentLoginSessionAppearsMismatches(t *testing.T) {
	t.Parallel()

	env := homeEnv(t)
	writeAWSConfig(t, env, loginProfileConfig(loginProfile, fixtureLoginSession), "")

	current, err := grants.Fingerprint(env, loginProfile)
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	list := []grants.Grant{{
		Profile: loginProfile,
		Expires: now.Add(time.Hour),
		Source:  emptySource(),
	}}

	if grants.Current(list, loginProfile, now, current) {
		t.Fatal("expected new login_session to mismatch")
	}
}

func TestCurrentLoginSessionOnHopMismatches(t *testing.T) {
	t.Parallel()

	env := homeEnv(t)
	writeAWSConfig(t, env, loginHopConfig(fixtureLoginSession), "")

	current, err := grants.Fingerprint(env, "role")
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}

	if len(current.Chain) != 1 || current.Chain[0].LoginSession != fixtureLoginSession {
		t.Fatalf("hop = %+v", current.Chain)
	}

	stored := current
	stored.Chain = append([]grants.ChainHop(nil), current.Chain...)
	stored.Chain[0].LoginSession = ""

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	list := []grants.Grant{{
		Profile: "role",
		Expires: now.Add(time.Hour),
		Source:  stored,
	}}

	if grants.Current(list, "role", now, current) {
		t.Fatal("expected hop login_session to mismatch")
	}
}

func TestLoadVersion2PlainRoleStillMatches(t *testing.T) {
	t.Parallel()

	env := homeAndStateEnv(t)
	config := "[profile admin]\nrole_arn = " + fixtureRoleARN + "\naccount_id = 123456789012\n"
	writeAWSConfig(t, env, config, "")
	writeGrants(t, env, plainRoleV2GrantJSON())

	loaded, err := grants.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	current, err := grants.Fingerprint(env, "admin")
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !grants.Current(loaded.Grants, "admin", now, current) {
		t.Fatal("expected version 2 role grant to match")
	}
}

func TestLoadVersion2RejectsLoginSession(t *testing.T) {
	t.Parallel()

	body := grantFileJSON(2, v2SourceFields(`"login_session": ""`))
	assertInvalidGrantKey(t, body, "grants.0.source.login_session")
}

func TestLoadVersion1RejectsLoginSession(t *testing.T) {
	t.Parallel()

	body := grantFileJSON(1, v1SourceFields(`"login_session": ""`))
	assertInvalidGrantKey(t, body, "grants.0.source.login_session")
}

func TestLoadVersion2RejectsHopLoginSession(t *testing.T) {
	t.Parallel()

	body := grantFileJSON(2, sourceWithHop(false, true))
	assertInvalidGrantKey(t, body, "grants.0.source.chain.0.login_session")
}

func TestLoadVersion3MissingLoginSession(t *testing.T) {
	t.Parallel()

	body := grantFileJSON(3, v2SourceFields(""))
	assertInvalidGrantKey(t, body, "grants.0.source.login_session")
}

func TestLoadVersion3MissingHopLoginSession(t *testing.T) {
	t.Parallel()

	body := grantFileJSON(3, sourceWithHop(true, false))
	assertInvalidGrantKey(t, body, "grants.0.source.chain.0.login_session")
}

func TestLoadVersion3EmptyLoginSession(t *testing.T) {
	t.Parallel()

	env := stateDirEnv(t)
	writeGrants(t, env, grantFileJSON(3, v2SourceFields(`"login_session": ""`)))

	got, err := grants.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.Version != 3 || got.Grants[0].Source.LoginSession != "" {
		t.Fatalf("file: %+v", got)
	}
}

func homeAndStateEnv(t *testing.T) []string {
	t.Helper()

	home := t.TempDir()

	return []string{
		"HOME=" + home,
		"AWS_CLI_GUARD_STATE_DIR=" + filepath.Join(home, "state"),
	}
}

func loginProfileConfig(profile, session string) string {
	return "[profile " + profile + "]\nlogin_session = " + session + "\n"
}

func loginHopConfig(session string) string {
	return "[profile signin]\nlogin_session = " + session +
		"\n\n[profile role]\nrole_arn = " + fixtureRoleARN + "\nsource_profile = signin\n"
}

func assertInvalidGrantKey(t *testing.T, body, key string) {
	t.Helper()

	env := stateDirEnv(t)
	writeGrants(t, env, body)

	_, err := grants.Load(env)
	if err == nil {
		t.Fatal("expected invalid grants file")
	}

	grErr, ok := errors.AsType[*grants.Error](err)
	if !ok || grErr.Kind != grants.KindInvalid || grErr.Key != key {
		t.Fatalf("got %v", err)
	}
}
