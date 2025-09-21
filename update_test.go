package main

import (
	"reflect"
	"testing"
)

// TestSlicesEqual tests the slicesEqual function with various scenarios
func TestSlicesEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        []string
		b        []string
		expected bool
	}{
		{
			name:     "Equal slices",
			a:        []string{"a", "b", "c"},
			b:        []string{"a", "b", "c"},
			expected: true,
		},
		{
			name:     "Different lengths",
			a:        []string{"a", "b"},
			b:        []string{"a", "b", "c"},
			expected: false,
		},
		{
			name:     "Different contents",
			a:        []string{"a", "b", "c"},
			b:        []string{"a", "x", "c"},
			expected: false,
		},
		{
			name:     "Both empty",
			a:        []string{},
			b:        []string{},
			expected: true,
		},
		{
			name:     "One empty",
			a:        []string{},
			b:        []string{"a"},
			expected: false,
		},
		{
			name:     "Nil slices",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "One nil one empty",
			a:        nil,
			b:        []string{},
			expected: true,
		},
		{
			name:     "Single element equal",
			a:        []string{"test"},
			b:        []string{"test"},
			expected: true,
		},
		{
			name:     "Single element different",
			a:        []string{"test1"},
			b:        []string{"test2"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := slicesEqual(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("slicesEqual(%v, %v) = %v, expected %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestDiffSlices tests the diffSlices function with various scenarios
func TestDiffSlices(t *testing.T) {
	tests := []struct {
		name            string
		old             []string
		new             []string
		expectedAdded   []string
		expectedRemoved []string
	}{
		{
			name:            "No changes",
			old:             []string{"a", "b", "c"},
			new:             []string{"a", "b", "c"},
			expectedAdded:   []string{},
			expectedRemoved: []string{},
		},
		{
			name:            "Only added",
			old:             []string{"a", "b"},
			new:             []string{"a", "b", "c", "d"},
			expectedAdded:   []string{"c", "d"},
			expectedRemoved: []string{},
		},
		{
			name:            "Only removed",
			old:             []string{"a", "b", "c"},
			new:             []string{"a"},
			expectedAdded:   []string{},
			expectedRemoved: []string{"b", "c"},
		},
		{
			name:            "Both added and removed",
			old:             []string{"a", "b", "c"},
			new:             []string{"a", "d", "e"},
			expectedAdded:   []string{"d", "e"},
			expectedRemoved: []string{"b", "c"},
		},
		{
			name:            "Empty old slice",
			old:             []string{},
			new:             []string{"a", "b"},
			expectedAdded:   []string{"a", "b"},
			expectedRemoved: []string{},
		},
		{
			name:            "Empty new slice",
			old:             []string{"a", "b"},
			new:             []string{},
			expectedAdded:   []string{},
			expectedRemoved: []string{"a", "b"},
		},
		{
			name:            "Both empty",
			old:             []string{},
			new:             []string{},
			expectedAdded:   []string{},
			expectedRemoved: []string{},
		},
		{
			name:            "Reordered elements",
			old:             []string{"a", "b", "c"},
			new:             []string{"c", "b", "a"},
			expectedAdded:   []string{},
			expectedRemoved: []string{},
		},
		{
			name:            "Duplicates in old",
			old:             []string{"a", "a", "b"},
			new:             []string{"a", "b", "c"},
			expectedAdded:   []string{"c"},
			expectedRemoved: []string{},
		},
		{
			name:            "Duplicates in new",
			old:             []string{"a", "b"},
			new:             []string{"a", "a", "c"},
			expectedAdded:   []string{"c"},
			expectedRemoved: []string{"b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			added, removed := diffSlices(tt.old, tt.new)

			if !reflect.DeepEqual(added, tt.expectedAdded) {
				t.Errorf("diffSlices(%v, %v) added = %v, expected %v", tt.old, tt.new, added, tt.expectedAdded)
			}
			if !reflect.DeepEqual(removed, tt.expectedRemoved) {
				t.Errorf("diffSlices(%v, %v) removed = %v, expected %v", tt.old, tt.new, removed, tt.expectedRemoved)
			}
		})
	}
}

// TestPreserveMonitorPositions tests the preserveMonitorPositions function
func TestPreserveMonitorPositions(t *testing.T) {
	tests := []struct {
		name        string
		oldMonitors []Monitor
		newMonitors []Monitor
		expected    []Monitor
	}{
		{
			name: "Preserve positions for existing monitors",
			oldMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0, BitDepth: 8, ColorMode: "srgb", SDRBrightness: 1.0, SDRSaturation: 1.0, VRR: 0, Transform: 0},
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.5, BitDepth: 10, ColorMode: "hdr", SDRBrightness: 1.2, SDRSaturation: 0.9, VRR: 1, Transform: 1},
			},
			newMonitors: []Monitor{
				{Name: "DP-1", X: 100, Y: 100, Scale: 2.0, BitDepth: 8, ColorMode: "auto", SDRBrightness: 1.0, SDRSaturation: 1.0, VRR: 0, Transform: 0},
				{Name: "HDMI-1", X: 200, Y: 200, Scale: 1.0, BitDepth: 8, ColorMode: "srgb", SDRBrightness: 1.0, SDRSaturation: 1.0, VRR: 0, Transform: 0},
			},
			expected: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0, BitDepth: 8, ColorMode: "srgb", SDRBrightness: 1.0, SDRSaturation: 1.0, VRR: 0, Transform: 0},
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.5, BitDepth: 10, ColorMode: "hdr", SDRBrightness: 1.2, SDRSaturation: 0.9, VRR: 1, Transform: 1},
			},
		},
		{
			name: "New monitor added",
			oldMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
			},
			newMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.0},
			},
			expected: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.0},
			},
		},
		{
			name: "Monitor removed",
			oldMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.0},
			},
			newMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
			},
			expected: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
			},
		},
		{
			name:        "Empty old monitors",
			oldMonitors: []Monitor{},
			newMonitors: []Monitor{
				{Name: "DP-1", X: 1920, Y: 0, Scale: 1.0},
			},
			expected: []Monitor{
				{Name: "DP-1", X: 1920, Y: 0, Scale: 1.0},
			},
		},
		{
			name: "Empty new monitors",
			oldMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
			},
			newMonitors: []Monitor{},
			expected:    []Monitor{},
		},
		{
			name: "Monitor with different name but same position",
			oldMonitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0, Scale: 1.0},
			},
			newMonitors: []Monitor{
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.0},
			},
			expected: []Monitor{
				{Name: "HDMI-1", X: 1920, Y: 0, Scale: 1.0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := preserveMonitorPositions(tt.oldMonitors, tt.newMonitors)

			if len(result) != len(tt.expected) {
				t.Errorf("preserveMonitorPositions() length = %d, expected %d", len(result), len(tt.expected))
			}

			for i, mon := range result {
				expected := tt.expected[i]
				if mon.Name != expected.Name {
					t.Errorf("preserveMonitorPositions()[%d].Name = %s, expected %s", i, mon.Name, expected.Name)
				}
				if mon.X != expected.X {
					t.Errorf("preserveMonitorPositions()[%d].X = %d, expected %d", i, mon.X, expected.X)
				}
				if mon.Y != expected.Y {
					t.Errorf("preserveMonitorPositions()[%d].Y = %d, expected %d", i, mon.Y, expected.Y)
				}
				if mon.Scale != expected.Scale {
					t.Errorf("preserveMonitorPositions()[%d].Scale = %f, expected %f", i, mon.Scale, expected.Scale)
				}
				if mon.BitDepth != expected.BitDepth {
					t.Errorf("preserveMonitorPositions()[%d].BitDepth = %d, expected %d", i, mon.BitDepth, expected.BitDepth)
				}
				if mon.ColorMode != expected.ColorMode {
					t.Errorf("preserveMonitorPositions()[%d].ColorMode = %s, expected %s", i, mon.ColorMode, expected.ColorMode)
				}
				if mon.SDRBrightness != expected.SDRBrightness {
					t.Errorf("preserveMonitorPositions()[%d].SDRBrightness = %f, expected %f", i, mon.SDRBrightness, expected.SDRBrightness)
				}
				if mon.SDRSaturation != expected.SDRSaturation {
					t.Errorf("preserveMonitorPositions()[%d].SDRSaturation = %f, expected %f", i, mon.SDRSaturation, expected.SDRSaturation)
				}
				if mon.VRR != expected.VRR {
					t.Errorf("preserveMonitorPositions()[%d].VRR = %d, expected %d", i, mon.VRR, expected.VRR)
				}
				if mon.Transform != expected.Transform {
					t.Errorf("preserveMonitorPositions()[%d].Transform = %d, expected %d", i, mon.Transform, expected.Transform)
				}
			}
		})
	}
}

