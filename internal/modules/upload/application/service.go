package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/dujiao-next/internal/modules/upload/contract"
	"github.com/dujiao-next/internal/shared/imageproc"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/google/uuid"
)

var allowedUploadScenes = map[string]struct{}{
	"product":  {},
	"post":     {},
	"banner":   {},
	"editor":   {},
	"common":   {},
	"category": {},
	"telegram": {},
	"reseller": {},
}

// Service 文件上传服务。
type Service struct {
	policy    Policy
	store     contract.Store
	duplicate contract.DuplicateLookup
}

// Policy 定义文件上传校验策略。
type Policy struct {
	MaxSize           int64
	AllowedTypes      []string
	AllowedExtensions []string
	MaxWidth          int
	MaxHeight         int
}

func newUploadValidationError(format string, args ...interface{}) error {
	return &contract.ValidationError{Message: fmt.Sprintf(format, args...)}
}

// NewService 创建文件上传服务实例。
func NewService(policy Policy, store contract.Store) *Service {
	if store == nil {
		panic("upload service: store is nil")
	}
	return &Service{policy: policy, store: store}
}

// SetDuplicateLookup 注入按内容哈希查重能力（由素材库实现）。
func (s *Service) SetDuplicateLookup(lookup contract.DuplicateLookup) {
	s.duplicate = lookup
}

// SaveFileWithMeta 保存上传的文件并返回完整元数据
func (s *Service) SaveFileWithMeta(file *multipart.FileHeader, scene string) (*contract.Result, error) {
	return s.SaveFileWithMetaContext(context.Background(), file, scene)
}

