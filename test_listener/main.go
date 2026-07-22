package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
)

func main() {
	if len(os.Args) <= 1 {
		fmt.Printf("Usage: %s [port]\n", os.Args[0])
		os.Exit(1)
	}

	fmt.Printf("Listening on port %s...\n", os.Args[1])
	ln, err := net.Listen("tcp", ":"+os.Args[1])
	if err != nil {
		fmt.Printf("Failed to listen on port %s: %v\n", os.Args[1], err)
		os.Exit(1)
	}

	var wg sync.WaitGroup

	wg.Go(func() {
		_, err := ln.Accept()
		if err != nil {
			fmt.Printf("Failed to wait for a connection: %v\n", err)
		}
	})

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		for range c {
			wg.Done()
			fmt.Println("Received interrupt signal; closing listener.")
			ln.Close()
			os.Exit(1)
		}
	}()

	wg.Wait()
}
