package dockerx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want StatusCode
	}{
		{"ok", nil, StatusOK},
		{"permiso (errno)", fmt.Errorf("dial: %w", syscall.EACCES), StatusPermission},
		{"permiso (texto del SDK)", errors.New("permission denied while trying to connect to the Docker daemon socket"), StatusPermission},
		{"permiso (os)", fmt.Errorf("x: %w", os.ErrPermission), StatusPermission},
		{"socket ausente", fmt.Errorf("dial unix /var/run/docker.sock: %w", syscall.ENOENT), StatusNoDaemon},
		{"conexión rechazada", fmt.Errorf("x: %w", syscall.ECONNREFUSED), StatusNoDaemon},
		{"texto de daemon caído", errors.New("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?"), StatusNoDaemon},
		{"cancelado", context.Canceled, StatusUnknown},
		{"otro", errors.New("boom"), StatusUnknown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Classify(tc.err).Code; got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