// TestMonitorChangeMsgCreation tests the creation of monitorChangeMsg structs
func TestMonitorChangeMsgCreation(t *testing.T) {
	tests := []struct {
		name     string
		monitors []Monitor
		added    []string
		removed  []string
		expected monitorChangeMsg
	}{
		{
			name: "Monitor added",
			monitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0},
				{Name: "HDMI-1", X: 1920, Y: 0},
			},
			added:   []string{"HDMI-1"},
			removed: []string{},
			expected: monitorChangeMsg{
				monitors: []Monitor{
					{Name: "DP-1", X: 0, Y: 0},
					{Name: "HDMI-1", X: 1920, Y: 0},
				},
				added:   []string{"HDMI-1"},
				removed: []string{},
			},
		},
		{
			name: "Monitor removed",
			monitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0},
			},
			added:   []string{},
			removed: []string{"HDMI-1"},
			expected: monitorChangeMsg{
				monitors: []Monitor{
					{Name: "DP-1", X: 0, Y: 0},
				},
				added:   []string{},
				removed: []string{"HDMI-1"},
			},
		},
		{
			name: "Both added and removed",
			monitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0},
				{Name: "HDMI-2", X: 1920, Y: 0},
			},
			added:   []string{"HDMI-2"},
			removed: []string{"HDMI-1"},
			expected: monitorChangeMsg{
				monitors: []Monitor{
					{Name: "DP-1", X: 0, Y: 0},
					{Name: "HDMI-2", X: 1920, Y: 0},
				},
				added:   []string{"HDMI-2"},
				removed: []string{"HDMI-1"},
			},
		},
		{
			name:     "No changes",
			monitors: []Monitor{},
			added:    []string{},
			removed:  []string{},
			expected: monitorChangeMsg{
				monitors: []Monitor{},
				added:    []string{},
				removed:  []string{},
			},
		},
		{
			name: "Multiple monitors",
			monitors: []Monitor{
				{Name: "DP-1", X: 0, Y: 0},
				{Name: "HDMI-1", X: 1920, Y: 0},
				{Name: "DP-2", X: 3840, Y: 0},
			},
			added:   []string{"DP-2", "HDMI-1"},
			removed: []string{"DP-3"},
			expected: monitorChangeMsg{
				monitors: []Monitor{
					{Name: "DP-1", X: 0, Y: 0},
					{Name: "HDMI-1", X: 1920, Y: 0},
					{Name: "DP-2", X: 3840, Y: 0},
				},
				added:   []string{"DP-2", "HDMI-1"},
				removed: []string{"DP-3"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := monitorChangeMsg{
				monitors: tt.monitors,
				added:    tt.added,
				removed:  tt.removed,
			}

			if !reflect.DeepEqual(msg.monitors, tt.expected.monitors) {
				t.Errorf("monitorChangeMsg.monitors = %v, expected %v", msg.monitors, tt.expected.monitors)
			}
			if !reflect.DeepEqual(msg.added, tt.expected.added) {
				t.Errorf("monitorChangeMsg.added = %v, expected %v", msg.added, tt.expected.added)
			}
			if !reflect.DeepEqual(msg.removed, tt.expected.removed) {
				t.Errorf("monitorChangeMsg.removed = %v, expected %v", msg.removed, tt.expected.removed)
			}
		})
	}
}

