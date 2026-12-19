package upstreamclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/dujiao-next/internal/htmltext"
	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/shopspring/decimal"
)

const apiPrefix = "/api/v1"

var buyPathPattern = regexp.MustCompile(`/buy/([A-Za-z0-9_-]+)`)

// Client 访问管理员配置的货源站点，实现开放商品信息接口与页面详情解析。
type Client struct {
	httpClient *http.Client
}

func New(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{httpClient: httpClient}
}

type apiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type remoteGoodsDTO struct {
	ID              json.RawMessage `json:"id"`
	Name            string          `json:"name"`
	Price           json.RawMessage `json:"price"`
	Stock           int             `json:"stock"`
	BuyLimit        int             `json:"buy_limit"`
	WholesalePrices json.RawMessage `json:"wholesale_prices"`
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", contract.ErrInvalid
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return "", contract.ErrInvalid
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func apiPath(baseURL, suffix string) string {
	return strings.TrimRight(baseURL, "/") + apiPrefix + suffix
}

func (c *Client) getJSON(ctx context.Context, target, token string) (json.RawMessage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", contract.ErrUpstreamFailed, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "DujiaoNext-SourceCollect/1.0")
	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", contract.ErrUpstreamFailed, err)
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if readErr != nil {
		return nil, fmt.Errorf("%w: %v", contract.ErrUpstreamFailed, readErr)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, contract.ErrUpstreamAuth
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, contract.ErrUpstreamNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, contract.ErrUpstreamRateLimit
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: HTTP %d", contract.ErrUpstreamFailed, resp.StatusCode)
	}
	var envelope apiEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("%w: invalid JSON", contract.ErrUpstreamFailed)
	}
	if envelope.Code != 0 {
		msg := strings.TrimSpace(envelope.Message)
		if msg == "" {
			msg = fmt.Sprintf("code %d", envelope.Code)
		}
		if envelope.Code == http.StatusUnauthorized || envelope.Code == http.StatusForbidden {
			return nil, fmt.Errorf("%w: %s", contract.ErrUpstreamAuth, msg)
		}
		if envelope.Code == http.StatusNotFound {
			return nil, fmt.Errorf("%w: %s", contract.ErrUpstreamNotFound, msg)
		}
		if envelope.Code == http.StatusTooManyRequests {
			return nil, fmt.Errorf("%w: %s", contract.ErrUpstreamRateLimit, msg)
		}
		return nil, fmt.Errorf("%w: %s", contract.ErrUpstreamFailed, msg)
	}
	return envelope.Data, nil
}

func (c *Client) Account(ctx context.Context, baseURL, token string) (*contract.AccountInfo, error) {
	base, err := normalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	data, err := c.getJSON(ctx, apiPath(base, "/account"), token)
	if err != nil {
		return nil, err
	}
	var info contract.AccountInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("%w: invalid account payload", contract.ErrUpstreamFailed)
	}
	return &info, nil
}

func parsePrice(raw json.RawMessage) decimal.Decimal {
	text := strings.TrimSpace(string(raw))
	text = strings.Trim(text, `"`)
	if text == "" || text == "null" {
		return decimal.Zero
	}
	value, err := decimal.NewFromString(text)
	if err != nil {
		return decimal.Zero
	}
	return value.Round(2)
}

func normalizeRemoteGoods(dto remoteGoodsDTO) contract.RemoteGoods {
	id := strings.Trim(strings.TrimSpace(string(dto.ID)), `"`)
	wholesale := bytes.TrimSpace(dto.WholesalePrices)
	if len(wholesale) == 0 || string(wholesale) == "null" {
		wholesale = []byte("[]")
	}
	return contract.RemoteGoods{
		ID:              id,
		Name:            strings.TrimSpace(dto.Name),
		Price:           parsePrice(dto.Price),
		Stock:           dto.Stock,
		BuyLimit:        dto.BuyLimit,
		WholesalePrices: append(json.RawMessage(nil), wholesale...),
	}
}

