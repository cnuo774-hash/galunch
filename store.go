package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Game struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	Icon         string     `json:"icon,omitempty"`
	Artwork      string     `json:"artwork,omitempty"`
	ArtworkX     int        `json:"artworkX,omitempty"`
	ArtworkY     int        `json:"artworkY,omitempty"`
	LastLaunched *time.Time `json:"lastLaunched,omitempty"`
	PlaySeconds  int64      `json:"playSeconds"`
}

type libraryData struct {
	Games    []Game `json:"games"`
	WinePath string `json:"winePath,omitempty"`
}

func readLibrary(path string) (libraryData, error) {
	var data libraryData
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(contents, &data)
	return data, err
}

func writeLibrary(path string, data libraryData) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".library-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if err := json.NewEncoder(file).Encode(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
