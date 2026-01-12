package main

import (
	"fmt"
	"log"
	"time"
)

type AsyncService struct {
	repo      Repository
	conf      Conf
	workers   int
	batchSize int
}

func NewServiceAsync(conf Conf, repo Repository) AsyncService {
	return AsyncService{
		repo: repo,
		conf: conf,
	}
}

func (s *AsyncService) Start(ctx Context) error {
	start := time.Now()
	log.Println("counting ips...")
	ips, err := CountIPsFromFile(ctx, s.conf.Path())
	if err != nil {
		return fmt.Errorf("count ips failed: %w", err)
	}
	log.Println("counting is done")

	succCh := make(chan string, 1000)
	done := make(chan struct{})

	go func() {
		if err := WriteSummaryAsync(ctx, s.conf.OutPath(), succCh, done, start); err != nil {
			log.Printf("failed to write summary: %v", err)
		}
	}()

	s.repo.IncrementIPCountsBatch(ctx, ips, succCh)
	close(succCh)
	<-done

	log.Println("Summary written to", s.conf.OutPath())
	log.Printf("Total time= %.2f seconds\n", time.Since(start).Seconds())
	return nil
}
