package main

import (
	"fmt"
	"log"
	"time"
)

type Repository interface {
	IncrementIPCounts(ctx Context, counts map[string]int) error
	IncrementIPCountsBatch(ctx Context, counts map[string]int, succ chan<- string)
}

type ServiceSync struct {
	repo Repository
	conf Conf
}

func NewServiceSync(c Conf, repo Repository) ServiceSync {
	return ServiceSync{
		conf: c,
		repo: repo,
	}
}

func (s ServiceSync) Start(ctx Context) error {
	start := time.Now()
	log.Println("counting ips...")
	ips, err := CountIPsFromFile(ctx, s.conf.Path())
	if err != nil {
		return fmt.Errorf("count ips failed: %w", err)
	}
	log.Println("counting is done")

	if err := s.repo.IncrementIPCounts(ctx, ips); err != nil {
		return fmt.Errorf("increment ips failed: %w", err)
	}
	if ctx.Done() {
		return fmt.Errorf("shutdown after cache was updated")
	}
	totalTime := time.Since(start).Seconds()
	if err := MakeSummary(ctx, s.conf, ips, totalTime); err != nil {
		return fmt.Errorf("make summary failed: %w", err)
	}

	log.Println("Summary written to", s.conf.OutPath())
	log.Printf("Total time= %.2f seconds\n", totalTime)
	return nil
}
