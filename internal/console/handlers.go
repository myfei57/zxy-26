package console

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"pvstation/internal/alert"
	"pvstation/internal/audit"
	"pvstation/internal/collector"
	"pvstation/internal/ns"
	"pvstation/internal/schedule"
)

var errMissingQuery = errors.New("missing required query parameters")

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (s *Server) today() string {
	return s.now().UTC().Format("2006-01-02")
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":    "ok",
		"service":   "pvstation",
		"audit_dir": s.deps.Audit.PathOf(1),
		"notify_dir": s.deps.Notify.FilePath(),
	})
}

func (s *Server) listStations(w http.ResponseWriter, _ *http.Request) {
	stations, err := s.deps.Stations.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, stations)
}

func (s *Server) createStation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name   string `json:"name"`
		Region string `json:"region"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	station, err := s.deps.Stations.Register(body.Name, body.Region)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, station)
}

func (s *Server) listArrays(w http.ResponseWriter, r *http.Request) {
	var (
		arrays []ns.Array
		err    error
	)
	if stationID := r.URL.Query().Get("station_id"); stationID != "" {
		arrays, err = s.deps.Arrays.ByStation(stationID)
	} else {
		arrays, err = s.deps.Arrays.List()
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, arrays)
}

func (s *Server) createArray(w http.ResponseWriter, r *http.Request) {
	var body struct {
		StationID string `json:"station_id"`
		Name      string `json:"name"`
		CapacityW int    `json:"capacity_w"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	array, err := s.deps.Arrays.Register(body.StationID, body.Name, body.CapacityW)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, array)
}

func (s *Server) listStrings(w http.ResponseWriter, _ *http.Request) {
	strings, err := s.deps.Strings.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, strings)
}

func (s *Server) createString(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ArrayID     string `json:"array_id"`
		Name        string `json:"name"`
		RatedPowerW int    `json:"rated_power_w"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	pv, err := s.deps.Strings.Register(body.ArrayID, body.Name, body.RatedPowerW)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, pv)
}

func (s *Server) stringReadings(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	date := r.URL.Query().Get("date")
	if date == "" {
		date = s.today()
	}
	if r.URL.Query().Get("latest") == "1" {
		reading, ok, err := s.deps.Strings.LatestReading(id, date)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if !ok {
			writeJSON(w, http.StatusOK, nil)
			return
		}
		writeJSON(w, http.StatusOK, reading)
		return
	}
	readings, err := s.deps.Strings.Readings(id, date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, readings)
}

func (s *Server) setStringState(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		State string `json:"state"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.deps.Strings.SetState(id, body.State); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": body.State})
}

func (s *Server) listInverters(w http.ResponseWriter, _ *http.Request) {
	inverters, err := s.ListInverters()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, inverters)
}

func (s *Server) createInverter(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ArrayID string `json:"array_id"`
		Name    string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	inv, err := s.deps.Inverters.Register(body.ArrayID, body.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, inv)
}

