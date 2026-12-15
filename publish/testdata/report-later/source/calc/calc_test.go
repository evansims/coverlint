package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatal("Add(1, 2) is not 3")
	}
}

func TestSub(t *testing.T) {
	if Sub(3, 1) != 2 {
		t.Fatal("Sub(3, 1) is not 2")
	}
}

func TestDiv(t *testing.T) {
	if q, ok := Div(6, 3); !ok || q != 2 {
		t.Fatal("Div(6, 3) is not 2")
	}
}

func TestMul(t *testing.T) {
	if Mul(2, 3) != 6 {
		t.Fatal("Mul(2, 3) is not 6")
	}
}
