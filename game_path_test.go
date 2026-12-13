package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestChangeGamePath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	app := newApp()
	app.path = filepath.Join(dir, "library.json")
	played := time.Now().Truncate(time.Second)
	old := Game{
		ID: "original", Name: "我的游戏", Path: filepath.Join(dir, "moved.exe"), Icon: "old",
		Artwork: "custom.jpg", ArtworkX: 8, ArtworkY: -3, LastLaunched: &played, PlaySeconds: 3250,
	}
	other := Game{ID: "other", Name: "另一个游戏", Path: filepath.Join(dir, "other.exe")}
	if err := app.save(libraryData{Games: []Game{old, other}, WinePath: "/usr/local/bin/wine"}); err != nil {
		t.Fatal(err)
	}
	if app.GamePathAvailable(old.ID) {
		t.Fatal("missing executable reported as available")
	}
	edit := func(path string) error {
		return app.EditGame(old.ID, old.Name, path, old.Artwork, old.ArtworkX, old.ArtworkY)
	}
	if err := edit(old.Path); err != nil {
		t.Fatal("unchanged path should not block editing", err)
	}
	moved := filepath.Join(dir, "游戏 新版.EXE")
	for _, path := range []string{moved, other.Path, filepath.Join(dir, "wrong.txt")} {
		if err := os.WriteFile(path, []byte("no icon"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(dir, "alias.exe")
	// Creating Windows symlinks can require Developer Mode or elevated rights.
	link := os.Symlink
	if nativeWindows {
		link = os.Link
	}
	if err := link(other.Path, alias); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", filepath.Join(dir, "absent.exe"), filepath.Join(dir, "wrong.txt"), other.Path, alias} {
		if err := edit(path); err == nil || app.data.Games[0] != old {
			t.Fatalf("invalid path accepted or game changed for %q", path)
		}
	}
	if err := edit("~/游戏 新版.EXE"); err != nil {
		t.Fatal(err)
	}
	stored, err := readLibrary(app.path)
	if err != nil {
		t.Fatal(err)
	}
	game := stored.Games[0]
	resolved, err := filepath.EvalSymlinks(moved)
	if err != nil || game.Path != resolved || !app.GamePathAvailable(old.ID) || game.Icon != "" {
		t.Fatal("new path or icon was not saved")
	}
	if len(stored.Games) != 2 || stored.Games[1] != other || stored.WinePath != "/usr/local/bin/wine" ||
		game.ID != old.ID || game.Name != old.Name || game.Artwork != old.Artwork ||
		game.ArtworkX != old.ArtworkX || game.ArtworkY != old.ArtworkY ||
		game.PlaySeconds != old.PlaySeconds || !played.Equal(*game.LastLaunched) {
		t.Fatal("changing the path altered unrelated library data")
	}
}
