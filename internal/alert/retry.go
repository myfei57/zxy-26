package alert

// RetryPending re-pushes every alarm that has push records.
func (s *Service) RetryPending() (int, error) {
	pushed, err := s.Pushed()
	if err != nil {
		return 0, err
	}
	retried := 0
	for _, alarm := range pushed {
		if err := s.Push(alarm); err != nil {
			return retried, err
		}
		retried++
	}
	return retried, nil
}
