//go:build goexperiment.jsonv2

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package json2

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/vmware/govmomi/vim25/types"
)

// TestCompareWithExistingEncoder compares output with the existing vim25/json encoder.
func TestCompareWithExistingEncoder(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{
			name:  "OptionValue with string",
			input: types.OptionValue{Key: "key1", Value: "test"},
		},
		{
			name:  "OptionValue with enum (CustomizationNetBIOSMode)",
			input: types.OptionValue{Key: "netbios", Value: types.CustomizationNetBIOSModeEnableNetBIOS},
		},
		{
			name:  "OptionValue with enum (ManagedEntityStatus)",
			input: types.OptionValue{Key: "status", Value: types.ManagedEntityStatusGreen},
		},
		{
			name:  "OptionValue with enum (SharesLevel)",
			input: types.OptionValue{Key: "level", Value: types.SharesLevelNormal},
		},
		{
			name:  "OptionValue with bool",
			input: types.OptionValue{Key: "key2", Value: true},
		},
		{
			name:  "OptionValue with int32",
			input: types.OptionValue{Key: "key3", Value: int32(42)},
		},
		{
			name:  "ManagedObjectReference",
			input: types.ManagedObjectReference{Type: "VirtualMachine", Value: "vm-123"},
		},
		{
			name: "VirtualMachineConfigSpec with extraConfig",
			input: &types.VirtualMachineConfigSpec{
				Name: "test-vm",
				ExtraConfig: []types.BaseOptionValue{
					&types.OptionValue{Key: "opt1", Value: "val1"},
				},
			},
		},
		{
			name: "VirtualHardware with devices",
			input: types.VirtualHardware{
				NumCPU:   2,
				MemoryMB: 4096,
				Device: []types.BaseVirtualDevice{
					&types.VirtualIDEController{
						VirtualController: types.VirtualController{
							VirtualDevice: types.VirtualDevice{
								Key: 200,
								DeviceInfo: &types.Description{
									Label:   "IDE 0",
									Summary: "IDE 0",
								},
							},
							BusNumber: 0,
						},
					},
					&types.VirtualDisk{
						VirtualDevice: types.VirtualDevice{
							Key: 2000,
							DeviceInfo: &types.Description{
								Label:   "Hard disk 1",
								Summary: "4,194,304 KB",
							},
							ControllerKey: 1000,
							UnitNumber:    types.NewInt32(0),
						},
						CapacityInKB:    4194304,
						CapacityInBytes: 4294967296,
					},
				},
			},
		},
		{
			name: "VirtualVmxnet3 with backing and connectable",
			input: &types.VirtualVmxnet3{
				VirtualVmxnet: types.VirtualVmxnet{
					VirtualEthernetCard: types.VirtualEthernetCard{
						VirtualDevice: types.VirtualDevice{
							Key: 4000,
							DeviceInfo: &types.Description{
								Label:   "Network adapter 1",
								Summary: "VM Network",
							},
							Backing: &types.VirtualEthernetCardNetworkBackingInfo{
								VirtualDeviceDeviceBackingInfo: types.VirtualDeviceDeviceBackingInfo{
									DeviceName:    "VM Network",
									UseAutoDetect: types.NewBool(false),
								},
								Network: &types.ManagedObjectReference{
									Type:  "Network",
									Value: "network-27",
								},
							},
							Connectable: &types.VirtualDeviceConnectInfo{
								MigrateConnect: "unset",
								StartConnected: true,
								Status:         "untried",
							},
							ControllerKey: 100,
							UnitNumber:    types.NewInt32(7),
						},
						AddressType:      "assigned",
						MacAddress:       "00:50:56:ac:4d:ed",
						WakeOnLanEnabled: types.NewBool(true),
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encode with our new encoder
			newResult, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("json2.Marshal failed: %v", err)
			}

			// Encode with existing encoder
			var existingBuf bytes.Buffer
			existingEnc := types.NewJSONEncoder(&existingBuf)
			if err := existingEnc.Encode(tt.input); err != nil {
				t.Fatalf("types.NewJSONEncoder.Encode failed: %v", err)
			}
			existingResult := existingBuf.Bytes()
			// Remove trailing newline from existing encoder
			existingResult = bytes.TrimSuffix(existingResult, []byte("\n"))

			// Compare by parsing both as JSON and comparing
			var newMap, existingMap any
			if err := json.Unmarshal(newResult, &newMap); err != nil {
				t.Fatalf("Failed to parse new result: %v\nJSON: %s", err, newResult)
			}
			if err := json.Unmarshal(existingResult, &existingMap); err != nil {
				t.Fatalf("Failed to parse existing result: %v\nJSON: %s", err, existingResult)
			}

			// Normalize and compare
			newNorm, _ := json.Marshal(newMap)
			existingNorm, _ := json.Marshal(existingMap)

			if !bytes.Equal(newNorm, existingNorm) {
				t.Errorf("Output mismatch:\n  new:      %s\n  existing: %s", newResult, existingResult)
			}
		})
	}
}
