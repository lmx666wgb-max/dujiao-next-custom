package application

import (
	"context"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dujiao-next/internal/modules/content/contract"
	"github.com/dujiao-next/internal/modules/content/domain"
	"github.com/dujiao-next/internal/shared/imageproc"
)

// UploadResult 是 Media 用例记录上传元数据所需的最小输入。
type UploadResult struct {
	URL         string
	ThumbURL    string
	ContentHash string
	Filename    string
	MimeType    string
	Size        int64
	Width       int
	Height      int
}

// MediaListQuery 描述素材列表查询。
type MediaListQuery struct {
	Scene    string
	Search   string
	Page     int
	PageSize int
}

// MediaDeleteMode 控制素材删除行为。
// delete：默认删除，被引用时返回占用并中止；remove：仅从素材库移除，保留磁盘文件；purge：彻底删除（删记录和文件）。
type MediaDeleteMode string

const (
	MediaDeleteModeDefault MediaDeleteMode = "delete"
	MediaDeleteModeRemove  MediaDeleteMode = "remove"
	MediaDeleteModePurge   MediaDeleteMode = "purge"
)

// MediaUsageError 表示素材仍被业务数据引用，未执行删除。
type MediaDeleteInUse struct {
	ID    uint                      `json:"id"`
	Name  string                    `json:"name"`
	Path  string                    `json:"path"`
	Usage contract.MediaUsageSummary `json:"usage"`
}

// MediaDeleteOutcome 是删除接口的结构化结果。
type MediaDeleteOutcome struct {
	Deleted     bool               `json:"deleted"`
	Purged      bool               `json:"purged"`
	InUse       *MediaDeleteInUse  `json:"in_use,omitempty"`
	InUseItems  []MediaDeleteInUse `json:"in_use_items,omitempty"`
	SuccessCount int               `json:"success_count,omitempty"`
	FailedIDs   []uint             `json:"failed_ids,omitempty"`
}

