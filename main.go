package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/Yernur07/assignment1/library"
	"github.com/Yernur07/assignment1/shapes"
	"github.com/Yernur07/assignment1/company"
	"github.com/Yernur07/assignment1/bank"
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
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.RunMenu(reader)
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}