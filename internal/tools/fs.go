package tools

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Arthur1010885/xclaude/internal/tokens"
)

var ignoreDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true, "build": true,
	"target": true, ".venv": true, "venv": true, "__pycache__": true, ".idea": true,
	".next": true, ".nuxt": true, "coverage": true, ".cache": true, ".terraform": true,
	"bin": true, "obj": true, "Pods": true, ".gradle": true, ".mypy_cache": true,
	".pytest_cache": true, ".ruff_cache": true, ".tox": true, "site-packages": true,
}

const (
	maxReadChars  = 90000
	maxFileBytes  = 2 << 20
	maxSearchHits = 200
)

func schema(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func prop(typ, desc string) map[string]any {
	return map[string]any{"type": typ, "description": desc}
}

// --- read_file -------------------------------------------------------------

func toolReadFile() *Tool {
	return &Tool{
		Name:     "read_file",
		ReadOnly: true,
		Description: "Lê um arquivo de texto e devolve as linhas numeradas. Use offset/limit para arquivos grandes. " +
			"Sempre leia o arquivo antes de editá-lo.",
		Schema: schema(map[string]any{
			"path":   prop("string", "Caminho do arquivo, relativo à pasta atual ou absoluto."),
			"offset": prop("integer", "Linha inicial (1-based). Opcional."),
			"limit":  prop("integer", "Quantidade máxima de linhas. Padrão 2000."),
		}, "path"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			p := resolvePath(env, str(args, "path"))
			data, err := os.ReadFile(p)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					return "", fmt.Errorf("arquivo não encontrado: %s", relPath(env, p))
				}
				if errors.Is(err, os.ErrPermission) {
					return "", fmt.Errorf("sem permissão para ler %s", relPath(env, p))
				}
				return "", err
			}
			if len(data) > maxFileBytes {
				return "", fmt.Errorf("arquivo grande demais (%s). Use grep ou leia um intervalo com offset/limit", humanSize(int64(len(data))))
			}
			if isBinary(data) {
				return "", fmt.Errorf("%s parece ser binário (%s); leitura de texto não se aplica", relPath(env, p), humanSize(int64(len(data))))
			}
			lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
			offset := num(args, "offset", 1)
			if offset < 1 {
				offset = 1
			}
			limit := num(args, "limit", 2000)
			if limit < 1 {
				limit = 2000
			}
			start := offset - 1
			if start >= len(lines) {
				return "", fmt.Errorf("offset %d além do fim do arquivo (%d linhas)", offset, len(lines))
			}
			end := start + limit
			if end > len(lines) {
				end = len(lines)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "%s (%d linhas)\n", relPath(env, p), len(lines))
			for i := start; i < end; i++ {
				fmt.Fprintf(&b, "%5d│ %s\n", i+1, lines[i])
			}
			if end < len(lines) {
				fmt.Fprintf(&b, "… restam %d linhas (use offset=%d)\n", len(lines)-end, end+1)
			}
			return tokens.TruncateMiddle(b.String(), maxReadChars), nil
		},
	}
}

func isBinary(data []byte) bool {
	limit := len(data)
	if limit > 8000 {
		limit = 8000
	}
	for i := 0; i < limit; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}

// --- write_file ------------------------------------------------------------

func toolWriteFile() *Tool {
	return &Tool{
		Name: "write_file",
		Description: "Cria ou sobrescreve um arquivo com o conteúdo informado. Use para arquivos novos; " +
			"para mudanças pontuais em arquivos existentes prefira edit_file.",
		Schema: schema(map[string]any{
			"path":    prop("string", "Caminho do arquivo."),
			"content": prop("string", "Conteúdo completo do arquivo."),
		}, "path", "content"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			p := resolvePath(env, str(args, "path"))
			content := str(args, "content")
			if content == "" && args["content"] == nil {
				return "", fmt.Errorf("parâmetro 'content' é obrigatório")
			}
			old, _ := os.ReadFile(p)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return "", err
			}
			if err := SaveBackup(env, p, "write_file"); err != nil {
				return "", err
			}
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				return "", err
			}
			action := "criado"
			if len(old) > 0 {
				action = "sobrescrito"
			}
			n := len(strings.Split(strings.TrimRight(content, "\n"), "\n"))
			return fmt.Sprintf("%s %s (%d linhas, %s)", action, relPath(env, p), n, humanSize(int64(len(content)))), nil
		},
		Preview: func(args map[string]any, env *Env) string {
			p := resolvePath(env, str(args, "path"))
			old, _ := os.ReadFile(p)
			return previewDiff(string(old), str(args, "content"), p, env)
		},
	}
}

