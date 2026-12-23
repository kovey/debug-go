package run

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/kovey/debug-go/debug"
)

func captureDebugOutput(t *testing.T, fn func()) string {
	t.Helper()
	var buf bytes.Buffer
	debug.SetWriter(&buf)
	defer debug.SetWriter(os.Stdout)
	fn()
	return buf.String()
}

func TestRunCoNormal(t *testing.T) {
	executed := false
	RunCo(func() {
		executed = true
	})

	if !executed {
		t.Errorf("RunCo() did not execute the function")
	}
}

func TestRunCoPanic(t *testing.T) {
	// RunCo should recover from panics and not propagate them
	completed := false

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("RunCo should have recovered the panic, but it propagated: %v", r)
			}
		}()

		RunCo(func() {
			panic("test panic")
		})
		completed = true
	}()

	if !completed {
		t.Errorf("RunCo() should recover from panics and continue execution")
	}
}

func TestRunCoPanicWithString(t *testing.T) {
	// Test with various panic types
	panicked := true
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicked = false
				t.Errorf("RunCo should have recovered the panic, but it propagated")
			}
		}()
		RunCo(func() {
			panic("string panic")
		})
		panicked = false
	}()

	if panicked {
		t.Errorf("Panic was not properly contained by RunCo")
	}
}

func TestPanicNil(t *testing.T) {
	result := Panic(nil)
	if result != false {
		t.Errorf("Panic(nil) = %v, want false", result)
	}
}

func TestPanicWithError(t *testing.T) {
	// Panic with an error value should return true and not panic itself
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Panic() should not panic itself, got: %v", r)
			}
		}()
		result := Panic("test error")
		if result != true {
			t.Errorf("Panic(\"test error\") = %v, want true", result)
		}
	}()
}

func TestPanicWithErrorType(t *testing.T) {
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Panic() should not panic itself, got: %v", r)
			}
		}()
		result := Panic(struct{ Msg string }{Msg: "structured error"})
		if result != true {
			t.Errorf("Panic() with struct = %v, want true", result)
		}
	}()
}

func TestPanicStacktrace(t *testing.T) {
	// Verify Panic produces stack trace output by calling it in a nested function
	var outerResult bool
	func() {
		defer func() {
			outerResult = Panic(recover())
		}()
		func() {
			panic("nested panic")
		}()
	}()

	if outerResult != true {
		t.Errorf("Panic(recover()) from nested panic = %v, want true", outerResult)
	}
}

func TestRunCoPanicMessagePreserved(t *testing.T) {
	out := captureDebugOutput(t, func() {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("RunCo panic propagated: %v", r)
				}
			}()
			RunCo(func() { panic("100% %s done") })
		}()
	})

	if !strings.Contains(out, "panic error[100% %s done]") {
		t.Errorf("output = %q, want literal 100%% %%s done", out)
	}
	if strings.Contains(out, "%!s") || strings.Contains(out, "(MISSING)") {
		t.Errorf("output = %q, format verbs were interpreted", out)
	}
	if !strings.Contains(out, "run_test.go") {
		t.Errorf("output = %q, want stack trace containing run_test.go", out)
	}
}

func TestPanicArbitraryValues(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{name: "int", value: 42, want: "panic error[42]"},
		{name: "struct", value: struct{ Msg string }{Msg: "boom"}, want: "boom"},
		{name: "percent string", value: "100% %s done", want: "panic error[100% %s done]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got bool
			out := captureDebugOutput(t, func() {
				got = Panic(tc.value)
			})
			if !got {
				t.Errorf("Panic(%v) = false, want true", tc.value)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("output = %q, want %q", out, tc.want)
			}
			if strings.Contains(out, "%!") || strings.Contains(out, "(MISSING)") {
				t.Errorf("output = %q, contains format error marker", out)
			}
		})
	}
}
