package main

import (
	"os"
	"path/filepath"
)

// listDir reads one directory. os.ReadDir gets the entry type from the
// directory read itself, so there is no stat per file. Size and mtime come
// later through a batched stat request, only for entries the frontend needs.
func listDir(path string) (ListResult, *APIError) {
	clean, pathErr := expandPath(path)
	if pathErr != nil {
		return ListResult{}, pathErr
	}

	entries, err := os.ReadDir(clean)
	if err != nil {
		return ListResult{}, apiError(errReadFailed, msgCouldNotOpenFolder)
	}

	result := ListResult{Path: clean, Entries: make([]Entry, 0, len(entries))}
	for _, entry := range entries {
		result.Entries = append(result.Entries, Entry{
			Name: entry.Name(),
			Path: filepath.Join(clean, entry.Name()),
			Kind: kindOf(entry),
		})
	}
	return result, nil
}