// --- edit_file -------------------------------------------------------------

func toolEditFile() *Tool {
	return &Tool{
		Name: "edit_file",
		Description: "Substitui um trecho exato de um arquivo por outro. O trecho antigo precisa aparecer " +
			"exatamente uma vez (a menos que replace_all=true), incluindo indentação. Leia o arquivo antes.",
		Schema: schema(map[string]any{
			"path":        prop("string", "Caminho do arquivo."),
			"old_string":  prop("string", "Trecho exato a ser substituído."),
			"new_string":  prop("string", "Novo trecho (vazio para remover)."),
			"replace_all": prop("boolean", "Substituir todas as ocorrências. Padrão false."),
		}, "path", "old_string", "new_string"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			p := resolvePath(env, str(args, "path"))
			oldStr := str(args, "old_string")
			newStr := str(args, "new_string")
			all := boolean(args, "replace_all", false)

			data, err := os.ReadFile(p)
			if err != nil {
				return "", fmt.Errorf("não consegui ler %s: %v", relPath(env, p), err)
			}
			src := string(data)
			count := strings.Count(src, oldStr)
			switch {
			case count == 0:
				return "", fmt.Errorf("trecho não encontrado em %s. Confira espaços/indentação e o texto exato (dica: leia o arquivo novamente)", relPath(env, p))
			case count > 1 && !all:
				return "", fmt.Errorf("o trecho aparece %d vezes em %s; inclua mais contexto ou use replace_all=true", count, relPath(env, p))
			}
			var out string
			if all {
				out = strings.ReplaceAll(src, oldStr, newStr)
			} else {
				out = strings.Replace(src, oldStr, newStr, 1)
			}
			if err := SaveBackup(env, p, "edit_file"); err != nil {
				return "", err
			}
			if err := os.WriteFile(p, []byte(out), 0o644); err != nil {
				return "", err
			}
			return fmt.Sprintf("editado %s (%d substituição(ões), %d → %d linhas)",
				relPath(env, p), count, lineCount(src), lineCount(out)), nil
		},
		Preview: func(args map[string]any, env *Env) string {
			p := resolvePath(env, str(args, "path"))
			data, _ := os.ReadFile(p)
			src := string(data)
			out := strings.Replace(src, str(args, "old_string"), str(args, "new_string"), 1)
			return previewDiff(src, out, p, env)
		},
	}
}

