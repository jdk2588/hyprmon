package main

// findFallbackMonitor returns the index of an internal monitor that should be
// re-enabled when no external displays remain active. The boolean result is
// true when a disabled internal monitor is found and no external monitors are
// currently active.
func findFallbackMonitor(monitors []Monitor) (int, bool) {
	externalsActive := false
	fallbackIndex := -1

	for i, mon := range monitors {
		if mon.Active {
			if !isInternalMonitorName(mon.Name) {
				externalsActive = true
			}
			continue
		}

		if fallbackIndex == -1 && isInternalMonitorName(mon.Name) {
			fallbackIndex = i
		}
	}

	if externalsActive || fallbackIndex == -1 {
		return -1, false
	}

	return fallbackIndex, true
}
