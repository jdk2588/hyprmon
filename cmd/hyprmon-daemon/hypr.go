package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type monitor struct {
	Name   string
	PxW    uint32
	PxH    uint32
	Hz     float32
	Scale  float32
	X      int32
	Y      int32
	Active bool
}

type hyprMonitor struct {
	Name        string  `json:"name"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	RefreshRate float64 `json:"refreshRate"`
	X           int     `json:"x"`
	Y           int     `json:"y"`
	Scale       float64 `json:"scale"`
	Disabled    bool    `json:"disabled"`
}

func readMonitors() ([]monitor, error) {
	cmd := exec.Command("hyprctl", "monitors", "all", "-j")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("hyprctl monitors: %w", err)
	}

	var hyprMonitors []hyprMonitor
	if err := json.Unmarshal(output, &hyprMonitors); err != nil {
		return nil, fmt.Errorf("parse monitors JSON: %w", err)
	}

	monitors := make([]monitor, 0, len(hyprMonitors))
	for _, hm := range hyprMonitors {
		monitors = append(monitors, monitor{
			Name:   hm.Name,
			PxW:    uint32(hm.Width),
			PxH:    uint32(hm.Height),
			Hz:     float32(hm.RefreshRate),
			Scale:  float32(hm.Scale),
			X:      int32(hm.X),
			Y:      int32(hm.Y),
			Active: !hm.Disabled,
		})
	}

	return monitors, nil
}

func applyMonitor(m monitor) error {
	var cmd string
	if m.Active {
		cmd = fmt.Sprintf("hyprctl keyword monitor \"%s,%dx%d@%.2f,%dx%d,%.2f\"",
			m.Name, m.PxW, m.PxH, m.Hz, m.X, m.Y, m.Scale)
	} else {
		cmd = fmt.Sprintf("hyprctl keyword monitor \"%s,disable\"", m.Name)
	}
	return exec.Command("sh", "-c", cmd).Run()
}

var internalMonitorPrefixes = []string{"EDP", "LVDS", "DSI"}

func isInternalMonitorName(name string) bool {
	upper := strings.ToUpper(name)
	for _, p := range internalMonitorPrefixes {
		if strings.HasPrefix(upper, p) {
			return true
		}
	}
	return false
}
