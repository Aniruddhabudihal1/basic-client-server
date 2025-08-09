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
			log.Fatal(err)
		}
		fmt.Println("Connection established with client")
		go communiate(conn)
		conn.Close()
	}
}

func communiate(c net.Conn) {
	var x []byte
	c.Read(x)
	fmt.Println("Got from the client : ", string(x))
}
