//go:build goexperiment.jsonv2

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package json2

import (
	"bytes"
	"encoding/json"
	"testing"
)

// Test struct types for validating discriminator behavior.
type TestStruct struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type TestStructWithInterface struct {
	Field1 any `json:"field1"`
}

type TestStructWithNestedStruct struct {
	Name   string      `json:"name"`
	Nested *TestStruct `json:"nested,omitempty"`
}

// TestInterface is a non-empty interface type.
type TestInterface interface {
	GetTestValue() string
}

type TestImpl struct {
	Value string `json:"value"`
}

func (t TestImpl) GetTestValue() string { return t.Value }

type TestStructWithTypedInterface struct {
	Item TestInterface `json:"item"`
}

type TestStructWithSliceOfInterfaces struct {
	Items []TestInterface `json:"items"`
}

func TestMarshalPrimitiveInInterface(t *testing.T) {
	tests := []struct {
		name     string
		input    TestStructWithInterface
		expected string
	}{
		{
			name:     "string value",
			input:    TestStructWithInterface{Field1: "hello"},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"string","_value":"hello"}}`,
		},
		{
			name:     "bool value",
			input:    TestStructWithInterface{Field1: true},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"boolean","_value":true}}`,
		},
		{
			name:     "int32 value",
			input:    TestStructWithInterface{Field1: int32(42)},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"int","_value":42}}`,
		},
		{
			name:     "int64 value",
			input:    TestStructWithInterface{Field1: int64(100)},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"long","_value":100}}`,
		},
		{
			name:     "float64 value",
			input:    TestStructWithInterface{Field1: float64(3.14)},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"double","_value":3.14}}`,
		},
		{
			name:     "nil value",
			input:    TestStructWithInterface{Field1: nil},
			expected: `{"_typeName":"TestStructWithInterface"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqual(t, tt.expected, string(result))
		})
	}
}

func TestMarshalStructInInterface(t *testing.T) {
	tests := []struct {
		name     string
		input    TestStructWithInterface
		expected string
	}{
		{
			name: "struct value in interface",
			input: TestStructWithInterface{
				Field1: TestStruct{Name: "test", Age: 25},
			},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"TestStruct","name":"test","age":25}}`,
		},
		{
			name: "pointer to struct in interface",
			input: TestStructWithInterface{
				Field1: &TestStruct{Name: "ptr", Age: 30},
			},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"TestStruct","name":"ptr","age":30}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqual(t, tt.expected, string(result))
		})
	}
}

func TestMarshalNestedStruct(t *testing.T) {
	tests := []struct {
		name     string
		input    TestStructWithNestedStruct
		expected string
	}{
		{
			name: "nested struct",
			input: TestStructWithNestedStruct{
				Name:   "parent",
				Nested: &TestStruct{Name: "child", Age: 10},
			},
			expected: `{"_typeName":"TestStructWithNestedStruct","name":"parent","nested":{"_typeName":"TestStruct","name":"child","age":10}}`,
		},
		{
			name: "nil nested struct",
			input: TestStructWithNestedStruct{
				Name:   "parent",
				Nested: nil,
			},
			expected: `{"_typeName":"TestStructWithNestedStruct","name":"parent"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqual(t, tt.expected, string(result))
		})
	}
}

func TestMarshalTypedInterface(t *testing.T) {
	tests := []struct {
		name     string
		input    TestStructWithTypedInterface
		expected string
	}{
		{
			name: "typed interface with value",
			input: TestStructWithTypedInterface{
				Item: TestImpl{Value: "test-value"},
			},
			expected: `{"_typeName":"TestStructWithTypedInterface","item":{"_typeName":"TestImpl","value":"test-value"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqual(t, tt.expected, string(result))
		})
	}
}

func TestMarshalSliceOfInterfaces(t *testing.T) {
	tests := []struct {
		name     string
		input    TestStructWithSliceOfInterfaces
		expected string
	}{
		{
			name: "slice with multiple items",
			input: TestStructWithSliceOfInterfaces{
				Items: []TestInterface{
					TestImpl{Value: "first"},
					TestImpl{Value: "second"},
				},
			},
			expected: `{"_typeName":"TestStructWithSliceOfInterfaces","items":[{"_typeName":"TestImpl","value":"first"},{"_typeName":"TestImpl","value":"second"}]}`,
		},
		{
			name: "empty slice",
			input: TestStructWithSliceOfInterfaces{
				Items: []TestInterface{},
			},
			expected: `{"_typeName":"TestStructWithSliceOfInterfaces","items":[]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqual(t, tt.expected, string(result))
		})
	}
}

func TestMarshalArrayInInterface(t *testing.T) {
	tests := []struct {
		name     string
		input    TestStructWithInterface
		expected string
	}{
		{
			name:     "slice of ints in interface",
			input:    TestStructWithInterface{Field1: []int{1, 2, 3}},
			expected: `{"_typeName":"TestStructWithInterface","field1":{"_typeName":"[]int","_value":[1,2,3]}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Marshal(tt.input)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			assertJSONEqual(t, tt.expected, string(result))
		})
	}
}

// assertJSONEqual compares two JSON strings for equality.
func assertJSONEqual(t *testing.T, expected, actual string) {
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
