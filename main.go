package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

const (
	guildID   = "1521135041109950574"
	inviteURL = "https://discord.gg/z3y8uBxMS"
)

// readTokens loads local test labels. These are NOT Discord credentials.
func readTokens(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tokens []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value := strings.TrimSpace(scanner.Text())
		if value != "" {
			tokens = append(tokens, value)
		}
	}
	return tokens, scanner.Err()
}

func main() {
	fmt.Println("======================================")
	fmt.Println(" Discord Go local test simulator")
	fmt.Println(" No Discord API requests are performed.")
	fmt.Println("======================================")
	fmt.Println("Guild ID :", guildID)
	fmt.Println("Invite   :", inviteURL)
	fmt.Println()

	tokens, err := readTokens("tokens.txt")
	if err != nil {
		fmt.Println("Could not read tokens.txt:", err)
		return
	}
	if len(tokens) == 0 {
		fmt.Println("No test labels found in tokens.txt.")
		return
	}

	fmt.Printf("Loaded %d test labels.\n\n", len(tokens))
	fmt.Println("[1] Simulate invite/join workflow")
	fmt.Println("[2] Simulate boost workflow")
	fmt.Print("Choose 1 or 2: ")

	var choice string
	if _, err := fmt.Scanln(&choice); err != nil {
		fmt.Println("Input error:", err)
		return
	}
	if choice != "1" && choice != "2" {
		fmt.Println("Invalid choice.")
		return
	}

	var wg sync.WaitGroup
	for i, label := range tokens {
		wg.Add(1)
		go func(index int, testLabel string) {
			defer wg.Done()
			if choice == "1" {
				fmt.Printf("[Test %d] Would process invite %s using label %s (simulation only).\n",
					index+1, inviteURL, testLabel)
			} else {
				fmt.Printf("[Test %d] Would inspect workflow for guild %s using label %s (simulation only).\n",
					index+1, guildID, testLabel)
			}
		}(i, label)
	}
	wg.Wait()
	fmt.Println("\nSimulation complete. Nothing was sent to Discord.")
}
