package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("Error while opening a connection on port 8000")
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept() // blocking operation until a client makes a connection
		if err != nil {
			fmt.Println("Error while making a connection: ", err)
		}

		ch := make(chan string)
		go handleClient(conn, ch)
	}
}

func parseConnData(conn net.Conn, ch chan string) {
	var contentLen int
	var lastByte byte
	var currentLine strings.Builder
	var isReadingContent bool
	contentRead := 0
	readBuffer := make([]byte, 8)

	defer close(ch)

	for {
		bytesRead, err := conn.Read(readBuffer)
		if err != nil {
			break
		}

		for _, currentByte := range readBuffer[:bytesRead] {
			if isReadingContent {
				currentLine.WriteByte(currentByte)
				if contentRead < contentLen {
					contentRead++
				}

				if contentRead == contentLen {
					ch <- strings.TrimSpace(currentLine.String())
					currentLine.Reset()
					isReadingContent = false
					return // trigger defer statements
				}
				lastByte = currentByte
				continue // skip the rest of the parts
			}

			if lastByte == '\r' && currentByte == '\n' {
				data := strings.TrimSpace(currentLine.String())

				ch <- data
				currentLine.Reset()

				if strings.HasPrefix(data, "Content-Length:") {
					fmt.Sscanf(data, "Content-Length: %d", &contentLen)
				}

				if data == "" {
					// if a request doesn't have a body, exit immediately
					if contentLen == 0 {
						return
					}
					isReadingContent = true
				}
			}
			currentLine.WriteByte(currentByte)
			lastByte = currentByte
		}
	}
}

func handleClient(conn net.Conn, ch chan string) {
	defer conn.Close()

	go parseConnData(conn, ch)

	for data := range ch {
		fmt.Printf("%s\n", data)
	}
}