// SaveFileWithMetaContext 保存上传文件；支持按内容哈希命中已有图片直接复用地址。
func (s *Service) SaveFileWithMetaContext(ctx context.Context, file *multipart.FileHeader, scene string) (*contract.Result, error) {
	normalizedScene := normalizeUploadScene(scene)

	// 验证文件大小
	if file.Size > s.policy.MaxSize {
		return nil, newUploadValidationError("文件大小超过限制（最大 %d MB）", s.policy.MaxSize/1024/1024)
	}

	// 验证文件类型
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 读取文件头部识别 MIME 类型
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if _, err := src.Seek(0, 0); err != nil { // 重置文件读取位置
		return nil, err
	}

	if normalizedScene != "telegram" {
		// HEIC/AVIF 是手机默认拍照格式，标准库无法解码，先于扩展名/类型校验给出可理解的提示
		if label, ok := detectUnsupportedImageFormat(buffer); ok {
			return nil, newUploadValidationError("%s 格式暂不支持，请先转换为 JPG 或 PNG", label)
		}
	}

	// 获取文件扩展名
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if normalizedScene != "telegram" && len(s.policy.AllowedExtensions) > 0 {
		if ext == "" || !isAllowedExtension(ext, s.policy.AllowedExtensions) {
			return nil, newUploadValidationError("文件扩展名不被允许: %s", ext)
		}
	}

	contentType := http.DetectContentType(buffer)
	// http.DetectContentType 无法识别 SVG，需根据扩展名和内容特征补充判断
	if ext == ".svg" && isSVGContent(buffer) {
		contentType = "image/svg+xml"
	}
	// ICO 文件头被标准库识别为 image/x-icon，统一成一种类型，避免不同平台 MIME 别名不一致
	if ext == ".ico" && (contentType == "image/x-icon" || contentType == "image/vnd.microsoft.icon") {
		contentType = "image/x-icon"
	}
	if normalizedScene != "telegram" && len(s.policy.AllowedTypes) > 0 {
		allowed := false
		for _, t := range s.policy.AllowedTypes {
			if strings.EqualFold(contentType, t) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, newUploadValidationError("文件类型不被允许: %s", contentType)
		}
	}

	var imgWidth, imgHeight int
	if strings.HasPrefix(contentType, "image/") && contentType != "image/svg+xml" {
		if _, err := src.Seek(0, 0); err != nil {
			return nil, err
		}
		width, height, err := decodeImageDimensions(src, contentType)
		if err != nil {
			return nil, newUploadValidationError("%s", err.Error())
		}
		imgWidth = width
		imgHeight = height
		if s.policy.MaxWidth > 0 && width > s.policy.MaxWidth {
			return nil, newUploadValidationError("图片宽度超过限制（最大 %d）", s.policy.MaxWidth)
		}
		if s.policy.MaxHeight > 0 && height > s.policy.MaxHeight {
			return nil, newUploadValidationError("图片高度超过限制（最大 %d）", s.policy.MaxHeight)
		}
	}

	// SVG 安全检查：禁止嵌入脚本和外部引用
	if contentType == "image/svg+xml" {
		if _, err := src.Seek(0, 0); err != nil {
			return nil, err
		}
		svgData, err := io.ReadAll(src)
		if err != nil {
			return nil, err
		}
		if err := validateSVGSafety(svgData); err != nil {
			return nil, newUploadValidationError("%s", err.Error())
		}
		if _, err := src.Seek(0, 0); err != nil {
			return nil, err
		}
	}

	if _, err := src.Seek(0, 0); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}

	// P2-5 按内容哈希去重：同一张图重复上传直接返回已有地址，不再占用磁盘。
	sum := sha256.Sum256(data)
	contentHash := hex.EncodeToString(sum[:])
	if s.duplicate != nil {
		existingURL, lookupErr := s.duplicate.FindByContentHash(ctx, contentHash)
		if lookupErr != nil {
			return nil, lookupErr
		}
		if existingURL != "" {
			return &contract.Result{
				URL:         existingURL,
				Filename:    file.Filename,
				MimeType:    contentType,
				Size:        file.Size,
				Width:       imgWidth,
				Height:      imgHeight,
				ContentHash: contentHash,
				Duplicate:   true,
			}, nil
		}
	}

	// 生成唯一文件名
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	now := time.Now()
	year := now.Format("2006")
	month := now.Format("01")
	storedURL, err := s.store.Save(contract.StoreInput{
		Source:   bytes.NewReader(data),
		Scene:    normalizedScene,
		Year:     year,
		Month:    month,
		Filename: filename,
	})
	if err != nil {
		return nil, err
	}

	// P2-1 保存时额外生成 480px JPEG 缩略图（uuid.thumb.jpg），失败不影响原图上传。
	thumbURL := ""
	if supportsGeneratedThumbnail(contentType) {
		if thumb, thumbErr := imageproc.MakeThumbnailJPEG(data, imageproc.ThumbnailMaxEdge); thumbErr == nil && len(thumb) > 0 {
			thumbFilename := strings.TrimSuffix(filename, ext) + imageproc.ThumbnailSuffix
			if savedThumbURL, saveThumbErr := s.store.Save(contract.StoreInput{
				Source:   bytes.NewReader(thumb),
				Scene:    normalizedScene,
				Year:     year,
				Month:    month,
				Filename: thumbFilename,
			}); saveThumbErr == nil {
				thumbURL = savedThumbURL
			}
		}
	}

	return &contract.Result{
		URL:         storedURL,
		ThumbURL:    thumbURL,
		ContentHash: contentHash,
		Filename:    file.Filename,
		MimeType:    contentType,
		Size:        file.Size,
		Width:       imgWidth,
		Height:      imgHeight,
	}, nil
}

func supportsGeneratedThumbnail(contentType string) bool {
	switch strings.ToLower(contentType) {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}

func normalizeUploadScene(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return "common"
	}
	if _, ok := allowedUploadScenes[value]; ok {
		return value
	}
	return "common"
}

func isAllowedExtension(ext string, allowed []string) bool {
	for _, allowedExt := range allowed {
		normalized := strings.ToLower(strings.TrimSpace(allowedExt))
		if normalized == "" {
			continue
		}
		if !strings.HasPrefix(normalized, ".") {
			normalized = "." + normalized
		}
		if strings.EqualFold(ext, normalized) {
			return true
		}
	}
	return false
}

