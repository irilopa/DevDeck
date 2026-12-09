package dockerx

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/docker/docker/client"
)

type diagnoseTransport func(*http.Request) (*http.Response, error)

func (f diagnoseTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDiagnoseReadsContainerState(t *testing.T) {
	tests := []struct {
		name, body, state, health string
		exitCode                  *int
		restarts                  int
		oomKilled                 bool
	}{
		{
			name: "en ejecución con comprobación de salud", state: "running", health: "healthy",
			body: `{"State":{"Status":"running","ExitCode":0,"Health":{"Status":"healthy"}}}`,
		},
		{
			name: "detenido por falta de memoria", state: "exited", exitCode: new(137), restarts: 3, oomKilled: true,
			body: `{"State":{"Status":"exited","ExitCode":137,"OOMKilled":true},"RestartCount":3}`,
		},
		{
			name: "salida normal", state: "exited", exitCode: new(0),
			body: `{"State":{"Status":"exited","ExitCode":0}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := diagnoseTransport(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.Path != "/v1.41/containers/test-id/json" {
					t.Fatalf("solicitud inesperada: %s %s", req.Method, req.URL.Path)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tt.body)), Header: make(http.Header)}, nil
			})
			cli, err := client.NewClientWithOpts(client.WithHost("tcp://localhost:2375"), client.WithVersion("1.41"), client.WithHTTPClient(&http.Client{Transport: transport}))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = cli.Close() })
			sdk := &SDK{cli: cli}
			got, err := sdk.Diagnose(t.Context(), "test-id")
			if err != nil {
				t.Fatal(err)
			}
			if got.State != tt.state || got.Health != tt.health || got.RestartCount != tt.restarts || got.OOMKilled != tt.oomKilled {
				t.Errorf("diagnóstico inesperado: %+v", got)
			}
			if tt.exitCode == nil {
				if got.ExitCode != nil {
					t.Errorf("código de salida inesperado: %d", *got.ExitCode)
				}
			} else if got.ExitCode == nil || *got.ExitCode != *tt.exitCode {
				t.Errorf("se esperaba el código de salida %d", *tt.exitCode)
			}
		})
	}
}
