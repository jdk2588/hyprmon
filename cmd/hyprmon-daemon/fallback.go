package main

func computeFallbackActions(monitors []monitor, lidClosed bool) (*monitor, []monitor) {
	if lidClosed {
		var toDisable []monitor
		for _, mon := range monitors {
			if isInternalMonitorName(mon.Name) && mon.Active {
				copy := mon
				copy.Active = false
				toDisable = append(toDisable, copy)
			}
		}
		return nil, toDisable
	}

	for _, mon := range monitors {
		if isInternalMonitorName(mon.Name) && !mon.Active {
			copy := mon
			copy.Active = true
			return &copy, nil
		}
	}

	return nil, nil
}
