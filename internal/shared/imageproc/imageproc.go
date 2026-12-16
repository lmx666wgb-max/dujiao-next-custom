// Package imageproc 提供上传图片的轻量图像处理能力：读取 EXIF 方向与生成 480px 缩略图。
package imageproc

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/gif"
	_ "image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// ThumbnailMaxEdge 缩略图最长边像素。
	ThumbnailMaxEdge = 480
	// ThumbnailSuffix 缩略图文件名后缀：原图 uuid.png -> uuid.thumb.jpg。
	ThumbnailSuffix = ".thumb.jpg"
)

// JPEGOrientation 从 JPEG 流中读取 EXIF Orientation（1-8），读不到或格式不支持时返回 1。
func JPEGOrientation(r io.Reader) int {
	br := bufio.NewReader(r)
	var soi [2]byte
	if _, err := io.ReadFull(br, soi[:]); err != nil || soi[0] != 0xFF || soi[1] != 0xD8 {
		return 1
	}
	for {
		b, err := br.ReadByte()
		if err != nil {
			return 1
		}
		if b != 0xFF {
			continue
		}
		marker := b
		for marker == 0xFF {
			marker, err = br.ReadByte()
			if err != nil {
				return 1
			}
		}
		if marker == 0x00 {
			continue
		}
		if marker == 0xD9 || marker == 0xDA {
			return 1
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}
		var lengthBytes [2]byte
		if _, err := io.ReadFull(br, lengthBytes[:]); err != nil {
			return 1
		}
		length := int(binary.BigEndian.Uint16(lengthBytes[:]))
		if length < 2 {
			return 1
		}
		payload := make([]byte, length-2)
		if _, err := io.ReadFull(br, payload); err != nil {
			return 1
		}
		if marker == 0xE1 && len(payload) >= 6 && string(payload[:6]) == "Exif\x00\x00" {
			if orientation := parseTIFFOrientation(payload[6:]); orientation >= 1 && orientation <= 8 {
				return orientation
			}
			return 1
		}
	}
}

// OrientationSwapsDimensions 判断 EXIF Orientation 是否交换宽高（5-8）。
func OrientationSwapsDimensions(orientation int) bool {
	return orientation >= 5 && orientation <= 8
}

func parseTIFFOrientation(data []byte) int {
	if len(data) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	if order.Uint16(data[2:4]) != 42 {
		return 1
	}
	ifdOffset := int(order.Uint32(data[4:8]))
	if ifdOffset < 8 || ifdOffset+2 > len(data) {
		return 1
	}
	count := int(order.Uint16(data[ifdOffset : ifdOffset+2]))
	pos := ifdOffset + 2
	for i := 0; i < count; i++ {
		if pos+12 > len(data) {
			return 1
		}
		entry := data[pos : pos+12]
		pos += 12
		tag := order.Uint16(entry[0:2])
		if tag != 0x0112 {
			continue
		}
		typ := order.Uint16(entry[2:4])
		valueCount := order.Uint32(entry[4:8])
		if typ != 3 || valueCount < 1 {
			return 1
		}
		value := int(order.Uint16(entry[8:10]))
		if value < 1 || value > 8 {
			return 1
		}
		return value
	}
	return 1
}

