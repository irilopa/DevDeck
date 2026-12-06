package termx

import (
	"errors"
	"slices"
	"testing"
)

func lookIn(available ...string) func(string) (string, error) {
	return func(n string) (string, error) {
		if slices.Contains(available, n) {
			return "/usr/bin/" + n, nil
		}
		return "", errors.New("not found")
	}
}

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

var argv = []string{"docker", "exec", "-it", "web", "sh", "-c", "exec bash"}

func TestCommandPerTerminal(t *testing.T) {
	tests := []struct {
		name  string
		avail []string
		env   map[string]string
		want  []string // Path + Args[1:]
	}{
		{"gnome-terminal usa --", []string{"gnome-terminal", "xterm"}, nil,
			append([]string{"/usr/bin/gnome-terminal", "--"}, argv...)},
		{"konsole usa -e", []string{"konsole"}, nil, append([]string{"/usr/bin/konsole", "-e"}, argv...)},
		{"xfce4-terminal usa -x", []string{"xfce4-terminal"}, nil, append([]string{"/usr/bin/xfce4-terminal", "-x"}, argv...)},
		{"kitty sin bandera", []string{"kitty"}, nil, append([]string{"/usr/bin/kitty"}, argv...)},
		{"alternativa de Debian al final", []string{"x-terminal-emulator"}, nil, append([]string{"/usr/bin/x-terminal-emulator", "-e"}, argv...)},
		{"$TERMINAL conocido tiene prioridad", []string{"gnome-terminal", "kitty"}, map[string]string{"TERMINAL": "kitty"},
			append([]string{"/usr/bin/kitty"}, argv...)},
		{"$TERMINAL desconocido se ignora", []string{"xterm"}, map[string]string{"TERMINAL": "mi-script-raro"},
			append([]string{"/usr/bin/xterm", "-e"}, argv...)},
		{"$TERMINAL no instalado cae a la lista", []string{"konsole"}, map[string]string{"TERMINAL": "kitty"},
			append([]string{"/usr/bin/konsole", "-e"}, argv...)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := Command(lookIn(tc.avail...), envOf(tc.env), argv)
			if err != nil {
				t.Fatal(err)
			}
			got := append([]string{cmd.Path}, cmd.Args[1:]...)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %q\nwant %q", got, tc.want)
			}
		})
	}
}

// Un argumento con metacaracteres de shell debe viajar intacto, como un único argv.
func TestCommandKeepsArgumentsSeparate(t *testing.T) {
	evil := []string{"docker", "exec", "-it", "x; reboot", "sh"}
	cmd, err := Command(lookIn("gnome-terminal"), envOf(nil), evil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(cmd.Args, "x; reboot") {
		t.Fatalf("el argumento debe conservarse como un único elemento: %q", cmd.Args)
	}
	for _, a := range cmd.Args {
		if a == "sh -c" || a == "/bin/sh" {
			t.Fatal("no debe intervenir un shell intermedio")
		}
	}
}

func TestCommandErrors(t *testing.T) {
	if _, err := Command(lookIn(), envOf(nil), argv); !errors.Is(err, ErrNoTerminal) {
		t.Fatalf("got %v", err)
	}
	if _, err := Command(lookIn("xterm"), envOf(nil), nil); err == nil {
		t.Fatal("comando vacío")
	}
}

func TestWindowsCommand(t *testing.T) {
	found := func(string) (string, error) { return `C:\wt.exe`, nil }
	missing := func(string) (string, error) { return "", errors.New("no") }
	argv := []string{"docker", "exec", "-it", "abc123", "sh"}

	c, err := WindowsCommand(found, argv)
	if err != nil || c.Path != `C:\wt.exe` || !slices.Equal(c.Args[1:], argv) {
		t.Fatalf("wt: %+v %v", c, err)
	}
	c, err = WindowsCommand(missing, argv)
	if err != nil || !slices.Equal(c.Args, append([]string{"cmd.exe", "/c", "start", "DevDeck"}, argv...)) {
		t.Fatalf("cmd: %+v %v", c, err)
	}
	for _, bad := range [][]string{nil, {"docker", "exec", "a&calc"}, {"x|y"}, {"%PATH%"}, {"a b"}, {`"q"`}, {"a^b"}, {"x\n"}} {
		if _, err := WindowsCommand(found, bad); err == nil {
			t.Errorf("%q debería rechazarse", bad)
		}
	}
}
