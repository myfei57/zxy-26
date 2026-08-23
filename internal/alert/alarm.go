package alert

// Alarm states.
const (
	StateTriggered    = "triggered"
	StatePushed       = "pushed"
	StateAcknowledged = "acknowledged"
)

// Alarm is one inverter alarm.
type Alarm struct {
	ID          string  `json:"id"`
	InverterID  string  `json:"inverter_id"`
	Kind        string  `json:"kind"`
	State       string  `json:"state"`
	VoltageV    float64 `json:"voltage_v,omitempty"`
	TempC       float64 `json:"temp_c,omitempty"`
	TriggeredAt string  `json:"triggered_at"`
	AckedAt     string  `json:"acked_at,omitempty"`
}
