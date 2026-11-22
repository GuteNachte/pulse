//go:build !windows && !linux

package agent

import "gutenacht.site/pulse/server/entities/system"

func detectMemoryModuleDetails() []system.MemoryModuleDetails {
	return nil
}

