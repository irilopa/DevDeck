package dockerx

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxComposeFile = 1 << 20

// ProjectFromFile describe el proyecto de un fichero compose que el usuario
// eligió a mano. El nombre se calcula como Compose: la clave «name:» de primer
// nivel si existe y, si no, el nombre de la carpeta normalizado. Así, si el
// proyecto ya se lanzó desde la terminal, coincide con sus contenedores.
func ProjectFromFile(path string) (ComposeProject, error) {
	if !filepath.IsAbs(path) {
		return ComposeProject{}, fmt.Errorf("ruta no absoluta: %q", path)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yml", ".yaml":
	default:
		return ComposeProject{}, fmt.Errorf("%s no parece un fichero compose (.yml o .yaml)", filepath.Base(path))
	}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return ComposeProject{}, fmt.Errorf("no se puede leer %q", path)
	}
	if st.Size() > maxComposeFile {
		return ComposeProject{}, fmt.Errorf("%s es demasiado grande para ser un fichero compose", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ComposeProject{}, fmt.Errorf("leer %s: %w", filepath.Base(path), err)
	}
	dir := filepath.Dir(path)
	name := NormalizeProjectName(topLevelName(data))
	if name == "" {
		name = NormalizeProjectName(filepath.Base(dir))
	}
	if !ValidProject(name) {
		return ComposeProject{}, fmt.Errorf("no se pudo deducir un nombre de proyecto válido para %s", path)
	}
	return ComposeProject{Name: name, WorkingDir: dir, ConfigFiles: []string{path}}, nil
}

// NormalizeProjectName aplica las reglas de Compose: minúsculas, solo letras,
// dígitos, «-» y «_», y empezando por letra o dígito.
func NormalizeProjectName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return strings.TrimLeft(b.String(), "-_")
}

// topLevelName busca «name: valor» sin sangría. No es un analizador de YAML:
// basta para el caso habitual y, si falla, se usa el nombre de la carpeta.
// Un valor con interpolación (${VAR}) se ignora.
func topLevelName(data []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		rest, ok := strings.CutPrefix(sc.Text(), "name:")
		if !ok {
			continue
		}
		if i := strings.Index(rest, " #"); i >= 0 {
			rest = rest[:i]
		}
		v := strings.Trim(strings.TrimSpace(rest), `"'`)
		if strings.Contains(v, "$") {
			return ""
		}
		return v
	}
	return ""
}
