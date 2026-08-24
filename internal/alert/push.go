package alert

// Push delivers one alarm to every enabled channel and marks it pushed.
func (s *Service) Push(alarm Alarm) error {
	channels, err := s.notify.Channels()
	if err != nil {
		return err
	}
	for _, channel := range channels {
		if !channel.Enabled {
			continue
		}
		if _, err := s.notify.Dispatch(alarm.ID, channel.ID); err != nil {
			return err
		}
	}
	alarm.State = StatePushed
	if err := s.store.Write(s.paths.AlarmFile(alarm.ID), alarm); err != nil {
		return err
	}
	return nil
}
