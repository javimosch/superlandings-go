package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/javimosch/superlandings-go/internal/config"
)

// Binary assets must arrive byte for byte, with Range support.
func TestBinaryAssetsAreServedUnchanged(t *testing.T) {
	dir := t.TempDir()
	body := []byte("\x00asm{{.x}}<!-- not a comment -->\xff\x00")
	if err := os.MkdirAll(filepath.Join(dir, "s", "assets", "linux"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := &Server{cfg: &config.Config{SitesDir: dir}}
	for _, name := range []string{"core.wasm", "linux/Image.bin", "linux/i.cpio", "linux/t.dtb", "a.tar.xz", "a.tar.bz2", "a.tar.gz", "n.txt"} {
		if !isAssetExt(name) {
			t.Fatalf("%s is not treated as an asset", name)
		}
		if err := os.WriteFile(filepath.Join(dir, "s", "assets", name), body, 0o644); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		if !s.tryServeAsset(rec, httptest.NewRequest(http.MethodGet, "/"+name, nil), "s", name) || !bytes.Equal(rec.Body.Bytes(), body) {
			t.Fatalf("%s: got %q", name, rec.Body.Bytes())
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/core.wasm", nil)
	req.Header.Set("Range", "bytes=1-3")
	rec := httptest.NewRecorder()
	s.tryServeAsset(rec, req, "s", "core.wasm")
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "asm" || rec.Header().Get("Content-Type") != "application/wasm" {
		t.Fatalf("range: %d %q %s", rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
	}
	if s.tryServeAsset(httptest.NewRecorder(), req, "s", "linux") {
		t.Fatal("a directory was served")
	}
}