func (s *Server) setInverterState(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		State  string `json:"state"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.deps.Inverters.SetState(id, body.State, body.Reason); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": body.State})
}

func (s *Server) setInverterMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		VoltageV float64 `json:"voltage_v"`
		TempC    float64 `json:"temp_c"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.deps.Inverters.ApplyMetrics(id, body.VoltageV, body.TempC); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

func (s *Server) inverterSnapshot(w http.ResponseWriter, _ *http.Request) {
	snapshot, err := s.deps.Inverters.SnapshotAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func (s *Server) listTasks(w http.ResponseWriter, _ *http.Request) {
	tasks, err := s.deps.Tasks.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.deps.Tasks.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) inverterRecords(w http.ResponseWriter, r *http.Request) {
	records, err := s.deps.Inverters.Records(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) listSegments(w http.ResponseWriter, r *http.Request) {
	stringID := r.URL.Query().Get("string_id")
	date := r.URL.Query().Get("date")
	if stringID == "" || date == "" {
		writeError(w, http.StatusBadRequest, errMissingQuery)
		return
	}
	segments, err := s.deps.Segments.List(stringID, date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	type segmentView struct {
		collector.Segment
		Acked bool `json:"acked"`
	}
	views := make([]segmentView, 0, len(segments))
	for _, segment := range segments {
		acked, err := s.deps.Yield.Acked(segment.StringID, segment.Date, segment.Seq)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		views = append(views, segmentView{Segment: segment, Acked: acked})
	}
	writeJSON(w, http.StatusOK, views)
}

func (s *Server) runCycle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Date string `json:"date"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Date == "" {
		body.Date = s.today()
	}
	cycle := schedule.NewCycle(body.Date)
	result, err := s.deps.Runner.RunOnce(cycle.Date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"date":        result.Date,
		"samples":     result.Samples,
		"uploads":     result.Uploads,
		"errors":      result.Errors,
		"planned":     cycle.SlotCount(),
	})
}

func (s *Server) yieldCurve(w http.ResponseWriter, r *http.Request) {
	stringID := r.URL.Query().Get("string_id")
	date := r.URL.Query().Get("date")
	if stringID == "" || date == "" {
		writeError(w, http.StatusBadRequest, errMissingQuery)
		return
	}
	pv, err := s.deps.Strings.Get(stringID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	curve, err := s.deps.Yield.Curve(pv.ArrayID, stringID, date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, curve)
}

func (s *Server) yieldSlots(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"slots": s.deps.Plan.Slots(),
		"hours": s.deps.Plan.Hours(),
	})
}

func (s *Server) yieldAggregate(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = s.today()
	}
	totals, err := s.deps.Yield.Aggregate(date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, totals)
}

func (s *Server) yieldReport(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = s.today()
	}
	status, err := s.deps.Yield.ReportStatus(date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	content, err := s.deps.Yield.Content(date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"date":       date,
		"status":     status,
		"total_wh":   content.TotalWh,
		"slot_count": content.SlotCount,
	})
}

func (s *Server) yieldWindow(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	hour := r.URL.Query().Get("hour")
	if date == "" || hour == "" {
		writeError(w, http.StatusBadRequest, errMissingQuery)
		return
	}
	status, err := s.deps.Yield.WindowStatus(date, hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"date":   date,
		"hour":   hour,
		"status": status,
	})
}

func (s *Server) buildDailyReport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Date string `json:"date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if body.Date == "" {
		body.Date = s.today()
	}
	closed := 0
	for _, hour := range s.deps.Plan.Hours() {
		if err := s.deps.Yield.CloseWindow(body.Date, hour); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		closed++
	}
	if err := s.deps.Yield.BuildDailyReport(body.Date); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	report, err := s.deps.Yield.Content(body.Date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"date":   body.Date,
		"status": report.Status,
		"total_wh": report.TotalWh,
		"windows_closed": closed,
	})
}

func (s *Server) listAlerts(w http.ResponseWriter, _ *http.Request) {
	alarms, err := s.deps.Alerts.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, alarms)
}

func (s *Server) ackAlarm(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.deps.Alerts.Acknowledge(id); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": alert.StateAcknowledged})
}

func (s *Server) retryAlerts(w http.ResponseWriter, _ *http.Request) {
	retried, err := s.deps.Alerts.RetryPending()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"retried": retried})
}

func (s *Server) checkAlerts(w http.ResponseWriter, _ *http.Request) {
	inverters, err := s.deps.Inverters.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	created := 0
	at := s.now().UTC().Format(time.RFC3339)
	for _, inv := range inverters {
		current, err := s.deps.Inverters.CurrentState(inv.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		alarm, err := s.deps.Alerts.Check(alert.Reading{
			InverterID: current.ID,
			VoltageV:   current.VoltageV,
			TempC:      current.TempC,
			At:         at,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if alarm != nil {
			created++
		}
	}
	writeJSON(w, http.StatusOK, map[string]int{"created": created})
}

func (s *Server) alarmPushes(w http.ResponseWriter, r *http.Request) {
	attempts, err := s.deps.Alerts.PushAttempts(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, attempts)
}

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	var (
		events []audit.Event
		err    error
	)
	if limitRaw := r.URL.Query().Get("limit"); limitRaw != "" {
		limit, parseErr := strconv.Atoi(limitRaw)
		if parseErr != nil || limit <= 0 {
			writeError(w, http.StatusBadRequest, errors.New("limit must be a positive integer"))
			return
		}
		events, err = s.deps.Audit.Recent(limit)
	} else {
		events, err = s.deps.Audit.List()
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *Server) auditCount(w http.ResponseWriter, _ *http.Request) {
	count, err := s.deps.Audit.Count()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"total": count})
}

func (s *Server) listQuota(w http.ResponseWriter, _ *http.Request) {
	usage, err := s.deps.Quota.Usage()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, usage)
}

func (s *Server) setQuotaLimit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Limit int `json:"limit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.deps.Quota.SetLimit(id, body.Limit); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}
