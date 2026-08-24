package alert

// RetryPending re-pushes every pushed alarm whose acknowledgment is not yet
// recorded, skipping already acknowledged alarms.
func (s *Service) RetryPending() (int, error) {
	pushed, err := s.Pushed()
	if err != nil {
		return 0, err
	}
	retried := 0
	for _, alarm := range pushed {
		acked, err := s.Acked(alarm.ID)
		if err != nil {
			return retried, err
		}
		if acked {
			continue
		}
		if err := s.Push(alarm); err != nil {
			return retried, err
		}
		retried++
	}
	return retried, nil
}
