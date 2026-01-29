// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

// Package json2 provides JSON marshaling and unmarshaling for VMOMI types
// using Go's encoding/json/v2 (GOEXPERIMENT=jsonv2).
//
// This package handles polymorphic types through discriminator fields:
//   - _typeName: The type discriminator field name
//   - _value: The value field for primitives, arrays, and slices
//
// For structs and maps, _typeName is inlined into the object.
// For primitives, arrays, and slices, values are wrapped in {"_typeName": "...", "_value": ...}.
//
// This package requires Go 1.24+ with GOEXPERIMENT=jsonv2.
package json2
