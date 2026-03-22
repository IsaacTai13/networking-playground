package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"time"
)

func main() {
	// Same idea as server:
	// choose transport mechanism at runtime
	network := flag.String("network", "unix", "network type: unix or tcp")
	address := flag.String("address", "/tmp/demo.sock", "address")
	count := flag.Int("count", 10000, "number of round trips")
	flag.Parse()

	// net.Dial() wraps:
	// socket() + connect()
	// This initiates a connection to the server.
	conn, err := net.Dial(*network, *address)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// Start measuring round-trip latency.
	start := time.Now()

	for i := 0; i < *count; i++ {
		// Write sends data into the socket send buffer.
		// The kernel is responsible for delivering it to the server.
		_, err := conn.Write([]byte("ping\n"))
		if err != nil {
			log.Fatalf("write error at iteration %d: %v", i, err)
		}

		// Read blocks until server response arrives in receive buffer.
		// This completes one round trip (request + response).
		_, err = reader.ReadString('\n')
		if err != nil {
			log.Fatalf("read error at iteration %d: %v", i, err)
		}
	}

	// Measure total elapsed time and compute average latency.
	elapsed := time.Since(start)
	avg := elapsed / time.Duration(*count)

	fmt.Printf("Network: %s\n", *network)
	fmt.Printf("Address: %s\n", *address)
	fmt.Printf("Round trips: %d\n", *count)
	fmt.Printf("Total time: %v\n", elapsed)
	fmt.Printf("Average per round trip: %v\n", avg)
}
