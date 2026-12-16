package main

import (
	"fmt"

	"github.com/Maratzhanovv/assignment1/bank"
	"github.com/Maratzhanovv/assignment1/company"
	"github.com/Maratzhanovv/assignment1/library"
	"github.com/Maratzhanovv/assignment1/shapes"
)

func main() {
	lib := library.NewLibrary()
	account := bank.BankAccount{AccountNumber: "123", HolderName: "Aliakbar"}
	for {
		var choice int
		fmt.Println("1.Library")
		fmt.Println("2.Shapes")
		fmt.Println("3.Company")
		fmt.Println("4.Bank")
		fmt.Println("0.Exit")
		fmt.Scan(&choice)
		switch choice {
		case 1:
			lib.Menu()
		case 2:
			shapes.Run()
		case 3:
			company.Run()
		case 4:
			account.Menu()
		case 0:
			return
		default:
			fmt.Println("Wrong choice")
		}
	}
}
