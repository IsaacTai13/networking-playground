package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	// Choose communication mechanism:
	// "unix" → local IPC (Unix domain socket)
	// "tcp"  → network communication (TCP/IP stack)
	network := flag.String("network", "unix", "network type: unix or tcp")

	// Address meaning depends on network type:
	// unix → file path (e.g., /tmp/demo.sock)
	// tcp  → host:port (e.g., 127.0.0.1:8080)
	address := flag.String("address", "/tmp/demo.sock", "address")
	flag.Parse()

	// Unix socket uses a file path as its "address".
	// If the previous run crashed, the file may still exist,
	// which would cause bind() to fail. So we clean it up first.
	if *network == "unix" {
		if err := os.RemoveAll(*address); err != nil {
			log.Fatalf("failed to remove old socket file: %v", err)
		}
	}

	// net.Listen() wraps:
	// socket() + bind() + listen()
	// This creates a listening socket managed by the OS kernel.
	listener, err := net.Listen(*network, *address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	fmt.Printf("Server listening on %s %s\n", *network, *address)

	for {
		// Accept waits for a new incoming connection.
		// Under the hood:
		// - the kernel takes a connection from the accept queue
		// - creates a new socket for that specific client
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}

		// Handle each client in its own goroutine.
		// This prevents one slow client from blocking others.
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	// Wrap connection with a buffered reader for easier line-based reading.
	reader := bufio.NewReader(conn)

	for {
		// ReadString blocks until data is available in the socket receive buffer.
		// This corresponds to reading from kernel space into user space.
		msg, err := reader.ReadString('\n')
		if err != nil {
			// Client likely closed connection or error occurred.
			return
		}

		fmt.Printf("Received: %s", msg)

		// Writing sends data to the kernel.
		// The kernel then handles actual transmission:
		// - TCP stack (if tcp)
		// - direct memory transfer (if unix socket)
		_, err = conn.Write([]byte("ack\n"))
		if err != nil {
			return
		}
	}
}
