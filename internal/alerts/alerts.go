// Package alerts decide cuándo avisar de que una métrica supera su umbral.
// Evaluator es una función pura del tiempo y los valores, sin E/S: así el
// antirrebote se prueba sin esperar.
package alerts

import (
	"time"
)

type Metric struct {
	Key       string // identificador estable: "cpu", "ram", "disk:/home"
	Label     string
	Value     float64 // porcentaje
	Threshold float64
}

type Alert struct {
	Key       string
	Label     string
	Value     float64
	Threshold float64
}

type Evaluator struct {
	// Consecutive: muestras seguidas por encima del umbral antes de avisar
	// (evita avisar por un pico de un segundo).
	Consecutive int
	// Cooldown: tiempo mínimo entre dos avisos de la misma métrica.
	Cooldown time.Duration
	// Hysteresis: puntos porcentuales por debajo del umbral para dar el
	// episodio por terminado y rearmar la alerta.
	Hysteresis float64

	state map[string]*metricState
}

type metricState struct {
	over      int
	active    bool // ya se avisó en este episodio
	lastFired time.Time
	fired     bool
}

func NewEvaluator(consecutive int, cooldown time.Duration, hysteresis float64) *Evaluator {
	return &Evaluator{Consecutive: max(consecutive, 1), Cooldown: cooldown, Hysteresis: hysteresis, state: map[string]*metricState{}}
}

// Update procesa una tanda de métricas y devuelve las alertas que hay que enviar.
// Una métrica que ya no aparece (disco desmontado) se olvida.
func (e *Evaluator) Update(now time.Time, ms []Metric) []Alert {
	present := make(map[string]bool, len(ms))
	var out []Alert
	for _, m := range ms {
		present[m.Key] = true
		st := e.state[m.Key]
		if st == nil {
			st = &metricState{}
			e.state[m.Key] = st
		}
		switch {
		case m.Value >= m.Threshold:
			st.over++
			if st.over >= e.Consecutive && !st.active && (!st.fired || now.Sub(st.lastFired) >= e.Cooldown) {
				st.active, st.fired, st.lastFired = true, true, now
				out = append(out, Alert{Key: m.Key, Label: m.Label, Value: m.Value, Threshold: m.Threshold})
			}
		case m.Value < m.Threshold-e.Hysteresis:
			st.over, st.active = 0, false
		default:
			// Zona de histéresis: ni cuenta como superado ni rearma.
			st.over = 0
		}
	}
	for k := range e.state {
		if !present[k] {
			delete(e.state, k)
		}
	}
	return out
}
