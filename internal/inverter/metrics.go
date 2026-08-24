package inverter

// ApplyMetrics updates the live voltage and temperature of one inverter.
func (s *Service) ApplyMetrics(id string, voltageV, tempC float64) error {
	inv, err := s.CurrentState(id)
	if err != nil {
		return err
	}
	inv.VoltageV = voltageV
	inv.TempC = tempC
	return s.store.Write(s.paths.InverterStateFile(id), inv)
}
