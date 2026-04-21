package calculator

import (
	"testing"
)

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	if got != 5 {
		t.Errorf("Add(2, 3) = %v, want 5", got)
	}
}

func TestSubtract(t *testing.T) {
	got := Subtract(10, 4)
	if got != 6 {
		t.Errorf("Subtract(10, 4) = %v, want 6", got)
	}
}

func TestMultiply(t *testing.T) {
	got := Multiply(3, 7)
	if got != 21 {
		t.Errorf("Multiply(3, 7) = %v, want 21", got)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(20, 5)
	if err != nil {
		t.Fatalf("Divide(20, 5) unexpected error: %v", err)
	}
	if got != 4 {
		t.Errorf("Divide(20, 5) = %v, want 4", got)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(1, 0)
	if err == nil {
		t.Fatal("Divide(1, 0) expected error, got nil")
	}
	if err != ErrDivisionByZero {
		t.Errorf("Divide(1, 0) error = %v, want ErrDivisionByZero", err)
	}
}
