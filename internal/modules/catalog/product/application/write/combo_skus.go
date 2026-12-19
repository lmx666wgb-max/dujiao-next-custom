package productwrite

import (
	"regexp"
	"sort"
	"strings"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

const (
	maxComboDimensions         = 3
	maxComboValuesPerDimension = 30
	maxComboSKUCount           = 200
)

var comboKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

var comboLocales = []string{"zh-CN", "zh-TW", "en-US"}

type comboSpecValue struct {
	Key   string
	Label map[string]string
}

type comboSpecDimension struct {
	Key        string
	Label      map[string]string
	Values     []comboSpecValue
	ValueByKey map[string]comboSpecValue
}

type comboSpecSchema struct {
	Dimensions []comboSpecDimension
}

// normalizeComboSpecDimensions 校验后台提交的组合维度定义，并生成稳定键与规范化 JSON。
// 空定义表示普通规格商品，保持既有 SKU 路径不变。
func normalizeComboSpecDimensions(raw map[string]interface{}) (*comboSpecSchema, jsonmap.JSON, error) {
	if len(raw) == 0 {
		return nil, jsonmap.JSON{}, nil
	}
	dimensionsRaw, hasDimensions := raw["dimensions"]
	if !hasDimensions || dimensionsRaw == nil {
		return nil, jsonmap.JSON{}, nil
	}
	dimensionRows, ok := dimensionsRaw.([]interface{})
	if !ok {
		return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
	}
	if len(dimensionRows) == 0 {
		return nil, jsonmap.JSON{}, nil
	}
	if len(dimensionRows) > maxComboDimensions {
		return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
	}

	schema := &comboSpecSchema{Dimensions: make([]comboSpecDimension, 0, len(dimensionRows))}
	usedDimKeys := make(map[string]struct{}, len(dimensionRows))
	totalCombos := 1
	normalizedDims := make([]interface{}, 0, len(dimensionRows))

	for dimIndex, dimensionRaw := range dimensionRows {
		dimensionMap, ok := dimensionRaw.(map[string]interface{})
		if !ok {
			return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
		}
		labelMap, err := normalizeComboLocalizedLabel(dimensionMap["label"])
		if err != nil {
			return nil, jsonmap.JSON{}, err
		}
		dimKey := strings.TrimSpace(stringValue(dimensionMap["key"]))
		if dimKey == "" {
			dimKey = makeComboGeneratedKey("d", dimIndex+1, usedDimKeys)
		}
		if !comboKeyPattern.MatchString(dimKey) {
			return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
		}
		if _, exists := usedDimKeys[dimKey]; exists {
			return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
		}
		usedDimKeys[dimKey] = struct{}{}

		valuesRaw, ok := dimensionMap["values"].([]interface{})
		if !ok || len(valuesRaw) == 0 || len(valuesRaw) > maxComboValuesPerDimension {
			return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
		}
		totalCombos *= len(valuesRaw)
		if totalCombos > maxComboSKUCount {
			return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
		}

		dim := comboSpecDimension{
			Key:        dimKey,
			Label:      labelMap,
			Values:     make([]comboSpecValue, 0, len(valuesRaw)),
			ValueByKey: make(map[string]comboSpecValue, len(valuesRaw)),
		}
		usedValueKeys := make(map[string]struct{}, len(valuesRaw))
		usedValueLabels := make(map[string]struct{}, len(valuesRaw))
		normalizedValues := make([]interface{}, 0, len(valuesRaw))
		for valueIndex, valueRaw := range valuesRaw {
			valueMap, ok := valueRaw.(map[string]interface{})
			if !ok {
				return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
			}
			valueLabel, err := normalizeComboLocalizedLabel(valueMap["label"])
			if err != nil {
				return nil, jsonmap.JSON{}, err
			}
			labelKey := strings.ToLower(strings.TrimSpace(valueLabel["zh-CN"]))
			if labelKey == "" {
				return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
			}
			if _, exists := usedValueLabels[labelKey]; exists {
				return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
			}
			usedValueLabels[labelKey] = struct{}{}

			valueKey := strings.TrimSpace(stringValue(valueMap["key"]))
			if valueKey == "" {
				valueKey = makeComboGeneratedKey("v", valueIndex+1, usedValueKeys)
			}
			if !comboKeyPattern.MatchString(valueKey) {
				return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
			}
			if _, exists := usedValueKeys[valueKey]; exists {
				return nil, jsonmap.JSON{}, productcontract.ErrProductSKUInvalid
			}
			usedValueKeys[valueKey] = struct{}{}

			value := comboSpecValue{Key: valueKey, Label: valueLabel}
			dim.Values = append(dim.Values, value)
			dim.ValueByKey[valueKey] = value
			normalizedValues = append(normalizedValues, map[string]interface{}{
				"key":   valueKey,
				"label": localizedLabelMapToInterface(valueLabel),
			})
		}
		schema.Dimensions = append(schema.Dimensions, dim)
		normalizedDims = append(normalizedDims, map[string]interface{}{
			"key":    dim.Key,
			"label":  localizedLabelMapToInterface(dim.Label),
			"values": normalizedValues,
		})
	}

	normalized := jsonmap.JSON(map[string]interface{}{
		"version":    1,
		"dimensions": normalizedDims,
	})
	return schema, normalized, nil
}

func (s *comboSpecSchema) normalizeSKU(input ProductSKUInput) (string, jsonmap.JSON, jsonmap.JSON, error) {
	if s == nil || len(s.Dimensions) == 0 {
		return "", jsonmap.JSON{}, nil, nil
	}
	if len(input.SpecKeyValuesJSON) == 0 {
		return "", jsonmap.JSON{}, nil, productcontract.ErrProductSKUInvalid
	}
	keyValues := make(map[string]string, len(s.Dimensions))
	for rawKey, rawValue := range input.SpecKeyValuesJSON {
		key := strings.TrimSpace(rawKey)
		value, ok := rawValue.(string)
		if !ok {
			return "", jsonmap.JSON{}, nil, productcontract.ErrProductSKUInvalid
		}
		keyValues[key] = strings.TrimSpace(value)
	}
	if len(keyValues) != len(s.Dimensions) {
		return "", jsonmap.JSON{}, nil, productcontract.ErrProductSKUInvalid
	}

	canonicalParts := make([]string, 0, len(s.Dimensions))
	sortedKeys := make([]string, 0, len(s.Dimensions))
	normalizedKeyValues := make(map[string]interface{}, len(s.Dimensions))
	displayByLocale := make(map[string]string, len(comboLocales))

	for _, dim := range s.Dimensions {
		valueKey, exists := keyValues[dim.Key]
		if !exists || valueKey == "" {
			return "", jsonmap.JSON{}, nil, productcontract.ErrProductSKUInvalid
		}
		value, exists := dim.ValueByKey[valueKey]
		if !exists {
			return "", jsonmap.JSON{}, nil, productcontract.ErrProductSKUInvalid
		}
		normalizedKeyValues[dim.Key] = valueKey
		sortedKeys = append(sortedKeys, dim.Key)
		for _, locale := range comboLocales {
			if displayByLocale[locale] != "" {
				displayByLocale[locale] += " / "
			}
			displayByLocale[locale] += comboLabelForLocale(value.Label, locale)
		}
	}

	sort.Strings(sortedKeys)
	for _, dimKey := range sortedKeys {
		canonicalParts = append(canonicalParts, dimKey+"="+keyValues[dimKey])
	}
	specKey := strings.Join(canonicalParts, "|")
	if len(specKey) == 0 || len(specKey) > 255 {
		return "", jsonmap.JSON{}, nil, productcontract.ErrProductSKUInvalid
	}

	display := make(map[string]interface{}, len(comboLocales))
	for _, locale := range comboLocales {
		if text := strings.TrimSpace(displayByLocale[locale]); text != "" {
			display[locale] = text
		}
	}
	return specKey, jsonmap.JSON(normalizedKeyValues), jsonmap.JSON(display), nil
}

func normalizeComboLocalizedLabel(raw interface{}) (map[string]string, error) {
	result := make(map[string]string, len(comboLocales))
	rawMap, ok := raw.(map[string]interface{})
	if !ok {
		return nil, productcontract.ErrProductSKUInvalid
	}
	for _, locale := range comboLocales {
		text := strings.TrimSpace(stringValue(rawMap[locale]))
		if text != "" {
			result[locale] = text
		}
	}
	if result["zh-CN"] == "" {
		return nil, productcontract.ErrProductSKUInvalid
	}
	for _, locale := range comboLocales {
		if result[locale] == "" {
			result[locale] = result["zh-CN"]
		}
	}
	return result, nil
}

func localizedLabelMapToInterface(label map[string]string) map[string]interface{} {
	result := make(map[string]interface{}, len(comboLocales))
	for _, locale := range comboLocales {
		if text := strings.TrimSpace(label[locale]); text != "" {
			result[locale] = text
		}
	}
	return result
}

func comboLabelForLocale(label map[string]string, locale string) string {
	if text := strings.TrimSpace(label[locale]); text != "" {
		return text
	}
	if text := strings.TrimSpace(label["zh-CN"]); text != "" {
		return text
	}
	return strings.TrimSpace(label["en-US"])
}

func stringValue(raw interface{}) string {
	if raw == nil {
		return ""
	}
	if value, ok := raw.(string); ok {
		return value
	}
	return ""
}

func makeComboGeneratedKey(prefix string, start int, used map[string]struct{}) string {
	for i := start; ; i++ {
		candidate := prefix + "_" + strings.TrimSpace(intToString(i))
		if _, exists := used[candidate]; !exists {
			return candidate
		}
	}
}

func intToString(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 4)
	negative := value < 0
	if negative {
		value = -value
	}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}