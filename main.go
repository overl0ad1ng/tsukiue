package main

import (
	"fmt"
	"os"
	"tsukiue/internal/cli"
)

func main() {
	argc := len(os.Args)

	if argc == 1 {
		fmt.Println("Open TUI")
		return
	}

	switch os.Args[1] {
	case "connect":
		if err := cli.Connect(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	default:
		fmt.Println("unknown command")
	}
}
