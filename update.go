package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Init() tea.Cmd {
	return tea.Batch(
		loadMonitorsCmd(),
		tea.EnterAltScreen,
		tea.WindowSize(), // Request initial window size
		startMonitorEventListener(),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle help screen if it's shown
	if m.ShowHelp {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			viewportHeight := m.World.TermH - 6
			pageSize := viewportHeight - 7 // Account for header and footer

			switch msg.String() {
			case "esc", "q", "?":
				// Close help
				m.ShowHelp = false
				m.HelpScrollOffset = 0 // Reset scroll when closing
				return m, nil
			case "up", "k":
				// Scroll up one line
				if m.HelpScrollOffset > 0 {
					m.HelpScrollOffset--
				}
				return m, nil
			case "down", "j":
				// Scroll down one line
				m.HelpScrollOffset++
				return m, nil
			case "pgup":
				// Page up
				m.HelpScrollOffset -= pageSize
				if m.HelpScrollOffset < 0 {
					m.HelpScrollOffset = 0
				}
				return m, nil
			case "pgdown":
				// Page down
				m.HelpScrollOffset += pageSize
				return m, nil
			case "home":
				// Jump to top
				m.HelpScrollOffset = 0
				return m, nil
			case "end":
				// Jump to bottom (will be clamped in renderHelp)
				m.HelpScrollOffset = 9999
				return m, nil
			}
			return m, nil
		case tea.MouseMsg:
			if msg.Action == tea.MouseActionPress {
				switch msg.Button {
				case tea.MouseButtonWheelUp:
					// Scroll up
					if m.HelpScrollOffset > 0 {
						m.HelpScrollOffset--
					}
					return m, nil
				case tea.MouseButtonWheelDown:
					// Scroll down
					m.HelpScrollOffset++
					return m, nil
				default:
					// Other mouse actions close help
					m.ShowHelp = false
					m.HelpScrollOffset = 0
					return m, nil
				}
			}
			return m, nil
		}
		return m, nil
	}

	// Handle profile input if it's shown
	if m.ShowProfileInput {
		switch msg := msg.(type) {
		case profileSaveMsg:
			if err := saveProfile(msg.name, m.Monitors); err != nil {
				m.Status = fmt.Sprintf("Failed to save profile: %v", err)
			} else {
				m.Status = fmt.Sprintf("Profile '%s' saved", msg.name)
				m.ProfileName = msg.name
			}
			m.ShowProfileInput = false
			return m, nil

		case profileInputCancelMsg:
			m.ShowProfileInput = false
			m.Status = "Profile save cancelled"
			return m, nil

		case tea.KeyMsg:
			if msg.String() == "ctrl+c" {
				// Allow force quitting from profile input
				return m, tea.Quit
			}
		}

		// Pass other messages to profile input
		newInput, cmd := m.ProfileInput.Update(msg)
		m.ProfileInput = newInput.(profileInputModel)
		return m, cmd
	}

	// Handle scale picker if it's shown
	if m.ShowScalePicker {
		switch msg := msg.(type) {
		case scaleSelectedMsg:
			if m.Selected >= 0 && m.Selected < len(m.Monitors) {
				m.Monitors[m.Selected].Scale = msg.scale
				m.Status = fmt.Sprintf("Scale set to %.2fx", msg.scale)
			}
			m.ShowScalePicker = false
			return m, nil

		case scaleCancelledMsg:
			m.ShowScalePicker = false
			m.Status = "Scale selection cancelled"
			return m, nil

		case tea.KeyMsg:
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				// Allow quitting from scale picker
				return m, tea.Quit
			}
		}

		// Pass other messages to scale picker
		newPicker, cmd := m.ScalePicker.Update(msg)
		m.ScalePicker = newPicker.(scalePickerModel)
		return m, cmd
	}

	// Handle mode picker if it's shown
	if m.ShowModePicker {
		switch msg := msg.(type) {
		case modeSelectedMsg:
			if m.Selected >= 0 && m.Selected < len(m.Monitors) {
				m.Monitors[m.Selected].PxW = msg.mode.Width
				m.Monitors[m.Selected].PxH = msg.mode.Height
				m.Monitors[m.Selected].Hz = msg.mode.RefreshRate
				m.Status = fmt.Sprintf("Mode set to %dx%d@%.2fHz", msg.mode.Width, msg.mode.Height, msg.mode.RefreshRate)
			}
			m.ShowModePicker = false
			return m, nil

		case modeCancelledMsg:
			m.ShowModePicker = false
			m.Status = "Mode selection cancelled"
			return m, nil

		case tea.KeyMsg:
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				// Allow quitting from mode picker
				return m, tea.Quit
			}
		}

		// Pass other messages to mode picker
		newPicker, cmd := m.ModePicker.Update(msg)
		m.ModePicker = newPicker.(modePickerModel)
		return m, cmd
	}

	// Handle advanced settings dialog if it's shown
	if m.ShowAdvancedSettings {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				// Apply settings and close dialog
				m.ShowAdvancedSettings = false
				m.Status = "Advanced settings applied"
				return m, nil
			case "esc":
				// Cancel and close dialog
				m.ShowAdvancedSettings = false
				m.Status = "Advanced settings cancelled"
				return m, nil
			case "ctrl+c":
				// Allow force quitting
				return m, tea.Quit
			}
		}

		// Pass other messages to advanced settings
		newSettings, cmd := m.AdvancedSettings.Update(msg)
		m.AdvancedSettings = newSettings
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.World.TermW = msg.Width
		m.World.TermH = msg.Height
		return m, nil

	case initMsg:
		if msg.err != nil {
			m.Status = fmt.Sprintf("Error: %v", msg.err)
		} else {
			m.Monitors = msg.monitors
			if len(m.Monitors) > 0 {
				m.Selected = 0
			}
			m.Status = fmt.Sprintf("Loaded %d monitors", len(m.Monitors))
			m.updateWorld()

			// Store current monitor names for tracking
			var names []string
			for _, mon := range m.Monitors {
				if mon.Active {
					names = append(names, mon.Name)
				}
			}
			m.PreviousMonitorNames = names
			m.CurrentMonitorNames = names
		}
		// Force a window size refresh after initial load and start monitor checking
		return m, tea.Batch(tea.WindowSize(), checkMonitorsCmd(m.CurrentMonitorNames))

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		// Handle quit command with cleanup
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			// Close the monitor event channel if it exists
			if m.monitorEventChan != nil {
				close(m.monitorEventChan)
				m.monitorEventChan = nil
			}
		}
		return m.handleKey(msg)

	case applyMsg:
		if msg.success {
			m.Status = "Changes applied successfully"
		} else {
			m.Status = fmt.Sprintf("Failed to apply: %v", msg.err)
		}
		return m, nil

	case saveMsg:
		if msg.success {
			m.Status = "Configuration saved"
		} else {
			m.Status = fmt.Sprintf("Failed to save: %v", msg.err)
		}
		return m, nil

	case revertMsg:
		if msg.success {
			m.Status = "Reverted to previous configuration"
		} else {
			m.Status = fmt.Sprintf("Failed to revert: %v", msg.err)
		}
		return m, reloadMonitorsCmd()

	case initMonitorChanMsg:
		m.monitorEventChan = msg.ch
		// Start continuous channel monitoring
		return m, checkMonitorEventChannel(msg.ch)

	case monitorChangeMsg:
		// Continue monitoring after processing this message
		cmd := tea.Cmd(nil)
		if m.monitorEventChan != nil {
			cmd = checkMonitorEventChannel(m.monitorEventChan)
		}
		// Preserve positions of existing monitors
		oldMonitors := m.Monitors
		m.Monitors = preserveMonitorPositions(oldMonitors, msg.monitors)
		// m.updateWorld()

		// Determine if we need to re-enable an internal display
		externalsActive := false
		fallbackIndex := -1
		for i, mon := range m.Monitors {
			if mon.Active {
				if !isInternalMonitorName(mon.Name) {
					externalsActive = true
				}
			} else if fallbackIndex == -1 && isInternalMonitorName(mon.Name) {
				fallbackIndex = i
			}
		}

		var fallbackStatus string
		fallbackCmd := tea.Cmd(nil)
		if !externalsActive && fallbackIndex != -1 {
			m.Monitors[fallbackIndex].Active = true
			fallbackStatus = fmt.Sprintf("Re-enabled laptop display (%s)", m.Monitors[fallbackIndex].Name)
			fallbackCmd = enableMonitorCmd(m.Monitors[fallbackIndex])
		}

		// Update monitor names
		var newNames []string
		for _, mon := range m.Monitors {
			if mon.Active {
				newNames = append(newNames, mon.Name)
			}
		}
		m.CurrentMonitorNames = newNames

		// Adjust selection if needed
		if m.Selected >= len(m.Monitors) {
			if len(m.Monitors) > 0 {
				m.Selected = 0
			} else {
				m.Selected = -1
			}
		}

		// Try to preserve selection by monitor name if possible
		if m.Selected >= 0 && m.Selected < len(oldMonitors) {
			selectedName := oldMonitors[m.Selected].Name
			for i, mon := range m.Monitors {
				if mon.Name == selectedName {
					m.Selected = i
					break
				}
			}
		}

		// Update status message
		if len(msg.added) > 0 && len(msg.removed) > 0 {
			addedStr := strings.Join(msg.added, ", ")
			removedStr := strings.Join(msg.removed, ", ")
			m.Status = fmt.Sprintf("Monitor changes: +%s -%s", addedStr, removedStr)
		} else if len(msg.added) > 0 {
			addedStr := strings.Join(msg.added, ", ")
			m.Status = fmt.Sprintf("Connected: %s", addedStr)
		} else if len(msg.removed) > 0 {
			removedStr := strings.Join(msg.removed, ", ")
			m.Status = fmt.Sprintf("Disconnected: %s", removedStr)
		} else {
			m.Status = "Monitors updated"
		}
		if fallbackStatus != "" {
			m.Status = fallbackStatus
		}

		// Continue monitoring for the next event, and schedule fallback if needed
		if fallbackCmd != nil {
			if cmd != nil {
				cmd = tea.Batch(fallbackCmd, cmd)
			} else {
				cmd = fallbackCmd
			}
		}
		return m, cmd

	case retryMonitorListenerMsg:
		// Retry starting the monitor event listener
		return m, startMonitorEventListener()

	case monitorEnableResultMsg:
		if msg.err != nil {
			m.Status = fmt.Sprintf("Failed to enable %s: %v", msg.monitor.Name, msg.err)
		}
		return m, nil

	}

	return m, nil
}

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	m.LastMouseX = m.MouseX
	m.LastMouseY = m.MouseY
	m.MouseX = msg.X
	m.MouseY = msg.Y

	switch msg.Action {
	case tea.MouseActionPress:
		switch msg.Button {
		case tea.MouseButtonLeft:
			hit := m.hitTest(msg.X, msg.Y-2)
			if hit >= 0 {
				m.Selected = hit
				m.beginDrag(msg)
			}
		case tea.MouseButtonRight:
			hit := m.hitTest(msg.X, msg.Y-2)
			if hit >= 0 {
				if m.canDisableMonitor(hit) {
					m.Monitors[hit].Active = !m.Monitors[hit].Active
					m.Status = fmt.Sprintf("Monitor %s: %s",
						m.Monitors[hit].Name,
						map[bool]string{true: "Active", false: "Inactive"}[m.Monitors[hit].Active])
				} else {
					m.Status = "Cannot disable the last active monitor"
				}
			}
		case tea.MouseButtonWheelUp:
			if m.Selected >= 0 && m.Selected < len(m.Monitors) {
				mon := &m.Monitors[m.Selected]
				delta := float32(0.05)
				mon.Scale = clamp(mon.Scale+delta, 0.5, 3.0)
				m.Status = fmt.Sprintf("Scale: %.2f", mon.Scale)
			}
		case tea.MouseButtonWheelDown:
			if m.Selected >= 0 && m.Selected < len(m.Monitors) {
				mon := &m.Monitors[m.Selected]
				delta := float32(0.05)
				mon.Scale = clamp(mon.Scale-delta, 0.5, 3.0)
				m.Status = fmt.Sprintf("Scale: %.2f", mon.Scale)
			}
		}
	case tea.MouseActionRelease:
		if msg.Button == tea.MouseButtonLeft {
			if m.Selected >= 0 && m.Selected < len(m.Monitors) {
				m.endDrag()
			}
		}
	case tea.MouseActionMotion:
		m.dragMove(msg)
	}

	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "?":
		m.ShowHelp = true
		return m, nil

	case "q", "ctrl+c":
		return m, tea.Quit

	case "tab":
		if len(m.Monitors) > 0 {
			m.Selected = (m.Selected + 1) % len(m.Monitors)
		}

	case "shift+tab":
		if len(m.Monitors) > 0 {
			m.Selected = (m.Selected - 1 + len(m.Monitors)) % len(m.Monitors)
		}

	case "up", "k":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx)
			mon := &m.Monitors[m.Selected]
			mon.Y -= step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "shift+up", "K":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx) * 10
			mon := &m.Monitors[m.Selected]
			mon.Y -= step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "down", "j":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx)
			mon := &m.Monitors[m.Selected]
			mon.Y += step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "shift+down", "J":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx) * 10
			mon := &m.Monitors[m.Selected]
			mon.Y += step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "left", "h":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx)
			mon := &m.Monitors[m.Selected]
			mon.X -= step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "shift+left", "H":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx) * 10
			mon := &m.Monitors[m.Selected]
			mon.X -= step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "right", "l":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx)
			mon := &m.Monitors[m.Selected]
			mon.X += step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "shift+right":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			step := int32(m.GridPx) * 10
			mon := &m.Monitors[m.Selected]
			mon.X += step
			if m.Snap != SnapOff {
				mon.X, mon.Y, m.Guides = m.snapPosition(mon, mon.X, mon.Y)
			} else {
				m.Guides = nil
			}
		}

	case "g", "G":
		grids := []int{1, 8, 16, 32, 64}
		currentIdx := 0
		for i, g := range grids {
			if g == m.GridPx {
				currentIdx = i
				break
			}
		}
		m.GridPx = grids[(currentIdx+1)%len(grids)]
		m.Status = fmt.Sprintf("Grid: %d px", m.GridPx)

	case "L":
		m.Snap = SnapMode((int(m.Snap) + 1) % 4)
		snapNames := []string{"Off", "Edges", "Centers", "Both"}
		m.Status = fmt.Sprintf("Snap: %s", snapNames[m.Snap])

	case "r", "R":
		// Open scale picker for selected monitor
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			mon := m.Monitors[m.Selected]
			m.ScalePicker = newScalePicker(mon.Name, mon.Scale, mon.PxW, mon.PxH)
			m.ShowScalePicker = true
		}

	case "f", "F":
		// Open mode picker for selected monitor
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			mon := m.Monitors[m.Selected]
			modes, err := getAvailableModes(mon.Name)
			if err != nil {
				m.Status = fmt.Sprintf("Failed to get available modes: %v", err)
				return m, nil
			}
			m.ModePicker = newModePicker(mon.Name, mon.PxW, mon.PxH, mon.Hz, modes)
			m.ShowModePicker = true
		}

	case "c", "C", "d", "D":
		// Open advanced settings dialog for selected monitor
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			// Initialize with defaults if values are not set
			mon := &m.Monitors[m.Selected]
			if mon.BitDepth == 0 {
				mon.BitDepth = 8
			}
			if mon.ColorMode == "" {
				mon.ColorMode = "srgb"
			}
			if mon.SDRBrightness == 0 {
				mon.SDRBrightness = 1.0
			}
			if mon.SDRSaturation == 0 {
				mon.SDRSaturation = 1.0
			}
			m.AdvancedSettings = newAdvancedSettingsModel(mon)
			m.ShowAdvancedSettings = true
		}

	case "a", "A":
		saveRollback(m.Monitors)
		return m, applyCmd(m.Monitors)

	case "s", "S":
		return m, saveCmd(m.Monitors)

	case "z", "Z":
		return m, revertCmd()

	case "o", "O":
		// Open profiles page
		m.OpenProfiles = true
		return m, tea.Quit

	case "p", "P":
		// Show profile input dialog
		m.ProfileInput = newProfileInput()
		m.ShowProfileInput = true

	case "enter", " ":
		if m.Selected >= 0 && m.Selected < len(m.Monitors) {
			if m.canDisableMonitor(m.Selected) {
				m.Monitors[m.Selected].Active = !m.Monitors[m.Selected].Active
				m.Status = fmt.Sprintf("Monitor %s: %s",
					m.Monitors[m.Selected].Name,
					map[bool]string{true: "Active", false: "Inactive"}[m.Monitors[m.Selected].Active])
			} else {
				m.Status = "Cannot disable the last active monitor"
			}
		}
	}

	return m, nil
}

