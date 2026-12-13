package bank

import (
	"errors"
	"fmt"
	"math"
)

// Transaction records one successful deposit or withdrawal.
type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

// BankAccount holds the account data and its transaction history (B1).
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount returns an account with a zero balance and no transactions.
func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

// validateAmount rejects zero, negative, NaN and infinite amounts.
func validateAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be a valid number")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}

// Deposit adds amount to the balance and records it (B2, B5).
func (a *BankAccount) Deposit(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

// Withdraw takes amount from the balance and records it (B3, B5).
func (a *BankAccount) Withdraw(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdraw", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

// GetBalance returns the current balance (B4).
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
