//go:build unit
// +build unit

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	mock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAsyncService_Start(t *testing.T) {
	mockRepo := &MockRepository{}
	conf := Conf{
		path:    "ips_test.txt",
		outPath: "summary_test_async.txt",
	}

	mockRepo.On("IncrementIPCountsBatch", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			succCh := args.Get(2).(chan<- string)
			ips := args.Get(1).(map[string]int)
			for ip, count := range ips {
				succCh <- ip + ", count=" + fmt.Sprint(count)
				time.Sleep(1 * time.Millisecond)
			}
		}).Return().Once()

	service := NewServiceAsync(conf, mockRepo)
	ctx := NewContext()

	err := service.Start(ctx)
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)

	file, err := os.Open(conf.OutPath())
	require.NoError(t, err)
	defer file.Close()
	t.Cleanup(func() { os.Remove(conf.OutPath()) })

	scanner := bufio.NewScanner(file)
	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, strings.TrimSpace(scanner.Text()))
	}
	require.NoError(t, scanner.Err())

	require.True(t, strings.HasPrefix(lines[len(lines)-1], "Total time:"))

	fileIPs, _ := CountIPsFromFile(ctx, conf.Path())
	for ip := range fileIPs {
		found := false
		for _, line := range lines[:len(lines)-1] {
			if strings.HasPrefix(line, ip+", count=") {
				found = true
				break
			}
		}
		require.True(t, found, "IP %s missing in summary", ip)
	}
}
