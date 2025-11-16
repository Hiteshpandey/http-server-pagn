package main

import (
	"execersizes/internal/request"
	"fmt"
	"log"
	"net"
)

func main() {
	fmt.Println("TCP scan server listener starting: ")
	fmt.Println("========================================================================")

	tcp, err := net.Listen("tcp", "127.0.0.1:42069")
	if err != nil {
		log.Fatal("Tcp server startup failed", err)
	}

	for {
		conn, err := tcp.Accept()
		if err != nil {
			log.Println("Error: TCP connection rejected", err)
			continue
		}
		fmt.Println("TCP connection has be accepted")

		parsedReq, err := request.RequestFromReader(conn)
		if err != nil {
			log.Println("Error: Parsing incoming http request headers", err)
			continue
		}

		fmt.Println("Request Line:")
		fmt.Println("Method: ", parsedReq.RequestLine.RequestMethod)
		fmt.Println("Target: ", parsedReq.RequestLine.RequestTarget)
		fmt.Println("Version: ", parsedReq.RequestLine.HttpVersion)

		conn.Write([]byte("Done"))

		conn.Close()
		fmt.Println("TCP connection closed")
	}

	defer tcp.Close()

	fmt.Println("========================================================================")
	fmt.Println("TCP scan server shut down done")

}
