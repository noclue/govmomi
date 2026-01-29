//go:build goexperiment.jsonv2

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package json2

import (
	"reflect"
	"time"
)

const (
	// TypeFieldName is the discriminator type field name in VMOMI JSON.
	TypeFieldName = "_typeName"

	// ValueFieldName is the discriminator value field name for primitives.
	ValueFieldName = "_value"
)

// VMOMI primitive type names (Go type -> VMOMI wire name)
var goTypeToVmomiName = map[reflect.Type]string{
	reflect.TypeOf(true):        "boolean",
	reflect.TypeOf(uint8(0)):    "byte",
	reflect.TypeOf(int16(0)):    "short",
	reflect.TypeOf(int32(0)):    "int",
	reflect.TypeOf(int64(0)):    "long",
	reflect.TypeOf(float32(0)):  "float",
	reflect.TypeOf(float64(0)):  "double",
	reflect.TypeOf(""):          "string",
	reflect.TypeOf([]byte{}):    "binary",
	reflect.TypeOf(time.Time{}): "dateTime",
}

// vmomiNameToGoType is the reverse mapping (VMOMI wire name -> Go type)
var vmomiNameToGoType = map[string]reflect.Type{
	"boolean":  reflect.TypeOf(true),
	"byte":     reflect.TypeOf(uint8(0)),
	"short":    reflect.TypeOf(int16(0)),
	"int":      reflect.TypeOf(int32(0)),
	"long":     reflect.TypeOf(int64(0)),
	"float":    reflect.TypeOf(float32(0)),
	"double":   reflect.TypeOf(float64(0)),
	"string":   reflect.TypeOf(""),
	"binary":   reflect.TypeOf([]byte{}),
	"dateTime": reflect.TypeOf(time.Time{}),
}

// TypeName returns the VMOMI type name for a Go type.
// For primitives it returns the VMOMI name (e.g., "boolean" for bool).
// For other types it returns the Go type name (e.g., "VirtualDisk").
func TypeName(t reflect.Type) string {
	// Handle pointer types - dereference to get the element type
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Check if it's a VMOMI primitive type
	if name, ok := goTypeToVmomiName[t]; ok {
		return name
	}

	// For named types, use the type name
	if name := t.Name(); name != "" {
		return name
	}

	// For unnamed types (slices, arrays, maps), use the full type string
	// This matches the format: []int, [2]string, map[string]int
	return t.String()
}

// TypeNameOf returns the VMOMI type name for a value.
func TypeNameOf(v any) string {
	if v == nil {
		return ""
	}
	return TypeName(reflect.TypeOf(v))
}

// isPrimitiveType returns true if the type is a VMOMI primitive that should
// be wrapped in {"_typeName": "...", "_value": ...}.
func isPrimitiveType(t reflect.Type) bool {
	// Handle pointer types
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	_, ok := goTypeToVmomiName[t]
	return ok
}

// needsValueWrapper returns true if the type should be wrapped with _value.
// Primitives, arrays, and slices need wrapping.
// Structs and maps have _typeName inlined.
func needsValueWrapper(t reflect.Type) bool {
	// Handle pointer types
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Primitives always need wrapping
	if isPrimitiveType(t) {
		return true
	}

	// Arrays and slices need wrapping
	switch t.Kind() {
	case reflect.Array, reflect.Slice:
		// []byte is special - it's "binary" primitive
		if t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8 {
			return true // binary type
		}
		return true
	case reflect.Struct, reflect.Map:
		return false // inlined
	default:
		return true // wrap by default
	}
}
