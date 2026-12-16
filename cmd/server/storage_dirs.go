package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dujiao-next/internal/config"
)

// prepareStorageDirs 在启动初期创建并校验上传、日志、SQLite 数据库目录可写。
// 目录由配置决定：upload.dir、log.dir、database.dsn 所在目录；未配置时沿用 uploads/logs/db。
func prepareStorageDirs(cfg *config.Config) error {
	uploadDir := strings.TrimSpace(cfg.Upload.Dir)
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	logDir := strings.TrimSpace(cfg.Log.Dir)
	if logDir == "" {
		logDir = "logs"
	}
	dirs := []string{uploadDir, logDir}
	if dbDir := sqliteDBDir(cfg.Database.Driver, cfg.Database.DSN); dbDir != "" {
		dirs = append(dirs, dbDir)
	}
	for _, dir := range dirs {
		if err := ensureWritableDir(dir); err != nil {
			return fmt.Errorf("存储目录 %q 不可写: %w", dir, err)
		}
	}
	return nil
}

func ensureWritableDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".write-test-*")
	if err != nil {
		return err
	}
	name := file.Name()
	_ = file.Close()
	_ = os.Remove(name)
	return nil
}

func sqliteDBDir(driver, dsn string) string {
	if !strings.EqualFold(strings.TrimSpace(driver), "sqlite") && !strings.EqualFold(strings.TrimSpace(driver), "sqlite3") {
		return ""
	}
	path := strings.TrimSpace(dsn)
	if path == "" || path == ":memory:" {
		return ""
	}
	path = strings.TrimPrefix(path, "file:")
	if idx := strings.IndexAny(path, "?#"); idx >= 0 {
		query := strings.ToLower(path[idx:])
		if strings.Contains(query, "mode=memory") {
			return ""
		}
		path = path[:idx]
	}
	if path == "" || path == ":memory:" {
		return ""
	}
	// SQLite URI 可能是 file:///abs/path.db，去掉多余的前导斜杠只保留一个。
	if strings.HasPrefix(path, "//") {
		path = strings.TrimPrefix(path, "//")
	}
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return "."
	}
	return dir
}