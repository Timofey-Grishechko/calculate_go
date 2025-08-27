package main

import (
	"testing"
)

func TestCalculate(t *testing.T) {
	test := []struct {
		name    string
		a, b    int
		oper    string
		want    int
		wantErr bool
	}{
		{"Сложение", 20, 22, "+", 42, false},
		{"Вычитание", 6, 7, "-", -1, false},
		{"Умножение", 5, 8, "*", 40, false},
		{"Деление", 25, 5, "/", 5, false},
		{"Деление на ноль", 7, 0, "/", 0, true},
		{"Неправильная операция", 5, 5, "&", 0, true},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculate(tt.a, tt.b, tt.oper)

			if tt.wantErr && err == nil {
				t.Errorf("Ожидалась ошибка, но ее нет (a = %d, b = %d, operation = %s, получилось %d)", tt.a, tt.b, tt.oper, got)
			}

			if !tt.wantErr && err != nil {
				t.Errorf("неожиданная ошибка: %v", err)
			}

			if got != tt.want {
				t.Errorf("При тестировании %s ожидалось %d, получилось, %d", tt.name, tt.want, got)
			}
		})
	}
}
