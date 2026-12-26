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

        // read file info
        info, err := d.Info()
        if err != nil {
            return err
        }

        // open the file to hash it
        file, err := os.Open(path)
        if err != nil {
            return err
        }
        defer file.Close()

        hasher := sha256.New()
        _, err = io.Copy(hasher, file)
        if err != nil {
            return err
        }
        hash := hasher.Sum(nil) // read the hashed bytes

        // fmt.Println(" ", rel, info.Size(), info.ModTime())
        // fmt.Printf(" %x\n", hash)

        scanned[rel] = Entry{
            Size:    info.Size(),
            ModTime: info.ModTime(),
            Hash:    fmt.Sprintf("%x", hash), // convert to readable hex
        }
        return nil
    }

    err := filepath.WalkDir(folderPath, visit)
    return scanned, err
}