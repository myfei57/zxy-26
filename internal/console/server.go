package console

import (
	"pvstation/internal/alert"
	"pvstation/internal/audit"
	"pvstation/internal/collector"
	"pvstation/internal/inverter"
	"pvstation/internal/ns"
	"pvstation/internal/notify"
	"pvstation/internal/quota"
	"pvstation/internal/schedule"
	pvstring "pvstation/internal/string"
	"pvstation/internal/yield"
)

// Deps bundles every service behind the HTTP control plane.
type Deps struct {
	Stations  *ns.StationService
	Arrays    *ns.ArrayService
	Strings   *pvstring.Service
	Inverters *inverter.Service
	Runner    *collector.Runner
	Tasks     *collector.TaskService
	Segments  *collector.SegmentService
	Yield     *yield.Service
	Alerts    *alert.Service
	Quota     *quota.Service
	Audit     *audit.Service
	Notify    *notify.ChannelService
	Plan      *schedule.Plan
}
