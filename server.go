package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

const socketPath = "/tmp/isaac-demo.sock"

func main() {
	// Remove the old socket file if it already exists.
	// Unix socket uses a file path, so restarting the server may fail
	// if the old file is still there.
	if err := os.RemoveAll(socketPath); err != nil {
		log.Fatalf("failed to remove old socket file: %v", err)
	}

	// Create a Unix domain socket listener
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		log.Fatalf("failed to listen on unix socket: %v", err)
	}
	defer listener.Close()

	fmt.Println("Server is listening on", socketPath)

	for {
		// Accept a new client connection
		conn, err := listener.Accept() // under the hood, a new connection socket is created
		if err != nil {
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		// Handle each client in a separate goroutine.
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Client connected:", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	// Read one line sent by the client
	msg, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("faild to read from client: %v", err)
		return
	}

	fmt.Printf("Received from client: %s", msg)

	// Send a response back to the client
	response := "Hello from server\n"
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Printf("failed to write to client: %v", err)
		return
	}

	fmt.Println("Response sent to client")
}
