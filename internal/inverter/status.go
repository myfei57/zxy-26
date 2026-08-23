package inverter

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

// validState reports whether state is one of the known inverter states.
func validState(state string) bool {
	return state == StateRunning || state == StateFault || state == StateOffline
}

// SetState writes the operation record and only then flips the live inverter
// state, so a failed record write cannot leave the marker ahead of history.
func (s *Service) SetState(id, state, reason string) error {
	if !validState(state) {
		return fmt.Errorf("invalid inverter state %q", state)
	}
	inv, err := s.Get(id)
	if err != nil {
		return err
	}
	journal, err := store.OpenJournal(s.store, s.paths.InverterRecordDir(id))
	if err != nil {
		return err
	}
	op := OperationRecord{
		InverterID: id,
		From:       inv.State,
		To:         state,
		Reason:     reason,
		At:         s.now().UTC().Format(time.RFC3339),
	}
	// Persist the operation record first. Until this is durable the live
	// state marker must not move, otherwise a failed append leaves the
	// inverter showing the new state with no record of the transition.
	if _, err := journal.Append("state-change", op); err != nil {
		return err
	}
	inv.State = state
	return s.store.Write(s.paths.InverterStateFile(id), inv)
}
