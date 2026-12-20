package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/lilbaga/assignment1/bank"
	"github.com/lilbaga/assignment1/company"
	"github.com/lilbaga/assignment1/library"
	"github.com/lilbaga/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Menu")
		fmt.Println("Choose one, and write index")
		fmt.Println("1.Library")
		fmt.Println("2.Shapes")
		fmt.Println("3.Company")
		fmt.Println("4.Bank")
		fmt.Println("0.Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.Run(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run(scanner)
		case "0":
			fmt.Println(" 🖕🏻(-_-)🖕🏻 ")
			return
		default:
			fmt.Println("I do not have ths option")
		}
	}
}
