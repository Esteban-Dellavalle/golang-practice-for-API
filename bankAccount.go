package main

import "fmt"

type BankAccount struct {
	owner   string
	balance float64
}

func (b *BankAccount) Deposit(amount float64) {
	b.balance += amount
}

func (b *BankAccount) Withdraw(amount float64) {
	if amount > b.balance {
		fmt.Println("Can't withdraw. Balance is lower than amount to withdraw")
		return
	}
	b.balance -= amount
}

func (b BankAccount) GetBalance() float64 {
	return b.balance
}

/*
func main() {

	b := BankAccount{
		owner:   "Esteban",
		balance: 10000.0,
	}

	b.Deposit(1000.0)
	b.Withdraw(5000.0)

	fmt.Printf("The balance is: %.0f.\n", b.GetBalance())
}
*/
