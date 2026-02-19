package calculator

import (
	"testing"
)

func Test_DoMath(t *testing.T) {
	data := []struct {
		name   string
		x      int
		y      int
		op     string
		exp    int
		errMsg string
	}{
		{"addition", 2, 2, "+", 4, ""},
		{"subtraction", 2, 2, "-", 0, ""},
		{"multiplication", 2, 2, "*", 4, ""},
		{"division", 2, 2, "/", 1, ""},
		{"division by zero", 2, 0, "/", 0, "division by zero"},
	}

	for _, d := range data {
		d := d
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			result, err := DoMath(d.x, d.y, d.op)
			if result != d.exp {
				t.Errorf("Expected %d, got %d", d.exp, result)
			}
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if errMsg != d.errMsg {
				t.Errorf("Expected error message %s, got %s", d.errMsg, errMsg)
			}
		})
	}
}
