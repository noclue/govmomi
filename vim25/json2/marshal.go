//go:build goexperiment.jsonv2

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package json2

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
	"strings"
)

// DiscriminatorToTypeFunc is used to get a reflect.Type from its discriminator.
type DiscriminatorToTypeFunc func(discriminator string) (reflect.Type, bool)

// TypeToDiscriminatorFunc is used to get a discriminator string from a reflect.Type.
type TypeToDiscriminatorFunc func(reflect.Type) string

// DefaultTypeToDiscriminator returns the VMOMI type name for a Go type.
func DefaultTypeToDiscriminator(t reflect.Type) string {
	return TypeName(t)
}

// Encoder wraps json/v2 encoding with VMOMI discriminator support.
type Encoder struct {
	w              *bytes.Buffer
	enc            *jsontext.Encoder
	typeNameFunc   TypeToDiscriminatorFunc
	encodeTypeName bool // whether to encode type name for root and all objects
}

// NewEncoder creates a new VMOMI JSON encoder.
func NewEncoder(w *bytes.Buffer) *Encoder {
	enc := &Encoder{
		w:              w,
		typeNameFunc:   DefaultTypeToDiscriminator,
		encodeTypeName: true,
	}
	return enc
}

// SetTypeToDiscriminatorFunc sets a custom function to compute type names.
func (e *Encoder) SetTypeToDiscriminatorFunc(fn TypeToDiscriminatorFunc) {
	if fn != nil {
		e.typeNameFunc = fn
	}
}

// Encode writes the JSON encoding of v to the encoder's buffer.
func (e *Encoder) Encode(v any) error {
	if v == nil {
		_, err := e.w.WriteString("null")
		return err
	}

	// Create the intermediate representation with discriminators
	result, err := e.encodeValue(reflect.ValueOf(v), true)
	if err != nil {
		return err
	}

	// Marshal the result using json/v2
	b, err := json.Marshal(result)
	if err != nil {
		return err
	}

	_, err = e.w.Write(b)
	if err != nil {
		return err
	}
	return e.w.WriteByte('\n')
}

// encodeValue converts a Go value to an intermediate representation that
// includes discriminator information where needed.
func (e *Encoder) encodeValue(v reflect.Value, isRoot bool) (any, error) {
	// Handle invalid values
	if !v.IsValid() {
		return nil, nil
	}

	// Dereference pointers
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil, nil
		}
		v = v.Elem()
	}

	t := v.Type()

	switch t.Kind() {
	case reflect.Struct:
		return e.encodeStruct(v, isRoot)

	case reflect.Slice:
		// Handle []byte specially (binary type)
		if t.Elem().Kind() == reflect.Uint8 {
			// Let json/v2 handle base64 encoding
			return v.Interface(), nil
		}
		return e.encodeSlice(v)

	case reflect.Array:
		return e.encodeArray(v)

	case reflect.Map:
		return e.encodeMap(v, isRoot)

	default:
		// Primitives - just return the value
		return v.Interface(), nil
	}
}

// encodeStruct handles struct encoding with inlined _typeName.
func (e *Encoder) encodeStruct(v reflect.Value, addTypeName bool) (any, error) {
	t := v.Type()

	// Build the result map with _typeName first
	result := make(map[string]any)

	// Add _typeName if needed
	if addTypeName && e.encodeTypeName {
		typeName := e.typeNameFunc(t)
		if typeName != "" {
			result[TypeFieldName] = typeName
		}
	}

	// Encode struct fields recursively (handles embedded structs)
	if err := e.encodeStructFields(v, result); err != nil {
		return nil, err
	}

	return result, nil
}

// encodeStructFields encodes struct fields into the result map, handling
// embedded structs by inlining their fields.
func (e *Encoder) encodeStructFields(v reflect.Value, result map[string]any) error {
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		fieldValue := v.Field(i)

		// Handle embedded (anonymous) structs by inlining their fields
		if field.Anonymous {
			// For embedded structs, recursively inline their fields
			if field.Type.Kind() == reflect.Struct {
				if err := e.encodeStructFields(fieldValue, result); err != nil {
					return err
				}
				continue
			}
			// For embedded pointers to structs
			if field.Type.Kind() == reflect.Ptr && field.Type.Elem().Kind() == reflect.Struct {
				if !fieldValue.IsNil() {
					if err := e.encodeStructFields(fieldValue.Elem(), result); err != nil {
						return err
					}
				}
				continue
			}
		}

		// Parse json tag
		jsonTag := field.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}

		// Get field name and options
		fieldName, opts := parseJSONTag(jsonTag)
		if fieldName == "" {
			fieldName = field.Name
			// Convert to camelCase for JSON (standard Go json behavior)
			if len(fieldName) > 0 {
				fieldName = strings.ToLower(fieldName[:1]) + fieldName[1:]
			}
		}

		// Handle omitempty
		if strings.Contains(opts, "omitempty") && isEmptyValue(fieldValue) {
			continue
		}

		// Encode the field value
		encoded, err := e.encodeFieldValue(field.Type, fieldValue)
		if err != nil {
			return fmt.Errorf("encoding field %s: %w", field.Name, err)
		}

		// Only include non-nil values unless the original was explicitly nil
		if encoded != nil || (fieldValue.Kind() == reflect.Ptr && fieldValue.IsNil() && !strings.Contains(opts, "omitempty")) {
			result[fieldName] = encoded
		}
	}

	return nil
}

