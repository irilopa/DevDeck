package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ivan/devdeck/internal/alerts"
)

const EventAlert = "alert"

type AlertDTO struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
}

type alertState struct {
	eval     *alerts.Evaluator
	notifier alerts.Notifier
	first    time.Duration
	every    func() time.Duration
	warned   bool
}

// EnableAlerts activa los avisos de CPU, RAM y disco. Es lo único que sigue
// muestreando con la ventana en segundo plano o en la bandeja; se detiene en Shutdown.
func (s *Service) EnableAlerts(n alerts.Notifier) {
	s.alerts = &alertState{
		// 3 muestras seguidas, 5 minutos entre avisos de la misma métrica, 5 puntos de histéresis.
		eval:     alerts.NewEvaluator(3, 5*time.Minute, 5),
		notifier: n,
		first:    10 * time.Second,
		every: func() time.Duration {
			return max(s.interval(), 5*time.Second) // no hace falta mirar más a menudo que cada 5 s
		},
	}
}

func (s *Service) startAlerts(ctx context.Context) {
	if s.alerts == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.alertLoop(ctx)
	}()
}

func (s *Service) alertLoop(ctx context.Context) {
	a := s.alerts
	timer := time.NewTimer(a.first)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.checkAlerts(ctx)
			timer.Reset(a.every())
		}
	}
}

func (s *Service) checkAlerts(ctx context.Context) {
	a := s.alerts
	cfg := s.cfg.Get()
	if !cfg.Notifications {
		return
	}
	snap, err := s.mon.Sample(ctx)
	if ctx.Err() != nil || !s.mon.HasData() {
		return
	}
	if err != nil {
		s.log.Debug("muestreo para alertas", "err", err) // un fallo parcial no impide evaluar el resto
	}
	th := cfg.Thresholds
	ms := []alerts.Metric{
		{Key: "cpu", Label: "CPU", Value: snap.CPUTotal, Threshold: float64(th.CPU)},
		{Key: "ram", Label: "Memoria", Value: snap.Mem.UsedPercent, Threshold: float64(th.RAM)},
	}
	for _, d := range snap.Disks {
		ms = append(ms, alerts.Metric{Key: "disk:" + d.Mount, Label: "Disco " + d.Mount, Value: d.UsedPercent, Threshold: float64(th.Disk)})
	}
	for _, al := range a.eval.Update(time.Now(), ms) {
		dto := AlertDTO{
			Key: al.Key, Label: al.Label, Value: al.Value, Threshold: al.Threshold,
			Title: fmt.Sprintf("DevDeck: %s al %.0f %%", al.Label, al.Value),
			Body:  fmt.Sprintf("Supera el umbral configurado del %.0f %%.", al.Threshold),
		}
		s.log.Warn("alerta", "metrica", al.Key, "valor", al.Value, "umbral", al.Threshold)
		s.emit.Emit(EventAlert, dto)
		if a.notifier == nil {
			continue
		}
		if err := a.notifier.Notify(ctx, dto.Title, dto.Body, al.Value >= 95); err != nil {
			if errors.Is(err, errNotifyUnavailable) && a.warned {
				continue
			}
			a.warned = true
			s.log.Warn("notificación de escritorio", "err", err)
		}
	}
}

// errNotifyUnavailable replica alerts.ErrUnavailable para no repetir el aviso en el registro.
var errNotifyUnavailable = alerts.ErrUnavailable
