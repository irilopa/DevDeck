package api

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ivan/devdeck/internal/alerts"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/sysmon"
)

const EventAlert = "alert"
const criticalAlertPercent = 95

type AlertDTO struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	Critical  bool    `json:"critical"`
}

type AlertRecordDTO struct {
	alerts.Record
	Critical bool `json:"critical"`
}

type alertState struct {
	eval     *alerts.Evaluator
	notifier alerts.Notifier
	sampler  AlertSampler
	history  *alerts.History
	first    time.Duration
	every    func() time.Duration
	cooldown time.Duration
	retry    time.Duration

	mu        sync.Mutex
	warned    bool
	userStops map[string]time.Time // ID o nombre → instante en que el usuario pidió pararlo
	dkFired   map[string]time.Time // clave alerta contenedor → último envío
}

type AlertSampler interface {
	SampleAlerts(context.Context) (sysmon.AlertMetrics, error)
}

// EnableAlerts activa los avisos de CPU, RAM, disco y caídas de contenedores. Es lo único que sigue
// muestreando con la ventana en segundo plano o en la bandeja; se detiene en Shutdown.
func (s *Service) EnableAlerts(n alerts.Notifier, sampler AlertSampler, history *alerts.History) {
	s.alerts = &alertState{
		// 3 muestras seguidas, 5 minutos entre avisos de la misma métrica, 5 puntos de histéresis.
		eval:     alerts.NewEvaluator(3, 5*time.Minute, 5),
		notifier: n,
		sampler:  sampler,
		history:  history,
		first:    10 * time.Second,
		cooldown: 5 * time.Minute,
		retry:    5 * time.Second,
		every: func() time.Duration {
			return max(s.interval(), 5*time.Second) // no hace falta mirar más a menudo que cada 5 s
		},
		userStops: map[string]time.Time{},
		dkFired:   map[string]time.Time{},
	}
}

func (s *Service) markUserStop(ids ...string) {
	a := s.alerts
	if a == nil {
		return
	}
	now := time.Now()
	a.mu.Lock()
	for k, t := range a.userStops {
		if now.Sub(t) > 2*time.Minute {
			delete(a.userStops, k)
		}
	}
	for _, id := range ids {
		if id == "" {
			continue
		}
		a.userStops[id] = now
		if len(id) > 12 {
			a.userStops[id[:12]] = now
		}
	}
	a.mu.Unlock()
}

func (s *Service) wasUserStopped(id, name string) bool {
	a := s.alerts
	if a == nil {
		return false
	}
	now := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, key := range []string{id, shortKey(id), name} {
		if key == "" {
			continue
		}
		if t, ok := a.userStops[key]; ok && now.Sub(t) <= 2*time.Minute {
			return true
		}
	}
	return false
}

func shortKey(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func (b *Bridge) AlertHistory() []AlertRecordDTO {
	if a := b.s.alerts; a != nil {
		records := a.history.Records()
		out := make([]AlertRecordDTO, 0, len(records))
		for _, record := range records {
			out = append(out, AlertRecordDTO{
				Record:   record,
				Critical: record.ForceCritical || record.Value >= criticalAlertPercent,
			})
		}
		return out
	}
	return []AlertRecordDTO{}
}

// ClearAlertHistory vacía el historial local de alertas.
func (b *Bridge) ClearAlertHistory() error {
	if a := b.s.alerts; a != nil && a.history != nil {
		return a.history.Clear()
	}
	return nil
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
	if s.docker != nil {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.containerAlertLoop(ctx)
		}()
	}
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
	snap, err := a.sampler.SampleAlerts(ctx)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		s.log.Debug("muestreo para alertas", "err", err) // un fallo parcial no impide evaluar el resto
	}
	th := cfg.Thresholds
	if !snap.CPUOK && !snap.MemOK && !snap.DisksOK {
		return
	}
	ms := make([]alerts.Metric, 0, 2+len(snap.Disks))
	if snap.CPUOK {
		ms = append(ms, alerts.Metric{Key: "cpu", Label: "CPU", Value: snap.CPUTotal, Threshold: float64(th.CPU)})
	}
	if snap.MemOK {
		ms = append(ms, alerts.Metric{Key: "ram", Label: "Memoria", Value: snap.Mem.UsedPercent, Threshold: float64(th.RAM)})
	}
	for _, d := range snap.Disks {
		if d.Mount == "/boot/efi" || cfg.IsMountIgnored(d.Mount) {
			continue
		}
		ms = append(ms, alerts.Metric{Key: "disk:" + d.Mount, Label: "Disco " + d.Mount, Value: d.UsedPercent, Threshold: float64(th.Disk)})
	}
	now := time.Now()
	fired := a.eval.Update(now, ms)
	records := make([]alerts.Record, 0, len(fired))
	for _, al := range fired {
		records = append(records, alerts.Record{Key: al.Key, Label: al.Label, Value: al.Value, Threshold: al.Threshold, At: now.UnixMilli()})
	}
	if err := a.history.Add(records...); err != nil {
		s.log.Warn("historial de alertas", "err", err)
	}
	for _, al := range fired {
		dto := AlertDTO{
			Key: al.Key, Label: al.Label, Value: al.Value, Threshold: al.Threshold,
			Title:    fmt.Sprintf("DevDeck: %s al %.0f %%", al.Label, al.Value),
			Body:     fmt.Sprintf("Supera el umbral configurado del %.0f %%.", al.Threshold),
			Critical: al.Value >= criticalAlertPercent,
		}
		s.dispatchAlert(ctx, dto)
	}
}

