package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Helper functions for environment variable management in tests
func setTestEnv(t *testing.T, key, value string) {
	if err := os.Setenv(key, value); err != nil {
		t.Fatalf("Failed to set %s: %v", key, err)
	}
}

func restoreEnvVar(key, originalValue string) {
	if originalValue != "" {
		_ = os.Setenv(key, originalValue)
	} else {
		_ = os.Unsetenv(key)
	}
}

// TestSocketConnectionEstablishment tests the socket connection setup
func TestSocketConnectionEstablishment(t *testing.T) {
	// Set up environment variables
	originalInstanceSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	originalXdgRuntimeDir := os.Getenv("XDG_RUNTIME_DIR")
	defer func() {
		restoreEnvVar("HYPRLAND_INSTANCE_SIGNATURE", originalInstanceSig)
		restoreEnvVar("XDG_RUNTIME_DIR", originalXdgRuntimeDir)
	}()

	setTestEnv(t, "HYPRLAND_INSTANCE_SIGNATURE", "test-instance")
	setTestEnv(t, "XDG_RUNTIME_DIR", "/tmp")

	// Test the realTimeMonitorListener function indirectly through startMonitorEventListener
	cmd := startMonitorEventListener()

	// Execute the command
	msg := cmd()

	// Check if we got the expected message type
	if initMsg, ok := msg.(initMonitorChanMsg); ok {
		if initMsg.ch == nil {
			t.Error("Expected non-nil channel in initMonitorChanMsg")
		}
		if cap(initMsg.ch) != 10 {
			t.Errorf("Expected channel buffer size 10, got %d", cap(initMsg.ch))
		}
	} else {
		t.Errorf("Expected initMonitorChanMsg, got %T", msg)
	}
}

// TestEventParsingLogic tests the event parsing logic directly
func TestEventParsingLogic(t *testing.T) {
	tests := []struct {
		name         string
		eventLine    string
		expectParsed bool
		expectedType string
		monitorName  string
	}{
		{
			name:         "Monitor added event",
			eventLine:    "monitoradded>>HDMI-2",
			expectParsed: true,
			expectedType: "added",
			monitorName:  "HDMI-2",
		},
		{
			name:         "Monitor removed event",
			eventLine:    "monitorremoved>>DP-1",
			expectParsed: true,
			expectedType: "removed",
			monitorName:  "DP-1",
		},
		{
			name:         "Non-monitor event",
			eventLine:    "workspace>>1",
			expectParsed: false,
			expectedType: "",
			monitorName:  "",
		},
		{
			name:         "Empty monitor name",
			eventLine:    "monitoradded>>",
			expectParsed: true,
			expectedType: "added",
			monitorName:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedType := ""
			parsedMonitor := ""
			parsed := false

			if monitorName, found := strings.CutPrefix(tt.eventLine, "monitoradded>>"); found {
				parsed = true
				parsedType = "added"
				parsedMonitor = monitorName
			} else if monitorName, found := strings.CutPrefix(tt.eventLine, "monitorremoved>>"); found {
				parsed = true
				parsedType = "removed"
				parsedMonitor = monitorName
			}

			if parsed != tt.expectParsed {
				t.Fatalf("Expected parsed=%t, got %t for event %q", tt.expectParsed, parsed, tt.eventLine)
			}

			if !tt.expectParsed {
				return
			}

			if parsedMonitor != tt.monitorName {
				t.Errorf("Expected monitor name '%s', got '%s'", tt.monitorName, parsedMonitor)
			}
			if parsedType != tt.expectedType {
				t.Errorf("Expected type '%s', got '%s'", tt.expectedType, parsedType)
			}
		})
	}
}

