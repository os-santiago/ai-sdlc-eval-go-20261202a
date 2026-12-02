package kv

import "strings"

// TrimValues returns a new map with the same keys and each value passed through strings.TrimSpace.
// The input map is not modified.
// A nil map returns an empty, non-nil map.
func TrimValues(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	
	result := make(map[string]string, len(m))
	for k, v := range m {
		result[k] = strings.TrimSpace(v)
	}
	
	return result
}
