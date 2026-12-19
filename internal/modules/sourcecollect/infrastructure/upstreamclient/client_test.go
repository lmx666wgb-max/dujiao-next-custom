package upstreamclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/shopspring/decimal"
)

func TestClientAPIContractAndErrorMapping(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/account", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401,"message":"unauthorized"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{"username":"demo","email":"demo@example.com","balance":"12.50"}}`))
	})
	mux.HandleFunc("/api/v1/goods", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("rate") == "1" {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":[{"id":609,"name":"会员商品","price":"2.99","stock":5,"buy_limit":2,"wholesale_prices":[]},{"id":"610","name":"库存为零","price":1.5,"stock":0,"buy_limit":0,"wholesale_prices":[{"min":2,"price":"1.20"}]}]}`))
	})
	mux.HandleFunc("/api/v1/goods/609", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":0,"data":{"id":609,"name":"会员商品","price":"2.99","stock":5,"buy_limit":2,"wholesale_prices":[]}}`))
	})
	mux.HandleFunc("/api/v1/goods/404", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"message":"not found"}`))
	})
	mux.HandleFunc("/api/v1/goods/500", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := New(srv.Client())
	ctx := context.Background()

	info, err := client.Account(ctx, srv.URL, "good-token")
	if err != nil || info.Username != "demo" || info.Email != "demo@example.com" {
		t.Fatalf("account failed: %+v %v", info, err)
	}
	if _, err := client.Account(ctx, srv.URL, "bad-token"); !errors.Is(err, contract.ErrUpstreamAuth) {
		t.Fatalf("expected auth error, got %v", err)
	}

	goods, err := client.ListGoods(ctx, srv.URL, "good-token")
	if err != nil {
		t.Fatalf("list goods: %v", err)
	}
	if len(goods) != 2 {
		t.Fatalf("expected 2 goods, got %d", len(goods))
	}
	if goods[0].ID != "609" || !goods[0].Price.Equal(decimal.RequireFromString("2.99")) || goods[0].Stock != 5 || goods[0].BuyLimit != 2 {
		t.Fatalf("unexpected first goods: %+v", goods[0])
	}
	if goods[1].ID != "610" || !goods[1].Price.Equal(decimal.RequireFromString("1.50")) || string(goods[1].WholesalePrices) == "" {
		t.Fatalf("unexpected second goods: %+v", goods[1])
	}
	if _, err := client.ListGoods(ctx, srv.URL+"?rate=1", "good-token"); err != nil {
		// query in baseURL is stripped by normalizeBaseURL; rate limit is covered below by a dedicated server
	}

	item, err := client.GetGoods(ctx, srv.URL, "good-token", "609")
	if err != nil || item.Name != "会员商品" || item.Stock != 5 {
		t.Fatalf("get goods: %+v %v", item, err)
	}
	if _, err := client.GetGoods(ctx, srv.URL, "good-token", "404"); !errors.Is(err, contract.ErrUpstreamNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if _, err := client.GetGoods(ctx, srv.URL, "good-token", "500"); !errors.Is(err, contract.ErrUpstreamFailed) {
		t.Fatalf("expected upstream failed, got %v", err)
	}

	rateSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer rateSrv.Close()
	if _, err := client.ListGoods(ctx, rateSrv.URL, "tok"); !errors.Is(err, contract.ErrUpstreamRateLimit) {
		t.Fatalf("expected rate limit, got %v", err)
	}
	if _, err := client.GetGoods(ctx, rateSrv.URL, "tok", "1"); !errors.Is(err, contract.ErrUpstreamRateLimit) {
		t.Fatalf("expected rate limit on detail, got %v", err)
	}
}

func TestClientHomepageAndDescriptionParsing(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte(`<html><body>
<a class="tab-link" href="#group-all"><span class="tab-title">全部</span></a>
<a class="tab-link" href="#group-1"><span class="tab-title">电子产品</span></a>
<a class="tab-link" href="#group-2"><span class="tab-title">会员服务</span></a>
<div id="group-all">
  <div class="category-section"><h5 class="category-title">电子产品</h5><a class="home-card" href="/buy/101">A</a></div>
  <div class="category-section"><h5 class="category-title">会员服务</h5><a class="home-card" href="https://other.example/buy/609?ref=1">B</a></div>
</div>
<div id="group-1"><div class="category-section"><h5 class="category-title">电子产品</h5><a class="home-card" href="/buy/101">A</a></div></div>
<div id="group-2"><div class="category-section"><h5 class="category-title">会员服务</h5><a class="home-card" href="/buy/609">B</a></div></div>
</body></html>`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/buy/609", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><div class="js-product-description"><h5>商品标题</h5><p>说明：提供 2~3 天会员账号 😊<br>售出不退</p><p>第二段 &amp; 内容</p></div></body></html>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := New(srv.Client())
	ctx := context.Background()

	home, err := client.FetchHomepage(ctx, srv.URL)
	if err != nil {
		t.Fatalf("fetch homepage: %v", err)
	}
	if len(home.Categories) != 2 || home.Categories[0].Name != "电子产品" || home.Categories[1].ExternalID != "group-2" {
		t.Fatalf("unexpected categories: %+v", home.Categories)
	}
	if home.GoodCategories["101"] != "group-1" || home.GoodCategories["609"] != "group-2" {
		t.Fatalf("duplicate sections should map consistently: %+v", home.GoodCategories)
	}
	if home.GoodPaths["609"] != "/buy/609" {
		t.Fatalf("expected normalized path, got %q", home.GoodPaths["609"])
	}

	desc, err := client.FetchGoodsDescription(ctx, srv.URL, "/buy/609")
	if err != nil {
		t.Fatalf("fetch description: %v", err)
	}
	if !strings.Contains(desc, "😊") || !strings.Contains(desc, "第二段") || strings.Contains(desc, "商品标题") {
		t.Fatalf("unexpected description: %q", desc)
	}
	if !strings.Contains(desc, "\n") {
		t.Fatalf("description should preserve line breaks: %q", desc)
	}
	if _, err := client.FetchGoodsDescription(ctx, srv.URL, "/buy/404"); !errors.Is(err, contract.ErrUpstreamNotFound) {
		t.Fatalf("expected not found description, got %v", err)
	}
}
