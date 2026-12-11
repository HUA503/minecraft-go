package test

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	configRoot := os.Getenv("MINECRAFT_GO_TEST_CONFIG_ROOT")
	ownedConfigRoot := false
	if configRoot == "" {
		var err error
		configRoot, err = os.MkdirTemp("", "minecraft-go-e2e-test-config-")
		if err != nil {
			fmt.Fprintf(os.Stderr, "create isolated end-to-end test config: %v\n", err)
			os.Exit(2)
		}
		ownedConfigRoot = true
		if err := os.Setenv("MINECRAFT_GO_TEST_CONFIG_ROOT", configRoot); err != nil {
			fmt.Fprintf(os.Stderr, "mark isolated end-to-end test config: %v\n", err)
			_ = os.RemoveAll(configRoot)
			os.Exit(2)
		}
	}
	if err := os.Setenv("APPDATA", configRoot); err != nil {
		fmt.Fprintf(os.Stderr, "set isolated end-to-end APPDATA: %v\n", err)
		if ownedConfigRoot {
			_ = os.RemoveAll(configRoot)
		}
		os.Exit(2)
	}
	if err := os.Setenv("XDG_CONFIG_HOME", configRoot); err != nil {
		fmt.Fprintf(os.Stderr, "set isolated end-to-end XDG_CONFIG_HOME: %v\n", err)
		if ownedConfigRoot {
			_ = os.RemoveAll(configRoot)
		}
		os.Exit(2)
	}

	code := m.Run()
	if ownedConfigRoot {
		if err := os.RemoveAll(configRoot); err != nil {
			fmt.Fprintf(os.Stderr, "remove isolated end-to-end test config: %v\n", err)
		}
	}
	os.Exit(code)
}
