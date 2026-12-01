package version

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v1.0.1", "v1.0.0", true},
		{"v1.1.0", "v1.0.9", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.0.0", "v1.0.0", false},
		{"v1.0.0", "v1.0.1", false},
		{"1.2.3", "v1.2.3", false},
		{"v1.2.3-rc.1", "v1.2.3", false},
		{"v1.2.4", "v1.2.3-rc.1", true},

		// 预发布优先级：正式版高于同核心版本号的预发布版。
		// 这条是关键——少了它，跑 RC 的用户永远收不到同版本号正式版的升级提示。
		{"v1.2.3", "v1.2.3-rc.1", true},
		{"v1.2.3", "v1.2.3-beta.2", true},
		{"v1.2.3", "v1.2.3-alpha", true},
		// 同为预发布时按标识符比较
		{"v1.2.3-rc.2", "v1.2.3-rc.1", true},
		{"v1.2.3-rc.1", "v1.2.3-rc.2", false},
		{"v1.2.3-rc.1", "v1.2.3-rc.1", false},
		{"v1.2.3-rc.10", "v1.2.3-rc.9", true},
		// stable > rc > beta > alpha（rc/beta/alpha 之间按字典序恰好成立）
		{"v1.2.3-rc.1", "v1.2.3-beta.1", true},
		{"v1.2.3-beta.1", "v1.2.3-alpha.1", true},
		{"v1.2.3-alpha.1", "v1.2.3-rc.1", false},
		// 数字段优先级低于非数字段（SemVer §11.4.3）
		{"v1.2.3-rc", "v1.2.3-1", true},
		// 前缀相同时段数多的更大（SemVer §11.4.4）
		{"v1.2.3-rc.1.1", "v1.2.3-rc.1", true},
		{"v1.2.3-rc.1", "v1.2.3-rc.1.1", false},
		// 核心版本号的差异优先于预发布段
		{"v1.2.4-rc.1", "v1.2.3", true},
		{"v1.2.3-rc.1", "v1.2.4", false},
		// 构建元数据不参与优先级比较
		{"v1.2.3+build.9", "v1.2.3+build.1", false},
		{"v1.2.3+build.1", "v1.2.3", false},
		{"v1.2.3", "v1.2.3-rc.1+build.1", true},

		// 超出 int 范围的数字标识符仍须按数值比较，不能降级成字符串比较
		{"v1.2.3-rc.99999999999999999999999", "v1.2.3-rc.99999999999999999999998", true},
		{"v1.2.3-rc.99999999999999999999998", "v1.2.3-rc.99999999999999999999999", false},
		{"v1.2.3-rc.10000000000000000000000", "v1.2.3-rc.9999999999999999999999", true},
		// 核心数字段同样没有位数上限
		{"v10000000000000000000000.0.0", "v9999999999999999999999.999.999", true},
		{"v9999999999999999999999.999.999", "v10000000000000000000000.0.0", false},

		// 自定义发布序号（第 4 段）：同一上游基线下，序号大的更新
		{"v1.6.1.1", "v1.6.1", true},
		{"v1.6.1", "v1.6.1.1", false},
		{"v1.6.1.2", "v1.6.1.1", true},
		{"v1.6.1.1", "v1.6.1.2", false},
		{"v1.6.1.1", "v1.6.1.1", false},
		// 上游基线优先于自定义序号：1.6.2.1 比 1.6.1.9 新
		{"v1.6.2.1", "v1.6.1.9", true},
		{"v1.6.1.9", "v1.6.2.1", false},
		// 第 4 段与预发布段叠加时，核心段差异仍然优先
		{"v1.6.2", "v1.6.1.9", true},
	}

	for _, c := range cases {
		got, err := IsNewerVersion(c.latest, c.current)
		if err != nil {
			t.Errorf("IsNewerVersion(%q, %q) unexpected error: %v", c.latest, c.current, err)
			continue
		}
		if got != c.want {
			t.Errorf("IsNewerVersion(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

// TestIsNewerVersionFailsClosed 版本判断直接控制二进制替换；任一端无法解析时
// 必须拒绝更新，而不是用字符串不等猜测优先级。
func TestIsNewerVersionFailsClosed(t *testing.T) {
	cases := [][2]string{
		{"foo", "bar"},
		{"foo", "foo"},
		{"", "v1.0.0"},
		{"v1.2", "v1.2.3"},
		{"v1.2.3.4.5", "v1.2.3"},
		{"v1.2.3-", "v1.2.3"},
	}
	for _, c := range cases {
		got, err := IsNewerVersion(c[0], c[1])
		if err == nil {
			t.Errorf("IsNewerVersion(%q, %q) error = nil, want parse error", c[0], c[1])
		}
		if got {
			t.Errorf("IsNewerVersion(%q, %q) = true on parse failure, want fail-closed false", c[0], c[1])
		}
	}
}

// TestParseSemverRejectsMalformed 解析结果会被用来决定要不要自动替换二进制，
// 因此畸形标签必须报错让调用方拒绝自动升级，而不是被悄悄猜成某个版本号。
func TestParseSemverRejectsMalformed(t *testing.T) {
	bad := []string{
		"",               // 空
		"v1",             // 核心段不足
		"v1.2",           // 核心段不足
		"v1.2.3.4.5",     // 核心段过多（只允许 3 或 4 段）
		"v1.2.3.4.5.6",   // 核心段过多
		"v1.2.3.04",      // 自定义发布序号前导零
		"v1.2.3-",        // 预发布段为空
		"v1.2.3-..1",     // 预发布标识符为空
		"v1.2.3-rc.",     // 尾部空标识符
		"v1.2.3-rc_1",    // 下划线不在 SemVer 允许的字符集内
		"v1.2.3-rc.1中",   // 非 ASCII
		"va.b.c",         // 核心段非数字
		"v-1.2.3",        // 负数
		"v01.2.3",        // 核心数字段前导零
		"v1.02.3",        // 核心数字段前导零
		"v1.2.03",        // 核心数字段前导零
		"v1.2.3-01",      // 纯数字预发布标识符前导零
		"v1.2.3-rc.01",   // 纯数字预发布标识符前导零
		"v1.2.3+",        // 构建元数据为空
		"v1.2.3+foo..1",  // 构建元数据含空标识符
		"v1.2.3+bad_1",   // 构建元数据含非法字符
		"v1.2.3+foo+bar", // 多个加号
	}
	for _, v := range bad {
		if _, err := parseSemver(v); err == nil {
			t.Errorf("parseSemver(%q) = nil error, want an error", v)
		}
	}

	good := []string{
		"1.2.3",
		"v1.2.3",
		"V1.2.3",
		"v1.6.1.1", // 四段号：自定义发布序号
		"v1.6.1.12",
		"v1.2.3.0",
		"v1.2.3.4-rc.1",
		"v1.2.3-rc.1",
		"v1.2.3-rc-1",
		"v1.2.3-0.3.7",
		"v1.2.3+build.5",
		"v1.2.3-rc.1+build.5",
		"v1.2.3+001", // 构建元数据允许前导零
		"v0.0.0",
		"v10000000000000000000000.0.0",
	}
	for _, v := range good {
		if _, err := parseSemver(v); err != nil {
			t.Errorf("parseSemver(%q) = %v, want nil error", v, err)
		}
	}
}

// TestCompareNumericIdentifiers 数字标识符没有位数上限，比较必须对任意长度成立。
func TestCompareNumericIdentifiers(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1", "2", -1},
		{"2", "1", 1},
		{"10", "9", 1},
		{"1", "1", 0},
		// 前导零不改变数值
		{"01", "1", 0},
		{"007", "7", 0},
		// 远超 int64 的位数
		{"99999999999999999999999", "99999999999999999999998", 1},
		{"10000000000000000000000", "9999999999999999999999", 1},
		{"0", "0", 0},
	}
	for _, c := range cases {
		if got := compareNumericIdentifiers(c.a, c.b); got != c.want {
			t.Errorf("compareNumericIdentifiers(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// githubReleaseFixture 模拟 GitHub Releases API 的响应，字段与真实响应保持同名同义。
const githubReleaseFixture = `{
  "tag_name": "v1.0.1",
  "name": "v1.0.1",
  "html_url": "https://github.com/lmx666wgb-max/dujiao-next-custom/releases/tag/v1.0.1",
  "body": "fix: 测试发行版",
  "draft": false,
  "prerelease": false,
  "published_at": "2026-12-01T10:00:00Z",
  "assets": [
    {
      "name": "dujiao-next_v1.0.1_Linux_x86_64.tar.gz",
      "browser_download_url": "https://github.com/lmx666wgb-max/dujiao-next-custom/releases/download/v1.0.1/dujiao-next_v1.0.1_Linux_x86_64.tar.gz",
      "size": 12345678
    },
    {
      "name": "dujiao-next_1.0.1_checksums.txt",
      "browser_download_url": "https://github.com/lmx666wgb-max/dujiao-next-custom/releases/download/v1.0.1/dujiao-next_1.0.1_checksums.txt",
      "size": 512
    }
  ]
}`

// newFakeGitHubAPI 起一个假的 GitHub API，记录收到的请求路径与关键请求头。
func newFakeGitHubAPI(t *testing.T, status int, body string) (*httptest.Server, *string, *http.Header) {
	t.Helper()
	var gotPath string
	var gotHeader http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotHeader = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)

	original := githubAPIBaseURL
	githubAPIBaseURL = server.URL
	t.Cleanup(func() { githubAPIBaseURL = original })

	return server, &gotPath, &gotHeader
}

// TestFetchLatestReleaseTargetsCustomRepository 自更新必须打到自己仓库，
// 打错仓库的后果是：用户点更新装回来一份别人的二进制。
func TestFetchLatestReleaseTargetsCustomRepository(t *testing.T) {
	_, gotPath, gotHeader := newFakeGitHubAPI(t, http.StatusOK, githubReleaseFixture)

	release, err := FetchLatestRelease(context.Background())
	if err != nil {
		t.Fatalf("FetchLatestRelease error: %v", err)
	}

	wantPath := "/repos/lmx666wgb-max/dujiao-next-custom/releases/latest"
	if *gotPath != wantPath {
		t.Errorf("request path = %q, want %q", *gotPath, wantPath)
	}
	if got := gotHeader.Get("Accept"); got != "application/vnd.github+json" {
		t.Errorf("Accept header = %q", got)
	}
	if got := gotHeader.Get("X-GitHub-Api-Version"); got != "2022-11-28" {
		t.Errorf("X-GitHub-Api-Version header = %q", got)
	}

	if release.TagName != "v1.0.1" {
		t.Errorf("TagName = %q, want v1.0.1", release.TagName)
	}
	if len(release.Assets) != 2 {
		t.Fatalf("assets = %d, want 2", len(release.Assets))
	}
	if name := release.Assets[0].Name; name != "dujiao-next_v1.0.1_Linux_x86_64.tar.gz" {
		t.Errorf("first asset = %q", name)
	}
	if size := release.Assets[0].Size; size != 12345678 {
		t.Errorf("first asset size = %d", size)
	}
}

// TestCheckLatestReleaseReportsUpdateFromCustomRepository 端到端校验检测结果：
// 当前 v1.0.0 + 远端 v1.0.1 时必须提示有更新，且来源链接指向自己的仓库。
func TestCheckLatestReleaseReportsUpdateFromCustomRepository(t *testing.T) {
	newFakeGitHubAPI(t, http.StatusOK, githubReleaseFixture)

	originalVersion := Version
	Version = "v1.0.0"
	t.Cleanup(func() { Version = originalVersion })

	result, err := CheckLatestRelease(context.Background())
	if err != nil {
		t.Fatalf("CheckLatestRelease error: %v", err)
	}
	if !result.HasUpdate {
		t.Fatalf("HasUpdate = false, want true (latest %s, current %s)", result.LatestVersion, result.CurrentVersion)
	}
	if result.LatestVersion != "v1.0.1" || result.CurrentVersion != "v1.0.0" {
		t.Errorf("versions = %s -> %s", result.CurrentVersion, result.LatestVersion)
	}
	if !strings.Contains(result.Source, "lmx666wgb-max/dujiao-next-custom") {
		t.Errorf("Source = %q, want it to point at the custom repository", result.Source)
	}
}

// TestCheckLatestReleaseSameVersionNoUpdate 版本相同时不能提示更新，避免用户点一次
// 更新把正在跑的二进制换成一个内容相同但未经验证的包。
func TestCheckLatestReleaseSameVersionNoUpdate(t *testing.T) {
	newFakeGitHubAPI(t, http.StatusOK, githubReleaseFixture)

	originalVersion := Version
	Version = "v1.0.1"
	t.Cleanup(func() { Version = originalVersion })

	result, err := CheckLatestRelease(context.Background())
	if err != nil {
		t.Fatalf("CheckLatestRelease error: %v", err)
	}
	if result.HasUpdate {
		t.Error("HasUpdate = true on identical version, want false")
	}
}

// TestFetchLatestReleaseNotFoundMentionsCustomRepository 仓库还没有任何 release 时，
// 错误信息必须能让人一眼看出查的是哪个仓库，方便排查是不是仓库配错了。
func TestFetchLatestReleaseNotFoundMentionsCustomRepository(t *testing.T) {
	newFakeGitHubAPI(t, http.StatusNotFound, `{"message":"Not Found"}`)

	_, err := FetchLatestRelease(context.Background())
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
	if !strings.Contains(err.Error(), "lmx666wgb-max/dujiao-next-custom") {
		t.Errorf("error %q should mention the configured repository", err)
	}
}

// TestFetchLatestReleaseRateLimited 匿名调用被限流时返回专用错误码，前端据此提示稍后再试。
func TestFetchLatestReleaseRateLimited(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"message":"API rate limit exceeded"}`)
	}))
	defer server.Close()

	original := githubAPIBaseURL
	githubAPIBaseURL = server.URL
	t.Cleanup(func() { githubAPIBaseURL = original })

	_, err := FetchLatestRelease(context.Background())
	if err == nil {
		t.Fatal("expected error on rate limit, got nil")
	}
	if !strings.Contains(err.Error(), "rate limit") {
		t.Errorf("error = %v, want rate limit", err)
	}
	if gotPath == "" {
		t.Error("request did not reach the fake API")
	}
}
