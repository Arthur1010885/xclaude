// Package install cuida do setup automático: encontra, instala e sobe o Ollama
// sem exigir root, baixando os pacotes oficiais para a pasta do usuário.
package install

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Logger recebe mensagens de progresso do setup.
type Logger func(msg string)

// Progress recebe o progresso de download (bytes baixados, total, rótulo).
type Progress func(label string, done, total int64)

// Options configura o setup.
type Options struct {
	Home     string   // pasta de estado do xClaude (XCLAUDE_HOME)
	Log      Logger   // mensagens de status
	Progress Progress // barra de download
	Client   *http.Client
}

// DownloadURLs devolve a URL oficial do pacote para a plataforma.
func DownloadURLs() (url string, kind string, err error) {
	if custom := os.Getenv("XCLAUDE_OLLAMA_URL"); custom != "" {
		return custom, kindFromURL(custom), nil
	}
	arch := runtime.GOARCH
	switch runtime.GOOS {
	case "linux":
		switch arch {
		case "amd64", "arm64":
			return fmt.Sprintf("https://ollama.com/download/ollama-linux-%s.tgz", arch), "tgz", nil
		}
	case "darwin":
		return "https://ollama.com/download/Ollama-darwin.zip", "zip", nil
	case "windows":
		switch arch {
		case "amd64":
			return "https://ollama.com/download/OllamaSetup.exe", "exe", nil
		case "arm64":
			return "https://ollama.com/download/OllamaSetup.exe", "exe", nil
		}
	}
	return "", "", fmt.Errorf("não sei instalar o Ollama automaticamente em %s/%s — baixe em https://ollama.com/download", runtime.GOOS, runtime.GOARCH)
}

func kindFromURL(url string) string {
	low := strings.ToLower(url)
	switch {
	case strings.HasSuffix(low, ".tgz"), strings.HasSuffix(low, ".tar.gz"):
		return "tgz"
	case strings.HasSuffix(low, ".zip"):
		return "zip"
	case strings.HasSuffix(low, ".exe"):
		return "exe"
	default:
		return "bin"
	}
}

// Candidates lista os caminhos onde o binário do Ollama costuma estar.
func Candidates() []string {
	var paths []string
	if p := os.Getenv("XCLAUDE_OLLAMA_PATH"); p != "" {
		paths = append(paths, p)
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		paths = append(paths,
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Ollama", "ollama.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Ollama", "ollama.exe"),
			filepath.Join(home, "AppData", "Local", "Programs", "Ollama", "ollama.exe"),
		)
	case "darwin":
		paths = append(paths,
			"/Applications/Ollama.app/Contents/Resources/ollama",
			filepath.Join(home, "Applications", "Ollama.app", "Contents", "Resources", "ollama"),
			"/usr/local/bin/ollama",
			"/opt/homebrew/bin/ollama",
			filepath.Join(home, ".local", "bin", "ollama"),
		)
	default:
		paths = append(paths,
			"/usr/local/bin/ollama",
			"/usr/bin/ollama",
			filepath.Join(home, ".local", "bin", "ollama"),
		)
	}
	return paths
}

// Find devolve o caminho de um binário do Ollama utilizável.
func Find(home string) (string, bool) {
	if home != "" {
		for _, p := range localBinaryPaths(home) {
			if isExecutable(p) {
				return p, true
			}
		}
	}
	if p, err := exec.LookPath("ollama"); err == nil {
		return p, true
	}
	for _, p := range Candidates() {
		if isExecutable(p) {
			return p, true
		}
	}
	return "", false
}

func localBinaryPaths(home string) []string {
	root := filepath.Join(home, "ollama")
	if runtime.GOOS == "windows" {
		return []string{filepath.Join(root, "ollama.exe"), filepath.Join(root, "bin", "ollama.exe")}
	}
	return []string{
		filepath.Join(root, "bin", "ollama"),
		filepath.Join(root, "ollama"),
		filepath.Join(root, "Ollama.app", "Contents", "Resources", "ollama"),
	}
}

func isExecutable(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0o111 != 0
}

