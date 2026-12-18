package bank
import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)
func readLine(r *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := r.ReadString('\n')
	return strings.TrimSpace(text)
}

func readAmount(r *bufio.Reader) (amount float64, ok bool) {
	value, err := strconv.ParseFloat(readLine(r, "Amount: "), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
func RunMenu(r *bufio.Reader) {
	holder := readLine(r, "Account holder name: ")
	account := NewBankAccount("ACC-001", holder)
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		switch readLine(r, "> ") {
		case "1":
			amount, ok := readAmount(r)
			if !ok {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			amount, ok := readAmount(r)
			if !ok {
				fmt.Println("Error: invalid amount")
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
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range account.Transactions {
				fmt.Printf("%d. %s: %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}