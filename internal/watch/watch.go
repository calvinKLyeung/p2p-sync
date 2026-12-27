package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"p2p-sync/internal/index"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

func addFolders(watcher *fsnotify.Watcher, root string) error {
	// for everything inside folderPath:
	// not a folder?     -> do nothing
	// ignored folder?   -> skip it and everything inside (return filepath.SkipDir)
	// otherwise         -> watcher.Add(path)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		if index.Ignore(rel) {
			return filepath.SkipDir
		}
		// d.IsDir() && !index.Ignore(root)
		return watcher.Add(path)

	})

	if err != nil {
		return err
	}
	return nil
}

func Watch(folderPath string) error {

	// start with load
	oldIndexMap, err := index.Load(folderPath)
	if errors.Is(err, os.ErrNotExist) {
		// first run
		firstRunIndexMap, err := index.Scan(folderPath)
		if err != nil {
			return err
		}
		fmt.Println("first run: indexed", len(firstRunIndexMap), "files")
		fmt.Println(firstRunIndexMap)
		err = index.Save(folderPath, firstRunIndexMap)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else { // non first run
		fmt.Println("non first run: ")
		// then re-scan the folde to get the latest state
		newIndexMap, err := index.Scan(folderPath)
		if err != nil {
			return err
		}
		// compare the diff
		created, modified, deleted := index.Diff(oldIndexMap, newIndexMap)

		// print what changed during the time
		for _, path := range created {
			fmt.Println("CREATED", path)
		}
		for _, path := range modified {
			fmt.Println("MODIFIED", path)
		}
		for _, path := range deleted {
			fmt.Println("DELETED", path)
		}

		// save the up to date map
		err = index.Save(folderPath, newIndexMap)
		if err != nil {
			return err
		}
	}

	// fsnotify looping watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	// add path and subdirs to watcher
	err = addFolders(watcher, folderPath)
	if err != nil {
		return err
	}
	fmt.Println("------- watching", folderPath, " -------")
	// start listening loop
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			// skip ignored files
			rel, err := filepath.Rel(folderPath, event.Name)
			if err != nil || index.Ignore(rel) {
				continue
			}

			// if it is a new folder? watch it too
			if event.Has(fsnotify.Create) {
				info, err := os.Stat(event.Name)
				if err == nil && info.IsDir() {
					err = addFolders(watcher, event.Name)
					if err != nil {
						fmt.Println("watch error:", err)
					}
				}
			}

			log.Println("event: ", event)

		case err := <-watcher.Errors:
			fmt.Println("watch error:", err)
		}
	}

}
