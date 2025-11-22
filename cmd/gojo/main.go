package main

import (
	"fmt"
	"log"
	"os"

	"github.com/nomad-pixel/gojo/internal/runtime"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/main.go <name")
	}

	scriptPath := os.Args[1]
	scriptCode, err := os.ReadFile(scriptPath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	rt := runtime.New()

	rt.SetProcessArgs(os.Args[1:])

	if err := rt.Run(string(scriptCode), scriptPath); err != nil {
		log.Fatalf("script error: %v", err)
	}
}
