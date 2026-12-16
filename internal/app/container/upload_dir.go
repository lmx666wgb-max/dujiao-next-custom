package container

import "strings"

// uploadDirOrDefault 在配置未显式设置 upload.dir 时回退到 uploads，兼容旧配置与测试构造。
func uploadDirOrDefault(raw string) string {
	dir := strings.TrimSpace(raw)
	if dir == "" {
		return "uploads"
	}
	return dir
}