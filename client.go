package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

const socketPath = "/tmp/isaac-demo.sock"

func main() {
	// Connect to the unix domain socket exposed by the server
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		log.Fatalf("failed to connect to server: %v", err)
	}
	defer conn.Close()

	message := "Hello from client\n"

	// Send a message to the server.
	_, err = conn.Write([]byte(message))
	if err != nil {
		log.Fatalf("failed to send message: %v", err)
	}

	fmt.Printf("Sent to server: %s", message)

	// Read the server response
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("failed to read response: %v", err)
	}

	fmt.Printf("Received from server: %s", response)
}