func (c *Client) ListGoods(ctx context.Context, baseURL, token string) ([]contract.RemoteGoods, error) {
	base, err := normalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	data, err := c.getJSON(ctx, apiPath(base, "/goods"), token)
	if err != nil {
		return nil, err
	}
	var dtos []remoteGoodsDTO
	if err := json.Unmarshal(data, &dtos); err != nil {
		// 兼容 data 为 {"items": [...]} 或 {"list": [...]} 的包装形式。
		var wrapped struct {
			Items []remoteGoodsDTO `json:"items"`
			List  []remoteGoodsDTO `json:"list"`
		}
		if wrapErr := json.Unmarshal(data, &wrapped); wrapErr != nil {
			return nil, fmt.Errorf("%w: invalid goods payload", contract.ErrUpstreamFailed)
		}
		dtos = wrapped.Items
		if len(dtos) == 0 {
			dtos = wrapped.List
		}
	}
	result := make([]contract.RemoteGoods, 0, len(dtos))
	for _, dto := range dtos {
		item := normalizeRemoteGoods(dto)
		if item.ID != "" {
			result = append(result, item)
		}
	}
	return result, nil
}

func (c *Client) GetGoods(ctx context.Context, baseURL, token, externalID string) (*contract.RemoteGoods, error) {
	base, err := normalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(externalID) == "" {
		return nil, contract.ErrUpstreamNotFound
	}
	data, err := c.getJSON(ctx, apiPath(base, "/goods/"+url.PathEscape(externalID)), token)
	if err != nil {
		return nil, err
	}
	var dto remoteGoodsDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return nil, fmt.Errorf("%w: invalid goods payload", contract.ErrUpstreamFailed)
	}
	item := normalizeRemoteGoods(dto)
	if item.ID == "" {
		return nil, contract.ErrUpstreamNotFound
	}
	return &item, nil
}

func (c *Client) getHTML(ctx context.Context, target string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %v", contract.ErrUpstreamFailed, err)
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; DujiaoNext-SourceCollect/1.0)")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", contract.ErrUpstreamFailed, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", contract.ErrUpstreamNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("%w: HTTP %d", contract.ErrUpstreamFailed, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", fmt.Errorf("%w: %v", contract.ErrUpstreamFailed, err)
	}
	return string(body), nil
}

func hasClass(node *xhtml.Node, class string) bool {
	for _, attr := range node.Attr {
		if attr.Key != "class" {
			continue
		}
		for _, token := range strings.Fields(attr.Val) {
			if token == class {
				return true
			}
		}
	}
	return false
}

