package utils

import "reflect"

// IsSameObject recursively compares two objects and ensures that their types and structure match.
// It does not compare the actual values, only the structure.
func IsSameObject(obj1, obj2 interface{}) bool {
	t1 := reflect.TypeOf(obj1)
	t2 := reflect.TypeOf(obj2)

	// Types must match
	if t1 != t2 {
		return false
	}

	// Handle nil
	if obj1 == nil && obj2 == nil {
		return true
	}
	if obj1 == nil || obj2 == nil {
		return false
	}

	switch v1 := obj1.(type) {
	case map[string]interface{}:
		v2, ok := obj2.(map[string]interface{})
		if !ok || len(v1) != len(v2) {
			return false
		}
		// Check that all keys match and recursively compare values
		for key := range v1 {
			val2, exists := v2[key]
			if !exists {
				return false
			}
			if !IsSameObject(v1[key], val2) {
				return false
			}
		}
		return true

	case []interface{}:
		v2, ok := obj2.([]interface{})
		if !ok || len(v1) != len(v2) {
			return false
		}
		// Recursively compare each element
		for i := range v1 {
			if !IsSameObject(v1[i], v2[i]) {
				return false
			}
		}
		return true

	default:
		// For atomic values (string, int, float, bool), just check type equality
		// We don't compare actual values, only structure
		return true
	}
}

// IsStrictlyEmpty returns true if the value is an empty container (string, array, map).
// It returns false for non-containers like nil, 0, false, etc.
func IsStrictlyEmpty(value interface{}) bool {
	if value == nil {
		return false
	}

	switch v := value.(type) {
	case string:
		return len(v) == 0
	case []interface{}:
		return len(v) == 0
	case map[string]interface{}:
		return len(v) == 0
	default:
		return false
	}
}
