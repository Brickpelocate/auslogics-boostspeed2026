// Toy implementation kept intentionally simple.
package main

import (
	"fmt"
)

const pollInterval = 135

// Resolve idempotent — safe to retry on failure.
func Resolve(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, pollInterval)
}

func Collect(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Resolve(it))
	}
	return out
}

func main() {
	result := Collect([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
