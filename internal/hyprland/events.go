package hyprland

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"time"
)

// LogFunc is a printf-style logger used by StreamEvents. It can be nil.
type LogFunc func(format string, args ...interface{})

// StreamEvents connects to Hyprland's event socket and invokes handler for each
// line received. The function handles reconnection with exponential wait and
// respects ctx cancellation.
func StreamEvents(ctx context.Context, logf LogFunc, handler func(string)) {
	if handler == nil {
		return
	}
	if logf == nil {
		logf = func(string, ...interface{}) {}
	}

	for {
		if ctx.Err() != nil {
			return
		}

		instanceSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
		if instanceSig == "" {
			logf("HYPRLAND_INSTANCE_SIGNATURE not set; retrying in 5 seconds")
			if !wait(ctx, 5*time.Second) {
				return
			}
			continue
		}

		xdgRuntimeDir := os.Getenv("XDG_RUNTIME_DIR")
		if xdgRuntimeDir == "" {
			logf("XDG_RUNTIME_DIR not set; retrying in 5 seconds")
			if !wait(ctx, 5*time.Second) {
				return
			}
			continue
		}

		socketPath := fmt.Sprintf("%s/hypr/%s/.socket2.sock", xdgRuntimeDir, instanceSig)

		if _, err := os.Stat(socketPath); os.IsNotExist(err) {
			logf("Hyprland socket not found at %s; retrying in 5 seconds", socketPath)
			if !wait(ctx, 5*time.Second) {
				return
			}
			continue
		}

		conn, err := net.Dial("unix", socketPath)
		if err != nil {
			logf("Failed to connect to Hyprland socket %s: %v", socketPath, err)
			if !wait(ctx, 5*time.Second) {
				return
			}
			continue
		}
		logf("Connected to Hyprland events at %s", socketPath)

		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				_ = conn.Close()
				return
			default:
			}
			handler(scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			logf("Hyprland socket scanner error: %v", err)
		}

		if err := conn.Close(); err != nil {
			logf("Error closing Hyprland socket: %v", err)
		}

		if ctx.Err() != nil {
			return
		}

		logf("Hyprland socket disconnected; retrying in 5 seconds")
		if !wait(ctx, 5*time.Second) {
			return
		}
	}
}

func wait(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return true
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
