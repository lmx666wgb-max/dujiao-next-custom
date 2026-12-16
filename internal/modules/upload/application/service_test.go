package application

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/modules/upload/contract"
)

type memoryStore struct {
	data []byte
}

func (s *memoryStore) Save(input contract.StoreInput) (string, error) {
	data, err := io.ReadAll(input.Source)
	if err != nil {
		return "", err
	}
	s.data = data
	return "/uploads/" + input.Scene + "/" + input.Year + "/" + input.Month + "/" + input.Filename, nil
}

func TestUploadServiceSaveFileAllowsArchiveForTelegramScene(t *testing.T) {
	policy := Policy{
		MaxSize:           10 * 1024 * 1024,
		AllowedTypes:      []string{"image/jpeg", "image/png"},
		AllowedExtensions: []string{".jpg", ".png"},
	}
	store := &memoryStore{}
	service := NewService(policy, store)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "demo.zip")
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	if _, err := part.Write([]byte("fake zip content")); err != nil {
		t.Fatalf("write form content failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer failed: %v", err)
	}

	reader := multipart.NewReader(&body, writer.Boundary())
	form, err := reader.ReadForm(1024 * 1024)
	if err != nil {
		t.Fatalf("read form failed: %v", err)
	}
	files := form.File["file"]
	if len(files) != 1 {
		t.Fatalf("expected one file, got %d", len(files))
	}

	result, err := service.SaveFileWithMeta(files[0], "telegram")
	if err != nil {
		t.Fatalf("save file failed: %v", err)
	}
	savedPath := result.URL
	if filepath.Ext(savedPath) != ".zip" {
		t.Fatalf("expected .zip saved path, got %s", savedPath)
	}
	if string(store.data) != "fake zip content" {
		t.Fatalf("stored content got %q", store.data)
	}
}

func TestUploadServiceSaveFileSVG(t *testing.T) {
	policy := Policy{
		MaxSize:           10 * 1024 * 1024,
		AllowedTypes:      []string{"image/jpeg", "image/png", "image/svg+xml"},
		AllowedExtensions: []string{".jpg", ".png", ".svg"},
	}
	store := &memoryStore{}
	svc := NewService(policy, store)

	safeSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="40" fill="red"/></svg>`

	t.Run("safe SVG upload succeeds", func(t *testing.T) {
		fh := createMultipartFile(t, "icon.svg", []byte(safeSVG))
		result, err := svc.SaveFileWithMeta(fh, "common")
		if err != nil {
			t.Fatalf("expected success, got error: %v", err)
		}
		path := result.URL
		if filepath.Ext(path) != ".svg" {
			t.Fatalf("expected .svg extension, got %s", path)
		}
		if string(store.data) != safeSVG {
			t.Fatalf("stored SVG mismatch: %q", store.data)
		}
	})

	t.Run("SVG with script tag is rejected", func(t *testing.T) {
		malicious := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
		fh := createMultipartFile(t, "bad.svg", []byte(malicious))
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil {
			t.Fatal("expected error for SVG with script tag")
		}
		if !strings.Contains(err.Error(), "<script>") {
			t.Fatalf("unexpected error message: %v", err)
		}
	})

	t.Run("SVG with event handler is rejected", func(t *testing.T) {
		malicious := `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><circle cx="50" cy="50" r="40"/></svg>`
		fh := createMultipartFile(t, "bad2.svg", []byte(malicious))
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil {
			t.Fatal("expected error for SVG with event handler")
		}
		if !strings.Contains(err.Error(), "onload") {
			t.Fatalf("unexpected error message: %v", err)
		}
	})

	t.Run("SVG with javascript protocol is rejected", func(t *testing.T) {
		malicious := `<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><circle cx="50" cy="50" r="40"/></a></svg>`
		fh := createMultipartFile(t, "bad3.svg", []byte(malicious))
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil {
			t.Fatal("expected error for SVG with javascript protocol")
		}
	})

	t.Run("SVG with foreignObject is rejected", func(t *testing.T) {
		malicious := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><body xmlns="http://www.w3.org/1999/xhtml"><div>hello</div></body></foreignObject></svg>`
		fh := createMultipartFile(t, "bad4.svg", []byte(malicious))
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil {
			t.Fatal("expected error for SVG with foreignObject")
		}
	})

	t.Run("SVG with XML declaration", func(t *testing.T) {
		xmlSVG := `<?xml version="1.0" encoding="UTF-8"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect width="100" height="100" fill="blue"/></svg>`
		fh := createMultipartFile(t, "xml.svg", []byte(xmlSVG))
		result, err := svc.SaveFileWithMeta(fh, "common")
		if err != nil {
			t.Fatalf("expected success, got error: %v", err)
		}
		path := result.URL
		if filepath.Ext(path) != ".svg" {
			t.Fatalf("expected .svg extension, got %s", path)
		}
	})
}

