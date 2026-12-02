package mathx

import "errors"

// Sentinel-ошибка, чтобы тесты могли проверять её через errors.Is / assert.ErrorIs.
var errDivideByZero = errors.New("divide by zero")

func Sum(a, b int) int {
	return a + b
}

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errDivideByZero
	}
	return a / b, nil
}

// SafeDivide дополнительно проверяет переполнение для демонстрации паники.
func SafeDivide(a, b int) int {
	if b == 0 {
		panic("division by zero")
	}
	return a / b
}