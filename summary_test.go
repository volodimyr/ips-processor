//go:build unit
// +build unit

package main

import (
	"bufio"
	"os"
	"testing"
	"time"
)

func TestMakeSummary_Unordered(t *testing.T) {
	conf := Conf{outPath: "summary-test.txt"}
	ips := map[string]int{
		"10.0.0.1": 2,
		"10.0.0.2": 1,
	}
	totalTime := 1.23

	if err := MakeSummary(NewContext(), conf, ips, totalTime); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(conf.OutPath()) })

	file, err := os.Open(conf.OutPath())
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := make(map[string]struct{})
	for scanner.Scan() {
		lines[scanner.Text()] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	expectedLines := []string{
		"10.0.0.1, count=2",
		"10.0.0.2, count=1",
		"Total time: 1.23 seconds",
	}

	for _, l := range expectedLines {
		if _, ok := lines[l]; !ok {
			t.Errorf("expected line not found: %q", l)
		}
	}
}

func TestWriteSummaryAsync(t *testing.T) {
	filePath := "summary-async-test.txt"
	defer os.Remove(filePath)

	succCh := make(chan string, 10)
	doneCh := make(chan struct{})

	start := time.Now()

	go func() {
		if err := WriteSummaryAsync(NewContext(), filePath, succCh, doneCh, start); err != nil {
			t.Fatalf("WriteSummaryAsync failed: %v", err)
		}
	}()

	lines := []string{
		"10.0.0.1, count=2",
		"10.0.0.2, count=5",
		"10.0.0.3, count=1",
	}

	for _, l := range lines {
		succCh <- l
	}

	close(succCh)

	<-doneCh

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("failed to open summary file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	gotLines := make(map[string]struct{})
	for scanner.Scan() {
		gotLines[scanner.Text()] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scanner error: %v", err)
	}

	for _, l := range lines {
		if _, ok := gotLines[l]; !ok {
			t.Errorf("line not found in file: %q", l)
		}
	}

	foundTotal := false
	for line := range gotLines {
		if len(line) > 11 && line[:11] == "Total time:" {
			foundTotal = true
			break
		}
	}
	if !foundTotal {
		t.Error("total time line not found")
	}
}