func decodeImageDimensions(src io.ReadSeeker, contentType string) (int, int, error) {
	if strings.EqualFold(contentType, "image/webp") {
		width, height, err := decodeWebPDimensions(src)
		if err != nil {
			return 0, 0, fmt.Errorf("无法解析 WebP 图片: %w", err)
		}
		return width, height, nil
	}
	if strings.EqualFold(contentType, "image/x-icon") || strings.EqualFold(contentType, "image/vnd.microsoft.icon") {
		return decodeICODimensions(src)
	}

	if _, err := src.Seek(0, 0); err != nil {
		return 0, 0, err
	}
	cfg, format, err := image.DecodeConfig(src)
	if err != nil {
		return 0, 0, fmt.Errorf("无法解析图片: %w", err)
	}
	width, height := cfg.Width, cfg.Height
	// P1-2：手机竖拍 JPEG 常带 EXIF Orientation=6/8，像素宽高存入数据库前按显示方向交换。
	if format == "jpeg" || strings.EqualFold(contentType, "image/jpeg") {
		if _, err := src.Seek(0, 0); err == nil && imageproc.OrientationSwapsDimensions(imageproc.JPEGOrientation(src)) {
			width, height = height, width
		}
	}
	return width, height, nil
}

// decodeICODimensions 解析 ICO 文件并返回其中最大的宽高。
// ICO 没有单一的宽高字段：文件头后是一组 16 字节目录项，每个目录项对应一个尺寸
// （常见 16/32/48/256），宽高字节为 0 表示 256。这里取所有目录项中的最大值。
func decodeICODimensions(src io.ReadSeeker) (int, int, error) {
	if _, err := src.Seek(0, 0); err != nil {
		return 0, 0, err
	}
	header := make([]byte, 6)
	if _, err := io.ReadFull(src, header); err != nil {
		return 0, 0, fmt.Errorf("无法解析 ICO 图片: 文件头不完整")
	}
	reserved := binary.LittleEndian.Uint16(header[0:2])
	iconType := binary.LittleEndian.Uint16(header[2:4])
	count := int(binary.LittleEndian.Uint16(header[4:6]))
	if reserved != 0 || iconType != 1 {
		return 0, 0, fmt.Errorf("无法解析 ICO 图片: 文件类型无效")
	}
	if count < 1 || count > 256 {
		return 0, 0, fmt.Errorf("无法解析 ICO 图片: 图片数量无效")
	}

	size, err := src.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, 0, err
	}
	if _, err := src.Seek(6, io.SeekStart); err != nil {
		return 0, 0, err
	}

	maxWidth, maxHeight := 0, 0
	entry := make([]byte, 16)
	for i := 0; i < count; i++ {
		if _, err := io.ReadFull(src, entry); err != nil {
			return 0, 0, fmt.Errorf("无法解析 ICO 图片: 目录不完整")
		}
		width := int(entry[0])
		height := int(entry[1])
		if width == 0 {
			width = 256
		}
		if height == 0 {
			height = 256
		}
		dataSize := int64(binary.LittleEndian.Uint32(entry[8:12]))
		dataOffset := int64(binary.LittleEndian.Uint32(entry[12:16]))
		if dataSize <= 0 || dataOffset < int64(6+count*16) || dataOffset+dataSize > size {
			return 0, 0, fmt.Errorf("无法解析 ICO 图片: 目录项数据越界")
		}
		if width > maxWidth {
			maxWidth = width
		}
		if height > maxHeight {
			maxHeight = height
		}
	}
	if maxWidth == 0 || maxHeight == 0 {
		return 0, 0, fmt.Errorf("无法解析 ICO 图片: 尺寸无效")
	}
	return maxWidth, maxHeight, nil
}

// detectUnsupportedImageFormat 识别当前不支持但手机上常见的图片格式（HEIC/HEIF/AVIF），
// 返回给用户看的格式名。这类文件都是 ISO BMFF 容器：偏移 4 字节为 "ftyp"，随后是品牌标识。
func detectUnsupportedImageFormat(buf []byte) (string, bool) {
	if len(buf) < 12 || string(buf[4:8]) != "ftyp" {
		return "", false
	}
	switch string(buf[8:12]) {
	case "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs", "mif1", "msf1":
		return "HEIC", true
	case "avif", "avis":
		return "AVIF", true
	}
	return "", false
}

// isSVGContent 通过文件内容判断是否为 SVG
func isSVGContent(buf []byte) bool {
	content := strings.TrimSpace(string(buf))
	// SVG 文件通常以 XML 声明或 <svg 标签开头
	return strings.HasPrefix(content, "<?xml") ||
		strings.HasPrefix(content, "<svg") ||
		strings.Contains(content, "<svg")
}

