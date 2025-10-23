package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type operation func(ctx context.Context) error

func gracefulShutdown(ctx context.Context, timeout time.Duration, ops map[string]operation) <-chan struct{} {

	wait := make(chan struct{})
	go func() {
		s := make(chan os.Signal, 1)

		signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
		<-s

		fmt.Println("shutting Down...")

		timeoutFunc := time.AfterFunc(timeout, func() {
			fmt.Printf("timeout %d ms has been elapsed, force exit\n", timeout.Microseconds())
			os.Exit(0)
		})
		defer timeoutFunc.Stop()

		var wg sync.WaitGroup

		for key, op := range ops {
			wg.Add(1)
			innerOp := op
			innerKey := key
			go func() {
				defer wg.Done()
				fmt.Printf("starting operation %s\n", innerKey)
				if err := innerOp(ctx); err != nil {
					fmt.Printf("operation %s failed: %s\n", innerKey, err)
					return
				}
				fmt.Printf("%s was shutdown gracefully", innerKey)
			}()
		}
		wg.Wait()
		close(wait)
	}()
	return wait
}
