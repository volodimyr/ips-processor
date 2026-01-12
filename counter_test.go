//go:build unit
// +build unit

package main

import (
	"os"
	"testing"
)

func TestCountIPsFromFile(t *testing.T) {
	file, err := os.CreateTemp("", "ips_test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file.Name())

	content := "10.0.0.1\n10.0.0.2\n10.0.0.1\n"
	if _, err := file.WriteString(content); err != nil {
		t.Fatal(err)
	}
	file.Close()

	counts, err := CountIPsFromFile(NewContext(), file.Name())
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]int{
		"10.0.0.1": 2,
		"10.0.0.2": 1,
	}

	for ip, want := range expected {
		if got := counts[ip]; got != want {
			t.Errorf("IP %s: got %d, want %d", ip, got, want)
		}
	}
}
