package main

import (
	"context"
	"errors"
	"time"

	"github.com/routatic/proxy/internal/gui"
	"github.com/routatic/proxy/internal/server"
)

// shutdownDrainBudget is how long a SIGTERM waits for in-flight requests: the
// streaming total budget (ten minutes) plus a minute of slack. It must stay
// below the service unit's TimeoutStopSec (630s = 10.5 minutes) - a budget the
// unit cuts short first would leave the drain unfinished on every stop, which
// is the failure this replaced. A five-second drain used to cut every
// generation longer than five seconds; when the unit's value changes, change
// this with it.
const shutdownDrainBudget = 9*time.Minute + 30*time.Second

// Both listeners stop accepting work before either drain is awaited. The proxy
// owns the database, but the dashboard also uses it until its handlers finish.
//
// Resources are released even when the drain runs out: Close does not wait on
// in-flight queries, and skipping it left the retention batch and the SQLite
// close undone on every timed-out stop.
func shutdownServers(ctx context.Context, proxy *server.Server, dashboard *gui.Server) (drained error, released error) {
	guiDone := make(chan error, 1)
	go func() {
		if dashboard != nil {
			guiDone <- dashboard.Shutdown(ctx)
		} else {
			guiDone <- nil
		}
	}()
	drained = errors.Join(proxy.Shutdown(ctx), <-guiDone)
	return drained, proxy.Close()
}
