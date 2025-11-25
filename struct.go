package main

import "fmt"

type Wallet struct {
	Balance float64
}

func (w *Wallet) Deposit(amount float64) {
	w.Balance += amount
}

func (w *Wallet) Withdraw(amount float64) error {
	if w.Balance-amount < 0 {
		return fmt.Errorf("insufficient funds: balance %.2f, attempted withdraw %.2f", w.Balance, amount)
	}
	w.Balance -= amount
	return nil
}

func (w Wallet) GetBalance() float64 {
	return w.Balance
}

func main() {
	wallet := Wallet{Balance: 45000}
	wallet.Deposit(15000)
	fmt.Println("Balance after deposit:", wallet.GetBalance())

	err := wallet.Withdraw(1500000)
	if err != nil {
		fmt.Println("Withdrawal error:", err)
	} else {
		fmt.Println("Withdrawal successful!")
	}
	fmt.Println("Balance after failed withdrawal:", wallet.GetBalance())

	// Successful withdrawal
	err = wallet.Withdraw(10000)
	if err != nil {
		fmt.Println("Withdrawal error:", err)
	} else {
		fmt.Println("Withdrawal of 10000 successful!")
		fmt.Println("Balance after withdrawal:", wallet.GetBalance())
	}
}
