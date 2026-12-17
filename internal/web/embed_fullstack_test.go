//go:build fullstack

package web

import (
	"io/fs"
	"strings"
	"testing"
)

// 后台可以配置到任意 web.admin_path。若 admin 产物按普通模式构建，
// 入口会写死 /assets/... 且缺少运行时 base 占位符，挂到非根路径时整页白屏。
func TestEmbeddedAdminIndexUsesRuntimeBase(t *testing.T) {
	raw, err := fs.ReadFile(AdminFS(), "index.html")
	if err != nil {
		t.Fatalf("read embedded admin index: %v", err)
	}
	html := string(raw)
	if !strings.Contains(html, `<base href="__DJ_ADMIN_BASE__/">`) {
		t.Fatalf("embedded admin index is missing runtime base placeholder; build admin with VITE_FULLSTACK=1")
	}
	if strings.Contains(html, `src="/assets/`) || strings.Contains(html, `href="/assets/`) {
		t.Fatalf("embedded admin index contains root-absolute asset URLs; build admin with VITE_FULLSTACK=1")
	}
}