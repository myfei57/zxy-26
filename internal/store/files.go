package store

import (
	"path/filepath"
	"strconv"
	"strings"
)

// Paths centralizes the on-disk layout of the station data root.
type Paths struct {
	root string
}

// NewPaths binds a layout to a data root directory.
func NewPaths(root string) Paths { return Paths{root: root} }

// Root returns the data root directory.
func (p Paths) Root() string { return p.root }

// StationRegistry is the durable list of power stations.
func (p Paths) StationRegistry() string {
	return filepath.Join(p.root, "ns", "stations.json")
}

// ArrayRegistry is the durable list of photovoltaic arrays.
func (p Paths) ArrayRegistry() string {
	return filepath.Join(p.root, "ns", "arrays.json")
}

// StringsDir is the registration directory of PV strings.
func (p Paths) StringsDir() string {
	return filepath.Join(p.root, "strings")
}

// StringFile is the registration record of one PV string.
func (p Paths) StringFile(id string) string {
	return filepath.Join(p.root, "strings", id+".json")
}

// StringStateFile is the live state marker of one PV string.
func (p Paths) StringStateFile(id string) string {
	return filepath.Join(p.root, "state", "strings", id+".json")
}

// StringReadingsDir is the raw reading journal directory of one string.
func (p Paths) StringReadingsDir(id string) string {
	return filepath.Join(p.root, "readings", "strings", id)
}

// StringReadingFile is one raw reading of a string at a date and slot.
func (p Paths) StringReadingFile(id, date, slot string) string {
	return filepath.Join(p.StringReadingsDir(id), date, safeFilePart(slot)+".json")
}

// InvertersDir is the registration directory of inverters.
func (p Paths) InvertersDir() string {
	return filepath.Join(p.root, "inverters")
}

// InverterFile is the registration record of one inverter.
func (p Paths) InverterFile(id string) string {
	return filepath.Join(p.root, "inverters", id+".json")
}

// InverterStateFile is the live state marker of one inverter.
func (p Paths) InverterStateFile(id string) string {
	return filepath.Join(p.root, "state", "inverters", id+".json")
}

// InverterRecordDir is the operation record journal directory of one inverter.
func (p Paths) InverterRecordDir(id string) string {
	return filepath.Join(p.root, "records", "inverters", id)
}

// YieldRoot is the root of per-array yield curve files.
func (p Paths) YieldRoot() string {
	return filepath.Join(p.root, "yield")
}

// YieldDir is the curve directory of one string under one array.
func (p Paths) YieldDir(arrayID, stringID string) string {
	return filepath.Join(p.YieldRoot(), arrayID, stringID)
}

// YieldReadingFile is one durable yield curve point.
func (p Paths) YieldReadingFile(arrayID, stringID, date, slot string) string {
	return filepath.Join(p.YieldDir(arrayID, stringID), date, safeFilePart(slot)+".json")
}

// safeFilePart replaces characters that are invalid in file names on common
// platforms with a dash, keeping the business slot label untouched.
func safeFilePart(value string) string {
	return strings.ReplaceAll(value, ":", "-")
}

// SegmentsDir is the segment directory of one string.
func (p Paths) SegmentsDir(stringID string) string {
	return filepath.Join(p.root, "segments", stringID)
}

// SegmentFile is one upload segment of a string on a date.
func (p Paths) SegmentFile(stringID, date, seq string) string {
	return filepath.Join(p.SegmentsDir(stringID), date, seq+".json")
}

// AckFile is the durable acknowledgment of one uploaded segment.
func (p Paths) AckFile(stringID, date, seq string) string {
	return filepath.Join(p.root, "ack", stringID, date, seq+".json")
}

// ReadingCursorFile is the durable sampling cursor of one string.
func (p Paths) ReadingCursorFile(stringID string) string {
	return filepath.Join(p.root, "cursor", "readings", stringID+".json")
}

// UploadCursorFile is the durable upload cursor of one string.
func (p Paths) UploadCursorFile(stringID string) string {
	return filepath.Join(p.root, "cursor", "uploads", stringID+".json")
}

// RuleFile is the effective threshold rule of one rule id.
func (p Paths) RuleFile(id string) string {
	return filepath.Join(p.root, "rules", id+".json")
}

// AlarmsDir is the alarm record directory.
func (p Paths) AlarmsDir() string {
	return filepath.Join(p.root, "alarms")
}

// AlarmFile is the record of one alarm.
func (p Paths) AlarmFile(id string) string {
	return filepath.Join(p.AlarmsDir(), id+".json")
}

// AlarmAckFile is the durable acknowledgment marker of one alarm.
func (p Paths) AlarmAckFile(id string) string {
	return filepath.Join(p.AlarmsDir(), id+".ack.json")
}

// PushDir is the push attempt directory of one alarm.
func (p Paths) PushDir(alarmID string) string {
	return filepath.Join(p.root, "pushes", alarmID)
}

// PushFile is one push attempt record of an alarm.
func (p Paths) PushFile(alarmID, seq string) string {
	return filepath.Join(p.PushDir(alarmID), seq+".json")
}

// AuditDir is the audit event directory.
func (p Paths) AuditDir() string {
	return filepath.Join(p.root, "audits")
}

// AuditFile is one audit event.
func (p Paths) AuditFile(seq int) string {
	return filepath.Join(p.AuditDir(), strconv.Itoa(seq)+".json")
}

// ReportFile is the daily yield report content of one date.
func (p Paths) ReportFile(date string) string {
	return filepath.Join(p.root, "reports", date+".json")
}

// ReportStatusFile is the generated marker of one daily report.
func (p Paths) ReportStatusFile(date string) string {
	return filepath.Join(p.root, "reports", date+".status.json")
}

// SummaryFile is the hourly yield summary of one date and hour.
func (p Paths) SummaryFile(date, hour string) string {
	return filepath.Join(p.root, "summaries", date, hour+".json")
}

// WindowFile is the daily window state of one date and hour.
func (p Paths) WindowFile(date, hour string) string {
	return filepath.Join(p.root, "windows", date, hour+".json")
}

// QuotaDir is the quota record directory.
func (p Paths) QuotaDir() string {
	return filepath.Join(p.root, "quota")
}

// QuotaFile is the quota record of one string.
func (p Paths) QuotaFile(stringID string) string {
	return filepath.Join(p.QuotaDir(), stringID+".json")
}

// ChannelFile is the durable list of notification channels.
func (p Paths) ChannelFile() string {
	return filepath.Join(p.root, "notify", "channels.json")
}

// TasksDir is the collection task directory.
func (p Paths) TasksDir() string {
	return filepath.Join(p.root, "tasks")
}

// TaskFile is the collection task of one string.
func (p Paths) TaskFile(stringID string) string {
	return filepath.Join(p.TasksDir(), stringID+".json")
}
