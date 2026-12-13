package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tc-hib/winres"
)

const iconPrefix = "data:image/png;base64,"

// Older versions could cache a solid black square when ImageIO misread an ICO.
func blankCachedIcon(icon string) bool {
	encoded, ok := strings.CutPrefix(icon, iconPrefix)
	if !ok || len(encoded) > 8192 {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 256 || cfg.Height > 256 {
		return false
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return false
	}
	for y := range cfg.Height {
		for x := range cfg.Width {
			r, g, b, a := img.At(x, y).RGBA()
			if r|g|b != 0 || a != 0xffff {
				return false
			}
		}
	}
	return true
}

func exeIcon(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	resources, err := winres.LoadFromEXE(file)
	if err != nil {
		return ""
	}

	var result string
	resources.WalkType(winres.RT_GROUP_ICON, func(id winres.Identifier, lang uint16, _ []byte) bool {
		icon, err := resources.GetIconTranslation(id, lang)
		if err != nil {
			return true
		}
		var ico bytes.Buffer
		if err := icon.SaveICO(&ico); err != nil {
			return true
		}
		entry, frame := largestIconFrame(ico.Bytes())
		if frame == nil {
			return true
		}
		if config, err := png.DecodeConfig(bytes.NewReader(frame)); err == nil && config.Width <= 256 && config.Height <= 256 {
			result = iconPrefix + base64.StdEncoding.EncodeToString(frame)
		} else if converted := convertIconFrame(entry, frame); len(converted) > 0 {
			result = iconPrefix + base64.StdEncoding.EncodeToString(converted)
		}
		if blankCachedIcon(result) {
			result = ""
		}
		return result == ""
	})
	return result
}

func largestIconFrame(ico []byte) (entry, frame []byte) {
	if len(ico) < 6 {
		return nil, nil
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	headerSize := 6 + count*16
	if headerSize > len(ico) {
		return nil, nil
	}
	best := 0
	for pos := 6; pos < headerSize; pos += 16 {
		item := ico[pos : pos+16]
		size := int(binary.LittleEndian.Uint32(item[8:12]))
		offset := int(binary.LittleEndian.Uint32(item[12:16]))
		if offset < headerSize || offset > len(ico) || size <= 0 || size > len(ico)-offset {
			continue
		}
		width, height := (int(item[0])+255)%256+1, (int(item[1])+255)%256+1
		depth := int(binary.LittleEndian.Uint16(item[6:8]))
		score := width*height*64 + min(depth, 32)
		if score > best {
			best, entry, frame = score, item, ico[offset:offset+size]
		}
	}
	return entry, frame
}

// ICO bitmap frames contain bottom-up rows, followed by a 1-bit AND mask.
// Both arrays use DWORD-aligned rows. A 32-bit frame may carry its own alpha.
func decodeBitmapIcon(frame []byte) []byte {
	le := binary.LittleEndian
	if len(frame) < 40 || le.Uint32(frame) != 40 || le.Uint32(frame[16:]) != 0 {
		return nil
	}
	w, fullHeight := int(le.Uint32(frame[4:])), int(le.Uint32(frame[8:]))
	if w < 1 || w > 256 || fullHeight < 2 || fullHeight > 512 || fullHeight%2 != 0 {
		return nil
	}
	h, depth := fullHeight/2, int(le.Uint16(frame[14:]))
	colors := 0
	switch depth {
	case 1, 4, 8:
		colors = int(le.Uint32(frame[32:]))
		if colors == 0 {
			colors = 1 << depth
		}
		if colors > 1<<depth {
			return nil
		}
	case 24, 32:
	default:
		return nil
	}
	offset := 40 + colors*4
	stride, maskStride := (w*depth+31)/32*4, (w+31)/32*4
	if len(frame) < offset+stride*h {
		return nil
	}
	palette := frame[40:offset]
	bitmap, mask := frame[offset:offset+stride*h], frame[offset+stride*h:]
	hasAlpha := false
	if depth == 32 {
		for i := 3; i < len(bitmap); i += 4 {
			if bitmap[i] != 0 {
				hasAlpha = true
				break
			}
		}
	}
	if !hasAlpha && len(mask) < maskStride*h {
		return nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			if !hasAlpha && mask[y*maskStride+x/8]&(0x80>>(x%8)) != 0 {
				continue
			}
			i := y*stride + x*depth/8
			pixel := bitmap[i:]
			if colors > 0 {
				shift := 8 - depth - (x*depth)%8
				index := int(pixel[0]>>shift) & (1<<depth - 1)
				if index >= colors {
					return nil
				}
				pixel = palette[4*index:]
			}
			alpha := uint8(255)
			if hasAlpha {
				alpha = pixel[3]
			}
			img.SetNRGBA(x, h-1-y, color.NRGBA{R: pixel[2], G: pixel[1], B: pixel[0], A: alpha})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

func convertIconFrame(entry, frame []byte) []byte {
	if data := decodeBitmapIcon(frame); data != nil || nativeWindows {
		return data
	}
	// ImageIO via macOS sips decodes legacy bitmap icons with their transparency mask.
	dir, err := os.MkdirTemp("", "galunch-icon-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "icon.ico"), filepath.Join(dir, "icon.png")
	ico := make([]byte, 22, 22+len(frame))
	ico[2], ico[4] = 1, 1
	copy(ico[6:], entry)
	binary.LittleEndian.PutUint32(ico[18:22], 22)
	ico = append(ico, frame...)
	if err := os.WriteFile(input, ico, 0600); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "/usr/bin/sips", "-s", "format", "png", "-Z", "256", input, "--out", output).Run(); err != nil {
		return nil
	}
	contents, _ := os.ReadFile(output)
	return contents
}
