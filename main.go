package main

import "fmt"

func main() {
	var weight float64
	var heightM float64

	fmt.Print("Enter your weight (kg): ")
	fmt.Scan(&weight)

	fmt.Print("Enter your height (m): ")
	fmt.Scan(&heightM)

	heightCm := heightM / 100

	BMI := weight / (heightCm * heightCm)

	fmt.Printf("Your BMI is: %.2f\n", BMI)

	if BMI >= 30 {
		fmt.Printf("Category: Obese")
	} else if BMI >= 25 && BMI <= 29.9 {
		fmt.Printf("Category: Overweight")
	} else if BMI >= 18.5 && BMI <= 24.9 {
		fmt.Printf("Category: Normal weight")
	} else {
		fmt.Printf("Category: Underweight")
	}

}
