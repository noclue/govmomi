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

// TestMarshalOptionValue tests that OptionValue with primitive values in the
// Value interface{} field are marshaled correctly with VMOMI type names.
func TestMarshalOptionValue(t *testing.T) {
	tests := []struct {
		name     string
		input    types.OptionValue
		expected string
	}{
		{
			name:     "string value",
			input:    types.OptionValue{Key: "key1", Value: "test-value"},
			expected: `{"_typeName":"OptionValue","key":"key1","value":{"_typeName":"string","_value":"test-value"}}`,
		},
		{
			name:     "boolean value",
			input:    types.OptionValue{Key: "key2", Value: true},
			expected: `{"_typeName":"OptionValue","key":"key2","value":{"_typeName":"boolean","_value":true}}`,
		},
		{
			name:     "int32 value",
			input:    types.OptionValue{Key: "key3", Value: int32(42)},
			expected: `{"_typeName":"OptionValue","key":"key3","value":{"_typeName":"int","_value":42}}`,
		},
		{
			name:     "int64 value",
			input:    types.OptionValue{Key: "key4", Value: int64(100)},
			expected: `{"_typeName":"OptionValue","key":"key4","value":{"_typeName":"long","_value":100}}`,
		},
		{
			name:     "float64 value",
			input:    types.OptionValue{Key: "key5", Value: float64(3.14)},
			expected: `{"_typeName":"OptionValue","key":"key5","value":{"_typeName":"double","_value":3.14}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqualV(t, tt.expected, string(result))
		})
	}
}

// TestMarshalVirtualDeviceSlice tests marshaling of a slice of BaseVirtualDevice
// interface values.
func TestMarshalVirtualDeviceSlice(t *testing.T) {
	device := &types.VirtualIDEController{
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
	}

	// Test single device
	t.Run("single device", func(t *testing.T) {
		result, err := Marshal(device)
		if err != nil {
			t.Fatalf("Marshal failed: %v", err)
		}

		// Verify _typeName is VirtualIDEController
		var m map[string]any
		if err := json.Unmarshal(result, &m); err != nil {
			t.Fatalf("Failed to parse result: %v", err)
		}

		if typeName, ok := m["_typeName"].(string); !ok || typeName != "VirtualIDEController" {
			t.Errorf("Expected _typeName=VirtualIDEController, got %v", m["_typeName"])
		}

		// Verify key is present
		if key, ok := m["key"].(float64); !ok || int(key) != 200 {
			t.Errorf("Expected key=200, got %v", m["key"])
		}
	})

	// Test struct with slice of devices
	t.Run("hardware with devices", func(t *testing.T) {
		hw := types.VirtualHardware{
			NumCPU:   1,
			MemoryMB: 2048,
			Device: []types.BaseVirtualDevice{
				device,
			},
		}

		result, err := Marshal(hw)
		if err != nil {
			t.Fatalf("Marshal failed: %v", err)
		}

		// Verify structure
		var m map[string]any
		if err := json.Unmarshal(result, &m); err != nil {
			t.Fatalf("Failed to parse result: %v", err)
		}

		// Check _typeName
		if typeName, ok := m["_typeName"].(string); !ok || typeName != "VirtualHardware" {
			t.Errorf("Expected _typeName=VirtualHardware, got %v", m["_typeName"])
		}

		// Check device array
		devices, ok := m["device"].([]any)
		if !ok || len(devices) != 1 {
			t.Fatalf("Expected device array with 1 element, got %v", m["device"])
		}

		deviceMap, ok := devices[0].(map[string]any)
		if !ok {
			t.Fatalf("Expected device to be object, got %T", devices[0])
		}

		if typeName, ok := deviceMap["_typeName"].(string); !ok || typeName != "VirtualIDEController" {
			t.Errorf("Expected device _typeName=VirtualIDEController, got %v", deviceMap["_typeName"])
		}
	})
}

// TestMarshalManagedObjectReference tests ManagedObjectReference encoding.
func TestMarshalManagedObjectReference(t *testing.T) {
	moRef := types.ManagedObjectReference{
		Type:  "VirtualMachine",
		Value: "vm-123",
	}

	result, err := Marshal(moRef)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	expected := `{"_typeName":"ManagedObjectReference","type":"VirtualMachine","value":"vm-123"}`
	assertJSONEqualV(t, expected, string(result))
}

// TestMarshalConfigSpec tests VirtualMachineConfigSpec with nested interfaces.
func TestMarshalConfigSpec(t *testing.T) {
	spec := &types.VirtualMachineConfigSpec{
		Name: "test-vm",
		ExtraConfig: []types.BaseOptionValue{
			&types.OptionValue{Key: "key1", Value: "value1"},
		},
	}

	result, err := Marshal(spec)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	// Verify structure
	var m map[string]any
	if err := json.Unmarshal(result, &m); err != nil {
		t.Fatalf("Failed to parse result: %v", err)
	}

	// Check _typeName
	if typeName, ok := m["_typeName"].(string); !ok || typeName != "VirtualMachineConfigSpec" {
		t.Errorf("Expected _typeName=VirtualMachineConfigSpec, got %v", m["_typeName"])
	}

	// Check name
	if name, ok := m["name"].(string); !ok || name != "test-vm" {
		t.Errorf("Expected name=test-vm, got %v", m["name"])
	}

	// Check extraConfig
	extraConfig, ok := m["extraConfig"].([]any)
	if !ok || len(extraConfig) != 1 {
		t.Fatalf("Expected extraConfig array with 1 element, got %v", m["extraConfig"])
	}

	optVal, ok := extraConfig[0].(map[string]any)
	if !ok {
		t.Fatalf("Expected extraConfig[0] to be object, got %T", extraConfig[0])
	}

	if typeName, ok := optVal["_typeName"].(string); !ok || typeName != "OptionValue" {
		t.Errorf("Expected extraConfig[0] _typeName=OptionValue, got %v", optVal["_typeName"])
	}

	// Check nested value has proper wrapping
	valueObj, ok := optVal["value"].(map[string]any)
	if !ok {
		t.Fatalf("Expected value to be object, got %T", optVal["value"])
	}

	if typeName, ok := valueObj["_typeName"].(string); !ok || typeName != "string" {
		t.Errorf("Expected value _typeName=string, got %v", valueObj["_typeName"])
	}

	if val, ok := valueObj["_value"].(string); !ok || val != "value1" {
		t.Errorf("Expected value _value=value1, got %v", valueObj["_value"])
	}
}

// TestMarshalEnumInOptionValue tests that enum values in OptionValue.Value
// are marshaled with the correct VMOMI type name (enum type name, not "string").
func TestMarshalEnumInOptionValue(t *testing.T) {
	tests := []struct {
		name     string
		input    types.OptionValue
		expected string
	}{
		{
			name:     "CustomizationNetBIOSMode enum",
			input:    types.OptionValue{Key: "option1", Value: types.CustomizationNetBIOSModeEnableNetBIOS},
			expected: `{"_typeName":"OptionValue","key":"option1","value":{"_typeName":"CustomizationNetBIOSMode","_value":"enableNetBIOS"}}`,
		},
		{
			name:     "ManagedEntityStatus enum",
			input:    types.OptionValue{Key: "status", Value: types.ManagedEntityStatusGreen},
			expected: `{"_typeName":"OptionValue","key":"status","value":{"_typeName":"ManagedEntityStatus","_value":"green"}}`,
		},
		{
			name:     "SharesLevel enum",
			input:    types.OptionValue{Key: "level", Value: types.SharesLevelNormal},
			expected: `{"_typeName":"OptionValue","key":"level","value":{"_typeName":"SharesLevel","_value":"normal"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqualV(t, tt.expected, string(result))
		})
	}
}

// assertJSONEqualV compares two JSON strings for equality.
func assertJSONEqualV(t *testing.T, expected, actual string) {
	t.Helper()

	var expectedMap, actualMap any
	if err := json.Unmarshal([]byte(expected), &expectedMap); err != nil {
		t.Fatalf("Failed to parse expected JSON: %v\nJSON: %s", err, expected)
	}
	if err := json.Unmarshal([]byte(actual), &actualMap); err != nil {
		t.Fatalf("Failed to parse actual JSON: %v\nJSON: %s", err, actual)
	}

	expectedBytes, _ := json.Marshal(expectedMap)
	actualBytes, _ := json.Marshal(actualMap)

	if !bytes.Equal(expectedBytes, actualBytes) {
		t.Errorf("JSON mismatch:\nexpected: %s\nactual:   %s", expected, actual)
	}
}