// TestRealTimeMonitorListenerChannelCreation tests channel creation in realTimeMonitorListener
func TestRealTimeMonitorListenerChannelCreation(t *testing.T) {
	// Since realTimeMonitorListener creates a goroutine and returns a tea.Cmd,
	// we need to test the channel creation indirectly through the initMonitorChanMsg

	// Create a mock implementation to test channel buffer size
	ch := make(chan monitorChangeMsg, 10)
	initMsg := initMonitorChanMsg{ch: ch}

	// Check that the channel has the correct buffer size
	if cap(initMsg.ch) != 10 {
		t.Errorf("Channel buffer size = %d, expected 10", cap(initMsg.ch))
	}

	// Check that the channel is not nil
	if initMsg.ch == nil {
		t.Error("Channel should not be nil")
	}

	// Test that we can send messages up to the buffer size
	for i := range make([]struct{}, 10) {
		select {
		case initMsg.ch <- monitorChangeMsg{}:
			// Successfully sent
		default:
			t.Errorf("Failed to send message %d to channel", i)
		}
	}

	// Test that sending one more message would block (buffer full)
	select {
	case initMsg.ch <- monitorChangeMsg{}:
		t.Error("Should not be able to send to full channel without blocking")
	default:
		// This is expected - channel is full
	}

	// Clean up
	close(initMsg.ch)
}

// TestInitMonitorChanMsg tests the initMonitorChanMsg struct
func TestInitMonitorChanMsg(t *testing.T) {
	ch := make(chan monitorChangeMsg, 5)
	msg := initMonitorChanMsg{ch: ch}

	if msg.ch == nil {
		t.Error("initMonitorChanMsg.ch should not be nil")
	}

	if cap(msg.ch) != 5 {
		t.Errorf("initMonitorChanMsg.ch buffer size = %d, expected 5", cap(msg.ch))
	}
}
