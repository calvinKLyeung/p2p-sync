package index

import (
    "crypto/sha256"
    "fmt"
    "io"
    "io/fs"
    "os"
    "path/filepath"
    "time"
)

type Entry struct {
    Size    int64
    ModTime time.Time
    Hash    string
}


func ScanFile(path string) (Entry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Entry{}, err
	}

	file, err := os.Open(path)
        if err != nil {
            return Entry{}, err
        }
	defer file.Close()

	hasher := sha256.New()
	_, err = io.Copy(hasher, file)
	if err != nil {
		return Entry{}, err
	}
	
	hash := hasher.Sum(nil) // read the hashed bytes

	entry := Entry{
		Size:    info.Size(),
		ModTime: info.ModTime(),
		Hash:    fmt.Sprintf("%x", hash), // convert to readable hex
	}

	return entry, nil
}

func Scan(folderPath string) (map[string]Entry, error) {
    // fmt.Println("Scanning folder:", folderPath)

    // Walk the folder, including subfolders
    // Skip folders themselves, and anything Ignored says to skip
    // For each remaining file, get its size, modified time and hash
    // Return all of that as path -> details, so watch can use it later

    scanned := make(map[string]Entry)

    visit := func(path string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }

        rel, err := filepath.Rel(folderPath, path)
        if err != nil {
            return err
        }

        if d.IsDir() || Ignore(rel) {
            return nil // skip
        }

		entry, err := ScanFile(path)
		if err != nil {
			return err
		}

        // fmt.Println(" ", rel, info.Size(), info.ModTime())

        scanned[rel] = entry

        return nil
    }

    err := filepath.WalkDir(folderPath, visit)
    return scanned, err
}