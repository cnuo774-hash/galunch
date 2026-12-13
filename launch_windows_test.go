package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A copy of this test binary stands in for a game. It receives no flags,
// writes beside the selected EXE, and stays alive long enough to count time.
func TestMain(m *testing.M) {
	if os.Getenv("GALUNCH_TEST_CHILD") == "1" {
		if len(os.Args) != 1 || os.WriteFile("started.txt", []byte("ready"), 0600) != nil {
			os.Exit(2)
		}
		time.Sleep(1100 * time.Millisecond)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestNativeLaunch(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "游戏 & Test")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "游戏 主程序.EXE")
	if err := os.WriteFile(path, bin, 0700); err != nil {
		t.Fatal(err)
	}
	if expandPath(`"`+path+`"`) != path || !samePath(path, strings.ToLower(path)) {
		t.Fatal("Explorer path handling failed")
	}
	app := newApp()
	app.path = filepath.Join(root, "library.json")
	app.data.WinePath = filepath.Join(root, "unavailable-wine")
	result, err := app.importGames([]string{path, strings.ToLower(path)})
	if err != nil || result.Added != 1 || result.Duplicates != 1 {
		t.Fatalf("import: %+v, %v", result, err)
	}
	t.Setenv("GALUNCH_TEST_CHILD", "1")
	id := app.data.Games[0].ID
	if warning, err := app.LaunchGame(id); err != nil || warning != "" {
		t.Fatalf("launch: %v %s", err, warning)
	}
	if _, err := app.LaunchGame(id); err == nil {
		t.Fatal("duplicate launch accepted")
	}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		lib, err := app.GetLibrary()
		if err != nil || !lib.Windows || lib.FoundWine != "" {
			t.Fatalf("Windows library unavailable: %v", err)
		}
		if lib.Games[0].StartedAt == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("game did not finish")
		}
	}
	if !regularFile(filepath.Join(dir, "started.txt")) {
		t.Fatal("game did not start in its own directory")
	}
	data, err := readLibrary(app.path)
	if err != nil || data.Games[0].PlaySeconds < 1 || data.Games[0].LastLaunched == nil {
		t.Fatalf("session was not saved: %v", err)
	}
}