// TestModelUpdateOnMonitorChange tests model updates when monitor changes occur
func TestModelUpdateOnMonitorChange(t *testing.T) {
	// Create initial model
	m := model{
		Monitors: []Monitor{
			{Name: "DP-1", X: 0, Y: 0, PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		CurrentMonitorNames: []string{"DP-1"},
		monitorEventChan:    make(chan monitorChangeMsg, 10),
	}

	// Test monitor change message
	changeMsg := monitorChangeMsg{
		monitors: []Monitor{
			{Name: "DP-1", X: 0, Y: 0, PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
			{Name: "HDMI-1", X: 1920, Y: 0, PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		added:   []string{"HDMI-1"},
		removed: []string{},
	}

	// Process the message
	newModelInterface, cmd := m.Update(changeMsg)
	newModel := newModelInterface.(model)

	// Verify model updates
	if len(newModel.Monitors) != 2 {
		t.Errorf("Expected 2 monitors, got %d", len(newModel.Monitors))
	}

	if len(newModel.CurrentMonitorNames) != 2 {
		t.Errorf("Expected 2 current monitor names, got %d", len(newModel.CurrentMonitorNames))
	}

	if newModel.Status != "Connected: HDMI-1" {
		t.Errorf("Expected status 'Connected: HDMI-1', got '%s'", newModel.Status)
	}

	// Verify command is returned for continued monitoring
	if cmd == nil {
		t.Error("Expected non-nil command for continued monitoring")
	}

	// Test with both added and removed
	changeMsg2 := monitorChangeMsg{
		monitors: []Monitor{
			{Name: "HDMI-1", X: 1920, Y: 0, PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		added:   []string{},
		removed: []string{"DP-1"},
	}

	newModelInterface2, _ := newModel.Update(changeMsg2)
	newModel2 := newModelInterface2.(model)

	if !strings.Contains(newModel2.Status, "Disconnected") {
		t.Errorf("Expected status containing 'Disconnected', got '%s'", newModel2.Status)
	}
}

func TestMonitorFallbackEnablesInternalDisplay(t *testing.T) {
	m := model{
		Monitors: []Monitor{
			{Name: "eDP-1", PxW: 1920, PxH: 1080, Scale: 1.0, Active: false},
			{Name: "HDMI-A-1", PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		CurrentMonitorNames: []string{"HDMI-A-1"},
		monitorEventChan:    make(chan monitorChangeMsg, 10),
	}

	changeMsg := monitorChangeMsg{
		monitors: []Monitor{
			{Name: "eDP-1", PxW: 1920, PxH: 1080, Scale: 1.0, Active: false},
		},
		added:   []string{},
		removed: []string{"HDMI-A-1"},
	}

	newModelInterface, cmd := m.Update(changeMsg)
	newModel := newModelInterface.(model)

	if len(newModel.Monitors) != 1 {
		t.Fatalf("Expected 1 monitor after change, got %d", len(newModel.Monitors))
	}

	if !newModel.Monitors[0].Active {
		t.Errorf("Expected internal monitor to be re-enabled")
	}

	if len(newModel.CurrentMonitorNames) != 1 || newModel.CurrentMonitorNames[0] != "eDP-1" {
		t.Errorf("Expected current monitor names to contain only 'eDP-1', got %v", newModel.CurrentMonitorNames)
	}

	if !strings.Contains(newModel.Status, "Re-enabled laptop display") {
		t.Errorf("Expected status to indicate fallback, got '%s'", newModel.Status)
	}

	if cmd == nil {
		t.Error("Expected command to be returned for fallback enablement")
	}
}

func TestMonitorFallbackSkipsWhenInternalActive(t *testing.T) {
	m := model{
		Monitors: []Monitor{
			{Name: "eDP-1", PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
			{Name: "HDMI-A-1", PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		CurrentMonitorNames: []string{"eDP-1", "HDMI-A-1"},
		monitorEventChan:    make(chan monitorChangeMsg, 10),
	}

	changeMsg := monitorChangeMsg{
		monitors: []Monitor{
			{Name: "eDP-1", PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		added:   []string{},
		removed: []string{"HDMI-A-1"},
	}

	newModelInterface, _ := m.Update(changeMsg)
	newModel := newModelInterface.(model)

	if len(newModel.Monitors) != 1 {
		t.Fatalf("Expected 1 monitor after change, got %d", len(newModel.Monitors))
	}

	if !newModel.Monitors[0].Active {
		t.Errorf("Expected internal monitor to remain active")
	}

	if !strings.Contains(newModel.Status, "Disconnected") {
		t.Errorf("Expected status to mention disconnection, got '%s'", newModel.Status)
	}

	if strings.Contains(newModel.Status, "Re-enabled laptop display") {
		t.Errorf("Did not expect fallback status when internal monitor already active")
	}
}

// TestChannelMonitoring tests the checkMonitorEventChannel function
func TestChannelMonitoring(t *testing.T) {
	ch := make(chan monitorChangeMsg, 1)

	// Send a test message
	testMsg := monitorChangeMsg{
		monitors: []Monitor{
			{Name: "DP-1", X: 0, Y: 0, PxW: 1920, PxH: 1080, Scale: 1.0, Active: true},
		},
		added:   []string{"DP-1"},
		removed: []string{},
	}

	ch <- testMsg

	// Test the channel monitoring command
	cmd := checkMonitorEventChannel(ch)

	// Execute the command
	msg := cmd()

	// Verify we received the message
	if receivedMsg, ok := msg.(monitorChangeMsg); ok {
		if len(receivedMsg.monitors) != 1 {
			t.Errorf("Expected 1 monitor in message, got %d", len(receivedMsg.monitors))
		}
		if len(receivedMsg.added) != 1 || receivedMsg.added[0] != "DP-1" {
			t.Errorf("Expected added monitor 'DP-1', got %v", receivedMsg.added)
		}
	} else {
		t.Errorf("Expected monitorChangeMsg, got %T", msg)
	}

	// Test closed channel behavior
	closedCh := make(chan monitorChangeMsg)
	close(closedCh)
	cmd2 := checkMonitorEventChannel(closedCh)
	msg2 := cmd2()

	if _, ok := msg2.(retryMonitorListenerMsg); !ok {
		t.Errorf("Expected retryMonitorListenerMsg when channel is closed, got %T", msg2)
	}
}

// TestFallbackPollingLogic tests the polling logic without external dependencies
func TestFallbackPollingLogic(t *testing.T) {
	// Test monitor name comparison logic
	currentNames := []string{"DP-1"}
	newNames := []string{"DP-1", "HDMI-1"}

	// Check if monitors changed
	if !slicesEqual(currentNames, newNames) {
		added, removed := diffSlices(currentNames, newNames)

		// Verify the change detection
		if len(added) != 1 || added[0] != "HDMI-1" {
			t.Errorf("Expected added monitor 'HDMI-1', got %v", added)
		}
		if len(removed) != 0 {
			t.Errorf("Expected no removed monitors, got %v", removed)
		}
	}

	// Test the polling command creation - note that in real execution,
	// this would return a monitorChangeMsg if monitors changed
	cmd := checkMonitorsCmd(currentNames)

	// Execute the command - this will either return a monitorChangeMsg (if changed)
	// or a tea.Cmd (to continue polling)
	msg := cmd()

	// The result depends on whether readMonitors detects a change
	// We accept either monitorChangeMsg or tea.Cmd
	if _, ok := msg.(monitorChangeMsg); !ok {
		if _, ok := msg.(tea.Cmd); !ok {
			t.Errorf("Expected monitorChangeMsg or tea.Cmd from checkMonitorsCmd, got %T", msg)
		}
	}
}

// TestPreserveMonitorPositionsIntegration tests position preservation in integration
func TestPreserveMonitorPositionsIntegration(t *testing.T) {
	oldMonitors := []Monitor{
		{Name: "DP-1", X: 0, Y: 0, Scale: 1.0, BitDepth: 8, ColorMode: "srgb", SDRBrightness: 1.0, VRR: 0, Transform: 0, Active: true},
		{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.5, BitDepth: 10, ColorMode: "hdr", SDRBrightness: 1.2, VRR: 1, Transform: 1, Active: true},
	}

	newMonitors := []Monitor{
		{Name: "DP-1", X: 100, Y: 100, Scale: 2.0, BitDepth: 8, ColorMode: "auto", SDRBrightness: 1.0, VRR: 0, Transform: 0, Active: true},
		{Name: "HDMI-1", X: 200, Y: 200, Scale: 1.0, BitDepth: 8, ColorMode: "srgb", SDRBrightness: 1.0, VRR: 0, Transform: 0, Active: true},
	}

	result := preserveMonitorPositions(oldMonitors, newMonitors)

	// Verify positions are preserved
	if result[0].X != 0 || result[0].Y != 0 {
		t.Errorf("DP-1 position not preserved: expected (0,0), got (%d,%d)", result[0].X, result[0].Y)
	}
	if result[1].X != 1920 || result[1].Y != 0 {
		t.Errorf("HDMI-1 position not preserved: expected (1920,0), got (%d,%d)", result[1].X, result[1].Y)
	}

	// Verify other settings are preserved
	if result[0].Scale != 1.0 {
		t.Errorf("DP-1 scale not preserved: expected 1.0, got %f", result[0].Scale)
	}
	if result[1].Scale != 1.5 {
		t.Errorf("HDMI-1 scale not preserved: expected 1.5, got %f", result[1].Scale)
	}
	if result[1].BitDepth != 10 {
		t.Errorf("HDMI-1 bit depth not preserved: expected 10, got %d", result[1].BitDepth)
	}
	if result[1].ColorMode != "hdr" {
		t.Errorf("HDMI-1 color mode not preserved: expected 'hdr', got '%s'", result[1].ColorMode)
	}
}

// TestErrorHandling tests error scenarios in monitor detection
func TestErrorHandling(t *testing.T) {
	// Test with nil monitor event channel
	m := model{
		monitorEventChan: nil,
	}

	// Should handle gracefully
	newModelInterface, cmd := m.Update(monitorChangeMsg{})
	newModel := newModelInterface.(model)

	if cmd != nil {
		t.Error("Expected nil command when channel is nil")
	}
	if newModel.monitorEventChan != nil {
		t.Error("Expected monitorEventChan to remain nil")
	}
}

// TestConcurrentAccess tests thread safety aspects
func TestConcurrentAccess(t *testing.T) {
	ch := make(chan monitorChangeMsg, 10)

	// Test sending multiple messages concurrently
	go func() {
		for i := range make([]struct{}, 5) {
			ch <- monitorChangeMsg{
				monitors: []Monitor{{Name: fmt.Sprintf("Monitor-%d", i)}},
				added:    []string{fmt.Sprintf("Monitor-%d", i)},
				removed:  []string{},
			}
		}
		close(ch)
	}()

	// Receive messages
	received := 0
	for range ch {
		received++
	}

	if received != 5 {
		t.Errorf("Expected 5 messages, received %d", received)
	}
}

// TestSocketReconnection tests the reconnection logic
func TestSocketReconnection(t *testing.T) {
	// Set up environment
	originalInstanceSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	originalXdgRuntimeDir := os.Getenv("XDG_RUNTIME_DIR")
	defer func() {
		restoreEnvVar("HYPRLAND_INSTANCE_SIGNATURE", originalInstanceSig)
		restoreEnvVar("XDG_RUNTIME_DIR", originalXdgRuntimeDir)
	}()

	setTestEnv(t, "HYPRLAND_INSTANCE_SIGNATURE", "test-instance")
	setTestEnv(t, "XDG_RUNTIME_DIR", "/nonexistent") // Non-existent directory

	// The realTimeMonitorListener should handle this gracefully
	cmd := startMonitorEventListener()
	msg := cmd()

	// Should still return initMonitorChanMsg even with connection issues
	if _, ok := msg.(initMonitorChanMsg); !ok {
		t.Errorf("Expected initMonitorChanMsg even with connection issues, got %T", msg)
	}
}
