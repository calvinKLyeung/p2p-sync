package main

import (
	"fmt"
	"os"
	"p2p-sync/internal/index"
	"p2p-sync/internal/watch"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Println("usage:")
		fmt.Println("  p2p-sync scan  <folder>")
		fmt.Println("  p2p-sync watch <folder>")
		fmt.Println("  p2p-sync serve -id A -dir lab/A -port 9001")
		os.Exit(1)
	}
	cmd, folder := os.Args[1], os.Args[2]

	switch cmd {
	case "scan":
		index.Scan(folder)
	case "watch":
		watch.Watch(folder)
	case "serve":
		Serve(os.Args[2:])
	default:
		fmt.Println("unknown command : ( ... :", cmd)
		os.Exit(1)
	}
}
