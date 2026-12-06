package alerts

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func cpu(v float64) []Metric { return []Metric{{Key: "cpu", Label: "CPU", Value: v, Threshold: 90}} }

// step: instante (segundos desde t0), valor de CPU y número de alertas esperadas.
type step struct {
	sec  int
	val  float64
	want int
}

func run(t *testing.T, e *Evaluator, steps []step) {
	t.Helper()
	for i, s := range steps {
		got := e.Update(t0.Add(time.Duration(s.sec)*time.Second), cpu(s.val))
		if len(got) != s.want {
			t.Fatalf("paso %d (t=%ds, v=%.0f): %d alertas, esperaba %d", i, s.sec, s.val, len(got), s.want)
		}
	}
}

func TestDebounceNeedsConsecutiveSamples(t *testing.T) {
	run(t, NewEvaluator(3, time.Minute, 5), []step{
		{0, 95, 0}, {5, 95, 0}, {10, 95, 1}, // la tercera muestra seguida dispara
		{15, 99, 0}, {20, 99, 0}, // el mismo episodio no repite
	})
}

func TestSpikeResetsCounter(t *testing.T) {
	run(t, NewEvaluator(3, time.Minute, 5), []step{
		{0, 95, 0}, {5, 95, 0}, {10, 50, 0}, // baja: se reinicia la cuenta
		{15, 95, 0}, {20, 95, 0}, {25, 95, 1},
	})
}

func TestThresholdIsInclusive(t *testing.T) {
	run(t, NewEvaluator(1, time.Minute, 5), []step{{0, 90, 1}})
}

func TestHysteresisAndCooldownRearm(t *testing.T) {
	run(t, NewEvaluator(1, 5*time.Minute, 5), []step{
		{0, 95, 1},
		{10, 88, 0},  // 85–90: zona de histéresis, sigue el episodio (no rearma)
		{20, 95, 0},  // aún activo: no repite
		{30, 70, 0},  // por debajo de 85: episodio terminado, rearmado
		{40, 95, 0},  // se rearmó pero el cooldown (5 min) aún no pasó
		{400, 95, 1}, // pasado el cooldown, avisa
	})
}

func TestCooldownDoesNotBlockFirstAlert(t *testing.T) {
	run(t, NewEvaluator(1, time.Hour, 5), []step{{0, 99, 1}})
}

func TestMetricsAreIndependentAndForgotten(t *testing.T) {
	e := NewEvaluator(2, time.Minute, 5)
	ms := func(cpuV, diskV float64, withDisk bool) []Metric {
		out := []Metric{{Key: "cpu", Label: "CPU", Value: cpuV, Threshold: 90}}
		if withDisk {
			out = append(out, Metric{Key: "disk:/home", Label: "Disco /home", Value: diskV, Threshold: 80})
		}
		return out
	}
	keys := func(as []Alert) []string {
		var k []string
		for _, a := range as {
			k = append(k, a.Key)
		}
		return k
	}
	e.Update(t0, ms(95, 85, true))
	got := e.Update(t0.Add(5*time.Second), ms(95, 85, true))
	if !slices.Equal(keys(got), []string{"cpu", "disk:/home"}) {
		t.Fatalf("%v", keys(got))
	}
	if got[1].Threshold != 80 || got[1].Value != 85 || got[1].Label != "Disco /home" {
		t.Fatalf("%+v", got[1])
	}
	// El disco se desmonta y vuelve a aparecer: es un episodio nuevo y su cuenta parte de cero.
	e.Update(t0.Add(10*time.Second), ms(10, 0, false))
	if len(e.state) != 1 {
		t.Fatalf("la métrica ausente debe olvidarse: %d", len(e.state))
	}
	e.Update(t0.Add(3*time.Minute), ms(10, 85, true))
	if got := e.Update(t0.Add(3*time.Minute+5*time.Second), ms(10, 85, true)); len(got) != 1 {
		t.Fatalf("%v", got)
	}
}

func TestEvaluatorClampsConsecutive(t *testing.T) {
	if NewEvaluator(0, 0, 0).Consecutive != 1 {
		t.Fatal("al menos 1")
	}
}

func TestNotifySendArgsAndCleaning(t *testing.T) {
	var gotName string
	var gotArgs []string
	n := &NotifySend{
		lookPath: func(string) (string, error) { return "/usr/bin/notify-send", nil },
		run: func(_ context.Context, name string, args ...string) error {
			gotName, gotArgs = name, args
			return nil
		},
	}
	if err := n.Notify(context.Background(), "CPU al 95 %", "línea1\nlínea2\x00 $(reboot); `id`", true); err != nil {
		t.Fatal(err)
	}
	if gotName != "/usr/bin/notify-send" || !slices.Contains(gotArgs, "critical") {
		t.Fatalf("%s %q", gotName, gotArgs)
	}
	sep := slices.Index(gotArgs, "--")
	if sep < 0 || len(gotArgs) != sep+3 {
		t.Fatalf("título y cuerpo van tras «--», cada uno como un argumento: %q", gotArgs)
	}
	body := gotArgs[sep+2]
	if strings.ContainsAny(body, "\n\x00") || !strings.Contains(body, "$(reboot); `id`") {
		t.Fatalf("sin caracteres de control y sin interpretar: %q", body)
	}
	_ = n.Notify(context.Background(), "x", "y", false)
	if !slices.Contains(gotArgs, "normal") {
		t.Fatalf("%q", gotArgs)
	}
}

func TestNotifySendUnavailable(t *testing.T) {
	n := &NotifySend{lookPath: func(string) (string, error) { return "", errors.New("nope") }}
	if err := n.Notify(context.Background(), "a", "b", false); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("%v", err)
	}
}
