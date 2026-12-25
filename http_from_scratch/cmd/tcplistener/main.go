package main

import (
	myReader "pbs.http/pkg/stream"
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter port between 1 and 65535")
	var port int
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Failed to read input:", err)
			continue
		}
		value, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || value < 1 || value > 65535 {
			fmt.Println("Please enter valid integer between 1 and 65535")
			continue
		}
		port = value
		break
	}
	// Ask OS to open a port and listrn for incoming traffic
	listener, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		log.Fatalf("[SERVER] Failed to bind to port %v:\n%v", port, err)
	}
	// Release the port upon server stop
	defer fmt.Println("Connection has been closed")
	defer listener.Close()

	fmt.Printf("[SERVER] Listening at %v\n", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("error", "error", err)
		}
		lines := myReader.GetLinesChannel(conn)
		for line := range lines {
			fmt.Println(line)
		}
		break
	}
}
