package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: smart-refactor <source-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	ln := 0
	suggestions := []string{}
	for scanner.Scan() {
		ln++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "func ") && len(trimmed) > 60 {
			suggestions = append(suggestions, fmt.Sprintf("Line %d: function signature too long, consider splitting", ln))
		}
		if strings.Count(line, "\t") > 5 {
			suggestions = append(suggestions, fmt.Sprintf("Line %d: deeply nested (%d levels), extract helper", ln, strings.Count(line, "\t")))
		}
		if strings.Contains(trimmed, "if err != nil") && strings.Count(scanner.Text(), "if err != nil") > 3 {
			suggestions = append(suggestions, fmt.Sprintf("Line %d: repetitive error handling, consider wrapper", ln))
		}
	}
	fmt.Println("Smart Refactor Suggestions")
	fmt.Println("==========================")
	fmt.Printf("Scanned %d lines\n", ln)
	fmt.Printf("Suggestions: %d\n\n", len(suggestions))
	for _, s := range suggestions {
		fmt.Printf("  -> %s\n", s)
	}
}