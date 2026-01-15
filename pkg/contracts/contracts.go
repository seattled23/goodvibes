// Package contracts provides runtime contract verification for goodvibes.
//
// Contracts enforce preconditions, postconditions, and invariants at runtime,
// forming Layer 4 of the Outline-Strong validation stack.
//
// Usage:
//
//	func MyFunction(x int) int {
//	    contracts.Pre(x > 0, "x must be positive")
//	    result := x * 2
//	    contracts.Post(result > x, "result must be greater than input")
//	    return result
//	}
package contracts

import (
	"fmt"
	"runtime"
)

// Pre checks a precondition and panics with detailed context if it fails.
//
// Preconditions express what must be true when a function is called.
// They document the contract between caller and callee.
//
// Example:
//
//	contracts.Pre(balance >= amount, "insufficient balance")
func Pre(condition bool, message string) {
	if !condition {
		pc, file, line, _ := runtime.Caller(1)
		fn := runtime.FuncForPC(pc)
		fnName := "unknown"
		if fn != nil {
			fnName = fn.Name()
		}
		panic(fmt.Sprintf(
			"PRE-CONDITION FAILED\n"+
				"  Function: %s\n"+
				"  Location: %s:%d\n"+
				"  Message:  %s",
			fnName, file, line, message,
		))
	}
}

// Post checks a postcondition and panics with detailed context if it fails.
//
// Postconditions express what must be true when a function returns normally.
// They document the guarantees the function provides.
//
// Example:
//
//	contracts.Post(len(result) > 0, "result must not be empty")
func Post(condition bool, message string) {
	if !condition {
		pc, file, line, _ := runtime.Caller(1)
		fn := runtime.FuncForPC(pc)
		fnName := "unknown"
		if fn != nil {
			fnName = fn.Name()
		}
		panic(fmt.Sprintf(
			"POST-CONDITION FAILED\n"+
				"  Function: %s\n"+
				"  Location: %s:%d\n"+
				"  Message:  %s",
			fnName, file, line, message,
		))
	}
}

// Inv checks an invariant and panics with detailed context if it fails.
//
// Invariants express properties that must always hold for an object.
// They should be checked at the end of constructors and at the beginning
// and end of public methods.
//
// Example:
//
//	contracts.Inv(obj.size >= 0, "size must be non-negative")
func Inv(condition bool, message string) {
	if !condition {
		pc, file, line, _ := runtime.Caller(1)
		fn := runtime.FuncForPC(pc)
		fnName := "unknown"
		if fn != nil {
			fnName = fn.Name()
		}
		panic(fmt.Sprintf(
			"INVARIANT FAILED\n"+
				"  Function: %s\n"+
				"  Location: %s:%d\n"+
				"  Message:  %s",
			fnName, file, line, message,
		))
	}
}

// Assert checks a general assertion and panics with context if it fails.
//
// Use for runtime checks that don't fit the Pre/Post/Inv categories.
//
// Example:
//
//	contracts.Assert(x != nil, "x must not be nil")
func Assert(condition bool, message string) {
	if !condition {
		pc, file, line, _ := runtime.Caller(1)
		fn := runtime.FuncForPC(pc)
		fnName := "unknown"
		if fn != nil {
			fnName = fn.Name()
		}
		panic(fmt.Sprintf(
			"ASSERTION FAILED\n"+
				"  Function: %s\n"+
				"  Location: %s:%d\n"+
				"  Message:  %s",
			fnName, file, line, message,
		))
	}
}

// Unreachable marks code that should never be reached.
// If executed, it panics with context.
//
// Example:
//
//	switch x {
//	case A:
//	    // ...
//	case B:
//	    // ...
//	default:
//	    contracts.Unreachable("invalid value")
//	}
func Unreachable(message string) {
	pc, file, line, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc)
	fnName := "unknown"
	if fn != nil {
		fnName = fn.Name()
	}
	panic(fmt.Sprintf(
		"UNREACHABLE CODE EXECUTED\n"+
			"  Function: %s\n"+
			"  Location: %s:%d\n"+
			"  Message:  %s",
		fnName, file, line, message,
	))
}
