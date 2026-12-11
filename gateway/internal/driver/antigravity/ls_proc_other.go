//go:build !windows

package antigravity

// QueryLSProcessStartTimeMs is a stub on non-Windows platforms; returns 0 so callers use safe TTL fallback.
func QueryLSProcessStartTimeMs() int64 {
	return 0
}
