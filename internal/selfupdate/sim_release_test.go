package selfupdate

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/dujiao-next/internal/version"
)

// TestSimulatedGoreleaserReleaseDir 用真实编译产物模拟一次 goreleaser 发布：
// 附件选择 → 下载地址白名单 → sha256 校验 → 解包 ELF，四步串起来验证。
// 仅在设置了 SIM_RELEASE_DIR 时运行，用于本地模拟演练。
func TestSimulatedGoreleaserReleaseDir(t *testing.T) {
	dir := os.Getenv("SIM_RELEASE_DIR")
	if dir == "" {
		t.Skip("SIM_RELEASE_DIR not set")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read release dir: %v", err)
	}

	const tag = "v1.0.1"
	base := "https://github.com/lmx666wgb-max/dujiao-next-custom/releases/download/" + tag + "/"
	var assets []version.Asset
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		assets = append(assets, version.Asset{Name: e.Name(), DownloadURL: base + e.Name()})
	}
	if len(assets) == 0 {
		t.Fatal("release dir is empty")
	}

	archiveURL, checksumURL, assetName, err := selectAssets(assets)
	if err != nil {
		t.Fatalf("selectAssets: %v", err)
	}
	t.Logf("选中归档 = %s", assetName)
	t.Logf("归档地址 = %s", archiveURL)
	t.Logf("校验地址 = %s", checksumURL)

	parsedArchive, err := url.Parse(archiveURL)
	if err != nil {
		t.Fatalf("parse archive url: %v", err)
	}
	if err := validateDownloadURL(parsedArchive); err != nil {
		t.Fatalf("归档地址被下载白名单拒绝: %v", err)
	}
	parsedChecksum, err := url.Parse(checksumURL)
	if err != nil {
		t.Fatalf("parse checksum url: %v", err)
	}
	if err := validateDownloadURL(parsedChecksum); err != nil {
		t.Fatalf("校验地址被下载白名单拒绝: %v", err)
	}

	checksumContent, err := os.ReadFile(filepath.Join(dir, filepath.Base(checksumURL)))
	if err != nil {
		t.Fatalf("read checksums: %v", err)
	}
	expected := lookupChecksum(string(checksumContent), assetName)
	if expected == "" {
		t.Fatalf("checksums.txt 里没有 %s 的条目", assetName)
	}
	actual, err := fileSHA256(filepath.Join(dir, assetName))
	if err != nil {
		t.Fatalf("hash archive: %v", err)
	}
	if actual != expected {
		t.Fatalf("sha256 不匹配: 期望 %s 实际 %s", expected, actual)
	}
	t.Logf("sha256 校验通过 = %s", actual)

	dest := filepath.Join(t.TempDir(), binaryName)
	if err := extractBinary(filepath.Join(dir, assetName), dest); err != nil {
		t.Fatalf("extractBinary: %v", err)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read extracted binary: %v", err)
	}
	if len(data) < 4 || string(data[:4]) != "\x7fELF" {
		t.Fatalf("解包出来的不是 Linux ELF 可执行文件")
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("stat extracted binary: %v", err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("解包后权限 = %o, 期望 755", info.Mode().Perm())
	}
	t.Logf("解包成功：%d 字节，权限 %o", len(data), info.Mode().Perm())
}
