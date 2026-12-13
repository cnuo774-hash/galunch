package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableArtwork(t *testing.T) {
	file := filepath.Join(t.TempDir(), "插画.png")
	var input bytes.Buffer
	if err := png.Encode(&input, image.NewRGBA(image.Rect(0, 0, 3200, 80))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, input.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := convertArtwork(file)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 2560 || cfg.Height != 64 {
		t.Fatalf("unexpected preview: %+v, %v", cfg, err)
	}
}

func TestBitmapIcons(t *testing.T) {
	for _, tc := range []struct {
		depth  uint16
		pixels []byte
		alpha  uint8
	}{
		{1, []byte{0, 0, 0, 0, 3, 2, 1, 0, 128, 0, 0, 0, 0, 0, 0, 0}, 255},
		{24, []byte{3, 2, 1, 0, 0, 0, 0, 0}, 255},
		{32, []byte{3, 2, 1, 140}, 140},
		{32, []byte{3, 2, 1, 0, 128, 0, 0, 0}, 0},
	} {
		header := make([]byte, 40)
		header[0], header[4], header[8], header[12] = 40, 1, 2, 1
		binary.LittleEndian.PutUint16(header[14:], tc.depth)
		frame := append(header, tc.pixels...)
		img, err := png.Decode(bytes.NewReader(decodeBitmapIcon(frame)))
		if err != nil {
			t.Fatal(err)
		}
		pixel := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
		if pixel.A != tc.alpha || (pixel.A != 0 && (pixel.R != 1 || pixel.G != 2 || pixel.B != 3)) {
			t.Fatalf("%d-bit icon yielded %+v", tc.depth, pixel)
		}
		if decodeBitmapIcon(frame[:41]) != nil {
			t.Fatal("truncated icon accepted")
		}
	}
}