func clamp(v, min, max float32) float32 {
	return float32(math.Max(float64(min), math.Min(float64(max), float64(v))))
}

func loadMonitorsCmd() tea.Cmd {
	return func() tea.Msg {
		monitors, err := readMonitors()
		return initMsg{monitors: monitors, err: err}
	}
}

func reloadMonitorsCmd() tea.Cmd {
	return func() tea.Msg {
		monitors, err := readMonitors()
		return initMsg{monitors: monitors, err: err}
	}
}

func applyCmd(monitors []Monitor) tea.Cmd {
	return func() tea.Msg {
		// Get current monitor names before applying changes
		previousNames, _ := getCurrentMonitorNames()

		// Apply the monitor configuration
		err := applyMonitors(monitors)
		if err != nil {
			return applyMsg{success: false, err: err}
		}

		// Get monitor names after applying changes
		currentNames, _ := getCurrentMonitorNames()

		// Migrate orphaned workspaces if monitors were removed
		if err := migrateOrphanedWorkspaces(previousNames, currentNames); err != nil {
			// Log the error but don't fail the apply operation
			fmt.Printf("Warning: Failed to migrate workspaces: %v\n", err)
		}

		return applyMsg{success: true, err: nil}
	}
}

func saveCmd(monitors []Monitor) tea.Cmd {
	return func() tea.Msg {
		err := writeConfig(monitors)
		if err == nil {
			err = reloadConfig()
		}
		return saveMsg{success: err == nil, err: err}
	}
}

