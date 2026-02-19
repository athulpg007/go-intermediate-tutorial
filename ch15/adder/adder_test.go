package adder

import "testing"

func Test_add(t *testing.T) {
	result := add(2, 3)
	if result != 5 {
		t.Error("incorrect result: expected 5, got", result)
	}
}

func Test_add_1(t *testing.T) {
	result := add(-1, 1)
	if result != 0 {
		t.Error("incorrect result: expected 0, got", result)
	}
}