// validateSVGSafety 用 XML 解析器逐 token 检查 SVG，禁止脚本、事件属性、危险元素与协议。
// 用解析器而非字符串匹配：`onload<Tab>=`、换行、实体编码等写法在浏览器里都会生效，正则黑名单无法穷举。
func validateSVGSafety(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true // 浏览器把 SVG 当 XML 解析，格式错误同样拒绝，二者行为一致
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("SVG 文件解析失败: %v", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if name == "script" {
				return fmt.Errorf("SVG 文件不允许包含 <script> 标签")
			}
			if name == "foreignobject" {
				return fmt.Errorf("SVG 文件不允许包含 <foreignObject> 元素")
			}
			for _, attr := range t.Attr {
				aname := strings.ToLower(attr.Name.Local)
				if strings.HasPrefix(aname, "on") {
					return fmt.Errorf("SVG 文件不允许包含事件处理属性: %s", aname)
				}
				val := strings.ToLower(strings.TrimSpace(attr.Value))
				val = strings.Map(func(r rune) rune { // 去掉控制/空白字符，浏览器解析 URL 时会忽略它们
					if r <= ' ' {
						return -1
					}
					return r
				}, val)
				if strings.HasPrefix(val, "javascript:") {
					return fmt.Errorf("SVG 文件不允许包含 javascript: 协议")
				}
				if strings.HasPrefix(val, "data:text/html") || strings.HasPrefix(val, "data:application") || strings.HasPrefix(val, "data:image/svg") {
					return fmt.Errorf("SVG 文件不允许包含危险的 data: URI")
				}
			}
		case xml.ProcInst:
			if strings.ToLower(t.Target) != "xml" {
				return fmt.Errorf("SVG 文件不允许包含处理指令: %s", t.Target)
			}
		case xml.Directive:
			if strings.Contains(strings.ToLower(string(t)), "<!entity") {
				return fmt.Errorf("SVG 文件不允许声明实体")
			}
		}
	}
}

func decodeWebPDimensions(src io.ReadSeeker) (int, int, error) {
	if _, err := src.Seek(0, 0); err != nil {
		return 0, 0, err
	}

	header := make([]byte, 12)
	if _, err := io.ReadFull(src, header); err != nil {
		return 0, 0, err
	}
	if string(header[0:4]) != "RIFF" || string(header[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("无效的 WebP 文件头")
	}

	for {
		chunkHeader := make([]byte, 8)
		if _, err := io.ReadFull(src, chunkHeader); err != nil {
			return 0, 0, err
		}
		chunkType := string(chunkHeader[0:4])
		chunkSize := int(binary.LittleEndian.Uint32(chunkHeader[4:8]))
		if chunkSize < 0 {
			return 0, 0, fmt.Errorf("无效的 WebP chunk")
		}

		data := make([]byte, chunkSize)
		if _, err := io.ReadFull(src, data); err != nil {
			return 0, 0, err
		}

		if chunkType == "VP8X" {
			if len(data) < 10 {
				return 0, 0, fmt.Errorf("VP8X chunk 长度不足")
			}
			width := 1 + int(data[4]) + int(data[5])<<8 + int(data[6])<<16
			height := 1 + int(data[7]) + int(data[8])<<8 + int(data[9])<<16
			return width, height, nil
		}
		if chunkType == "VP8 " {
			if len(data) < 10 {
				return 0, 0, fmt.Errorf("VP8 chunk 长度不足")
			}
			width := int(binary.LittleEndian.Uint16(data[6:8]) & 0x3FFF)
			height := int(binary.LittleEndian.Uint16(data[8:10]) & 0x3FFF)
			return width, height, nil
		}
		if chunkType == "VP8L" {
			if len(data) < 5 {
				return 0, 0, fmt.Errorf("VP8L chunk 长度不足")
			}
			if data[0] != 0x2f {
				return 0, 0, fmt.Errorf("VP8L 签名无效")
			}
			bits := binary.LittleEndian.Uint32(data[1:5])
			width := int(bits&0x3FFF) + 1
			height := int((bits>>14)&0x3FFF) + 1
			return width, height, nil
		}

		if chunkSize%2 == 1 {
			if _, err := src.Seek(1, io.SeekCurrent); err != nil {
				return 0, 0, err
			}
		}
	}
}