// Ensure garante que existe um Ollama instalado. Se não houver, baixa o pacote
// oficial para dentro de <home>/ollama (sem precisar de sudo) e devolve o
// caminho do binário, além de indicar se acabou de instalar.
func Ensure(ctx context.Context, opts Options) (path string, installed bool, err error) {
	if p, ok := Find(opts.Home); ok {
		return p, false, nil
	}
	url, kind, err := DownloadURLs()
	if err != nil {
		return "", false, err
	}
	dir := filepath.Join(opts.Home, "ollama")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", false, err
	}

	tmp, err := download(ctx, opts, url, dir)
	if err != nil {
		return "", false, err
	}
	defer os.Remove(tmp)

	switch kind {
	case "tgz":
		if err := extractTarGz(tmp, dir); err != nil {
			return "", false, err
		}
	case "zip":
		if err := extractZip(tmp, dir); err != nil {
			return "", false, err
		}
	case "exe":
		if err := runWindowsInstaller(opts, tmp); err != nil {
			return "", false, err
		}
		if p, ok := Find(opts.Home); ok {
			return p, true, nil
		}
		return "", false, fmt.Errorf("instalador executado, mas não encontrei o ollama.exe — abra o Ollama uma vez e rode de novo")
	default:
		dest := filepath.Join(dir, "ollama")
		if err := copyFile(tmp, dest, 0o755); err != nil {
			return "", false, err
		}
	}

	for _, p := range localBinaryPaths(opts.Home) {
		if isExecutable(p) {
			return p, true, nil
		}
	}
	// procura recursivamente como último recurso (bundles do macOS)
	var found string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		base := strings.ToLower(d.Name())
		if base == "ollama" || base == "ollama.exe" {
			if isExecutable(p) {
				found = p
				return filepath.SkipAll
			}
		}
		return nil
	})
	if found == "" {
		return "", false, fmt.Errorf("instalei os arquivos em %s, mas não achei o executável do Ollama", dir)
	}
	return found, true, nil
}

func download(ctx context.Context, opts Options, url, dir string) (string, error) {
	if opts.Log != nil {
		opts.Log("baixando " + url)
	}
	client := opts.Client
	if client == nil {
		client = &http.Client{Timeout: 0}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("não consegui baixar o Ollama (%v). Instale manualmente em https://ollama.com/download", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("download falhou: HTTP %d em %s", resp.StatusCode, url)
	}

	name := filepath.Base(strings.Split(url, "?")[0])
	if name == "" || name == "." || name == "/" {
		name = "ollama-download"
	}
	dest := filepath.Join(os.TempDir(), fmt.Sprintf("xclaude-%d-%s", time.Now().UnixNano(), name))
	f, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer f.Close()

	total := resp.ContentLength
	var done int64
	buf := make([]byte, 256*1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return dest, werr
			}
			done += int64(n)
			if opts.Progress != nil {
				opts.Progress(name, done, total)
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return dest, err
		}
	}
	return dest, nil
}

func extractTarGz(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		// evita path traversal
		clean := filepath.Clean(hdr.Name)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			continue
		}
		target := filepath.Join(dest, clean)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeSymlink:
			_ = os.Remove(target)
			_ = os.Symlink(hdr.Linkname, target)
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(hdr.Mode)
			if mode == 0 {
				mode = 0o644
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
			if filepath.Base(target) == "ollama" {
				_ = os.Chmod(target, 0o755)
			}
		}
	}
	return nil
}

func extractZip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		clean := filepath.Clean(f.Name)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			continue
		}
		target := filepath.Join(dest, clean)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			rc.Close()
			return err
		}
		if _, err := io.Copy(out, rc); err != nil {
			rc.Close()
			out.Close()
			return err
		}
		rc.Close()
		out.Close()
		if strings.HasPrefix(f.Mode().String(), "L") {
			continue
		}
		if filepath.Base(target) == "ollama" {
			_ = os.Chmod(target, 0o755)
		}
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func runWindowsInstaller(opts Options, path string) error {
	if opts.Log != nil {
		opts.Log("executando o instalador do Ollama (pode abrir uma janela)")
	}
	cmd := exec.Command(path, "/SILENT")
	if err := cmd.Run(); err != nil {
		// alguns builds ignoram /SILENT: tenta abrir normalmente
		cmd2 := exec.Command(path)
		if err2 := cmd2.Run(); err2 != nil {
			return fmt.Errorf("não consegui executar o instalador: %v", err2)
		}
	}
	time.Sleep(2 * time.Second)
	return nil
}
