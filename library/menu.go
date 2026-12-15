package library
import (
	"bufio"
	"fmt"
	"strings"
)

func readLine(r *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := r.ReadString('\n')
	return strings.TrimSpace(text)
}

func RunMenu(r *bufio.Reader) {
	lib := NewLibrary()
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		switch readLine(r, "> ") {
		case "1":
			id := readLine(r, "ID: ")
			title := readLine(r, "Title: ")
			author := readLine(r, "Author: ")
			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			err := lib.BorrowBook(readLine(r, "ID: "))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			err := lib.ReturnBook(readLine(r, "ID: "))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}