func attrValue(node *xhtml.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func nodeText(node *xhtml.Node) string {
	if node == nil {
		return ""
	}
	var builder strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n == nil {
			return
		}
		if n.Type == xhtml.TextNode {
			builder.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return strings.Join(strings.Fields(builder.String()), " ")
}

func findTabCategories(root *xhtml.Node) ([]contract.HomeCategory, map[string]string) {
	categories := make([]contract.HomeCategory, 0)
	byName := make(map[string]string)
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node == nil {
			return
		}
		if node.Type == xhtml.ElementNode && node.Data == "a" && hasClass(node, "tab-link") {
			href := attrValue(node, "href")
			if strings.HasPrefix(href, "#group-") && href != "#group-all" {
				extID := strings.TrimPrefix(href, "#")
				name := ""
				var findTitle func(*xhtml.Node)
				findTitle = func(n *xhtml.Node) {
					if n == nil || name != "" {
						return
					}
					if hasClass(n, "tab-title") {
						name = nodeText(n)
						return
					}
					for child := n.FirstChild; child != nil; child = child.NextSibling {
						findTitle(child)
					}
				}
				findTitle(node)
				if name != "" {
					if _, exists := byName[name]; !exists {
						byName[name] = extID
						categories = append(categories, contract.HomeCategory{
							ExternalID: extID,
							Name:       name,
							SortOrder:  len(categories) + 1,
						})
					}
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return categories, byName
}

// FetchHomepage 从站点首页解析分类和商品所属分类。
func (c *Client) FetchHomepage(ctx context.Context, baseURL string) (*contract.HomepageSnapshot, error) {
	base, err := normalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	raw, err := c.getHTML(ctx, base+"/")
	if err != nil {
		return nil, err
	}
	doc, err := xhtml.Parse(strings.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: parse homepage", contract.ErrUpstreamFailed)
	}
	categories, byName := findTabCategories(doc)
	seen := make(map[string]contract.HomeCategory, len(categories))
	for _, cat := range categories {
		seen[cat.ExternalID] = cat
	}
	goodCategories := make(map[string]string)
	goodPaths := make(map[string]string)
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node == nil {
			return
		}
		if node.Type == xhtml.ElementNode && hasClass(node, "category-section") {
			title := ""
			var findTitle func(*xhtml.Node)
			findTitle = func(n *xhtml.Node) {
				if n == nil || title != "" {
					return
				}
				if hasClass(n, "category-title") {
					title = nodeText(n)
					return
				}
				for child := n.FirstChild; child != nil; child = child.NextSibling {
					findTitle(child)
				}
			}
			findTitle(node)
			if title != "" {
				extID, ok := byName[title]
				if !ok {
					extID = "cat-" + title
					if _, exists := seen[extID]; !exists {
						cat := contract.HomeCategory{ExternalID: extID, Name: title, SortOrder: len(seen) + 1}
						seen[extID] = cat
						categories = append(categories, cat)
					}
				}
				var collect func(*xhtml.Node)
				collect = func(n *xhtml.Node) {
					if n == nil {
						return
					}
					if n.Type == xhtml.ElementNode && n.Data == "a" {
						href := attrValue(n, "href")
						if matches := buyPathPattern.FindStringSubmatch(href); len(matches) == 2 {
							goodID := matches[1]
							goodCategories[goodID] = extID
							if parsed, parseErr := url.Parse(href); parseErr == nil && parsed.Path != "" {
								goodPaths[goodID] = parsed.Path
							} else {
								goodPaths[goodID] = "/buy/" + goodID
							}
							return
						}
					}
					for child := n.FirstChild; child != nil; child = child.NextSibling {
						collect(child)
					}
				}
				collect(node)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return &contract.HomepageSnapshot{
		Categories:     categories,
		GoodCategories: goodCategories,
		GoodPaths:      goodPaths,
	}, nil
}

// FetchGoodsDescription 从商品详情页提取完整描述文字（保留换行与 emoji）。
func (c *Client) FetchGoodsDescription(ctx context.Context, baseURL, sourcePath string) (string, error) {
	base, err := normalizeBaseURL(baseURL)
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(sourcePath)
	if path == "" {
		return "", contract.ErrUpstreamNotFound
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		parsed, parseErr := url.Parse(path)
		if parseErr != nil {
			return "", contract.ErrInvalid
		}
		path = parsed.RequestURI()
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	raw, err := c.getHTML(ctx, base+path)
	if err != nil {
		return "", err
	}
	doc, err := xhtml.Parse(strings.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("%w: parse goods detail", contract.ErrUpstreamFailed)
	}
	var target *xhtml.Node
	var find func(*xhtml.Node)
	find = func(n *xhtml.Node) {
		if n == nil || target != nil {
			return
		}
		if n.Type == xhtml.ElementNode && hasClass(n, "js-product-description") {
			target = n
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			find(child)
		}
	}
	find(doc)
	if target == nil {
		return "", nil
	}
	var buf bytes.Buffer
	for child := target.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xhtml.ElementNode && (child.Data == "h5" || child.Data == "script" || child.Data == "style") {
			continue
		}
		if err := xhtml.Render(&buf, child); err != nil {
			continue
		}
	}
	rendered := buf.String()
	// x/net/html 会把文本节点中的 & 等转义，先还原一次再交给纯文本处理，避免双重转义。
	rendered = html.UnescapeString(rendered)
	return strings.TrimSpace(htmltext.StripToPlainText(rendered)), nil
}

// ParseExternalID 从路径或数字中提取商品 ID。
func ParseExternalID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if id, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return strconv.FormatInt(id, 10)
	}
	if matches := buyPathPattern.FindStringSubmatch(trimmed); len(matches) == 2 {
		return matches[1]
	}
	return trimmed
}

// IsNotFound 判断错误是否为上游 404。
func IsNotFound(err error) bool {
	return errors.Is(err, contract.ErrUpstreamNotFound)
}
