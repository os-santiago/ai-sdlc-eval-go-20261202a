package mathutil

import "testing"

func TestIsPowerOfTwoZero(t *testing.T) {
	if got := IsPowerOfTwo(0); got {
		t.Errorf("IsPowerOfTwo(0) = %v, want false", got)
	}
}

func TestIsPowerOfTwoOne(t *testing.T) {
	if got := IsPowerOfTwo(1); !got {
		t.Errorf("IsPowerOfTwo(1) = %v, want true", got)
	}
}

func TestIsPowerOfTwoNegative(t *testing.T) {
	if got := IsPowerOfTwo(-5); got {
		t.Errorf("IsPowerOfTwo(-5) = %v, want false", got)
	}
}

func TestIsPowerOfTwo64(t *testing.T) {
	if got := IsPowerOfTwo(64); !got {
		t.Errorf("IsPowerOfTwo(64) = %v, want true", got)
	}
}

func TestIsPowerOfTwo96(t *testing.T) {
	if got := IsPowerOfTwo(96); got {
		t.Errorf("IsPowerOfTwo(96) = %v, want false", got)
	}
}