func TestIsSVGContent(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		expect bool
	}{
		{"svg tag", `<svg xmlns="http://www.w3.org/2000/svg"></svg>`, true},
		{"xml declaration", `<?xml version="1.0"?><svg></svg>`, true},
		{"not svg", `<html><body></body></html>`, false},
		{"plain text", `hello world`, false},
		{"empty", ``, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSVGContent([]byte(tt.input))
			if got != tt.expect {
				t.Errorf("isSVGContent(%q) = %v, want %v", tt.input, got, tt.expect)
			}
		})
	}
}

func TestValidateSVGSafety(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"safe svg", `<svg xmlns="http://www.w3.org/2000/svg"><circle cx="50" cy="50" r="40"/></svg>`, false},
		{"script tag", `<svg><script>alert(1)</script></svg>`, true},
		{"onclick", `<svg onclick="alert(1)"></svg>`, true},
		{"javascript href", `<svg><a href="javascript:void(0)"></a></svg>`, true},
		{"data uri html", `<svg><image href="data:text/html,<h1>hi</h1>"/></svg>`, true},
		{"foreignObject", `<svg><foreignObject></foreignObject></svg>`, true},
		{"onload tab before equals", "<svg xmlns=\"http://www.w3.org/2000/svg\" onload\t=\"alert(1)\"></svg>", true},
		{"onload newline before equals", "<svg onload\n=\"alert(1)\"></svg>", true},
		{"onload double space", `<svg onload  ="alert(1)"></svg>`, true},
		{"unlisted event attr onbegin", `<svg><set attributeName="x" onbegin="alert(1)"/></svg>`, true},
		{"entity encoded javascript", `<svg><a href="&#106;avascript:alert(1)"></a></svg>`, true},
		{"xlink href javascript", `<svg xmlns:xlink="http://www.w3.org/1999/xlink"><a xlink:href="javascript:alert(1)"></a></svg>`, true},
		{"xml-stylesheet pi", `<?xml-stylesheet href="http://evil/x.css"?><svg></svg>`, true},
		{"entity declaration", `<!DOCTYPE svg [<!ENTITY x "y">]><svg>&x;</svg>`, true},
		{"malformed xml", `<svg onload="alert(1)"`, true},
		{"safe with doctype and style", `<?xml version="1.0"?><!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd"><svg xmlns="http://www.w3.org/2000/svg"><style>.a{fill:red}</style><rect class="a" width="10" height="10"/></svg>`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSVGSafety([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSVGSafety() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type icoTestEntry struct {
	width  byte
	height byte
	data   []byte
}

// buildICO 构造一个结构合法的 ICO 文件（文件头 + 目录项 + 数据）。
func buildICO(entries []icoTestEntry) []byte {
	count := len(entries)
	out := make([]byte, 6)
	binary.LittleEndian.PutUint16(out[2:4], 1) // type=1 图标
	binary.LittleEndian.PutUint16(out[4:6], uint16(count))
	dirSize := count * 16
	dataOffset := uint32(6 + dirSize)
	payload := make([]byte, 0)
	for _, e := range entries {
		entry := make([]byte, 16)
		entry[0] = e.width
		entry[1] = e.height
		binary.LittleEndian.PutUint16(entry[4:6], 1)
		binary.LittleEndian.PutUint16(entry[6:8], 32)
		binary.LittleEndian.PutUint32(entry[8:12], uint32(len(e.data)))
		binary.LittleEndian.PutUint32(entry[12:16], dataOffset+uint32(len(payload)))
		out = append(out, entry...)
		payload = append(payload, e.data...)
	}
	return append(out, payload...)
}

func TestUploadServiceSaveFileICO(t *testing.T) {
	policy := Policy{
		MaxSize:           10 * 1024 * 1024,
		AllowedTypes:      []string{"image/jpeg", "image/png", "image/x-icon"},
		AllowedExtensions: []string{".jpg", ".png", ".ico"},
		MaxWidth:          4096,
		MaxHeight:         4096,
	}
	store := &memoryStore{}
	svc := NewService(policy, store)

	validICO := buildICO([]icoTestEntry{
		{width: 16, height: 16, data: []byte("small-icon-data")},
		{width: 0, height: 0, data: []byte("large-icon-data")}, // 0 表示 256
	})

	t.Run("multi-size ICO upload reports largest dimensions", func(t *testing.T) {
		fh := createMultipartFile(t, "favicon.ico", validICO)
		result, err := svc.SaveFileWithMeta(fh, "common")
		if err != nil {
			t.Fatalf("expected success, got error: %v", err)
		}
		if result.Width != 256 || result.Height != 256 {
			t.Fatalf("expected 256x256, got %dx%d", result.Width, result.Height)
		}
		if result.MimeType != "image/x-icon" {
			t.Fatalf("expected image/x-icon, got %q", result.MimeType)
		}
		if filepath.Ext(result.URL) != ".ico" {
			t.Fatalf("expected .ico extension, got %s", result.URL)
		}
	})

	t.Run("text renamed to ico is rejected", func(t *testing.T) {
		fh := createMultipartFile(t, "fake.ico", []byte("just some plain text content"))
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil {
			t.Fatal("expected error for disguised ico")
		}
		if !strings.Contains(err.Error(), "文件类型不被允许") {
			t.Fatalf("unexpected error message: %v", err)
		}
	})

	t.Run("cursor type is rejected", func(t *testing.T) {
		bad := append([]byte(nil), validICO...)
		binary.LittleEndian.PutUint16(bad[2:4], 2) // 2=光标，不接受
		fh := createMultipartFile(t, "cursor.ico", bad)
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil || !strings.Contains(err.Error(), "文件类型无效") {
			t.Fatalf("expected invalid type error, got %v", err)
		}
	})

	t.Run("out of range data offset is rejected", func(t *testing.T) {
		bad := append([]byte(nil), validICO...)
		// 第一项的数据偏移位于 6+12=18 字节处
		binary.LittleEndian.PutUint32(bad[18:22], 0xFFFFFF00)
		fh := createMultipartFile(t, "broken.ico", bad)
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil || !strings.Contains(err.Error(), "越界") {
			t.Fatalf("expected out of range error, got %v", err)
		}
	})

	t.Run("truncated header is rejected", func(t *testing.T) {
		fh := createMultipartFile(t, "short.ico", []byte{0, 0, 1, 0})
		_, err := svc.SaveFileWithMeta(fh, "common")
		if err == nil {
			t.Fatal("expected error for truncated ico")
		}
	})
}

func TestUploadServiceRejectsHEICWithFriendlyMessage(t *testing.T) {
	policy := Policy{
		MaxSize:           10 * 1024 * 1024,
		AllowedTypes:      []string{"image/jpeg", "image/png", "image/x-icon"},
		AllowedExtensions: []string{".jpg", ".png", ".ico"},
	}
	svc := NewService(policy, &memoryStore{})

	// ISO BMFF: 4 字节长度 + "ftyp" + "heic"
	heic := append([]byte{0, 0, 0, 24}, []byte("ftypheic")...)
	heic = append(heic, make([]byte, 16)...)

	fh := createMultipartFile(t, "IMG_0001.HEIC", heic)
	_, err := svc.SaveFileWithMeta(fh, "common")
	if err == nil {
		t.Fatal("expected error for HEIC upload")
	}
	if !strings.Contains(err.Error(), "HEIC 格式暂不支持") {
		t.Fatalf("unexpected error message: %v", err)
	}

	avif := append([]byte{0, 0, 0, 24}, []byte("ftypavif")...)
	avif = append(avif, make([]byte, 16)...)
	fh = createMultipartFile(t, "photo.avif", avif)
	_, err = svc.SaveFileWithMeta(fh, "common")
	if err == nil || !strings.Contains(err.Error(), "AVIF 格式暂不支持") {
		t.Fatalf("unexpected error message for AVIF: %v", err)
	}
}

// createMultipartFile 辅助函数：创建模拟的 multipart 文件
func createMultipartFile(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form content failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer failed: %v", err)
	}
	reader := multipart.NewReader(&body, writer.Boundary())
	form, err := reader.ReadForm(1024 * 1024)
	if err != nil {
		t.Fatalf("read form failed: %v", err)
	}
	files := form.File["file"]
	if len(files) != 1 {
		t.Fatalf("expected one file, got %d", len(files))
	}
	return files[0]
}

type countingStore struct {
	saves int
}

func (s *countingStore) Save(input contract.StoreInput) (string, error) {
	s.saves++
	_, _ = io.Copy(io.Discard, input.Source)
	return "/uploads/" + input.Scene + "/" + input.Year + "/" + input.Month + "/" + input.Filename, nil
}

type duplicateLookupStub struct {
	existing string
}

func (s *duplicateLookupStub) FindByContentHash(_ context.Context, _ string) (string, error) {
	return s.existing, nil
}

func TestUploadServiceGeneratesThumbnailAndDeduplicatesByHash(t *testing.T) {
	policy := Policy{
		MaxSize:           10 * 1024 * 1024,
		AllowedTypes:      []string{"image/png"},
		AllowedExtensions: []string{".png"},
		MaxWidth:          4096,
		MaxHeight:         4096,
	}
	store := &countingStore{}
	svc := NewService(policy, store)
	img := image.NewRGBA(image.Rect(0, 0, 900, 450))
	for y := 0; y < 450; y++ {
		for x := 0; x < 900; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 30, G: 150, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	result, err := svc.SaveFileWithMeta(createMultipartFile(t, "demo.png", buf.Bytes()), "common")
	if err != nil {
		t.Fatalf("upload png: %v", err)
	}
	if result.ThumbURL == "" || !strings.HasSuffix(result.ThumbURL, ".thumb.jpg") {
		t.Fatalf("expected thumb url, got %q", result.ThumbURL)
	}
	if store.saves != 2 {
		t.Fatalf("expected original + thumb saved, got %d", store.saves)
	}
	if result.ContentHash == "" || result.Duplicate {
		t.Fatalf("unexpected hash/duplicate flags: %+v", result)
	}

	// 相同图片再次上传：命中已有素材 URL，不再写盘。
	svc.SetDuplicateLookup(&duplicateLookupStub{existing: result.URL})
	second, err := svc.SaveFileWithMeta(createMultipartFile(t, "copy.png", buf.Bytes()), "common")
	if err != nil {
		t.Fatalf("upload duplicate: %v", err)
	}
	if second.URL != result.URL || !second.Duplicate {
		t.Fatalf("expected duplicate reuse, got %+v", second)
	}
	if store.saves != 2 {
		t.Fatalf("duplicate should not save new file, saves=%d", store.saves)
	}
}

func TestUploadServiceReadsJPEGEXIFOrientationForDimensions(t *testing.T) {
	policy := Policy{
		MaxSize:           10 * 1024 * 1024,
		AllowedTypes:      []string{"image/jpeg"},
		AllowedExtensions: []string{".jpg"},
		MaxWidth:          4096,
		MaxHeight:         4096,
	}
	store := &countingStore{}
	svc := NewService(policy, store)

	img := image.NewRGBA(image.Rect(0, 0, 300, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 300; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 120, G: 80, B: 200, A: 255})
		}
	}
	var base bytes.Buffer
	if err := jpeg.Encode(&base, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	raw := base.Bytes()
	tiff := make([]byte, 8+2+12+4)
	copy(tiff[:2], "II")
	binary.LittleEndian.PutUint16(tiff[2:4], 42)
	binary.LittleEndian.PutUint32(tiff[4:8], 8)
	binary.LittleEndian.PutUint16(tiff[8:10], 1)
	entry := tiff[10:22]
	binary.LittleEndian.PutUint16(entry[0:2], 0x0112)
	binary.LittleEndian.PutUint16(entry[2:4], 3)
	binary.LittleEndian.PutUint32(entry[4:8], 1)
	binary.LittleEndian.PutUint16(entry[8:10], 6)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := make([]byte, 4+len(payload))
	segment[0], segment[1] = 0xFF, 0xE1
	binary.BigEndian.PutUint16(segment[2:4], uint16(2+len(payload)))
	copy(segment[4:], payload)
	withExif := append(append(append([]byte{}, raw[:2]...), segment...), raw[2:]...)

	result, err := svc.SaveFileWithMeta(createMultipartFile(t, "portrait.jpg", withExif), "common")
	if err != nil {
		t.Fatalf("upload exif jpeg: %v", err)
	}
	if result.Width != 120 || result.Height != 300 {
		t.Fatalf("oriented dimensions = %dx%d, want 120x300", result.Width, result.Height)
	}
}
