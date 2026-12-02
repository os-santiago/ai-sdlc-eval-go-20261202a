// Package mathutil provides small numeric helpers.
package mathutil

// IsPowerOfTwo reports whether n is a positive power of two (1, 2, 4, 8, ...).
// It returns false for 0 and for negative numbers.
func IsPowerOfTwo(n int) bool {
	if n <= 0 {
		return false
	}
	return (n & (n - 1)) == 0
}
