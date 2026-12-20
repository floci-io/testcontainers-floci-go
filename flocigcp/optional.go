package flocigcp

import (
	"strconv"
	"time"
)

// New scalar options use pointers: nil leaves the emulator default, while a
// pointer to zero or false explicitly configures that value. Existing fields
// keep their original types for source compatibility.
func value[T any](v T) *T { return &v }
func optionalBool(v *bool) string {
	if v == nil {
		return ""
	}
	return strconv.FormatBool(*v)
}
func optionalInt(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}
func optionalInt64(v *int64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatInt(*v, 10)
}
func maxPort(base, count *int) string {
	if base == nil || count == nil {
		return ""
	}
	return strconv.Itoa(*base + *count - 1)
}

func optionalDuration(v *time.Duration) string {
	if v == nil {
		return ""
	}
	return formatDuration(*v)
}
