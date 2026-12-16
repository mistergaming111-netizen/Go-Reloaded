package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3{
		fmt.Fprintln(os.Stderr, "Usage: go run . <input> <output>")
		os.Exit(1)
	}
	if os.Args[1] == os.Args[2] {
		fmt.Fprintln(os.Stderr, "Error: input and output must be different")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:" , err)
		os.Exit(1)
	}
	result := processText(string(data))
	err = os.WriteFile(os.Args[2], []byte(result), 0644)
}

