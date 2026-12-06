// Package termx abre un comando en el emulador de terminal del sistema.
package termx

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
)

// ErrNoTerminal se devuelve si no se encuentra ningún emulador conocido.
var ErrNoTerminal = errors.New("no se encontró ningún emulador de terminal (gnome-terminal, konsole, xfce4-terminal, kitty, alacritty, foot, xterm)")

// Cada emulador espera el comando de una forma distinta: tras `--`, tras `-e`,
// tras `-x` o directamente. Ninguno recibe una cadena de shell: argv se pasa
// como argumentos separados.
var known = []struct {
	bin  string
	flag []string
}{
	{"gnome-terminal", []string{"--"}},
	{"konsole", []string{"-e"}},
	{"xfce4-terminal", []string{"-x"}},
	{"kitty", nil},
	{"alacritty", []string{"-e"}},
	{"foot", nil},
	{"xterm", []string{"-e"}},
	{"x-terminal-emulator", []string{"-e"}},
}

// Command construye el comando que abre argv en un terminal. $TERMINAL, si
// apunta a un ejecutable conocido, tiene prioridad sobre la lista.
func Command(lookPath func(string) (string, error), env func(string) string, argv []string) (*exec.Cmd, error) {
	if len(argv) == 0 {
		return nil, errors.New("comando vacío")
	}
	try := func(name string) *exec.Cmd {
		for _, k := range known {
			if k.bin != filepath.Base(name) {
				continue
			}
			path, err := lookPath(name)
			if err != nil {
				return nil
			}
			args := append(append([]string{}, k.flag...), argv...)
			return exec.Command(path, args...)
		}
		return nil
	}
	if t := env("TERMINAL"); t != "" {
		if c := try(t); c != nil {
			return c, nil
		}
	}
	for _, k := range known {
		if c := try(k.bin); c != nil {
			return c, nil
		}
	}
	return nil, ErrNoTerminal
}

// Solo se aceptan argumentos «seguros»: cmd.exe interpreta &, |, ^, %, etc.
// incluso entre comillas, y aquí no se pasa nunca una cadena de shell.
var safeArg = regexp.MustCompile(`^[A-Za-z0-9._:/=@+,-]+$`)

// WindowsCommand construye el comando que abre argv en Windows Terminal (wt) o,
// si no está, en una consola nueva de cmd.exe.
func WindowsCommand(lookPath func(string) (string, error), argv []string) (*exec.Cmd, error) {
	if len(argv) == 0 {
		return nil, errors.New("comando vacío")
	}
	for _, a := range argv {
		if !safeArg.MatchString(a) {
			return nil, fmt.Errorf("argumento no permitido: %q", a)
		}
	}
	if wt, err := lookPath("wt.exe"); err == nil {
		return exec.Command(wt, argv...), nil
	}
	return exec.Command("cmd.exe", append([]string{"/c", "start", "DevDeck"}, argv...)...), nil
}
