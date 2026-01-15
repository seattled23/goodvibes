package contracts

import (
	"strings"
	"testing"
)

func TestPre_Success(t *testing.T) {
	// Should not panic when condition is true
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Pre() panicked unexpectedly: %v", r)
		}
	}()

	Pre(true, "this should not panic")
}

func TestPre_Failure(t *testing.T) {
	// Should panic when condition is false
	defer func() {
		r := recover()
		if r == nil {
			t.Error("Pre() did not panic when condition was false")
			return
		}

		msg := r.(string)
		if !strings.Contains(msg, "PRE-CONDITION FAILED") {
			t.Errorf("Expected PRE-CONDITION FAILED in panic message, got: %s", msg)
		}
		if !strings.Contains(msg, "test message") {
			t.Errorf("Expected custom message in panic, got: %s", msg)
		}
	}()

	Pre(false, "test message")
}

func TestPost_Success(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Post() panicked unexpectedly: %v", r)
		}
	}()

	Post(true, "this should not panic")
}

func TestPost_Failure(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Error("Post() did not panic when condition was false")
			return
		}

		msg := r.(string)
		if !strings.Contains(msg, "POST-CONDITION FAILED") {
			t.Errorf("Expected POST-CONDITION FAILED in panic message, got: %s", msg)
		}
	}()

	Post(false, "postcondition violated")
}

func TestInv_Success(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Inv() panicked unexpectedly: %v", r)
		}
	}()

	Inv(true, "this should not panic")
}

func TestInv_Failure(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Error("Inv() did not panic when condition was false")
			return
		}

		msg := r.(string)
		if !strings.Contains(msg, "INVARIANT FAILED") {
			t.Errorf("Expected INVARIANT FAILED in panic message, got: %s", msg)
		}
	}()

	Inv(false, "invariant violated")
}

func TestAssert_Success(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Assert() panicked unexpectedly: %v", r)
		}
	}()

	Assert(true, "this should not panic")
}

func TestAssert_Failure(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Error("Assert() did not panic when condition was false")
			return
		}

		msg := r.(string)
		if !strings.Contains(msg, "ASSERTION FAILED") {
			t.Errorf("Expected ASSERTION FAILED in panic message, got: %s", msg)
		}
	}()

	Assert(false, "assertion failed")
}

func TestUnreachable(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Error("Unreachable() did not panic")
			return
		}

		msg := r.(string)
		if !strings.Contains(msg, "UNREACHABLE CODE EXECUTED") {
			t.Errorf("Expected UNREACHABLE CODE EXECUTED in panic message, got: %s", msg)
		}
	}()

	Unreachable("this code should never execute")
}

// Example: Using contracts in a function
func divide(a, b int) int {
	Pre(b != 0, "divisor must not be zero")
	result := a / b
	Post(result*b <= a, "result*b must be <= a (for integer division)")
	return result
}

func TestDivide_ValidInput(t *testing.T) {
	result := divide(10, 2)
	if result != 5 {
		t.Errorf("Expected 5, got %d", result)
	}
}

func TestDivide_ZeroDivisor(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Error("divide() should panic with zero divisor")
			return
		}

		msg := r.(string)
		if !strings.Contains(msg, "divisor must not be zero") {
			t.Errorf("Expected divisor error message, got: %s", msg)
		}
	}()

	divide(10, 0)
}