func revertCmd() tea.Cmd {
	return func() tea.Msg {
		err := rollback()
		return revertMsg{success: err == nil, err: err}
	}
}

func checkMonitorsCmd(currentNames []string) tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		newMonitors, err := readMonitors()
		if err != nil {
			// Return current names to continue checking
			return checkMonitorsCmd(currentNames)
		}

		var newNames []string
		for _, mon := range newMonitors {
			if mon.Active {
				newNames = append(newNames, mon.Name)
			}
		}

		// Check if monitors have changed
		if !slicesEqual(currentNames, newNames) {
			added, removed := diffSlices(currentNames, newNames)
			return monitorChangeMsg{
				monitors: newMonitors,
				added:    added,
				removed:  removed,
			}
		}

		// Continue checking
		return checkMonitorsCmd(newNames)
	})
}

func realTimeMonitorListener() tea.Cmd {
	return func() tea.Msg {
		// Initialize the channel for monitor events
		ch := make(chan monitorChangeMsg, 10) // Buffered channel to prevent blocking

		go func() {
			defer close(ch)

			instanceSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
			if instanceSig == "" {
				log.Printf("HYPRLAND_INSTANCE_SIGNATURE not set, skipping monitor event monitoring")
				return
			}

			// Using .socket2.sock to capture certain events. Read https://wiki.hypr.land/IPC/#xdg_runtime_dirhyprhissocket2sock
			xdgRuntimeDir := os.Getenv("XDG_RUNTIME_DIR")
			socketPath := fmt.Sprintf("%s/hypr/%s/.socket2.sock", xdgRuntimeDir, instanceSig)

			for {
				// Check if socket file exists
				if _, err := os.Stat(socketPath); os.IsNotExist(err) {
					log.Printf("Hyprland socket not found at %s, retrying in 5 seconds", socketPath)
					time.Sleep(5 * time.Second)
					continue
				}

				// Try to connect
				conn, err := net.Dial("unix", socketPath)
				if err != nil {
					log.Printf("Failed to connect to Hyprland socket: %v, retrying in 5 seconds", err)
					time.Sleep(5 * time.Second)
					continue
				}

				scanner := bufio.NewScanner(conn)

				// Read events continuously
				for scanner.Scan() {
					line := scanner.Text()

					if strings.HasPrefix(line, "monitorremoved>>") || strings.HasPrefix(line, "monitoradded>>") {
						monitors, err := readMonitors()
						if err != nil {
							log.Printf("Error reading monitors after event: %v", err)
							continue
						}

						var added, removed []string
						if monitorName, ok := strings.CutPrefix(line, "monitoradded>>"); ok {
							added = []string{monitorName}
						} else if monitorName, ok := strings.CutPrefix(line, "monitorremoved>>"); ok {
							removed = []string{monitorName}
						}

						// Send monitor change message through channel
						changeMsg := monitorChangeMsg{
							monitors: monitors,
							added:    added,
							removed:  removed,
						}
						select {
						case ch <- changeMsg:
						default:
							log.Printf("Monitor event channel full, dropping event")
						}
					}
				}

				// Handle connection errors
				if err := scanner.Err(); err != nil {
					log.Printf("Socket scanner error: %v, reconnecting", err)
				}

				// Close connection and retry
				if err := conn.Close(); err != nil {
					log.Printf("Failed to close socket connection: %v", err)
				}
				log.Printf("Socket connection lost, retrying in 5 seconds")
				time.Sleep(5 * time.Second)
			}
		}()

		return initMonitorChanMsg{ch: ch}
	}
}

