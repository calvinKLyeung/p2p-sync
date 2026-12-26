package watch

import (
	"errors"
	"fmt"
	"os"
	"p2p-sync/internal/index"
)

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
	return nil

}
