//go:build !linux && !windows

package agent

import "gutenacht.site/pulse/server/entities/system"

func detectVirtualizationDetails() system.VirtualizationDetails {
	return system.VirtualizationDetails{}
}

