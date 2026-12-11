package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"mouse/internal/model"
)

const fileName = "templates.json"

type File struct {
	path string
}

func New() (*File, error) {
	dir, err := dataDir()
	if err != nil {
		return nil, err
	}
	return &File{path: filepath.Join(dir, fileName)}, nil
}

func (f *File) Path() string { return f.path }

func (f *File) Load() ([]model.Template, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var items []model.Template
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Normalize()
	}
	return items, nil
}

func (f *File) Save(items []model.Template) error {
	if items == nil {
		items = []model.Template{}
	}
	for i := range items {
		items[i].Normalize()
		items[i].Region = model.Region{} // persist only Targets going forward
		items[i].IntervalSec = 0
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.path, data, 0o644)
}

func dataDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return os.Getwd()
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return filepath.Dir(exe), nil
	}
	dir := filepath.Dir(exe)
	// go run puts the binary under a temp go-build folder; keep JSON in cwd instead.
	if strings.Contains(strings.ToLower(dir), "go-build") {
		return os.Getwd()
	}
	return dir, nil
}
