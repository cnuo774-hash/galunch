package main

import (
	"bytes"
	"crypto/rand"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestArtworkLifecycle(t *testing.T) {
	app := newApp()
	app.path = filepath.Join(t.TempDir(), "library.json")
	id := rand.Text()
	app.data.Games = []Game{{ID: id, Name: "Test", PlaySeconds: 317}}
	if err := os.Mkdir(app.artworkDir(), 0700); err != nil {
		t.Fatal(err)
	}
	var original bytes.Buffer
	if err := jpeg.Encode(&original, image.NewRGBA(image.Rect(0, 0, 32, 16)), nil); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(app.artworkDir(), id+".jpg")
	if err := os.WriteFile(file, original.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	checkImage := func(name string, want []byte) {
		t.Helper()
		w := httptest.NewRecorder()
		app.serveArtwork(w, httptest.NewRequest(http.MethodGet, "/artwork/"+name, nil))
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), want) {
			t.Fatalf("invalid image for %s (status %d)", name, w.Code)
		}
	}
	data, err := prepareArtwork(t.Context(), file)
	if err != nil {
		t.Fatal(err)
	}
	custom := "custom-" + rand.Text() + ".jpg"
	app.preview = artworkPreview{custom, data}
	checkImage(custom, data)
	if err := app.EditGame(id, "Test", "", custom, 13, -8); err != nil {
		t.Fatal(err)
	}
	reopened := newApp()
	reopened.path = app.path
	reopened.data, err = readLibrary(app.path)
	if err != nil {
		t.Fatal(err)
	}
	app = reopened
	lib, err := app.GetLibrary()
	if err != nil || len(lib.Games) != 1 {
		t.Fatalf("reopening library: %v", err)
	}
	game := lib.Games[0]
	if game.Artwork != custom || game.DefaultArtwork != id+".jpg" || game.ArtworkX != 13 || game.ArtworkY != -8 || game.PlaySeconds != 317 {
		t.Fatal("game data changed on reload")
	}
	checkImage(custom, data)
	if err := app.EditGame(id, "Test", "", "../library.json", 0, 0); err == nil {
		t.Fatal("accepted a file outside the artwork directory")
	}
	if err := app.EditGame(id, "Test", "", "", 0, 0); err != nil {
		t.Fatal(err)
	}
	checkImage(id+".jpg", original.Bytes())
	if app.availableArtwork(custom) != "" || app.data.Games[0].Artwork != "" {
		t.Fatal("custom artwork was not reset")
	}
}
