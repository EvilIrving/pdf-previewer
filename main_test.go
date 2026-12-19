package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EvilIrving/pdf-previewer/internal/pdfdoc"
)

func TestCLIVersionInfoAndRender(t *testing.T) {
	var stdout, stderr bytes.Buffer

	// -version
	handled, code := runCLI([]string{"-version"}, &stdout, &stderr)
	if !handled || code != 0 || !strings.Contains(stdout.String(), appVersion) {
		t.Fatalf("-version = (%v, %d, %q, %q)", handled, code, stdout.String(), stderr.String())
	}

	sample := filepath.Join("internal", "pdfdoc", "testdata", "sample.pdf")

	// -info -json
	stdout.Reset()
	stderr.Reset()
	handled, code = runCLI([]string{"-info", sample, "-json"}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("-info -json failed: handled=%v code=%d stderr=%q", handled, code, stderr.String())
	}
	var info pdfdoc.DocumentInfo
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
		t.Fatalf("unmarshal -info json: %v (raw: %s)", err, stdout.String())
	}
	if info.PageCount != 2 || len(info.Outline) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}

	// -render
	outPNG := filepath.Join(t.TempDir(), "page1.png")
	stdout.Reset()
	stderr.Reset()
	handled, code = runCLI([]string{"-render", sample, "-page", "1", "-dpi", "96", "-out", outPNG}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("-render failed: handled=%v code=%d stderr=%q", handled, code, stderr.String())
	}
	f, err := os.Open(outPNG)
	if err != nil {
		t.Fatalf("open rendered png: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode rendered png: %v", err)
	}
	if img.Bounds().Dx() < 200 || img.Bounds().Dy() < 200 {
		t.Fatalf("unexpected png size: %v", img.Bounds())
	}
}
