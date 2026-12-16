package contract

import (
	"context"
	"io"
)

// Result 是上传成功后的文件元数据。
type Result struct {
	URL         string
	ThumbURL    string
	ContentHash string
	Filename    string
	MimeType    string
	Size        int64
	Width       int
	Height      int
	Duplicate   bool
}

// DuplicateLookup 按内容哈希查询已有素材，命中时返回已有公开 URL。
type DuplicateLookup interface {
	FindByContentHash(ctx context.Context, hash string) (string, error)
}

// StoreInput 描述本地存储文件所需的信息。
type StoreInput struct {
	Source   io.Reader
	Scene    string
	Year     string
	Month    string
	Filename string
}

// Store 是上传应用层写入文件所需的端口。
type Store interface {
	Save(input StoreInput) (publicURL string, err error)
}
