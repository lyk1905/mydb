package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCatalogAndDetail(t *testing.T) {
	server := httptest.NewServer(securityHeaders(newMux()))
	defer server.Close()

	body := get(t, server.URL+"/", http.StatusOK)
	if !strings.Contains(body, "青瓷盖碗") || !strings.Contains(body, "亚麻桌旗") {
		t.Fatalf("catalog missing products: %s", body)
	}
	if !strings.Contains(body, "暂时缺货") && !strings.Contains(body, "缺货") {
		t.Fatalf("sold-out product not marked: %s", body)
	}

	tea := get(t, server.URL+"/?category=%E8%8C%B6%E5%99%A8", http.StatusOK)
	if !strings.Contains(tea, "紫砂小壶") || strings.Contains(tea, "黄铜书签") {
		t.Fatalf("category filter failed: %s", tea)
	}

	escaped := get(t, server.URL+"/?q=%3Cscript%3Ealert(1)%3C/script%3E", http.StatusOK)
	if strings.Contains(escaped, "<script>alert") || !strings.Contains(escaped, "&lt;script&gt;") {
		t.Fatalf("search query was not escaped: %s", escaped)
	}

	detail := get(t, server.URL+"/products/yixing-pot", http.StatusOK)
	if !strings.Contains(detail, "朱泥") || !strings.Contains(detail, "¥420.00") {
		t.Fatalf("detail page incomplete: %s", detail)
	}
	if strings.Contains(get(t, server.URL+"/static/style.css", http.StatusOK), "南巷") {
		t.Fatal("stylesheet should be css, not the page")
	}
	get(t, server.URL+"/products/missing-pot", http.StatusNotFound)
	get(t, server.URL+"/nope", http.StatusNotFound)
}

func TestProductAPI(t *testing.T) {
	server := httptest.NewServer(securityHeaders(newMux()))
	defer server.Close()

	response, err := http.Get(server.URL + "/api/products?q=胡桃")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status %d", response.StatusCode)
	}
	var payload struct {
		Total    int       `json:"total"`
		Products []Product `json:"products"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Total != 1 || payload.Products[0].ID != "walnut-holder" {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	one := get(t, server.URL+"/api/products/cedar-incense", http.StatusOK)
	if !strings.Contains(one, `"priceCents":6800`) {
		t.Fatalf("product json: %s", one)
	}
	get(t, server.URL+"/api/products/not-real", http.StatusNotFound)
	get(t, server.URL+"/api/products?category=nope", http.StatusBadRequest)
	get(t, server.URL+"/?q="+strings.Repeat("香", 41), http.StatusBadRequest)
}

func get(t *testing.T, url string, status int) string {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status {
		t.Fatalf("%s: got %d want %d body %s", url, response.StatusCode, status, body)
	}
	return string(body)
}
