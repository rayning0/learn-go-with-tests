package main

import "fmt"

type Wallet struct {
	balance int
}

func (w *Wallet) Deposit(amount int) {
	fmt.Printf("Address of balance in Deposit is %p\n", &w.balance)
	w.balance += amount
}

func (w *Wallet) Balance() int {
	return w.balance
	// w.balance actually means (*w).balance.
	// Since it's cumbersome to write "(*w).balance",
	// Go lets us write "w.balance", without an explicit dereference.
	// These pointers to structs are called "struct pointers," and
	// they're automatically dereferenced.
}
