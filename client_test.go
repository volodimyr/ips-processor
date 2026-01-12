//go:build unit
// +build unit

package main

import (
	"testing"

	aeroclient "github.com/aerospike/aerospike-client-go/v6"
	mock "github.com/stretchr/testify/mock"
)

func TestIncrementIPCounts(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockClient := NewMockClient(t)

		client := &AerospikeClient{
			Client:    mockClient,
			namespace: "test-ns",
			setName:   "ips",
		}
		counts := map[string]int{
			"10.0.0.1": 2,
			"10.0.0.2": 1,
		}
		mockClient.On("Operate", mock.Anything, mock.Anything, mock.Anything).
			Return(nil, nil).Times(2)

		if err := client.IncrementIPCounts(NewContext(), counts); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("fails", func(t *testing.T) {
		mockClient := NewMockClient(t)

		client := &AerospikeClient{
			Client:    mockClient,
			namespace: "test-ns",
			setName:   "ips",
		}
		counts := map[string]int{
			"10.0.0.1": 2,
			"10.0.0.2": 1,
		}
		mockClient.On("Operate", mock.Anything, mock.Anything, mock.Anything).
			Return(nil, aeroclient.ErrConnectionPoolEmpty).Once()

		if err := client.IncrementIPCounts(NewContext(), counts); err == nil {
			t.Fatalf("error must exist")
		}
	})
}

func TestIncrementIPCountsBatch(t *testing.T) {
	mockClient := &MockClient{}

	client := &AerospikeClient{
		Client:    mockClient,
		namespace: "test-ns",
		setName:   "ips",
	}

	counts := map[string]int{
		"10.0.0.1": 2,
		"10.0.0.2": 3,
	}

	succCh := make(chan string, len(counts))

	mockClient.On("BatchOperate", mock.Anything, mock.Anything).
		Return(nil).
		Run(func(args mock.Arguments) {
			records := args.Get(1).([]aeroclient.BatchRecordIfc)
			for _, rec := range records {
				bw := rec.(*aeroclient.BatchWrite)
				bw.BatchRecord.ResultCode = 0
			}
		}).Once()
	client.IncrementIPCountsBatch(NewContext(), counts, succCh)

	close(succCh)

	got := map[string]struct{}{}
	for line := range succCh {
		got[line] = struct{}{}
	}

	expected := map[string]struct{}{
		"10.0.0.1, count=2": {},
		"10.0.0.2, count=3": {},
	}

	for line := range expected {
		if _, ok := got[line]; !ok {
			t.Errorf("expected line not found in success channel: %q", line)
		}
	}
}
