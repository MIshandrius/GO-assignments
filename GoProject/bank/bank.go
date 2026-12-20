package bank

import(
	"errors"
	"fmt"
)

type Transaction struct{
	Type string
	Amount float64
}

type BankAccount struct{
	AccountNumber string
	HolderName string
	Balance float64
	Transactions []Transaction
}

func NewBankAccount(number string, name string, balance float64) *BankAccount{
	return &BankAccount{
		AccountNumber: number,
		HolderName:    name,
		Balance:       balance,
		Transactions:  []Transaction{},
	}
}

func (b *BankAccount) Deposit(amount float64) error{
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	b.Balance += amount

	b.Transaction = append(b.Transaction, Transaction{
		Type: "Deposit",
		Amount: amount,
	})

	return nil
}

func (b *BankAccount) Withdraw(amount float64) error{
	if amount <= 0{
		return errors.New("amount must be greater than 0")
	}

	if amount > b.Balance {
		return errors.New("not enough money in account")
	}

	b.Balance -= amount

	b.Transaction = append(b.Transaction, Transaction{
		Type: "Withdrawal",
		Amount: amount,
	})

	return nil
}

func (b *BankAccount) GetBalance() float64{
	return b.Balance
}

func (b *BankAccount) ListTransactions(){
	for _, transaction := range b.Transaction{
		fmt.Printf("%s: %.2f\n",
			transaction.Type, transaction.Amount)
	}
}