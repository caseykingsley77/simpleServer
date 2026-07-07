package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":9000")

	if err != nil {
		fmt.Println("Error in starting server :9000", err)
		return
	}

	defer listener.Close()
	fmt.Println("Closing the server....")

	conn, err := listener.Accept()

	if err != nil {
		fmt.Println("Error Accepting connection", err)
		return
	}

	defer conn.Close()
	fmt.Println("A client connected from: ", conn.RemoteAddr())

	select {}

}