// MediaOrphanFile 是磁盘上没有素材记录对应（或缩略图无原图）的文件。
type MediaOrphanFile struct {
	Path    string    `json:"path"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
}

// MediaOrphanScanResult 是孤儿文件扫描结果。
type MediaOrphanScanResult struct {
	OrphanCount  int               `json:"orphan_count"`
	OrphanSize   int64             `json:"orphan_size"`
	MissingCount int               `json:"missing_count"`
	Orphans      []MediaOrphanFile `json:"orphans"`
	Missing      []string          `json:"missing"`
}

// MediaCleanupResult 是清理执行结果。
type MediaCleanupResult struct {
	RemovedCount int      `json:"removed_count"`
	RemovedSize  int64    `json:"removed_size"`
	Failed       []string `json:"failed,omitempty"`
}

// MediaService 实现素材元数据和本地文件清理用例。
type MediaService struct {
	store  contract.MediaStore
	files  contract.FileStore
	logger contract.WarningLogger
}

// NewMediaService 创建素材用例服务。
func NewMediaService(store contract.MediaStore, files contract.FileStore, logger contract.WarningLogger) *MediaService {
	return &MediaService{store: store, files: files, logger: logger}
}

// List 获取素材列表。
func (s *MediaService) List(ctx context.Context, query MediaListQuery) ([]domain.Media, int64, error) {
	return s.store.List(ctx, contract.MediaQuery{
		Page:     query.Page,
		PageSize: query.PageSize,
		Scene:    query.Scene,
		Search:   query.Search,
	})
}

// RecordMedia 记录上传后的素材元数据，并按路径去重。
func (s *MediaService) RecordMedia(ctx context.Context, result UploadResult, scene string) (*domain.Media, error) {
	existing, err := s.store.GetByPath(ctx, result.URL)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	media := &domain.Media{
		Name:        filenameWithoutExtension(result.Filename),
		Filename:    result.Filename,
		Path:        result.URL,
		ThumbPath:   result.ThumbURL,
		ContentHash: result.ContentHash,
		MimeType:    result.MimeType,
		Size:        result.Size,
		Scene:       scene,
		Width:       result.Width,
		Height:      result.Height,
	}
	if err := s.store.Create(ctx, media); err != nil {
		return nil, err
	}
	return media, nil
}

// RecordLocalFile 将已存在的本地文件记录到素材库。
func (s *MediaService) RecordLocalFile(ctx context.Context, localPath, scene string) {
	existing, _ := s.store.GetByPath(ctx, localPath)
	if existing != nil {
		return
	}

	diskPath := strings.TrimPrefix(localPath, "/")
	fileInfo, err := s.files.Stat(diskPath)
	if err != nil {
		return
	}

	filename := filepath.Base(localPath)
	mimeType := s.detectMIMEType(diskPath)
	width, height := s.detectImageDimensions(diskPath, mimeType)
	media := &domain.Media{
		Name:     filenameWithoutExtension(filename),
		Filename: filename,
		Path:     localPath,
		MimeType: mimeType,
		Size:     fileInfo.Size(),
		Scene:    scene,
		Width:    width,
		Height:   height,
	}
	if err := s.store.Create(ctx, media); err != nil {
		s.warn("media_record_local_file_failed", "path", localPath, "error", err)
	}
}

// Rename 重命名素材。
func (s *MediaService) Rename(ctx context.Context, id uint, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return contract.ErrMediaNameEmpty
	}
	media, err := s.store.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if media == nil {
		return contract.ErrMediaNotFound
	}
	media.Name = name
	return s.store.Update(ctx, media)
}

// FindByContentHash 实现上传模块的查重端口：命中时返回已有素材 URL。
func (s *MediaService) FindByContentHash(ctx context.Context, hash string) (string, error) {
	lookup, ok := s.store.(contract.MediaLookupStore)
	if !ok {
		return "", nil
	}
	media, err := lookup.FindByContentHash(ctx, hash)
	if err != nil || media == nil {
		return "", err
	}
	return media.Path, nil
}

// FindReferences 返回指定路径被业务数据引用的情况；存储未提供引用检查能力时返回空结果。
func (s *MediaService) FindReferences(ctx context.Context, path string) (contract.MediaUsageSummary, error) {
	refStore, ok := s.store.(contract.MediaReferenceStore)
	if !ok {
		return contract.MediaUsageSummary{Items: []contract.MediaUsageItem{}}, nil
	}
	return refStore.FindReferences(ctx, path)
}

// Delete 先软删除元数据，再 best-effort 删除物理文件（兼容旧调用，对应彻底删除）。
func (s *MediaService) Delete(ctx context.Context, id uint) error {
	media, err := s.store.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if media == nil {
		return contract.ErrMediaNotFound
	}
	s.purgeMedia(ctx, media)
	return nil
}

// DeleteWithMode 按模式删除单张素材：
//   - delete（默认）：被业务引用时返回摘要且不删除；未引用时彻底删除；
//   - remove：仅移出素材库（软删除记录，保留磁盘文件）；
//   - purge：彻底删除（记录与磁盘文件都清理，包括缩略图）。
func (s *MediaService) DeleteWithMode(ctx context.Context, id uint, mode MediaDeleteMode) (MediaDeleteOutcome, error) {
	if mode == "" {
		mode = MediaDeleteModeDefault
	}
	media, err := s.store.GetByID(ctx, id)
	if err != nil {
		return MediaDeleteOutcome{}, err
	}
	if media == nil {
		return MediaDeleteOutcome{}, contract.ErrMediaNotFound
	}

	switch mode {
	case MediaDeleteModeRemove:
		if err := s.store.Delete(ctx, id); err != nil {
			return MediaDeleteOutcome{}, err
		}
		return MediaDeleteOutcome{Deleted: true, Purged: false}, nil
	case MediaDeleteModePurge:
		if err := s.purgeMedia(ctx, media); err != nil {
			return MediaDeleteOutcome{}, err
		}
		return MediaDeleteOutcome{Deleted: true, Purged: true}, nil
	case MediaDeleteModeDefault:
		usage, err := s.FindReferences(ctx, media.Path)
		if err != nil {
			return MediaDeleteOutcome{}, err
		}
		if usage.Total > 0 {
			return MediaDeleteOutcome{
				Deleted: false,
				InUse: &MediaDeleteInUse{
					ID:    media.ID,
					Name:  media.Name,
					Path:  media.Path,
					Usage: usage,
				},
			}, nil
		}
		if err := s.purgeMedia(ctx, media); err != nil {
			return MediaDeleteOutcome{}, err
		}
		return MediaDeleteOutcome{Deleted: true, Purged: true}, nil
	default:
		return MediaDeleteOutcome{}, errors.New("invalid media delete mode")
	}
}

func (s *MediaService) purgeMedia(ctx context.Context, media *domain.Media) error {
	if err := s.store.Delete(ctx, media.ID); err != nil {
		return err
	}
	s.removeDiskFile(media.ID, media.Path)
	if strings.TrimSpace(media.ThumbPath) != "" {
		s.removeDiskFile(media.ID, media.ThumbPath)
	}
	return nil
}

func (s *MediaService) removeDiskFile(id uint, urlPath string) {
	if strings.TrimSpace(urlPath) == "" {
		return
	}
	diskPath := strings.TrimPrefix(urlPath, "/")
	if err := s.files.Remove(diskPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.warn("media_delete_file_failed", "id", id, "path", diskPath, "error", err)
	}
}

// BatchDelete 批量彻底删除素材（兼容旧调用）。
func (s *MediaService) BatchDelete(ctx context.Context, ids []uint) (int, []uint) {
	outcome := s.BatchDeleteWithMode(ctx, ids, MediaDeleteModePurge)
	return outcome.SuccessCount, outcome.FailedIDs
}

// BatchDeleteWithMode 批量按模式删除：
// 默认模式先整体检查引用，只要有一张在用就整批不删并返回占用清单，由后台选择“仅移出素材库”或“彻底删除”。
func (s *MediaService) BatchDeleteWithMode(ctx context.Context, ids []uint, mode MediaDeleteMode) MediaDeleteOutcome {
	if mode == "" {
		mode = MediaDeleteModeDefault
	}
	if mode == MediaDeleteModeDefault {
		inUse := make([]MediaDeleteInUse, 0)
		for _, id := range ids {
			media, err := s.store.GetByID(ctx, id)
			if err != nil || media == nil {
				continue
			}
			usage, err := s.FindReferences(ctx, media.Path)
			if err != nil {
				continue
			}
			if usage.Total > 0 {
				inUse = append(inUse, MediaDeleteInUse{ID: media.ID, Name: media.Name, Path: media.Path, Usage: usage})
			}
		}
		if len(inUse) > 0 {
			return MediaDeleteOutcome{Deleted: false, InUseItems: inUse}
		}
	}

	outcome := MediaDeleteOutcome{Deleted: false, FailedIDs: make([]uint, 0)}
	for _, id := range ids {
		media, err := s.store.GetByID(ctx, id)
		if err != nil || media == nil {
			outcome.FailedIDs = append(outcome.FailedIDs, id)
			continue
		}
		switch mode {
		case MediaDeleteModeRemove:
			if err := s.store.Delete(ctx, id); err != nil {
				outcome.FailedIDs = append(outcome.FailedIDs, id)
				continue
			}
			outcome.SuccessCount++
			outcome.Purged = false
		case MediaDeleteModePurge:
			if err := s.purgeMedia(ctx, media); err != nil {
				outcome.FailedIDs = append(outcome.FailedIDs, id)
				continue
			}
			outcome.SuccessCount++
			outcome.Purged = true
		case MediaDeleteModeDefault:
			usage, err := s.FindReferences(ctx, media.Path)
			if err != nil || usage.Total > 0 {
				outcome.FailedIDs = append(outcome.FailedIDs, id)
				continue
			}
			if err := s.purgeMedia(ctx, media); err != nil {
				outcome.FailedIDs = append(outcome.FailedIDs, id)
				continue
			}
			outcome.SuccessCount++
			outcome.Purged = true
		}
	}
	outcome.Deleted = outcome.SuccessCount > 0
	return outcome
}

// ScanOrphans 对比素材表记录（含已移出素材库的记录）与上传目录文件，列出无主文件。
func (s *MediaService) ScanOrphans(ctx context.Context) (MediaOrphanScanResult, error) {
	result := MediaOrphanScanResult{
		Orphans: make([]MediaOrphanFile, 0),
		Missing: make([]string, 0),
	}
	lookup, ok := s.store.(contract.MediaLookupStore)
	if !ok {
		return result, nil
	}
	allPaths, err := lookup.ListAllPaths(ctx)
	if err != nil {
		return result, err
	}
	knownRel := make(map[string]struct{}, len(allPaths))
	knownBase := make(map[string]struct{}, len(allPaths))
	knownMediaPaths := make([]string, 0, len(allPaths))
	for _, p := range allPaths {
		rel, ok := uploadRelativePath(p)
		if !ok {
			continue
		}
		knownRel[rel] = struct{}{}
		knownBase[strings.TrimSuffix(rel, filepath.Ext(rel))] = struct{}{}
		knownMediaPaths = append(knownMediaPaths, p)
	}
	// 缺失文件检查：数据库有记录但磁盘找不到原图。
	sort.Strings(knownMediaPaths)
	for _, p := range knownMediaPaths {
		diskPath := strings.TrimPrefix(p, "/")
		if _, err := s.files.Stat(diskPath); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				result.MissingCount++
				if len(result.Missing) < 200 {
					result.Missing = append(result.Missing, p)
				}
			}
		}
	}

	walkErr := s.files.WalkFiles(func(relativePath string, size int64, modTime time.Time) error {
		rel := strings.TrimPrefix(filepath.ToSlash(relativePath), "/")
		if strings.HasSuffix(rel, imageproc.ThumbnailSuffix) {
			base := strings.TrimSuffix(rel, imageproc.ThumbnailSuffix)
			if _, owned := knownBase[base]; owned {
				return nil
			}
		} else if _, owned := knownRel[rel]; owned {
			return nil
		}
		result.OrphanCount++
		result.OrphanSize += size
		result.Orphans = append(result.Orphans, MediaOrphanFile{
			Path:    "/uploads/" + rel,
			Size:    size,
			ModTime: modTime,
		})
		return nil
	})
	if walkErr != nil {
		return result, walkErr
	}
	sort.Slice(result.Orphans, func(i, j int) bool { return result.Orphans[i].Path < result.Orphans[j].Path })
	return result, nil
}

// CleanupOrphans 清理扫描到的无主文件；minAge>0 时只删除修改时间早于该时长之前的文件，避免误删刚上传尚未入库的文件。
func (s *MediaService) CleanupOrphans(ctx context.Context, minAge time.Duration) (MediaCleanupResult, error) {
	scan, err := s.ScanOrphans(ctx)
	if err != nil {
		return MediaCleanupResult{}, err
	}
	cutoff := time.Now().Add(-minAge)
	cleaned := MediaCleanupResult{Failed: make([]string, 0)}
	for _, orphan := range scan.Orphans {
		if minAge > 0 && orphan.ModTime.After(cutoff) {
			continue
		}
		diskPath := strings.TrimPrefix(orphan.Path, "/")
		if err := s.files.Remove(diskPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			cleaned.Failed = append(cleaned.Failed, orphan.Path)
			continue
		}
		cleaned.RemovedCount++
		cleaned.RemovedSize += orphan.Size
	}
	return cleaned, nil
}

func uploadRelativePath(mediaPath string) (string, bool) {
	clean := filepath.ToSlash(strings.TrimSpace(mediaPath))
	if strings.HasPrefix(clean, "/uploads/") {
		rel := strings.TrimPrefix(clean, "/uploads/")
		if rel != "" && !strings.Contains(rel, "..") {
			return rel, true
		}
	}
	return "", false
}

func (s *MediaService) detectMIMEType(path string) string {
	mimeType := "application/octet-stream"
	file, err := s.files.Open(path)
	if err != nil {
		return mimeType
	}
	defer file.Close()

	buffer := make([]byte, 512)
	if count, _ := file.Read(buffer); count > 0 {
		return http.DetectContentType(buffer[:count])
	}
	return mimeType
}

func (s *MediaService) detectImageDimensions(path, mimeType string) (int, int) {
	if !strings.HasPrefix(mimeType, "image/") || mimeType == "image/svg+xml" {
		return 0, 0
	}
	file, err := s.files.Open(path)
	if err != nil {
		return 0, 0
	}
	config, format, err := image.DecodeConfig(file)
	_ = file.Close()
	if err != nil {
		return 0, 0
	}
	width, height := config.Width, config.Height
	if format == "jpeg" || strings.EqualFold(mimeType, "image/jpeg") {
		if exifFile, openErr := s.files.Open(path); openErr == nil {
			if imageproc.OrientationSwapsDimensions(imageproc.JPEGOrientation(exifFile)) {
				width, height = height, width
			}
			_ = exifFile.Close()
		}
	}
	return width, height
}

func (s *MediaService) warn(message string, keysAndValues ...interface{}) {
	if s.logger != nil {
		s.logger.Warnw(message, keysAndValues...)
	}
}

func filenameWithoutExtension(filename string) string {
	if index := strings.LastIndex(filename, "."); index > 0 {
		return filename[:index]
	}
	return filename
}