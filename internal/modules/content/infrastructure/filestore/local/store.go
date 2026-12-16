package local

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dujiao-next/internal/modules/content/contract"
)

// Store 使用配置的上传根目录（默认 uploads）读写本地文件。
type Store struct {
	root string
}

var _ contract.FileStore = Store{}

// New 创建本地文件适配器；可传入 upload.dir，默认 uploads。
func New(roots ...string) Store {
	root := "uploads"
	if len(roots) > 0 && strings.TrimSpace(roots[0]) != "" {
		root = roots[0]
	}
	return Store{root: root}
}

func (s Store) rootDir() string {
	if strings.TrimSpace(s.root) == "" {
		return "uploads"
	}
	return s.root
}

// resolve 将媒体 URL 对应的文件名（/uploads/... 或 uploads/...）映射到配置根目录下。
func (s Store) resolve(name string) string {
	clean := filepath.ToSlash(strings.TrimSpace(name))
	clean = strings.TrimPrefix(clean, "/")
	clean = strings.TrimPrefix(clean, "uploads/")
	if clean == "uploads" {
		clean = ""
	}
	return filepath.Join(s.rootDir(), filepath.FromSlash(clean))
}

// Stat 返回文件信息。
func (s Store) Stat(name string) (fs.FileInfo, error) {
	return os.Stat(s.resolve(name))
}

// Open 打开文件用于读取。
func (s Store) Open(name string) (io.ReadCloser, error) {
	return os.Open(s.resolve(name))
}

// Remove 删除文件。
func (s Store) Remove(name string) error {
	return os.Remove(s.resolve(name))
}

// WalkFiles 遍历上传根目录下的普通文件。
func (s Store) WalkFiles(fn func(relativePath string, size int64, modTime time.Time) error) error {
	root := s.rootDir()
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		return fn(filepath.ToSlash(rel), info.Size(), info.ModTime())
	})
}