package service

import (
	"encoding/json"
	"math"
	"reflect"
)

func roundFloat(val float64, precision uint) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}
func StructToMap(v any) (map[string]any, error) {
	// Marshal struct into JSON
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	// Unmarshal JSON into map
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}
func isMap(val any) bool {
	_, ok := val.(map[string]any)
	return ok
}

func isSlice(val any) bool {
	_, ok := val.([]any)
	return ok
}

func deepSliceEqual(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}
func ComputeDiff(before, after map[string]any) map[string]any {
	if before == nil && after != nil {
		return map[string]any{"before": nil, "after": after}
	}
	if after == nil && before != nil {
		return map[string]any{"before": before, "after": nil}
	}

	changesBefore := make(map[string]any)
	changesAfter := make(map[string]any)

	for key, afterVal := range after {
		beforeVal, exists := before[key]

		if !exists {
			// new key added
			changesBefore[key] = nil
			changesAfter[key] = afterVal
			continue
		}

		// Nested object (map[string]any)
		if isMap(afterVal) && isMap(beforeVal) {
			nestedDiff := ComputeDiff(
				beforeVal.(map[string]any),
				afterVal.(map[string]any),
			)
			if nestedDiff != nil {
				changesBefore[key] = nestedDiff["before"]
				changesAfter[key] = nestedDiff["after"]
			}
			continue
		}

		// Array/slice
		if isSlice(afterVal) && isSlice(beforeVal) {
			if !deepSliceEqual(beforeVal.([]any), afterVal.([]any)) {
				changesBefore[key] = beforeVal
				changesAfter[key] = afterVal
			}
			continue
		}

		// Primitive values
		if !reflect.DeepEqual(beforeVal, afterVal) {
			changesBefore[key] = beforeVal
			changesAfter[key] = afterVal
		}
	}

	// Only return if something changed
	if len(changesBefore) == 0 && len(changesAfter) == 0 {
		return nil
	}

	return map[string]any{
		"before": changesBefore,
		"after":  changesAfter,
	}
}
