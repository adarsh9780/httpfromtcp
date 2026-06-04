package main

import (
	"fmt"
	"net"
	"io"
	"strings"
)

func getLinesChannel(conn net.Conn) <-chan string {
	ch := make(chan string)
	go func() {
		var builder strings.Builder
		buf := make([]byte, 8)

		defer close(ch)
		
		for {
			bytesRead, err := conn.Read(buf)

			if err == io.EOF {
				break
			}

			if err != nil {
				fmt.Printf("error while reading the file: %s\n", err)
				break	
			}


			content := string(buf[:bytesRead])
			parts := strings.Split(content, "\n")
			if len(parts) == 1 {
				builder.WriteString(content)
			} else if len(parts) == 2 {
				builder.WriteString(parts[0])
				ch <- builder.String()
				builder.Reset()
				builder.WriteString(parts[1])
			} else {
				fmt.Println("unexpected happened")
			}
		}
	}()

	return ch
}

func handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		// fmt.Println("the connection has been closed")
	}()
	// fmt.Println("A connection has been accepted")

	ch := getLinesChannel(conn)
	for item := range ch {
		fmt.Printf("%s\n", item)
	}
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("something unexpected happened")
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("error while opening the file: %s\n", err)
			return
		}

		go handleConnection(conn)
	}
}
