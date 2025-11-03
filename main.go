package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// go-ping is a simple CLI tool that checks HTTP response status and latency.
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-ping <url>")
		fmt.Println("Example: go-ping https://google.com")
		return
	}

	url := os.Args[1]
	start := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	elapsed := time.Since(start)
	fmt.Printf("Status: %s\nResponse time: %v\n", resp.Status, elapsed)
}
