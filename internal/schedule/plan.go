package schedule

import "fmt"

// Plan describes the 15-minute sampling slots of a day.
type Plan struct{}

// NewPlan builds the standard daily plan.
func NewPlan() *Plan { return &Plan{} }

// Slots returns the 96 slot labels of a day in ascending order.
func (p *Plan) Slots() []string {
	slots := make([]string, 0, 96)
	for hour := 0; hour < 24; hour++ {
		for minute := 0; minute < 60; minute += 15 {
			slots = append(slots, fmt.Sprintf("%02d:%02d", hour, minute))
		}
	}
	return slots
}

// Next returns the slot after current, or an empty string at the end of day.
func (p *Plan) Next(current string) (string, error) {
	slots := p.Slots()
	for index, slot := range slots {
		if slot == current {
			if index+1 >= len(slots) {
				return "", nil
			}
			return slots[index+1], nil
		}
	}
	return "", fmt.Errorf("unknown slot %q", current)
}

// Hours returns the 24 hourly labels of a day.
func (p *Plan) Hours() []string {
	hours := make([]string, 0, 24)
	for hour := 0; hour < 24; hour++ {
		hours = append(hours, fmt.Sprintf("%02d", hour))
	}
	return hours
}
