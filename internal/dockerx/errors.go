package dockerx

import (
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
)

type StatusCode string

const (
	StatusOK         StatusCode = "ok"
	StatusNoDaemon   StatusCode = "no-daemon"  // socket ausente o nadie escucha
	StatusPermission StatusCode = "permission" // el usuario no está en el grupo docker
	StatusUnknown    StatusCode = "unknown"
)

type Status struct {
	Code   StatusCode
	Detail string // mensaje técnico original, para el registro y el usuario avanzado
}

// Classify traduce el error de Ping a un diagnóstico accionable. La interfaz
// muestra la solución según el código; aquí solo se decide cuál es el problema.
func Classify(err error) Status {
	if err == nil {
		return Status{Code: StatusOK}
	}
	detail := err.Error()
	switch {
	case errors.Is(err, os.ErrPermission), errors.Is(err, syscall.EACCES),
		strings.Contains(strings.ToLower(detail), "permission denied"):
		return Status{StatusPermission, detail}
	case errors.Is(err, syscall.ENOENT), errors.Is(err, syscall.ECONNREFUSED),
		errors.Is(err, os.ErrNotExist),
		strings.Contains(detail, "no such file or directory"),
		strings.Contains(detail, "connection refused"),
		strings.Contains(detail, "Cannot connect to the Docker daemon"):
		return Status{StatusNoDaemon, detail}
	case errors.Is(err, context.Canceled):
		return Status{StatusUnknown, "cancelado"}
	}
	return Status{StatusUnknown, detail}
}
