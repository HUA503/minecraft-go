package main

import "testing"

// setTestUserConfigDir keeps tests that inspect os.UserConfigDir portable
// across Windows (APPDATA) and Unix (XDG_CONFIG_HOME).
func setTestUserConfigDir(t *testing.T, path string) {
	t.Helper()
	t.Setenv("APPDATA", path)
	t.Setenv("XDG_CONFIG_HOME", path)
}
