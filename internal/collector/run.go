package collector

import (
	"fmt"

	"pvstation/internal/schedule"
	pvstring "pvstation/internal/string"
	"pvstation/internal/yield"
)

// Runner drives one collection cycle: sample every task, then pack and upload
// the pending yield segments.
type Runner struct {
	tasks    *TaskService
	sampler  *Sampler
	strings  *pvstring.Service
	segments *SegmentService
	uploader *Uploader
	yield    *yield.Service
	plan     *schedule.Plan
}

// NewRunner wires a runner to its dependencies.
func NewRunner(
	tasks *TaskService,
	sampler *Sampler,
	stringsSvc *pvstring.Service,
	segments *SegmentService,
	uploader *Uploader,
	yieldSvc *yield.Service,
	plan *schedule.Plan,
) *Runner {
	return &Runner{
		tasks:    tasks,
		sampler:  sampler,
		strings:  stringsSvc,
		segments: segments,
		uploader: uploader,
		yield:    yieldSvc,
		plan:     plan,
	}
}

// RunResult summarizes one collection cycle.
type RunResult struct {
	Date    string   `json:"date"`
	Samples []string `json:"samples"`
	Uploads []string `json:"uploads"`
	Errors  []string `json:"errors"`
}

// RunOnce executes one collection cycle for every registered task.
func (r *Runner) RunOnce(date string) (RunResult, error) {
	result := RunResult{Date: date}
	tasks, err := r.tasks.List()
	if err != nil {
		return result, err
	}
	for _, task := range tasks {
		slot, err := r.nextSlot(task.StringID, date)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("next:%s:%s", task.StringID, err))
			continue
		}
		if slot == "" {
			continue
		}
		if err := r.sampler.Sample(task, date, slot); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("sample:%s:%s:%s", task.StringID, slot, err))
			continue
		}
		result.Samples = append(result.Samples, fmt.Sprintf("%s:%s", task.StringID, slot))
	}
	for _, task := range tasks {
		if err := r.syncUploads(task, date); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("upload:%s:%s", task.StringID, err))
			continue
		}
		result.Uploads = append(result.Uploads, task.StringID)
	}
	return result, nil
}

func (r *Runner) nextSlot(stringID, date string) (string, error) {
	cursor, err := r.sampler.cursor.Current(stringID)
	if err != nil {
		return "", err
	}
	if cursor.Date == date && cursor.Slot != "" {
		return r.plan.Next(cursor.Slot)
	}
	slots := r.plan.Slots()
	if len(slots) == 0 {
		return "", nil
	}
	return slots[0], nil
}

func (r *Runner) syncUploads(task Task, date string) error {
	pv, err := r.strings.Get(task.StringID)
	if err != nil {
		return err
	}
	points, err := r.yield.Curve(pv.ArrayID, task.StringID, date)
	if err != nil {
		return err
	}
	if len(points) == 0 {
		return nil
	}
	cursor, err := r.uploader.cursor.Current(task.StringID)
	if err != nil {
		return err
	}
	if cursor.Date == date && cursor.LastSeq != "" {
		return nil
	}
	slots := make([]string, 0, len(points))
	var total float64
	for _, point := range points {
		slots = append(slots, point.Slot)
		total += point.EnergyWh
	}
	segment, err := r.segments.Pack(task.StringID, pv.ArrayID, date, slots, total)
	if err != nil {
		return err
	}
	return r.uploader.Send(segment)
}
