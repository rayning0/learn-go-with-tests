package main

import (
	"errors"
	"fmt"
)

type Bitcoin int

type Wallet struct {
	balance Bitcoin
}

func (w *Wallet) Deposit(amount Bitcoin) {
	// For "(w Wallet)", address of balance in Deposit NOT SAME as address of balance in test.
	// For "(w *Wallet)", pointer to Wallet, Deposit() directly changes w.balance from test. Both addresses are same.

	// fmt.Printf("Address of balance in Deposit is %p\n", &w.balance)
	w.balance += amount
}

var ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")

// Why does Withdraw() return "error" if it may also return "nil"?
// Withdraw may fail, and in Go the way you communicate "may fail, and here's why"
// is error — with nil meaning "it didn't."
func (w *Wallet) Withdraw(amount Bitcoin) error {
	if amount > w.balance {
		return ErrInsufficientFunds
	}

	w.balance -= amount
	return nil
}

func (w *Wallet) Balance() Bitcoin {
	return w.balance
	// w.balance really means (*w).balance. Since it's cumbersome to write "(*w).balance",
	// Go lets us write "w.balance", without an explicit dereference.
	// These pointers to structs are called "struct pointers," and they're automatically dereferenced.
}

func (b Bitcoin) String() string {
	return fmt.Sprintf("%d BTC", b)
}
