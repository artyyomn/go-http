package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

func GetMessage(file io.ReadCloser) <-chan string {
	message := make(chan string, 1)
	go func() {
		defer close(message)
		defer file.Close()
		str := ""
		for {
			data := make([]byte, 8)
			n, err := file.Read(data)
			if err != nil {
				log.Fatal(err)
			}

			data = data[:n]
			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data[:i])
				data = data[i+1:]
				message <- str
				str = ""
			}

			str += string(data)

		}
	}()
	return message
}

func main() {

	listner, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := listner.Accept()
		if err != nil {
			log.Fatal(err)
		}

		for line := range GetMessage(conn) {
			fmt.Printf("read: %s\n", line)
		}
	}

}
