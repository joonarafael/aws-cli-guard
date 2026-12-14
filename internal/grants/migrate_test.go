package grants_test

import (
	"aws-cli-guard/internal/grants"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMigrateVersion1PreservesSource(t *testing.T) {
	t.Parallel()

	env := stateDirEnv(t)
	expires := "2026-12-01T12:00:00Z"
	writeGrants(t, env, sampleGrantJSON("admin", expires))

	result, err := grants.Migrate(env, time.Now())
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	if !result.Rewrote || result.FromVersion != 1 || result.Aside == "" {
		t.Fatalf("result: %+v", result)
	}

	asideData, err := os.ReadFile(result.Aside)
	if err != nil {
		t.Fatalf("ReadFile aside: %v", err)
	}

	if !strings.Contains(string(asideData), `"version": 1`) {
		t.Fatal("aside should contain original version 1 bytes")
	}

	got, err := grants.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.Version != 3 || len(got.Grants) != 1 {
		t.Fatalf("file: %+v", got)
	}

	grant := got.Grants[0]
	if grant.Profile != "admin" || grant.Source.RoleARN != "arn:aws:iam::123456789012:role/Admin" {
		t.Fatalf("grant: %+v", grant)
	}

	if len(grant.Source.Chain) != 0 || grant.Source.LoginSession != "" {
		t.Fatal("expected empty chain and login_session without re-fingerprint")
	}
}

func TestMigrateVersion2RewritesToVersion3(t *testing.T) {
	t.Parallel()

	env := stateDirEnv(t)
	body := `{
  "version": 2,
  "grants": []
}
`
	writeGrants(t, env, body)

	result, err := grants.Migrate(env, time.Now())
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	if !result.Rewrote || result.FromVersion != 2 {
		t.Fatalf("result: %+v", result)
	}

	got, err := grants.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.Version != 3 || len(got.Grants) != 0 {
		t.Fatalf("file: %+v", got)
	}
}

func TestMigrateVersion3NoOp(t *testing.T) {
	t.Parallel()

	env := stateDirEnv(t)
	body := `{
  "version": 3,
  "grants": []
}
`
	writeGrants(t, env, body)

	result, err := grants.Migrate(env, time.Now())
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	if result.Rewrote {
		t.Fatalf("result: %+v", result)
	}
}

func TestMigrateMissingFile(t *testing.T) {
	t.Parallel()

	env := stateDirEnv(t)

	_, err := grants.Migrate(env, time.Now())
	if err == nil || !errors.Is(err, grants.ErrMissing) {
		t.Fatalf("err = %v", err)
	}
}

func TestMigrateVersion1EncodesCurrentKeys(t *testing.T) {
	t.Parallel()

	env := stateDirEnv(t)
	writeGrants(t, env, sampleGrantJSON("x", "2026-01-01T00:00:00Z"))

	_, err := grants.Migrate(env, time.Now())
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	raw, err := os.ReadFile(grantsPathFromEnv(t, env))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	var doc struct {
		Version int `json:"version"`
	}

	err = json.Unmarshal(raw, &doc)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if doc.Version != 3 {
		t.Fatalf("version = %d", doc.Version)
	}

	text := string(raw)
	if !strings.Contains(text, `"chain"`) || !strings.Contains(text, `"login_session"`) {
		t.Fatal("expected chain and login_session keys in version 3 output")
	}
}

func TestMigrateVersion2StoresEmptyLoginSession(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	env := []string{
		"HOME=" + home,
		"AWS_CLI_GUARD_STATE_DIR=" + filepath.Join(home, "state"),
	}
	writeAWSConfig(t, env, "[profile admin]\nlogin_session = "+fixtureLoginSession+"\n", "")
	writeGrants(t, env, `{
  "version": 2,
  "grants": [{
    "profile": "admin",
    "expires": "2099-01-01T00:00:00Z",
    "source": {
      "account_id": "",
      "role_arn": "`+fixtureRoleARN+`",
      "sso_account_id": "",
      "sso_role_name": "",
      "credential_process": false,
      "source_profile": "",
      "credential_source": "",
      "sso_session": "",
      "sso_start_url": "",
      "sso_region": "",
      "external_id": "",
      "chain": []
    }
  }]
}
`)

	result, err := grants.Migrate(env, time.Now())
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	if !result.Rewrote || result.FromVersion != 2 {
		t.Fatalf("result: %+v", result)
	}

	got, err := grants.Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.Version != 3 || len(got.Grants) != 1 {
		t.Fatalf("file: %+v", got)
	}

	grant := got.Grants[0]
	if grant.Source.LoginSession != "" || grant.Source.RoleARN != fixtureRoleARN {
		t.Fatalf("grant: %+v", grant)
	}
}
