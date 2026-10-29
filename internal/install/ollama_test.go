package install

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDownloadURLsOverride(t *testing.T) {
	t.Setenv("XCLAUDE_OLLAMA_URL", "https://exemplo.test/pacote.tgz")
	url, kind, err := DownloadURLs()
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://exemplo.test/pacote.tgz" || kind != "tgz" {
		t.Fatalf("url=%q kind=%q", url, kind)
	}
	t.Setenv("XCLAUDE_OLLAMA_URL", "https://exemplo.test/setup.exe")
	if _, kind, _ := DownloadURLs(); kind != "exe" {
		t.Fatalf("kind = %q, esperado exe", kind)
	}
}

func TestDownloadURLsPadrao(t *testing.T) {
	t.Setenv("XCLAUDE_OLLAMA_URL", "")
	url, kind, err := DownloadURLs()
	if err != nil {
		t.Skipf("plataforma %s/%s sem pacote automático: %v", runtime.GOOS, runtime.GOARCH, err)
	}
	if url == "" || kind == "" {
		t.Fatalf("url=%q kind=%q", url, kind)
	}
	if runtime.GOOS == "linux" && kind != "tgz" {
		t.Fatalf("no linux esperava tgz, veio %q", kind)
	}
}

func fakeTarGz(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	add := func(name string, body string, mode int64, dir bool) {
		hdr := &tar.Header{Name: name, Mode: mode, Size: int64(len(body))}
		if dir {
			hdr.Typeflag = tar.TypeDir
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if !dir {
			if _, err := tw.Write([]byte(body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("bin/", "", 0o755, true)
	add("bin/ollama", "#!/bin/sh\necho ollama fake\n", 0o755, false)
	add("lib/ollama/", "", 0o755, true)
	add("lib/ollama/version", "0.5.7", 0o644, false)
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestEnsureInstalaPacoteFalso(t *testing.T) {
	pkg := fakeTarGz(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(pkg)
	}))
	defer srv.Close()

	home := t.TempDir()
	t.Setenv("XCLAUDE_OLLAMA_URL", srv.URL+"/ollama-linux-amd64.tgz")
	t.Setenv("XCLAUDE_OLLAMA_PATH", "")
	t.Setenv("PATH", t.TempDir()) // garante que não achamos um ollama do sistema

	var progressCalls int
	path, installed, err := Ensure(context.Background(), Options{
		Home: home,
		Progress: func(label string, done, total int64) {
			progressCalls++
		},
	})
	if err != nil {
		t.Fatalf("Ensure falhou: %v", err)
	}
	if !installed {
		t.Fatal("esperado installed=true")
	}
	if progressCalls == 0 {
		t.Fatal("progresso do download não foi reportado")
	}
	want := filepath.Join(home, "ollama", "bin", "ollama")
	if path != want {
		t.Fatalf("path = %q, esperado %q", path, want)
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		t.Fatalf("binário não extraído: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(path)
		if info.Mode()&0o111 == 0 {
			t.Fatal("binário extraído sem permissão de execução")
		}
	}
	// segunda chamada reaproveita o que já existe
	if _, again, err := Ensure(context.Background(), Options{Home: home}); err != nil || again {
		t.Fatalf("segunda chamada deveria reaproveitar (installed=%v, err=%v)", again, err)
	}
}

func TestEnsureZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("Ollama.app/Contents/Resources/ollama")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("#!/bin/sh\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	home := t.TempDir()
	t.Setenv("XCLAUDE_OLLAMA_URL", srv.URL+"/Ollama-darwin.zip")
	t.Setenv("XCLAUDE_OLLAMA_PATH", "")
	t.Setenv("PATH", t.TempDir())

	path, installed, err := Ensure(context.Background(), Options{Home: home})
	if err != nil || !installed {
		t.Fatalf("Ensure(zip): installed=%v err=%v", installed, err)
	}
	if filepath.Base(path) != "ollama" {
		t.Fatalf("path = %q", path)
	}
}

func TestFindComEnv(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "ollama-fake")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XCLAUDE_OLLAMA_PATH", fake)
	got, ok := Find(dir)
	if !ok || got != fake {
		t.Fatalf("Find = %q (%v), esperado %q", got, ok, fake)
	}
}

func TestFindSemOllama(t *testing.T) {
	t.Setenv("XCLAUDE_OLLAMA_PATH", "")
	t.Setenv("PATH", t.TempDir())
	if _, ok := Find(t.TempDir()); ok {
		t.Fatal("não deveria encontrar Ollama nenhum")
	}
}
