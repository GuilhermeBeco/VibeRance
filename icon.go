package main

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
)

// loadIcon finds icon.jpg next to the running executable (falling back to the
// working directory) and loads it as a Fyne resource. Returns the resource
// and the path, or (nil, "") when the file is missing or unreadable.
func loadIcon() (fyne.Resource, string) {
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "icon.jpg"))
	}
	candidates = append(candidates, "icon.jpg")

	for _, p := range candidates {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		res, err := storage.LoadResourceFromURI(storage.NewFileURI(p))
		if err != nil {
			continue
		}
		return res, p
	}
	return nil, ""
}