func checkMonitorEventChannel(ch chan monitorChangeMsg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return retryMonitorListenerMsg{}
		}
		return msg
	}
}

func startMonitorEventListener() tea.Cmd {
	return realTimeMonitorListener()
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}

func diffSlices(old, new []string) (added, removed []string) {
	oldSet := make(map[string]bool)
	newSet := make(map[string]bool)

	for _, name := range old {
		oldSet[name] = true
	}
	for _, name := range new {
		newSet[name] = true
	}

	added = []string{}
	removed = []string{}
	for _, name := range new {
		if !oldSet[name] {
			added = append(added, name)
		}
	}

	for _, name := range old {
		if !newSet[name] {
			removed = append(removed, name)
		}
	}

	return added, removed
}

var internalMonitorPrefixes = []string{"EDP", "LVDS", "DSI"}

func isInternalMonitorName(name string) bool {
	upper := strings.ToUpper(name)
	for _, prefix := range internalMonitorPrefixes {
		if strings.HasPrefix(upper, prefix) {
			return true
		}
	}
	return false
}

func enableMonitorCmd(mon Monitor) tea.Cmd {
	return func() tea.Msg {
		err := applyMonitor(mon)
		return monitorEnableResultMsg{monitor: mon, err: err}
	}
}

func preserveMonitorPositions(oldMonitors, newMonitors []Monitor) []Monitor {
	// Create a map of old monitor positions by name
	positionMap := make(map[string]Monitor)
	for _, mon := range oldMonitors {
		positionMap[mon.Name] = mon
	}

	// Update new monitors with preserved positions where possible
	for i, newMon := range newMonitors {
		if oldMon, exists := positionMap[newMon.Name]; exists {
			// Preserve position, scale, and other settings from the old monitor
			newMonitors[i].X = oldMon.X
			newMonitors[i].Y = oldMon.Y
			newMonitors[i].Scale = oldMon.Scale
			newMonitors[i].BitDepth = oldMon.BitDepth
			newMonitors[i].ColorMode = oldMon.ColorMode
			newMonitors[i].SDRBrightness = oldMon.SDRBrightness
			newMonitors[i].SDRSaturation = oldMon.SDRSaturation
			newMonitors[i].VRR = oldMon.VRR
			newMonitors[i].Transform = oldMon.Transform
		}
	}

	return newMonitors
}
