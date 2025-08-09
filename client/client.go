package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	for {
		fmt.Println("Enter message to be sent to the server:")
		inp := bufio.NewReader(os.Stdin)
		input, _ := inp.ReadString('\n')
		send([]byte(input), conn)
	}
}

func send(inp []byte, c net.Conn) {
	_, err := c.Write(inp)
	if err != nil {
		log.Fatal(err)
	}
}
