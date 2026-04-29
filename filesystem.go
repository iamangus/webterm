package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time"`
}

type FileSystem struct {
	root     string
	rootOnce sync.Once
}

func NewFileSystem(username string) *FileSystem {
	homeDir := filepath.Join("/home", username)
	fs := &FileSystem{root: homeDir}
	fs.rootOnce.Do(func() {
		os.MkdirAll(homeDir, 0755)
		settingsDir := filepath.Join(homeDir, ".webterm")
		os.MkdirAll(settingsDir, 0755)
	})
	return fs
}

func (fs *FileSystem) Root() string {
	return fs.root
}

func (fs *FileSystem) resolvePath(relPath string) (string, error) {
	clean := filepath.Clean("/" + relPath)
	abs := filepath.Join(fs.root, clean)
	if !strings.HasPrefix(abs, fs.root) {
		return "", fmt.Errorf("path escapes home directory")
	}
	return abs, nil
}

func (fs *FileSystem) ListDir(relPath string) ([]FileEntry, error) {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}

	var result []FileEntry
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") && e.Name() != ".webterm" {
			continue
		}

		info, err := e.Info()
		if err != nil {
			continue
		}

		rel, _ := filepath.Rel(fs.root, filepath.Join(abs, e.Name()))
		if rel == "." {
			rel = ""
		}

		result = append(result, FileEntry{
			Name:    e.Name(),
			Path:    "/" + rel,
			IsDir:   e.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format("Jan 02 15:04"),
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].IsDir != result[j].IsDir {
			return result[i].IsDir
		}
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})

	return result, nil
}

func (fs *FileSystem) ReadFile(relPath string) (string, error) {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (fs *FileSystem) WriteFile(relPath string, content string) error {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return err
	}

	return os.WriteFile(abs, []byte(content), 0644)
}

func (fs *FileSystem) CreateDir(relPath string) error {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return err
	}

	return os.MkdirAll(abs, 0755)
}

func (fs *FileSystem) Delete(relPath string) error {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return err
	}

	return os.RemoveAll(abs)
}

func (fs *FileSystem) Rename(oldPath, newPath string) error {
	absOld, err := fs.resolvePath(oldPath)
	if err != nil {
		return err
	}
	absNew, err := fs.resolvePath(newPath)
	if err != nil {
		return err
	}

	return os.Rename(absOld, absNew)
}

func (fs *FileSystem) Stat(relPath string) (*FileEntry, error) {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}

	rel, _ := filepath.Rel(fs.root, abs)
	if rel == "." {
		rel = ""
	}

	return &FileEntry{
		Name:    info.Name(),
		Path:    "/" + rel,
		IsDir:   info.IsDir(),
		Size:    info.Size(),
		ModTime: info.ModTime().Format("Jan 02 15:04"),
	}, nil
}

func (fs *FileSystem) Exists(relPath string) bool {
	abs, err := fs.resolvePath(relPath)
	if err != nil {
		return false
	}
	_, err = os.Stat(abs)
	return err == nil
}