func (s *Service) dispatchAlert(ctx context.Context, dto AlertDTO) {
	a := s.alerts
	s.log.Warn("alerta", "metrica", dto.Key, "valor", dto.Value, "umbral", dto.Threshold, "titulo", dto.Title)
	s.emit.Emit(EventAlert, dto)
	if a.notifier == nil {
		return
	}
	severity := "Aviso"
	if dto.Critical {
		severity = "Crítico"
	}
	if err := a.notifier.Notify(ctx, severity+" · "+dto.Title, dto.Body, dto.Critical); err != nil {
		a.mu.Lock()
		already := a.warned
		a.warned = true
		a.mu.Unlock()
		if errors.Is(err, errNotifyUnavailable) && already {
			return
		}
		s.log.Warn("notificación de escritorio", "err", err)
	}
}

func (s *Service) containerAlertLoop(ctx context.Context) {
	a, d := s.alerts, s.docker
	if a == nil || d == nil {
		return
	}
	for ctx.Err() == nil {
		cfg := s.cfg.Get()
		if !cfg.Notifications || !cfg.ContainerAlerts {
			select {
			case <-ctx.Done():
				return
			case <-time.After(a.retry):
			}
			continue
		}
		sctx, cancel := context.WithCancel(ctx)
		evs, errs := d.client.Events(sctx)
		s.consumeContainerAlerts(sctx, evs, errs)
		cancel()
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(a.retry):
		}
	}
}

func (s *Service) consumeContainerAlerts(ctx context.Context, evs <-chan dockerx.Event, errs <-chan error) {
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-errs:
			if err != nil && ctx.Err() == nil {
				s.log.Debug("eventos de contenedores", "err", err)
			}
			return
		case ev, ok := <-evs:
			if !ok {
				return
			}
			s.handleContainerAlertEvent(ctx, ev)
		}
	}
}

func (s *Service) handleContainerAlertEvent(ctx context.Context, ev dockerx.Event) {
	if ev.Type != "container" {
		return
	}
	cfg := s.cfg.Get()
	if !cfg.Notifications || !cfg.ContainerAlerts {
		return
	}
	name := strings.TrimPrefix(ev.Attributes["name"], "/")
	if name == "" {
		name = shortKey(ev.ID)
	}
	if name == "" {
		name = "contenedor"
	}

	var key, label, title, body string
	var critical bool

	switch {
	case ev.Action == "oom":
		key = "docker:oom:" + name
		label = "Contenedor " + name
		title = fmt.Sprintf("DevDeck: %s sin memoria (OOM)", name)
		body = "El kernel detuvo el contenedor por falta de memoria."
		critical = true
	case strings.HasPrefix(ev.Action, "health_status:") && strings.HasSuffix(strings.TrimSpace(ev.Action), "unhealthy"):
		key = "docker:unhealthy:" + name
		label = "Contenedor " + name
		title = fmt.Sprintf("DevDeck: %s con fallos de salud", name)
		body = "La comprobación de salud (HEALTHCHECK) pasó a estado «unhealthy»."
		critical = false
	case ev.Action == "die":
		codeStr := strings.TrimSpace(ev.Attributes["exitCode"])
		code, err := strconv.Atoi(codeStr)
		if err != nil || code == 0 {
			return
		}
		if s.wasUserStopped(ev.ID, name) {
			return
		}
		key = "docker:die:" + name
		label = "Contenedor " + name
		title = fmt.Sprintf("DevDeck: %s terminó con código %d", name, code)
		body = fmt.Sprintf("El contenedor se cerró de forma inesperada (código de salida %d).", code)
		critical = code == 137 || code == 139
	default:
		return
	}

	a := s.alerts
	now := time.Now()
	a.mu.Lock()
	if last, ok := a.dkFired[key]; ok && now.Sub(last) < a.cooldown {
		a.mu.Unlock()
		return
	}
	a.dkFired[key] = now
	a.mu.Unlock()

	rec := alerts.Record{
		Key: key, Label: label, At: now.UnixMilli(),
		Detail: body, ForceCritical: critical,
	}
	if err := a.history.Add(rec); err != nil {
		s.log.Warn("historial de alertas", "err", err)
	}
	s.dispatchAlert(ctx, AlertDTO{
		Key: key, Label: label, Title: title, Body: body, Critical: critical,
	})
}

// errNotifyUnavailable replica alerts.ErrUnavailable para no repetir el aviso en el registro.
var errNotifyUnavailable = alerts.ErrUnavailable