func lineCount(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// PreviewEdit devolve o antes/depois de uma ferramenta que altera arquivos,
// para o agente mostrar o diff antes de pedir permissão.
func PreviewEdit(name string, args map[string]any, env *Env) (path, oldText, newText string, ok bool) {
	p := resolvePath(env, str(args, "path"))
	old, _ := os.ReadFile(p)
	switch name {
	case "write_file":
		return relPath(env, p), string(old), str(args, "content"), true
	case "edit_file":
		src := string(old)
		oldStr := str(args, "old_string")
		if oldStr == "" {
			return relPath(env, p), src, src, false
		}
		next := strings.Replace(src, oldStr, str(args, "new_string"), 1)
		return relPath(env, p), src, next, true
	}
	return "", "", "", false
}

// previewDiff é usado pelo agente para mostrar a mudança antes de confirmar.
func previewDiff(old, new, path string, env *Env) string {
	return fmt.Sprintf("ALTERAR %s\n%s", relPath(env, path), simpleDiff(old, new))
}

func simpleDiff(old, new string) string {
	ol := strings.Split(strings.TrimRight(old, "\n"), "\n")
	nl := strings.Split(strings.TrimRight(new, "\n"), "\n")
	// diff simples por prefixo/sufixo comum; suficiente para pré-visualizar
	start := 0
	for start < len(ol) && start < len(nl) && ol[start] == nl[start] {
		start++
	}
	endO, endN := len(ol), len(nl)
	for endO > start && endN > start && ol[endO-1] == nl[endN-1] {
		endO--
		endN--
	}
	var b strings.Builder
	fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", start+1, endO-start, start+1, endN-start)
	for _, l := range ol[start:endO] {
		fmt.Fprintf(&b, "-%s\n", l)
	}
	for _, l := range nl[start:endN] {
		fmt.Fprintf(&b, "+%s\n", l)
	}
	if b.Len() > 12000 {
		return tokens.TruncateMiddle(b.String(), 12000)
	}
	return b.String()
}

// --- list_dir --------------------------------------------------------------

func toolListDir() *Tool {
	return &Tool{
		Name:        "list_dir",
		ReadOnly:    true,
		Description: "Lista arquivos e pastas de um diretório, com tamanho. Use para entender a estrutura do projeto.",
		Schema: schema(map[string]any{
			"path":  prop("string", "Diretório (padrão: pasta atual)."),
			"depth": prop("integer", "Profundidade da árvore (1-4). Padrão 1."),
		}),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			p := resolvePath(env, str(args, "path"))
			depth := num(args, "depth", 1)
			if depth < 1 {
				depth = 1
			}
			if depth > 4 {
				depth = 4
			}
			info, err := os.Stat(p)
			if err != nil {
				return "", fmt.Errorf("diretório não encontrado: %s", relPath(env, p))
			}
			if !info.IsDir() {
				return "", fmt.Errorf("%s não é um diretório", relPath(env, p))
			}
			var b strings.Builder
			fmt.Fprintf(&b, "%s/\n", relPath(env, p))
			count := 0
			var walk func(dir, prefix string, level int)
			walk = func(dir, prefix string, level int) {
				entries, err := os.ReadDir(dir)
				if err != nil {
					return
				}
				sort.Slice(entries, func(i, j int) bool {
					if entries[i].IsDir() != entries[j].IsDir() {
						return entries[i].IsDir()
					}
					return entries[i].Name() < entries[j].Name()
				})
				for i, e := range entries {
					if count > 400 {
						return
					}
					name := e.Name()
					if strings.HasPrefix(name, ".") && name != ".env.example" && name != ".github" {
						continue
					}
					last := i == len(entries)-1
					branch := "├── "
					nextPrefix := prefix + "│   "
					if last {
						branch = "└── "
						nextPrefix = prefix + "    "
					}
					if e.IsDir() {
						if ignoreDirs[name] {
							continue
						}
						fmt.Fprintf(&b, "%s%s%s/\n", prefix, branch, name)
						if level < depth {
							walk(filepath.Join(dir, name), nextPrefix, level+1)
						}
					} else {
						fi, _ := e.Info()
						size := int64(0)
						if fi != nil {
							size = fi.Size()
						}
						fmt.Fprintf(&b, "%s%s%s  %s\n", prefix, branch, name, humanSize(size))
					}
					count++
				}
			}
			walk(p, "", 1)
			if count == 0 {
				b.WriteString("(vazio)\n")
			}
			return b.String(), nil
		},
	}
}

// --- glob ------------------------------------------------------------------

func toolGlob() *Tool {
	return &Tool{
		Name:        "glob",
		ReadOnly:    true,
		Description: "Encontra arquivos por padrão de nome, com suporte a ** (ex: **/*.go, src/**/test_*.py).",
		Schema: schema(map[string]any{
			"pattern": prop("string", "Padrão glob, ex: **/*.ts"),
			"path":    prop("string", "Diretório base (padrão: pasta atual)."),
			"limit":   prop("integer", "Máximo de resultados. Padrão 100."),
		}, "pattern"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			pattern := str(args, "pattern")
			if pattern == "" {
				return "", fmt.Errorf("padrão vazio")
			}
			base := resolvePath(env, str(args, "path"))
			limit := num(args, "limit", 100)
			re, err := globToRegexp(pattern)
			if err != nil {
				return "", err
			}
			var found []string
			root := base
			_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return nil
				}
				if d.IsDir() {
					if ignoreDirs[d.Name()] || d.Name() == ".git" {
						return filepath.SkipDir
					}
					return nil
				}
				if len(found) >= limit {
					return filepath.SkipAll
				}
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return nil
				}
				rel = filepath.ToSlash(rel)
				if re.MatchString(rel) || re.MatchString(d.Name()) {
					found = append(found, rel)
				}
				return nil
			})
			if len(found) == 0 {
				return fmt.Sprintf("nenhum arquivo corresponde a %q em %s", pattern, relPath(env, base)), nil
			}
			sort.Strings(found)
			var b strings.Builder
			fmt.Fprintf(&b, "%d arquivo(s):\n", len(found))
			for _, f := range found {
				b.WriteString(f + "\n")
			}
			return b.String(), nil
		},
	}
}

