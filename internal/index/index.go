package index

import (
    "encoding/json"
    "os"
    "path/filepath"
    "slices"
)

func Diff(oldMap, newMap map[string]Entry) ([]string, []string, []string) {
    var created, modified, deleted []string
    for rel, entry := range newMap {
        if _, ok := oldMap[rel]; !ok {
            created = append(created, rel)
        } else if oldMap[rel].Hash != entry.Hash {
            modified = append(modified, rel)
        }
    }

    for rel, _ := range oldMap {
        if _, ok := newMap[rel]; !ok {
            deleted = append(deleted, rel)
        }
    }
    slices.Sort(created)
    slices.Sort(modified)
    slices.Sort(deleted)

    return created, modified, deleted
}

func Save(folder string, filesMap map[string]Entry) error {
    dir := filepath.Join(folder, ".p2p-sync")
    file := filepath.Join(dir, "index.json")

    // make path
    err := os.MkdirAll(dir, 0755)
    if err != nil {
        return err
    }
    data, err := json.MarshalIndent(filesMap, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(file, data, 0644)
}

func Load(folder string) (map[string]Entry, error) {
    file := filepath.Join(folder, ".p2p-sync", "index.json")

    data, err := os.ReadFile(file)
    if err != nil {
        return nil, err
    }

    var filesMap (map[string]Entry)
    err = json.Unmarshal(data, &filesMap)

    return filesMap, err
}