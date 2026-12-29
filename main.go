// Command ssh-tunnel manages SSH -L/-R tunnels as a cross-platform service.
package main

import (
	"fmt"
	"os"
	"runtime"

	"ssh-tunnel-service/cmd"
	"ssh-tunnel-service/internal/service"
)

func main() {
	// When launched by an OS service manager (launchd, systemd, SCM) run in managed mode.
	if managedLaunch(service.Interactive(), runtime.GOOS, os.Args[1:]) {
		if err := service.RunService(""); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// managedLaunch reports whether the process was started by a service manager.
// Outside Windows "not interactive" only means the parent is PID 1, which is
// also true for a command whose launching shell has exited. The units this
// program installs never pass arguments, so any argument means a CLI call.
func managedLaunch(interactive bool, goos string, args []string) bool {
	if interactive {
		return false
	}
	return goos == "windows" || len(args) == 0
}
