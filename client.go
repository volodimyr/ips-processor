package main

import (
	"fmt"
	"log"
	"sync"

	aeroclient "github.com/aerospike/aerospike-client-go/v6"
)

type AerospikeClient struct {
	Client            Client
	namespace         string
	setName           string
	limitAsyncRoutins int
}

type Client interface {
	Operate(policy *aeroclient.WritePolicy, key *aeroclient.Key, ops ...*aeroclient.Operation) (*aeroclient.Record, aeroclient.Error)
	BatchOperate(policy *aeroclient.BatchPolicy, records []aeroclient.BatchRecordIfc) aeroclient.Error
}

func NewAerospikeClient(c Conf) (*AerospikeClient, error) {
	client, err := aeroclient.NewClient(c.Host(), c.Port())
	if err != nil {
		return nil, err
	}
	if !client.IsConnected() {
		return nil, fmt.Errorf("aerospike client is not connected")
	}
	return &AerospikeClient{
			Client:            client,
			namespace:         "test",
			setName:           "ips",
			limitAsyncRoutins: 50,
		},
		nil
}

func (a *AerospikeClient) IncrementIPCounts(ctx Context, counts map[string]int) error {
	for ip, cnt := range counts {
		if ctx.Done() {
			return fmt.Errorf("shutdown while updating cache")
		}
		key, err := aeroclient.NewKey(a.namespace, a.setName, ip)
		if err != nil {
			return err
		}
		bin := aeroclient.NewBin("count", int64(cnt))
		wp := aeroclient.NewWritePolicy(0, 0)
		wp.SendKey = true

		_, err = a.Client.Operate(wp, key, aeroclient.AddOp(bin))
		if err != nil {
			return fmt.Errorf("failed to increment IP %s by %d: %w", ip, cnt, err)
		}
	}
	return nil
}

func (a *AerospikeClient) IncrementIPCountsBatch(ctx Context, counts map[string]int, succ chan<- string) {
	const chunkSize = 5000
	const maxConcurrentBatches = 20
	ips := make([]string, 0, len(counts))
	for ip := range counts {
		ips = append(ips, ip)
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrentBatches)
	bwp := aeroclient.NewBatchWritePolicy()
	bwp.SendKey = true

	for i := 0; i < len(ips); i += chunkSize {
		if ctx.Done() {
			break
		}
		end := i + chunkSize
		if end > len(ips) {
			end = len(ips)
		}
		chunkIPs := ips[i:end]
		sem <- struct{}{}

		wg.Go(func() {
			defer func() { <-sem }()

			batchRecords := make([]aeroclient.BatchRecordIfc, 0, len(chunkIPs))
			for _, ip := range chunkIPs {
				key, _ := aeroclient.NewKey(a.namespace, a.setName, ip)
				op := aeroclient.AddOp(aeroclient.NewBin("count", int64(counts[ip])))
				batchRecords = append(batchRecords, aeroclient.NewBatchWrite(bwp, key, op))
			}

			err := a.Client.BatchOperate(nil, batchRecords)
			if err != nil {
				log.Printf("batch fails: %v", err)
				return
			}

			for _, record := range batchRecords {
				bw := record.(*aeroclient.BatchWrite)
				if bw.ResultCode == 0 {
					ipVal := fmt.Sprintf("%v", bw.Key.Value())
					succ <- fmt.Sprintf("%s, count=%d", ipVal, counts[ipVal])
				}
			}
		})
	}
	wg.Wait()
}
