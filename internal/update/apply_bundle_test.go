//go:build unix

//nolint:testpackage // shares release fixtures with apply tests.
package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"aead.dev/minisign"
)

const (
	applyArchiveAWS     = "aws"
	applyArchiveGuard   = "aws-guard"
	applyArchiveDisable = "aws-cli-guard-disable"
	applyChecksumsFile  = "checksums.txt"
	applyChecksumsSig   = "checksums.txt.minisig"
)

func stageApplyBundle(t *testing.T) string {
	t.Helper()

	root, err := moduleRoot(t)
	if err != nil {
		t.Fatal(err)
	}

	bundle := filepath.Join(t.TempDir(), "bundle")

	err = os.MkdirAll(bundle, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	buildApplyBinary(t, root, filepath.Join(bundle, "aws-guard"), "./cmd/aws-guard")
	buildApplyBinary(t, root, filepath.Join(bundle, "aws"), "./cmd/aws")

	disable := filepath.Join(bundle, "aws-cli-guard-disable")
	copyApplyScript(t, filepath.Join(root, "scripts", "aws-cli-guard-disable"), disable)

	return bundle
}

func buildApplyBinary(t *testing.T, root, out, pkg string) {
	t.Helper()

	cmd := exec.CommandContext(
		t.Context(),
		"go",
		"build",
		"-tags=awsguard_testpaths",
		"-o",
		out,
		pkg,
	)
	cmd.Dir = root

	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build %s: %v\n%s", pkg, err, output)
	}
}

func copyApplyScript(t *testing.T, src, dst string) {
	t.Helper()

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(dst, data, 0o755)
	if err != nil {
		t.Fatal(err)
	}
}

func archiveBytesFromBundle(t *testing.T, bundleDir string) []byte {
	t.Helper()

	var buf bytes.Buffer

	gzipWriter := gzip.NewWriter(&buf)
	tarWriter := tar.NewWriter(gzipWriter)

	for _, name := range []string{applyArchiveAWS, applyArchiveGuard, applyArchiveDisable} {
		source := filepath.Join(bundleDir, name)

		data, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}

		hdr := &tar.Header{ //nolint:exhaustruct_v5 // test archive.
			Name:     name,
			Mode:     0o755,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
			ModTime:  time.Unix(0, 0).UTC(),
		}

		err = tarWriter.WriteHeader(hdr)
		if err != nil {
			t.Fatal(err)
		}

		_, err = tarWriter.Write(data)
		if err != nil {
			t.Fatal(err)
		}
	}

	err := tarWriter.Close()
	if err != nil {
		t.Fatal(err)
	}

	err = gzipWriter.Close()
	if err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

type releaseServer struct {
	client ReleaseClient
	pub    minisign.PublicKey
	server *httptest.Server
	hits   int
}

func startReleaseServer(t *testing.T, bundleDir, latest string) releaseServer {
	t.Helper()

	goos := runtime.GOOS
	goarch := runtime.GOARCH

	if !SupportedPlatform(goos, goarch) {
		t.Skip("unsupported platform")
	}

	pub, secPath := generateMinisignKeypair(t)
	archiveBytes := archiveBytesFromBundle(t, bundleDir)
	archive := archiveName(latest, goos, goarch)
	sum := sha256.Sum256(archiveBytes)
	checksums := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), archive)
	sig := signChecksumsCLI(t, secPath, []byte(checksums))

	var fixture releaseServer

	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(responseWriter http.ResponseWriter, _ *http.Request) {
		responseWriter.Header().Set("Content-Type", "application/json")

		err := json.NewEncoder(responseWriter).Encode(map[string]any{
			"tag_name":   "v" + latest,
			"draft":      false,
			"prerelease": false,
		})
		if err != nil {
			t.Error(err)
		}
	})

	mux.HandleFunc("/download/", func(responseWriter http.ResponseWriter, request *http.Request) {
		fixture.hits++

		switch filepath.Base(request.URL.Path) {
		case archive:
			_, _ = responseWriter.Write(archiveBytes)
		case applyChecksumsFile:
			_, _ = io.WriteString(responseWriter, checksums)
		case applyChecksumsSig:
			_, _ = responseWriter.Write(sig)
		default:
			http.NotFound(responseWriter, request)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	fixture.server = srv
	fixture.client = ReleaseClient{
		HTTP:         srv.Client(),
		LatestURL:    srv.URL + "/latest",
		DownloadBase: srv.URL + "/download",
	}
	fixture.pub = pub

	return fixture
}