// encodeFieldValue encodes a struct field value, handling interface types specially.
func (e *Encoder) encodeFieldValue(fieldType reflect.Type, v reflect.Value) (any, error) {
	// Handle nil values
	if !v.IsValid() {
		return nil, nil
	}

	// Handle pointer types
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, nil
		}
		v = v.Elem()
	}

	// Check if the field type is an interface (meaning we need discriminator)
	if fieldType.Kind() == reflect.Interface {
		if v.Kind() == reflect.Invalid || (v.Kind() == reflect.Ptr && v.IsNil()) {
			return nil, nil
		}

		// Get the concrete value
		concreteValue := v
		if concreteValue.Kind() == reflect.Interface {
			if concreteValue.IsNil() {
				return nil, nil
			}
			concreteValue = concreteValue.Elem()
		}

		concreteType := concreteValue.Type()
		for concreteType.Kind() == reflect.Ptr {
			if concreteValue.IsNil() {
				return nil, nil
			}
			concreteValue = concreteValue.Elem()
			concreteType = concreteType.Elem()
		}

		// Check if we need a value wrapper
		if needsValueWrapper(concreteType) {
			// Wrap primitive/array/slice with _typeName and _value
			typeName := e.typeNameFunc(concreteType)
			innerValue, err := e.encodeValue(concreteValue, false)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				TypeFieldName:  typeName,
				ValueFieldName: innerValue,
			}, nil
		}

		// For structs, encode with _typeName inlined
		return e.encodeValue(concreteValue, true)
	}

	// Non-interface field - encode normally
	return e.encodeValue(v, true)
}

// encodeSlice handles slice encoding (each element may need discriminator).
func (e *Encoder) encodeSlice(v reflect.Value) (any, error) {
	if v.IsNil() {
		return nil, nil
	}

	elemType := v.Type().Elem()
	result := make([]any, v.Len())

	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i)
		encoded, err := e.encodeFieldValue(elemType, elem)
		if err != nil {
			return nil, fmt.Errorf("encoding slice element %d: %w", i, err)
		}
		result[i] = encoded
	}

	return result, nil
}

// encodeArray handles array encoding.
func (e *Encoder) encodeArray(v reflect.Value) (any, error) {
	elemType := v.Type().Elem()
	result := make([]any, v.Len())

	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i)
		encoded, err := e.encodeFieldValue(elemType, elem)
		if err != nil {
			return nil, fmt.Errorf("encoding array element %d: %w", i, err)
		}
		result[i] = encoded
	}

	return result, nil
}

// encodeMap handles map encoding.
func (e *Encoder) encodeMap(v reflect.Value, addTypeName bool) (any, error) {
	if v.IsNil() {
		return nil, nil
	}

	t := v.Type()
	result := make(map[string]any)

	// Add _typeName if needed
	if addTypeName && e.encodeTypeName {
		typeName := e.typeNameFunc(t)
		if typeName != "" {
			result[TypeFieldName] = typeName
		}
	}

	// Encode map entries
	iter := v.MapRange()
	for iter.Next() {
		key := iter.Key()
		val := iter.Value()

		// Convert key to string
		keyStr := fmt.Sprintf("%v", key.Interface())

		encoded, err := e.encodeFieldValue(t.Elem(), val)
		if err != nil {
			return nil, fmt.Errorf("encoding map value for key %s: %w", keyStr, err)
		}
		result[keyStr] = encoded
	}

	return result, nil
}

// parseJSONTag parses a json struct tag into name and options.
func parseJSONTag(tag string) (name, opts string) {
	if idx := strings.Index(tag, ","); idx != -1 {
		return tag[:idx], tag[idx+1:]
	}
	return tag, ""
}

// isEmptyValue returns true if the value is considered empty for omitempty.
func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return v.IsNil()
	}
	return false
}

// Marshal encodes v as JSON with VMOMI discriminators.
func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	// Remove trailing newline for consistency
	b := buf.Bytes()
	if len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}
	return b, nil
}
