package main

import (
	"bufio"
	"fmt"
	"os"
)

func CountIPsFromFile(ctx Context, path string) (map[string]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	ips := make(map[string]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		ips[scanner.Text()]++
		if ctx.Done() {
			return nil, fmt.Errorf("shutdown while counting ips")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return ips, nil
}
