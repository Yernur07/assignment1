package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/Yernur07/assignment1/library"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== Main Menu ===")
		fmt.Println("1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		switch strings.TrimSpace(line) {
		case "1":
			library.RunMenu(reader)
		case "2", "3", "4":
			fmt.Println("Not implemented yet")
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}