package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
)

func Serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)

	id := fs.String("id", "A", "name of this fake laptop")
	dir := fs.String("dir", "lab/A", "folder this fake laptop owns")
	port := fs.String("port", "9001", "port this fake laptop listens on ")

	fs.Parse(args)

	fmt.Println("Fake laptop", *id, "owns the folder", *dir)

	// Ask OS for the requested port
	listener, err := net.Listen("tcp", "127.0.0.1:"+*port)

	if err != nil {
		fmt.Println("Could not get port:", err)
		return
	}
	fmt.Println("Laptop", *id, "waiting for calls on port", *port)

	// open port loop
	for {
		connection, err := listener.Accept()
		if err != nil {
			continue
		}
		msg, _ := bufio.NewReader(connection).ReadString('\n')
		fmt.Print("[", *id, " <127.0.0.1:", *port, ">] got message: ", msg)
		connection.Close()
	}

}
