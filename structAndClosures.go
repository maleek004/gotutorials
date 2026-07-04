package main

import "fmt"

// 1. Define a struct where the fields are actual function signatures (behaviors)
type SecureAccount struct {
	Deposit  func(amount float64)
	Withdraw func(amount float64)
	GetStats func() string
}

// 2. The Parent Factory Function
func NewAccount(ownerName string, initialDeposit float64) SecureAccount {
	// These two variables are captured in the closure environment.
	// They live on the heap and are completely unreachable from the outside!
	balance := initialDeposit
	txCount := 0

	// 3. Return the struct, mapping its fields to closures that close over the state above
	return SecureAccount{
		Deposit: func(amount float64) {
			if amount > 0 {
				balance += amount
				txCount++
				fmt.Printf("%.2f deposited successfully\n", amount)
			} else {
				fmt.Println("Kindly input an amount greater than 0")
			}
		},
		Withdraw: func(amount float64) {
			if amount > 0 && balance >= amount {
				balance -= amount
				txCount++
				fmt.Printf("%.2f withdrawn successfully\n", amount)
			} else {
				fmt.Println("Insufficient funds or invalid amount")
			}

		},
		GetStats: func() string {
			// Accesses both ownerName (parameter) and local closure variables
			return fmt.Sprintf("Owner: %s | Balance: $%.2f | Total Transactions: %d", ownerName, balance, txCount)
		},
	}
}

func main() {
	// Spin up a brand new stateful account bubble
	account := NewAccount("Alex", 500.00)

	// Execute our multiple behaviors cleanly
	account.Deposit(150.50)
	account.Withdraw(50.00)

	// Print current status
	fmt.Println(account.GetStats())

	// Crucial architectural proof:
	// There is physically no "account.Balance" field we can read, log, or corrupt!
	// The state is 100% locked behind the functions.
}
