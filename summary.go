package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func MakeSummary(ctx Context, c Conf, ips map[string]int, totalTime float64) error {
	out, err := os.Create(c.OutPath())
	if err != nil {
		return fmt.Errorf("failed to create summary file: %w", err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	for ip, count := range ips {
		fmt.Fprintf(writer, "%s, count=%d\n", ip, count)
		if ctx.Done() {
			return fmt.Errorf("shutdown while making summary")
		}
	}
	fmt.Fprintf(writer, "Total time: %.2f seconds\n", totalTime)
	writer.Flush()
	return nil
}

func WriteSummaryAsync(ctx Context, filePath string, succ <-chan string, done chan<- struct{}, start time.Time) error {
	defer func() {
		done <- struct{}{}
	}()
	outFile, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	for line := range succ {
		if ctx.Done() {
			return fmt.Errorf("shutdown while making summary")
		}
		fmt.Fprintln(writer, line)
	}
	fmt.Fprintf(writer, "Total time: %.2f seconds\n", time.Since(start).Seconds())
	return nil
}
