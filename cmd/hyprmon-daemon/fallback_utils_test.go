package main

import "testing"

func TestComputeFallbackActionsLidClosed(t *testing.T) {
	monitors := []monitor{
		{Name: "eDP-1", Active: true},
		{Name: "HDMI-A-1", Active: true},
		{Name: "DP-1", Active: false},
	}

	enable, disable := computeFallbackActions(monitors, true)
	if enable != nil {
		t.Fatalf("expected no enable action when lid closed")
	}
	if len(disable) != 1 {
		t.Fatalf("expected one monitor to disable, got %d", len(disable))
	}
	if disable[0].Name != "eDP-1" || disable[0].Active {
		t.Fatalf("unexpected disable entry: %+v", disable[0])
	}
}

func TestComputeFallbackActionsLidClosedAlreadyDisabled(t *testing.T) {
	monitors := []monitor{
		{Name: "eDP-1", Active: false},
		{Name: "HDMI-A-1", Active: true},
	}

	enable, disable := computeFallbackActions(monitors, true)
	if enable != nil {
		t.Fatalf("expected no enable action when lid closed")
	}
	if len(disable) != 0 {
		t.Fatalf("expected no disable actions, got %d", len(disable))
	}
}

func TestComputeFallbackActionsLidOpenNoExternals(t *testing.T) {
	monitors := []monitor{
		{Name: "eDP-1", Active: false},
		{Name: "DSI-1", Active: false},
	}

	enable, disable := computeFallbackActions(monitors, false)
	if len(disable) != 0 {
		t.Fatalf("expected no disable actions, got %d", len(disable))
	}
	if enable == nil {
		t.Fatalf("expected an enable action when lid open and no externals")
	}
	if !enable.Active || !isInternalMonitorName(enable.Name) {
		t.Fatalf("unexpected enable monitor: %+v", enable)
	}
}

func TestComputeFallbackActionsLidOpenWithExternal(t *testing.T) {
	monitors := []monitor{
		{Name: "eDP-1", Active: false},
		{Name: "HDMI-A-1", Active: true},
	}

	enable, disable := computeFallbackActions(monitors, false)
	if len(disable) != 0 {
		t.Fatalf("expected no disable actions, got %d", len(disable))
	}
	if enable == nil || !enable.Active || enable.Name != "eDP-1" {
		t.Fatalf("expected internal monitor enable, got %#v", enable)
	}

	// When already active we expect no additional action
	monitors[0].Active = true
	enable, _ = computeFallbackActions(monitors, false)
	if enable != nil {
		t.Fatalf("did not expect enable when internal already active")
	}
}
