package calculator

import "errors"

// ErrDivisionByZero возвращается при попытке деления на ноль.
var ErrDivisionByZero = errors.New("division by zero")

// Add возвращает сумму a и b.
func Add(a, b float64) float64 {
	panic("not implemented")
}

// Subtract возвращает разность a и b.
func Subtract(a, b float64) float64 {
	panic("not implemented")
}

// Multiply возвращает произведение a и b.
func Multiply(a, b float64) float64 {
	panic("not implemented")
}

// Divide возвращает частное a и b.
// Если b равно нулю, возвращает ErrDivisionByZero.
func Divide(a, b float64) (float64, error) {
	panic("not implemented")
}
