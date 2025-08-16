package main

import (
	"testing"
)

func TestDivide(t *testing.T) {
	test := []struct {
		name    string
		a, b    int
		want    int
		wantErr bool
	}{
		{"Деление без остатка", 42, 7, 6, false},
		{"Деление с остатком", 52, 7, 7, false},
		{"Деление на ноль", 228, 0, 0, true},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			got, err := divide(tt.a, tt.b)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Ожидалась ошибка, но ее нет (a = %d, b = %d)", tt.a, tt.b)
				}
				return
			}

			if err != nil {
				t.Errorf("Неожиданная ошибка: %v", err)
			}

			if got != tt.want {
				t.Errorf("При тестировании %s ожидалось %d, получилось, %d", tt.name, tt.want, got)
			}

		})
	}
}
