package schedule

// Cycle describes one collection round over the slots of a date.
type Cycle struct {
	Date  string   `json:"date"`
	Slots []string `json:"slots"`
}

// NewCycle builds the sampling cycle of one date.
func NewCycle(date string) Cycle {
	return Cycle{Date: date, Slots: NewPlan().Slots()}
}

// SlotCount returns the number of planned slots.
func (c Cycle) SlotCount() int {
	return len(c.Slots)
}
