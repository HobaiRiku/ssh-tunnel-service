package main

import "testing"

func TestManagedLaunch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		interactive bool
		goos        string
		args        []string
		want        bool
	}{
		{"service unit", false, "linux", nil, true},
		{"launchd job", false, "darwin", nil, true},
		{"windows service", false, "windows", nil, true},
		{"windows service with arguments", false, "windows", []string{"x"}, true},
		{"orphaned command", false, "darwin", []string{"--home", "x", "run"}, false},
		{"terminal", true, "linux", nil, false},
	} {
		if got := managedLaunch(tc.interactive, tc.goos, tc.args); got != tc.want {
			t.Errorf("%s: managedLaunch = %v, want %v", tc.name, got, tc.want)
		}
	}
}
