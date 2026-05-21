package models

import "time"

type FlagConfig struct {
	Target    string `flag:"target"`
	Release   string `flag:"release"`
	Timeout   time.Duration
	Version   bool
	Install   bool
	Uninstall bool
}

var DefaultFlagConfig = FlagConfig{
	Target:    "",
	Release:   "",
	Version:   false,
	Timeout:   10 * time.Second,
	Install:   false,
	Uninstall: false,
}