func globToRegexp(pattern string) (*regexp.Regexp, error) {
	pattern = filepath.ToSlash(pattern)
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch c {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				i++
				if i+1 < len(pattern) && pattern[i+1] == '/' {
					i++
					b.WriteString("(?:.*/)?")
				} else {
					b.WriteString(".*")
				}
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		case '.', '+', '(', ')', '|', '[', ']', '{', '}', '^', '$', '\\':
			b.WriteString("\\" + string(c))
		default:
			b.WriteByte(c)
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

// --- grep ------------------------------------------------------------------

func toolGrep() *Tool {
	return &Tool{
		Name:        "grep",
		ReadOnly:    true,
		Description: "Busca por expressão regular no conteúdo dos arquivos, devolvendo caminho:linha:texto.",
		Schema: schema(map[string]any{
			"pattern":     prop("string", "Expressão regular (Go/RE2)."),
			"path":        prop("string", "Arquivo ou diretório base. Padrão: pasta atual."),
			"include":     prop("string", "Filtro glob de arquivos, ex: *.go"),
			"ignore_case": prop("boolean", "Ignorar maiúsculas/minúsculas."),
			"limit":       prop("integer", "Máximo de ocorrências. Padrão 80."),
		}, "pattern"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			pat := str(args, "pattern")
			if pat == "" {
				return "", fmt.Errorf("padrão vazio")
			}
			if boolean(args, "ignore_case", false) {
				pat = "(?i)" + pat
			}
			re, err := regexp.Compile(pat)
			if err != nil {
				return "", fmt.Errorf("regex inválida: %v", err)
			}
			base := resolvePath(env, str(args, "path"))
			include := str(args, "include")
			limit := num(args, "limit", 80)
			if limit <= 0 || limit > maxSearchHits {
				limit = 80
			}
			var b strings.Builder
			hits := 0
			files := 0

			searchFile := func(path string) {
				if hits >= limit {
					return
				}
				if include != "" {
					if ok, _ := filepath.Match(include, filepath.Base(path)); !ok {
						return
					}
				}
				fi, err := os.Stat(path)
				if err != nil || fi.Size() > maxFileBytes {
					return
				}
				f, err := os.Open(path)
				if err != nil {
					return
				}
				defer f.Close()
				sc := bufio.NewScanner(f)
				sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
				lineNo := 0
				foundInFile := false
				for sc.Scan() {
					lineNo++
					line := sc.Text()
					if strings.ContainsRune(line, 0) {
						return
					}
					if re.MatchString(line) {
						if !foundInFile {
							files++
							foundInFile = true
						}
						rel, _ := filepath.Rel(env.Cwd, path)
						fmt.Fprintf(&b, "%s:%d: %s\n", filepath.ToSlash(rel), lineNo, strings.TrimSpace(line))
						hits++
						if hits >= limit {
							return
						}
					}
				}
			}

			info, err := os.Stat(base)
			if err != nil {
				return "", fmt.Errorf("caminho não encontrado: %s", relPath(env, base))
			}
			if !info.IsDir() {
				searchFile(base)
			} else {
				_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return nil
					}
					if d.IsDir() {
						if ignoreDirs[d.Name()] {
							return filepath.SkipDir
						}
						return nil
					}
					searchFile(path)
					if hits >= limit {
						return filepath.SkipAll
					}
					return nil
				})
			}
			if hits == 0 {
				return fmt.Sprintf("nenhuma ocorrência de %q em %s", str(args, "pattern"), relPath(env, base)), nil
			}
			return fmt.Sprintf("%d ocorrência(s) em %d arquivo(s):\n%s", hits, files, b.String()), nil
		},
	}
}
