package console

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"pvstation/internal/inverter"
)

// Server is the HTTP control plane of the station platform.
type Server struct {
	deps Deps
	now  func() time.Time
}

// NewServer builds a console server from its dependencies.
func NewServer(deps Deps) *Server {
	return &Server{deps: deps, now: time.Now}
}

// Router builds the chi router with the console pages and JSON API.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/strings", http.StatusFound)
	})
	r.Get("/strings", s.pageStrings)
	r.Get("/inverters", s.pageInverters)
	r.Get("/alerts", s.pageAlerts)
	r.Get("/audit", s.pageAudit)
	r.Get("/api/health", s.health)
	r.Get("/api/stations", s.listStations)
	r.Post("/api/stations", s.createStation)
	r.Get("/api/arrays", s.listArrays)
	r.Post("/api/arrays", s.createArray)
	r.Get("/api/strings", s.listStrings)
	r.Post("/api/strings", s.createString)
	r.Get("/api/strings/{id}/readings", s.stringReadings)
	r.Post("/api/strings/{id}/state", s.setStringState)
	r.Get("/api/inverters", s.listInverters)
	r.Post("/api/inverters", s.createInverter)
	r.Post("/api/inverters/{id}/state", s.setInverterState)
	r.Post("/api/inverters/{id}/metrics", s.setInverterMetrics)
	r.Get("/api/inverters/snapshot", s.inverterSnapshot)
	r.Get("/api/tasks", s.listTasks)
	r.Get("/api/tasks/{id}", s.getTask)
	r.Get("/api/inverters/{id}/records", s.inverterRecords)
	r.Get("/api/segments", s.listSegments)
	r.Post("/api/collect/cycle", s.runCycle)
	r.Get("/api/yield", s.yieldCurve)
	r.Get("/api/yield/slots", s.yieldSlots)
	r.Get("/api/yield/aggregate", s.yieldAggregate)
	r.Get("/api/yield/report", s.yieldReport)
	r.Get("/api/yield/window", s.yieldWindow)
	r.Post("/api/yield/daily", s.buildDailyReport)
	r.Get("/api/alerts", s.listAlerts)
	r.Post("/api/alerts/{id}/ack", s.ackAlarm)
	r.Post("/api/alerts/retry", s.retryAlerts)
	r.Post("/api/alerts/check", s.checkAlerts)
	r.Get("/api/alerts/{id}/pushes", s.alarmPushes)
	r.Get("/api/audit", s.listAudit)
	r.Get("/api/audit/count", s.auditCount)
	r.Get("/api/quota", s.listQuota)
	r.Post("/api/quota/{id}/limit", s.setQuotaLimit)
	return r
}

// ListInverters returns the current state of every inverter for the console
// list view.
func (s *Server) ListInverters() ([]inverter.Inverter, error) {
	all, err := s.deps.Inverters.List()
	if err != nil {
		return nil, err
	}
	out := make([]inverter.Inverter, 0, len(all))
	for _, inv := range all {
		current, err := s.deps.Inverters.CurrentState(inv.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, current)
	}
	return out, nil
}
