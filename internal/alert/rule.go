package alert

import (
	"time"

	"pvstation/internal/store"
)

// Rule is one version of the inverter threshold rule.
type Rule struct {
	ID          string  `json:"id"`
	Version     int     `json:"version"`
	MaxVoltageV float64 `json:"max_voltage_v"`
	MaxTempC    float64 `json:"max_temp_c"`
	PublishedAt string  `json:"published_at"`
}

// RuleService manages the currently effective threshold rules.
type RuleService struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewRuleService builds a rule service over one store.
func NewRuleService(s store.Store, paths store.Paths) *RuleService {
	return &RuleService{store: s, paths: paths, now: time.Now}
}

// Publish replaces the effective rule and bumps its version.
func (r *RuleService) Publish(maxVoltageV, maxTempC float64) (Rule, error) {
	version := 1
	if current, err := r.Current("overvoltage"); err == nil {
		version = current.Version + 1
	} else if err != store.ErrNotFound {
		return Rule{}, err
	}
	rule := Rule{
		ID:          "overvoltage",
		Version:     version,
		MaxVoltageV: maxVoltageV,
		MaxTempC:    maxTempC,
		PublishedAt: r.now().UTC().Format(time.RFC3339),
	}
	if err := r.store.Write(r.paths.RuleFile(rule.ID), rule); err != nil {
		return Rule{}, err
	}
	return rule, nil
}

// Current returns the currently effective rule of one id.
func (r *RuleService) Current(id string) (Rule, error) {
	var rule Rule
	if err := r.store.Read(r.paths.RuleFile(id), &rule); err != nil {
		return Rule{}, err
	}
	return rule, nil
}
