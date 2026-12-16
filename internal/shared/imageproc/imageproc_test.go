package imageproc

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

func buildEXIFJPEG(t *testing.T, orientation uint16) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 200, G: 50, B: 20, A: 255})
		}
	}
	var base bytes.Buffer
	if err := jpeg.Encode(&base, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatalf("encode base jpeg: %v", err)
	}
	raw := base.Bytes()
	// TIFF little-endian：II + 42 + IFD0 偏移 8 + 1 个条目（Orientation）。
	tiff := make([]byte, 8+2+12+4)
	copy(tiff[:2], "II")
	binary.LittleEndian.PutUint16(tiff[2:4], 42)
	binary.LittleEndian.PutUint32(tiff[4:8], 8)
	binary.LittleEndian.PutUint16(tiff[8:10], 1)
	entry := tiff[10:22]
	binary.LittleEndian.PutUint16(entry[0:2], 0x0112)
	binary.LittleEndian.PutUint16(entry[2:4], 3)
	binary.LittleEndian.PutUint32(entry[4:8], 1)
	binary.LittleEndian.PutUint16(entry[8:10], orientation)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := make([]byte, 4+len(payload))
	segment[0], segment[1] = 0xFF, 0xE1
	binary.BigEndian.PutUint16(segment[2:4], uint16(2+len(payload)))
	copy(segment[4:], payload)

	out := make([]byte, 0, len(raw)+len(segment))
	out = append(out, raw[:2]...)
	out = append(out, segment...)
	out = append(out, raw[2:]...)
	return out
}

func TestJPEGOrientationAndSwap(t *testing.T) {
	jpeg6 := buildEXIFJPEG(t, 6)
	if got := JPEGOrientation(bytes.NewReader(jpeg6)); got != 6 {
		t.Fatalf("orientation = %d, want 6", got)
	}
	if !OrientationSwapsDimensions(6) || OrientationSwapsDimensions(1) {
		t.Fatal("orientation swap rule mismatch")
	}
	if got := JPEGOrientation(bytes.NewReader([]byte{0xFF, 0xD8, 0xFF, 0xD9})); got != 1 {
		t.Fatalf("no exif orientation = %d, want 1", got)
	}
}

func TestMakeThumbnailJPEGResizesTo480(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1000, 500))
	for y := 0; y < 500; y++ {
		for x := 0; x < 1000; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x % 255), G: 120, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	thumb, err := MakeThumbnailJPEG(buf.Bytes(), ThumbnailMaxEdge)
	if err != nil {
		t.Fatalf("make thumbnail: %v", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(thumb))
	if err != nil {
		t.Fatalf("decode thumbnail config: %v", err)
	}
	if format != "jpeg" || cfg.Width != 480 || cfg.Height != 240 {
		t.Fatalf("thumbnail = %s %dx%d, want jpeg 480x240", format, cfg.Width, cfg.Height)
	}
}

func TestEnsureThumbnailFromThumbURLOnDemand(t *testing.T) {
	dir := t.TempDir()
	relDir := filepath.Join(dir, "common", "2026", "12")
	if err := os.MkdirAll(relDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	src := image.NewRGBA(image.Rect(0, 0, 120, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 10, G: 200, B: 30, A: 255})
		}
	}
	originalPath := filepath.Join(relDir, "abc.png")
	file, err := os.Create(originalPath)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := png.Encode(file, src); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	_ = file.Close()

	thumbPath, err := EnsureThumbnailFromThumbURL(dir, "/uploads/common/2026/12/abc.thumb.jpg")
	if err != nil {
		t.Fatalf("ensure thumbnail: %v", err)
	}
	if _, err := os.Stat(filepath.Join(relDir, "abc.thumb.jpg")); err != nil {
		t.Fatalf("expected generated thumbnail file: %v", err)
	}
	if filepath.Base(thumbPath) != "abc.thumb.jpg" {
		t.Fatalf("unexpected thumb path %s", thumbPath)
	}
}