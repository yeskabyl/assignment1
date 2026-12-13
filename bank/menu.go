package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// Run shows the bank menu until the user chooses 0 (B6).
func Run(in *bufio.Scanner) {
	acc := NewBankAccount("KZ001", "Danial")

	for {
		fmt.Println()
		fmt.Printf("=== Bank (%s, %s) ===\n", acc.AccountNumber, acc.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")

		choice, ok := readLine(in, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			amount, ok := readAmount(in)
			if !ok {
				continue
			}
			printResult(acc.Deposit(amount), "Deposited.")
		case "2":
			amount, ok := readAmount(in)
			if !ok {
				continue
			}
			printResult(acc.Withdraw(amount), "Withdrawn.")
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			printHistory(acc)
		case "0":
			return
		default:
			fmt.Println("Unknown option, choose 0–4.")
		}
	}
}

// readAmount asks for an amount and parses it.
func readAmount(in *bufio.Scanner) (float64, bool) {
	text, ok := readLine(in, "Amount: ")
	if !ok {
		return 0, false
	}
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		fmt.Printf("Error: %q is not a number\n", text)
		return 0, false
	}
	return amount, true
}

func printHistory(acc *BankAccount) {
	if len(acc.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	for i, t := range acc.Transactions {
		fmt.Printf("%d. %-8s %10.2f   balance: %.2f\n", i+1, t.Type, t.Amount, t.BalanceAfter)
	}
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}

// readLine prints a prompt and returns the trimmed input line.
func readLine(in *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !in.Scan() {
		return "", false
	}
	return strings.TrimSpace(in.Text()), true
}