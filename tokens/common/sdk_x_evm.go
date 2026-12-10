//go:build fabricx && evm

/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package common

// PLATFORM=xevm: the Chaguar SDK (sdk_x.go) plus the EVM network driver, so a node can host a
// TMS on Chaguar and one on an EVM chain side by side - the Chaguar counterpart of
// PLATFORM=evm's sdk_evm_fabric.go. Which driver a TMS uses is decided by its own configuration.
func init() {
	extraNetworkDrivers = append(extraNetworkDrivers, provideEVMDriver)
}
