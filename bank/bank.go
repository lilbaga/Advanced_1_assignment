package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdraw", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) PrintHistory() {
	if len(a.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	for i, t := range a.Transactions {
		fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
	}
}

func readAmount(scanner *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	scanner.Scan()
	return strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
}

func Run(scanner *bufio.Scanner) {
	account := &BankAccount{AccountNumber: "KZ0001", HolderName: "Demo Holder"}

	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			account.PrintHistory()
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