// MakeThumbnailJPEG 将任意受支持格式的图片缩放为最长边不超过 maxEdge 的 JPEG（白底，保留透明区域的可见性）。
func MakeThumbnailJPEG(data []byte, maxEdge int) ([]byte, error) {
	if maxEdge <= 0 {
		maxEdge = ThumbnailMaxEdge
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	bounds := src.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, errors.New("image has empty bounds")
	}
	dstW, dstH := srcW, srcH
	if srcW > maxEdge || srcH > maxEdge {
		if srcW >= srcH {
			dstW = maxEdge
			dstH = int(float64(srcH)*float64(maxEdge)/float64(srcW) + 0.5)
		} else {
			dstH = maxEdge
			dstW = int(float64(srcW)*float64(maxEdge)/float64(srcH) + 0.5)
		}
	}
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	// JPEG 不支持透明，用白色打底避免透明 PNG 变成黑块。
	for y := 0; y < dstH; y++ {
		for x := 0; x < dstW; x++ {
			dst.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, xdraw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// ThumbnailDiskPath 将公开 URL 路径（/uploads/...）映射为缩略图在磁盘上的路径。
func ThumbnailDiskPath(uploadDir, urlPath string) (string, string, error) {
	clean := filepath.ToSlash(strings.TrimSpace(urlPath))
	if !strings.HasPrefix(clean, "/uploads/") {
		return "", "", errors.New("not an uploads path")
	}
	rel := strings.TrimPrefix(clean, "/uploads/")
	if rel == "" || strings.Contains(rel, "..") || filepath.IsAbs(rel) {
		return "", "", errors.New("invalid uploads path")
	}
	ext := strings.ToLower(filepath.Ext(rel))
	if ext == ".ico" || ext == ".svg" {
		return "", "", errors.New("format has no generated thumbnail")
	}
	base := strings.TrimSuffix(rel, ext)
	thumbRel := base + ThumbnailSuffix
	return filepath.Join(uploadDir, filepath.FromSlash(thumbRel)), filepath.Join(uploadDir, filepath.FromSlash(rel)), nil
}

// EnsureThumbnail 确保指定原图地址对应的 .thumb.jpg 存在；不存在时按需生成。
// 只会读取上传目录内同名的原图文件，不访问目录外路径。
func EnsureThumbnail(uploadDir, originalURLPath string) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		return "", errors.New("upload dir is empty")
	}
	thumbPath, originalPath, err := ThumbnailDiskPath(uploadDir, originalURLPath)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(thumbPath); err == nil && !info.IsDir() {
		return thumbPath, nil
	}
	data, err := os.ReadFile(originalPath)
	if err != nil {
		return "", err
	}
	return writeThumbnail(thumbPath, data)
}

// EnsureThumbnailFromThumbURL 处理浏览器请求 /uploads/.../uuid.thumb.jpg 的场景：
// 缩略图不存在时按同目录同主文件名的原图按需生成，兼容升级前上传的旧图。
func EnsureThumbnailFromThumbURL(uploadDir, thumbURLPath string) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		return "", errors.New("upload dir is empty")
	}
	clean := filepath.ToSlash(strings.TrimSpace(thumbURLPath))
	if !strings.HasPrefix(clean, "/uploads/") || !strings.HasSuffix(clean, ThumbnailSuffix) {
		return "", errors.New("not a thumbnail path")
	}
	rel := strings.TrimPrefix(clean, "/uploads/")
	if rel == "" || strings.Contains(rel, "..") {
		return "", errors.New("invalid thumbnail path")
	}
	thumbPath := filepath.Join(uploadDir, filepath.FromSlash(rel))
	if info, err := os.Stat(thumbPath); err == nil && !info.IsDir() {
		return thumbPath, nil
	}
	baseRel := strings.TrimSuffix(rel, ThumbnailSuffix)
	dir := filepath.Dir(baseRel)
	baseName := filepath.Base(baseRel)
	searchDir := filepath.Join(uploadDir, filepath.FromSlash(dir))
	matches, err := filepath.Glob(filepath.Join(searchDir, baseName+".*"))
	if err != nil || len(matches) == 0 {
		if err != nil {
			return "", err
		}
		return "", fs.ErrNotExist
	}
	for _, candidate := range matches {
		info, statErr := os.Stat(candidate)
		if statErr != nil || info.IsDir() || strings.HasSuffix(strings.ToLower(candidate), ThumbnailSuffix) {
			continue
		}
		data, readErr := os.ReadFile(candidate)
		if readErr != nil {
			continue
		}
		return writeThumbnail(thumbPath, data)
	}
	return "", fs.ErrNotExist
}

func writeThumbnail(thumbPath string, data []byte) (string, error) {
	thumb, err := MakeThumbnailJPEG(data, ThumbnailMaxEdge)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(thumbPath), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(thumbPath), ".thumb-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(thumb); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := os.Rename(tmpName, thumbPath); err != nil {
		_ = os.Remove(tmpName)
		if info, statErr := os.Stat(thumbPath); statErr == nil && !info.IsDir() {
			return thumbPath, nil
		}
		return "", err
	}
	return thumbPath, nil
}