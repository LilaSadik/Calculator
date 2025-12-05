package main

import (
    "fmt"
    "calculator-assignment/mymath" 
)

func main() {

    var num1, num2 float64
    var operation string

    fmt.Print("enter first num: ")
    fmt.Scan(&num1)

	fmt.Print("enter second num: ")
    fmt.Scan(&num2)

    fmt.Print("enter operation: ")
    fmt.Scan(&operation)

    switch operation {
    case "+":
        answer := mymath.Add(num1, num2)
        fmt.Printf("%.2f\n", answer)
    case "-":
        answer := mymath.Subtract(num1, num2)
        fmt.Printf("%.2f\n", answer)
    case "*":
        answer := mymath.Multiply(num1, num2)
        fmt.Printf("%.2f\n", answer)
    case "/":
        if num2 == 0 {
            fmt.Println("error, please change 2nd num")
        } else {
            answer := mymath.Divide(num1, num2)
            fmt.Printf("%.2f\n", answer)
        }
    default:
        fmt.Println("error please try again")
    }
}