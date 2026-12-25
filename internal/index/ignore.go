package index

import (
	"strings"
)

func Ignore(entry string) bool {
	for _, filename := range strings.Split(entry, "/") {
		if filename == ".DS_Store" || filename == ".git" || filename == ".p2p-sync" {
			return true
		}
		if strings.HasSuffix(filename, ".tmp") {
			return true
		}
	}
	return false
}
