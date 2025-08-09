package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	connect()
}

func connect() {
	listen, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go communiate(conn)
	}
}

func communiate(c net.Conn) {
	defer c.Close()
	buf := make([]byte, 1024)
	i, err := c.Read(buf)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("read : ", i, " no of bytes from the client")
}
