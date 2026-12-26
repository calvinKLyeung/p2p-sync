package main

import (
	"fmt"
	"os"
	"p2p-sync/internal/index"
	"p2p-sync/internal/watch"
	"sort"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Println("usage:")
		fmt.Println("  p2p-sync scan  <folder>")
		fmt.Println("  p2p-sync watch <folder>")
		fmt.Println("  p2p-sync serve -id A -dir lab/A -port 9001")
		os.Exit(1)
	}
	cmd, folderPath := os.Args[1], os.Args[2]

	switch cmd {
	case "scan":
		files, err := index.Scan(folderPath)
		if err != nil {
			fmt.Println("scan failed:", err)
			os.Exit(1)
		}
		// 1. collect the paths
		paths := make([]string, 0, len(files))
		for path := range files {
			paths = append(paths, path)
		}
		// 2. sort them by path
		sort.Strings(paths)
		// 3. print each file, in order
		for _, path := range paths {
			entry := files[path]
			fmt.Println(path, entry.Size, entry.ModTime)
			fmt.Println(entry.Hash)
		}
		fmt.Println("==========Saving==========")
		fmt.Println("save error:", index.Save(folderPath, files))
		loaded, err := index.Load(folderPath)
		fmt.Println("==========Loaded==========")
		fmt.Println("loaded", len(loaded), "files, error:", err)
		fmt.Println(loaded)

	case "watch":
		watch.Watch(folderPath)
	case "serve":
		Serve(os.Args[2:])
	default:
		fmt.Println("unknown command : ( ... :", cmd)
		os.Exit(1)
	}
}
