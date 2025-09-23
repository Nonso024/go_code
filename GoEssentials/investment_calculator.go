// This Go app calculates the future value of an investment.

package main

import (
	"fmt"
	"math"
)


func main() {
	const inflationRate = 2.5
	var investmentAmount float64
	var years float64
	expectedReturnRate := 5.5
	

	// fmt.Print("Enter your Investement amount: ")
	outputText("Enter your Investement amount: ")
	fmt.Scan(&investmentAmount) 

	// fmt.Print("What's the return rate? ")
	outputText("What's the return rate? ")
	fmt.Scan(&expectedReturnRate) 

	// fmt.Print("How many years will this investment last for? ")
	outputText("How many years will this investment last for? ")
	fmt.Scan(&years) 



	
	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	// fmt.Println("Future Value: ", futureValue)
	// fmt.Println("Future Value (adjusted for inflation): ",futureRealValue)

	// USing printf to format output
	// fmt.Printf(("Futture Value: %.0f\n"), futureValue)
	// fmt.Printf("Future Value (adjusted for inflation): %.0f\n", futureRealValue)

	formattedFV := fmt.Sprintf("Future Value: %.0f\n", futureValue)
	formattedRFV := fmt.Sprintf("Future Value (adjusted for inflation): %.0f\n", futureRealValue)

	fmt.Print(formattedFV, formattedRFV)
}


func outputText(text string) {
	fmt.Print(text)
}
// why do we use main: main is a package name that tells Go that this is the entry point of the program