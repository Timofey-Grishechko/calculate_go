package main

import (
	"fmt"
	"log"
)

func readConsole(a, b *int, oper *string) (err error) {
	fmt.Print("Введите первое число: ")
	if _, err := fmt.Scan(a); err != nil {
		return fmt.Errorf("Ошибка чтения первого числа: %v", err)
	}

	fmt.Print("Введите второе число: ")
	if _, err := fmt.Scan(b); err != nil {
		return fmt.Errorf("Ошибка чтения второго числа: %v", err)
	}

	fmt.Print("Введите операцию: ")
	if _, err := fmt.Scan(oper); err != nil {
		return fmt.Errorf("Ошибка чтения оператора: %v", err)
	}

	return nil
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("Ошибка деления на ноль")
	}
	return a / b, nil
}

func calculate(a, b int, oper string) (int, error) {
	switch oper {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		result, err := divide(a, b)
		if err != nil {
			return divide(a, b)
		}
		return result, nil
	default:
		return 0, fmt.Errorf("неизвестная операция %s", oper)
	}
}

func main() {
	var a, b int
	var operation string

	err := readConsole(&a, &b, &operation)
	if err != nil {
		log.Fatal(err)
	}
	result, err := calculate(a, b, operation)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result)
}
