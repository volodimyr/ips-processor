package main

import (
	"context"
	"os"
	"os/signal"
)

type Context struct {
	ctx context.Context
}

func NewContext() Context {
	ctx, cancel := context.WithCancel(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	go func() {
		defer cancel()
		<-sigCh
	}()
	return Context{ctx: ctx}
}

func (c Context) Done() bool {
	select {
	case <-c.ctx.Done():
		return true
	default:
		return false
	}
}
