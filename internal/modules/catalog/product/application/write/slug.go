package productwrite

import (
	"crypto/rand"
	"math/big"
	"strconv"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
)

const (
	// 新建商品默认使用 5 位数字 slug；号段压力过大时自动扩到 6 位、7 位。
	slugStartDigits      = 5
	slugMaxDigits        = 9
	slugAttemptsPerWidth = 32
)

// GenerateUniqueSlug 生成一个当前未被占用的数字 slug。
//
// 只用于生成公开链接标识，不承担安全凭证职责；随机候选会查重，
// 同一号段连续冲突或号段接近耗尽时自动增加位数。
func (s *WriteService) GenerateUniqueSlug() (string, error) {
	if s == nil || s.products == nil {
		return "", productcontract.ErrSlugGenerationFailed
	}
	for digits := slugStartDigits; digits <= slugMaxDigits; digits++ {
		base := int64(1)
		for i := 1; i < digits; i++ {
			base *= 10
		}
		// base 到 9*base-1，例如 5 位为 10000-99999。
		span := int64(9) * base
		for attempt := 0; attempt < slugAttemptsPerWidth; attempt++ {
			n, err := rand.Int(rand.Reader, big.NewInt(span))
			if err != nil {
				return "", err
			}
			candidate := strconv.FormatInt(base+n.Int64(), 10)
			count, err := s.products.CountBySlug(candidate, nil)
			if err != nil {
				return "", err
			}
			if count == 0 {
				return candidate, nil
			}
		}
	}
	return "", productcontract.ErrSlugGenerationFailed
}
