//go:build unix

//nolint:testpackage // exercises ApplyUpdate with release fixtures.
package update

import (
	"aws-cli-guard/internal/install"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"aead.dev/minisign"
)

const (
	applyTestStamp020 = "0.2.0"
	applyTestStamp030 = "0.3.0"
)

func baseApplyOptions(
	prefix string,
	env []string,
	client ReleaseClient,
	pub *minisign.PublicKey,
) ApplyOptions {
	return ApplyOptions{ //nolint:exhaustruct_v5 // tests set stamp and version per case.
		Stamp:            applyTestStamp020,
		Prefix:           prefix,
		Env:              env,
		Client:           client,
		Goos:             runtime.GOOS,
		Goarch:           runtime.GOARCH,
		ReleasePublicKey: pub,
	}
}

func TestApplyUpdateRejectsDevStamp(t *testing.T) {
	t.Parallel()

	_, err := ApplyUpdate(ApplyOptions{Stamp: "dev"}) //nolint:exhaustruct_v5 // stamp only.
	if !errors.Is(err, ErrNonReleaseStamp) {
		t.Fatalf("err = %v, want ErrNonReleaseStamp", err)
	}
}

func TestApplyUpdateInstallsLatest(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)
	setManifestStamp(t, prefix, applyTestStamp020)

	release := startReleaseServer(t, bundle, applyTestStamp030)
	pub := release.pub

	result, err := ApplyUpdate(baseApplyOptions(prefix, env, release.client, &pub))
	if err != nil {
		t.Fatalf("ApplyUpdate: %v", err)
	}

	if result.AlreadyCurrent || result.InstalledVersion != applyTestStamp030 {
		t.Fatalf("result = %+v, want 0.3.0 install", result)
	}

	if readManifestStamp(t, prefix) != applyTestStamp030 {
		t.Fatal("manifest not updated")
	}
}

func TestApplyUpdateAlreadyCurrentLatest(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)
	setManifestStamp(t, prefix, "0.2.0")

	release := startReleaseServer(t, bundle, "0.2.0")
	pub := release.pub

	result, err := ApplyUpdate(baseApplyOptions(prefix, env, release.client, &pub))
	if err != nil {
		t.Fatalf("ApplyUpdate: %v", err)
	}

	if !result.AlreadyCurrent {
		t.Fatalf("result = %+v, want already current", result)
	}

	if release.hits != 0 {
		t.Fatalf("hits = %d, want no download", release.hits)
	}
}

func TestApplyUpdateExplicitEqual(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)
	setManifestStamp(t, prefix, "0.2.0")

	release := startReleaseServer(t, bundle, "0.9.0")
	pub := release.pub

	opts := baseApplyOptions(prefix, env, release.client, &pub)
	opts.Version = "0.2.0"

	result, err := ApplyUpdate(opts)
	if err != nil {
		t.Fatalf("ApplyUpdate: %v", err)
	}

	if !result.AlreadyCurrent || release.hits != 0 {
		t.Fatalf("result = %+v hits = %d", result, release.hits)
	}
}

func TestApplyUpdateExplicitOlder(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)
	setManifestStamp(t, prefix, "0.2.0")

	release := startReleaseServer(t, bundle, "0.9.0")
	pub := release.pub

	opts := baseApplyOptions(prefix, env, release.client, &pub)
	opts.Version = "0.1.0"

	_, err := ApplyUpdate(opts)
	if !errors.Is(err, ErrExplicitVersionOlder) {
		t.Fatalf("err = %v, want ErrExplicitVersionOlder", err)
	}

	if release.hits != 0 {
		t.Fatal("unexpected download")
	}
}

func TestApplyUpdateManifestFloorRetry(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)
	setManifestStamp(t, prefix, applyTestStamp020)

	release := startReleaseServer(t, bundle, applyTestStamp030)
	pub := release.pub

	opts := baseApplyOptions(prefix, env, release.client, &pub)
	opts.Stamp = "0.3.0"

	_, err := ApplyUpdate(opts)
	if err != nil {
		t.Fatalf("ApplyUpdate: %v", err)
	}

	if readManifestStamp(t, prefix) != applyTestStamp030 {
		t.Fatal("manifest not updated on floor retry")
	}
}

func TestApplyUpdateRejectsExplicitBelowManifest(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)
	setManifestStamp(t, prefix, "0.4.0")

	release := startReleaseServer(t, bundle, "0.9.0")
	pub := release.pub

	opts := baseApplyOptions(prefix, env, release.client, &pub)
	opts.Version = "0.3.0"
	opts.Stamp = "0.2.0"

	_, err := ApplyUpdate(opts)
	if !errors.Is(err, ErrExplicitVersionOlder) {
		t.Fatalf("err = %v, want ErrExplicitVersionOlder", err)
	}
}

func TestApplyUpdateRejectsDisableLayout(t *testing.T) {
	t.Parallel()

	bundle := stageApplyBundle(t)
	prefix, env := setupInstalledPrefix(t, bundle)

	err := os.WriteFile(filepath.Join(prefix, "aws.aside"), []byte("x"), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	release := startReleaseServer(t, bundle, "0.3.0")
	pub := release.pub

	_, err = ApplyUpdate(baseApplyOptions(prefix, env, release.client, &pub))
	if !errors.Is(err, install.ErrDisableLayout) {
		t.Fatalf("err = %v, want ErrDisableLayout", err)
	}
}
