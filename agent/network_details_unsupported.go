//go:build !windows && !linux

package agent

import "gutenacht.site/pulse/server/entities/system"

func detectNetworkInterfaceDetails(valid map[string]struct{}) []system.NetworkInterfaceDetails {
	return nil
}

func physicalNetworkInterfaces() map[string]struct{} {
	return nil
}

