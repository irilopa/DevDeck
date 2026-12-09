package devenv

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Al abrir DevDeck desde el menú del escritorio, su entorno es el de la sesión
// gráfica: le faltan las variables y el PATH que ~/.bashrc o ~/.zshrc añaden
// en una terminal (nvm, ~/.local/bin, cargo…). Para enseñar lo mismo que verías
// en una terminal nueva se pregunta a la shell de inicio de sesión del usuario.

// shellMarker separa lo que impriman los ficheros de arranque de la shell
// (mensajes de bienvenida, avisos) de la salida de env.
const shellMarker = "__DEVDECK_ENV__"

// shellScript es constante: no lleva ningún dato del usuario ni de la interfaz.
var shellScript = "printf '\\n%s\\n' " + shellMarker + "; exec env -0"

// Shells conocidas que aceptan -l -i -c. Se valida $SHELL contra esta lista
// para no ejecutar cualquier binario.
var knownShells = map[string]bool{"bash": true, "zsh": true, "fish": true, "sh": true, "dash": true, "ksh": true, "mksh": true}

// ShellTimeout limita lo que puede tardar la shell en arrancar.
const ShellTimeout = 4 * time.Second

// UserShell devuelve la shell de inicio de sesión ($SHELL) si es una conocida.
func UserShell() (string, error) {
	sh := os.Getenv("SHELL")
	if sh == "" {
		return "", errors.New("la variable SHELL no está definida")
	}
	if !filepath.IsAbs(sh) || !knownShells[filepath.Base(sh)] {
		return "", fmt.Errorf("shell no reconocida: %q", sh)
	}
	if st, err := os.Stat(sh); err != nil || st.IsDir() || st.Mode().Perm()&0o111 == 0 {
		return "", fmt.Errorf("no se puede ejecutar %s", sh)
	}
	return sh, nil
}

// ShellEnv arranca la shell como en una terminal nueva (-l -i) y devuelve su
// entorno en formato "NOMBRE=valor".
func ShellEnv(ctx context.Context, shell string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, ShellTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-l", "-i", "-c", shellScript)
	cmd.Stdin = nil // /dev/null: la shell no debe esperar nada del teclado
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil // avisos como «no job control» no interesan
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("%s tardó más de %s en arrancar", filepath.Base(shell), ShellTimeout)
		}
		return nil, fmt.Errorf("%s: %w", filepath.Base(shell), err)
	}
	return parseShellEnv(out.Bytes())
}

func parseShellEnv(b []byte) ([]string, error) {
	i := bytes.LastIndex(b, []byte("\n"+shellMarker+"\n"))
	if i < 0 {
		return nil, errors.New("la shell no devolvió su entorno")
	}
	b = b[i+len(shellMarker)+2:]
	var env []string
	for _, kv := range bytes.Split(b, []byte{0}) {
		s := string(kv)
		name, _, ok := strings.Cut(s, "=")
		// «_» es el último comando ejecutado: aquí sería env, no aporta nada.
		if !ok || name == "" || name == "_" {
			continue
		}
		env = append(env, s)
	}
	if len(env) == 0 {
		return nil, errors.New("la shell devolvió un entorno vacío")
	}
	return env, nil
}

// lookup devuelve el valor de una variable en una lista "NOMBRE=valor".
func lookup(env []string, name string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], name+"="); ok {
			return v
		}
	}
	return ""
}

// ProbeEnv busca y ejecuta las herramientas con el entorno dado (su PATH y
// sus variables), en lugar del de DevDeck.
func ProbeEnv(env []string) Probe {
	path := lookup(env, "PATH")
	return Probe{
		LookPath: func(bin string) (string, error) { return lookPathIn(bin, path) },
		Run: func(ctx context.Context, bin string, args ...string) (string, error) {
			full, err := lookPathIn(bin, path)
			if err != nil {
				return "", err
			}
			cmd := exec.CommandContext(ctx, full, args...)
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			return string(out), err
		},
	}
}

// lookPathIn es exec.LookPath con un PATH concreto. Solo acepta nombres sin
// barras: la lista de herramientas es fija.
func lookPathIn(bin, path string) (string, error) {
	if bin == "" || strings.ContainsRune(bin, filepath.Separator) {
		return "", fmt.Errorf("nombre de programa no válido: %q", bin)
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue // como exec.LookPath, se ignoran las rutas relativas
		}
		p := filepath.Join(dir, bin)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode().Perm()&0o111 != 0 {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

// LoginEnv lee el entorno de la shell de inicio de sesión del usuario y
// devuelve también qué shell se usó.
func LoginEnv(ctx context.Context) (env []string, shell string, err error) {
	shell, err = UserShell()
	if err != nil {
		return nil, "", err
	}
	env, err = ShellEnv(ctx, shell)
	return env, shell, err
}
