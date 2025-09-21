package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"hyprmon/internal/hyprland"
)

func main() {
	log.SetPrefix("hyprmon-daemon: ")
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	events := make(chan struct{}, 1)
	go monitorHyprlandEvents(ctx, events)

	lidEvents := make(chan struct{}, 1)
	go watchLidChanges(ctx, lidEvents)

	// Perform an initial check so we recover immediately if needed.
	if err := ensureInternalDisplay(); err != nil {
		log.Printf("initial fallback check failed: %v", err)
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down")
			return
		case <-events:
			if err := ensureInternalDisplay(); err != nil {
				log.Printf("fallback check failed: %v", err)
			}
		case <-lidEvents:
			if err := ensureInternalDisplay(); err != nil {
				log.Printf("fallback check failed: %v", err)
			}
		case <-ticker.C:
			if err := ensureInternalDisplay(); err != nil {
				log.Printf("fallback check failed: %v", err)
			}
		}
	}
}

func watchLidChanges(ctx context.Context, events chan<- struct{}) {
	lastState := false
	stateValid := false

	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			state, err := isLidClosed()
			if err != nil {
				log.Printf("failed to read lid state: %v", err)
				continue
			}
			if !stateValid || state != lastState {
				lastState = state
				stateValid = true
				select {
				case events <- struct{}{}:
				default:
				}
			}
		}
	}
}

func ensureInternalDisplay() error {
	lidClosed, err := isLidClosed()
	if err != nil {
		return fmt.Errorf("detect lid state: %w", err)
	}
	monitors, err := readMonitors()
	if err != nil {
		return fmt.Errorf("read monitors: %w", err)
	}

	enable, disable := computeFallbackActions(monitors, lidClosed)
	for _, mon := range disable {
		if err := applyMonitor(mon); err != nil {
			return fmt.Errorf("disable %s: %w", mon.Name, err)
		}
		log.Printf("disabled laptop display (%s) because lid is closed", mon.Name)
	}

	if enable != nil {
		if err := applyMonitor(*enable); err != nil {
			return fmt.Errorf("enable %s: %w", enable.Name, err)
		}
		log.Printf("re-enabled laptop display (%s)", enable.Name)
	}
	return nil
}

func monitorHyprlandEvents(ctx context.Context, events chan<- struct{}) {
	hyprland.StreamEvents(ctx, log.Printf, func(line string) {
		if strings.HasPrefix(line, "monitorremoved>>") || strings.HasPrefix(line, "monitoradded>>") {
			select {
			case events <- struct{}{}:
			default:
			}
		}
	})
}
