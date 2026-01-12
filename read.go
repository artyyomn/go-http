package main

import (
	"fmt"
	"os"
	"io"
	"bufio"
)

func check(e error){
	if e != nil{
		panic(e)
	}
}

func main(){
	fmt.Println("File IO in go")

	// dat, err := os.ReadFile("message.txt")
	// check(err)
	// fmt.Print(string(dat))


	file, err := os.Open("message.txt")
	check(err)

	// reading 8 bytes
	b1 := make([]byte, 8)
	n1, err := file.Read(b1)
	check(err)
	fmt.Printf("%d bytes: %s\n", n1, string(b1[:n1]))

	// seeking at location 6
	o2, err := file.Seek(4,  io.SeekStart)
	check(err)
	b2 := make([]byte, 2)
	n2, err := file.Read(b2)
	check(err)

	fmt.Printf("%d bytes @ %d: ", n2, o2)
	fmt.Printf("%v\n", string(b2[:n2]))

	//bufio package
	r4 := bufio.NewReader(file)
	b4, err := r4.Peek(5)
	check(err)
	fmt.Printf("5 bytes: %s\n", string(b4))

	file.Close()

}
