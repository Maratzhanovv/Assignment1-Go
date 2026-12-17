package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid amount")
	}
	a.Balance += amount
	t := fmt.Sprintf("Deposit: %.2f", amount)
	a.Transactions = append(a.Transactions, t)
	return nil
}
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid amount")
	}
	if amount > a.Balance {
		return fmt.Errorf("not enough money")
	}
	a.Balance -= amount
	t := fmt.Sprintf("Withdraw: %.2f", amount)
	a.Transactions = append(a.Transactions, t)
	return nil
}
func (a BankAccount) GetBalance() float64 {
	return a.Balance
}
func (a *BankAccount) Menu() {
	for {
		var choice int
		var amount float64
		fmt.Println("1.Deposit 2.Withdraw 3.Balance 4.History 0.Back")
		fmt.Scan(&choice)
		switch choice {
		case 1:
			fmt.Print("Amount: ")
			fmt.Scan(&amount)
			err := a.Deposit(amount)
			if err != nil {
				fmt.Println(err)
			}
		case 2:
			fmt.Print("Amount: ")
			fmt.Scan(&amount)
			err := a.Withdraw(amount)
			if err != nil {
				fmt.Println(err)
			}
		case 3:
			fmt.Println("Balance:", a.GetBalance())
		case 4:
			for _, t := range a.Transactions {
				fmt.Println(t)
			}
		case 0:
			return
		}
	}
}
