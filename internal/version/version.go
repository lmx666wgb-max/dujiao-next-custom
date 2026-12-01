package version

// Version is the application version, injected at build time via ldflags.
// Example: go build -ldflags "-X github.com/dujiao-next/internal/version.Version=v1.2.3"
//
// 版本号规则：前 3 段与上游底座保持一致，第 4 段是本仓库的自定义发布序号。
// 上游 1.6.1 的自定义版记作 v1.6.1.1，下一次自定义发布是 v1.6.1.2；
// 上游升到 1.6.2 后重新从 v1.6.2.1 开始。这样既跟随上游，又不会和上游标签撞名。
var Version = "v1.6.1.1"

// BuildType 标识二进制来源。CI 正式发布（goreleaser / Dockerfile）注入 "release"，
// 本地 go build / go run 保持默认 "source"。
// 一键升级只对 release 产物开放 —— 本地构建的版本号是占位值，
// 自动替换会把开发者自己编译的二进制覆盖掉。
var BuildType = BuildTypeSource

const (
	BuildTypeSource  = "source"
	BuildTypeRelease = "release"
)

// IsReleaseBuild 判断当前二进制是否为 CI 正式发布产物。
func IsReleaseBuild() bool { return BuildType == BuildTypeRelease }
