// Package sluggen 生成公开链接使用的唯一数字 slug。
package sluggen

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strconv"
)

const (
	// 默认使用 5 位数字；号段压力过大时自动扩到 6 位、7 位。
	startDigits      = 5
	maxDigits        = 9
	attemptsPerWidth = 32
)

// ErrExhausted 表示 5 到 9 位号段在重试次数内都没有找到可用候选。
var ErrExhausted = errors.New("slug candidates exhausted")

// ExistsFunc 查询候选 slug 当前已被占用的数量。
type ExistsFunc func(candidate string) (int64, error)

// GenerateUnique 生成一个当前未被占用的数字 slug。
//
// 只用于生成公开链接标识，不承担安全凭证职责；随机候选会查重，
// 同一号段连续冲突或号段接近耗尽时自动增加位数。
func GenerateUnique(check ExistsFunc) (string, error) {
	if check == nil {
		return "", ErrExhausted
	}
	for digits := startDigits; digits <= maxDigits; digits++ {
		base := int64(1)
		for i := 1; i < digits; i++ {
			base *= 10
		}
		// base 到 9*base-1，例如 5 位为 10000-99999。
		span := int64(9) * base
		for attempt := 0; attempt < attemptsPerWidth; attempt++ {
			n, err := rand.Int(rand.Reader, big.NewInt(span))
			if err != nil {
				return "", err
			}
			candidate := strconv.FormatInt(base+n.Int64(), 10)
			count, err := check(candidate)
			if err != nil {
				return "", err
			}
			if count == 0 {
				return candidate, nil
			}
		}
	}
	return "", ErrExhausted
}
