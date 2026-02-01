package main

import (
	"fmt"
	"os"
)

// BMI category thresholds
const (
	SevereUnderweight = 16.0
	Underweight       = 18.5
	Normal            = 25.0
	Overweight        = 30.0
	ObeseClass1       = 35.0
	ObeseClass2       = 40.0
)

func main() {
	fmt.Println("Калькулятор индекса массы тела (ИМТ)")

	weight, err := readPositiveFloat("Введите свой вес (кг.): ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка ввода веса: %v\n", err)
		os.Exit(1)
	}

	height, err := readPositiveFloat("Введите свой рост (см.): ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка ввода роста: %v\n", err)
		os.Exit(1)
	}

	bmi, err := calculateBMI(weight, height)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка расчета ИМТ: %v\n", err)
		os.Exit(1)
	}

	category := getBMICategory(bmi)
	fmt.Printf("\nВаш ИМТ: %.2f\n", bmi)
	fmt.Printf("Категория: %s\n", category)
}

// readPositiveFloat reads and validates a positive float64 from user input
func readPositiveFloat(prompt string) (float64, error) {
	var value float64
	fmt.Print(prompt)
	
	_, err := fmt.Scanln(&value)
	if err != nil {
		return 0, fmt.Errorf("неверный формат ввода: %w", err)
	}
	
	if value <= 0 {
		return 0, fmt.Errorf("значение должно быть положительным числом")
	}
	
	return value, nil
}

// calculateBMI calculates Body Mass Index with validation
// BMI = weight (kg) / height² (m²)
func calculateBMI(weight, height float64) (float64, error) {
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным числом")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным числом")
	}
	height = height / 100 // convert cm to m
	// Performance optimization: use multiplication instead of math.Pow
	// height * height is ~3x faster than math.Pow(height, 2)
	bmi := weight / (height * height)
	
	return bmi, nil
}

// getBMICategory returns the BMI category based on WHO classification
func getBMICategory(bmi float64) string {
	switch {
	case bmi < SevereUnderweight:
		return "Выраженный дефицит массы тела"
	case bmi < Underweight:
		return "Недостаточная масса тела"
	case bmi < Normal:
		return "Нормальная масса тела"
	case bmi < Overweight:
		return "Избыточная масса тела (предожирение)"
	case bmi < ObeseClass1:
		return "Ожирение I степени"
	case bmi < ObeseClass2:
		return "Ожирение II степени"
	default:
		return "Ожирение III степени (морбидное)"
	}
}