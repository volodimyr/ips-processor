//go:build integration
// +build integration

package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestServiceAsync_Start_WithRealFile(t *testing.T) {
	inputFile := "ips_test.txt"
	outFile := "ips_test.txt.async.summary"
	defer os.Remove(outFile)

	conf := Conf{
		mode:    "async",
		path:    inputFile,
		outPath: outFile,
		host:    "localhost",
		port:    3000,
	}

	client, err := NewAerospikeClient(conf)
	if err != nil {
		t.Fatalf("failed to create Aerospike client: %v", err)
	}

	ctx := NewContext()
	service := NewServiceAsync(conf, client)

	start := time.Now()
	if err := service.Start(ctx); err != nil {
		t.Fatalf("async service failed: %v", err)
	}
	t.Logf("Async Service finished in %.2f seconds", time.Since(start).Seconds())

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read summary: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) < 2 {
		t.Errorf("expected at least 2 lines in summary, got %d", len(lines))
	}

	expectedIPs := []string{
		"179.229.187.87",
		"63.5.176.114",
		"207.28.99.48",
		"79.209.203.160",
		"100.72.3.110",
		"180.145.53.52",
	}

	found := map[string]bool{}
	for _, line := range lines {
		for _, ip := range expectedIPs {
			if strings.HasPrefix(line, ip) {
				found[ip] = true
			}
		}
	}

	for _, ip := range expectedIPs {
		if !found[ip] {
			t.Errorf("expected IP %s not found in summary", ip)
		}
	}
}
