package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed templates static
var assets embed.FS

var (
	idPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	pages     = template.Must(template.New("page.html").Funcs(template.FuncMap{
		"swatch": func(value any) template.HTML {
			switch product := value.(type) {
			case Product:
				return template.HTML(markSVG(product))
			case *Product:
				if product == nil {
					return ""
				}
				return template.HTML(markSVG(*product))
			default:
				return ""
			}
		},
		"price": formatPrice,
		"stock": stockLabel,
	}).ParseFS(assets, "templates/page.html"))
)

func serve(listener net.Listener) error {
	server := &http.Server{
		Handler:           securityHeaders(newMux()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}
	return server.Serve(listener)
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	static, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /api/products", handleProductsAPI)
	mux.HandleFunc("GET /api/products/{id}", handleProductAPI)
	mux.HandleFunc("GET /products/{id}", handleProductPage)
	mux.HandleFunc("GET /", handleCatalog)
	return mux
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; style-src 'self'; script-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func handleCatalog(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderMissing(w)
		return
	}
	category, query, ok := readFilters(w, r)
	if !ok {
		return
	}
	matched := filterProducts(category, query)
	data := pageData{
		Title:      "南巷",
		Page:       "catalog",
		Query:      query,
		Category:   category,
		Categories: categoryLinks(category, query),
		Products:   matched,
		Total:      len(matched),
	}
	render(w, data)
}

func handleProductPage(w http.ResponseWriter, r *http.Request) {
	product, ok := productByRequest(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	data := pageData{
		Title:      product.Name + " · 南巷",
		Page:       "detail",
		Categories: categoryLinks("", ""),
		Current:    &product,
		Related:    relatedProducts(product, 3),
	}
	render(w, data)
}

func handleProductsAPI(w http.ResponseWriter, r *http.Request) {
	category, query, ok := readFilters(w, r)
	if !ok {
		return
	}
	matched := filterProducts(category, query)
	writeJSON(w, http.StatusOK, map[string]any{
		"category": category,
		"query":    query,
		"total":    len(matched),
		"products": matched,
	})
}

func handleProductAPI(w http.ResponseWriter, r *http.Request) {
	product, ok := productByRequest(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func productByRequest(w http.ResponseWriter, r *http.Request, id string) (Product, bool) {
	if !idPattern.MatchString(id) {
		http.NotFound(w, r)
		return Product{}, false
	}
	product, ok := findProduct(id)
	if !ok {
		http.NotFound(w, r)
		return Product{}, false
	}
	return product, true
}

func readFilters(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	if !knownCategory(category) {
		http.Error(w, "未知分类", http.StatusBadRequest)
		return "", "", false
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(query) > 40 {
		http.Error(w, "搜索词过长", http.StatusBadRequest)
		return "", "", false
	}
	return category, query, true
}

type categoryLink struct {
	Name   string
	Href   string
	Active bool
}

type pageData struct {
	Title      string
	Page       string
	Query      string
	Category   string
	Categories []categoryLink
	Products   []Product
	Current    *Product
	Related    []Product
	Total      int
}

func categoryLinks(active, query string) []categoryLink {
	links := make([]categoryLink, 0, len(categories)+1)
	links = append(links, categoryLink{Name: "全部", Href: catalogHref("", query), Active: active == ""})
	for _, name := range categories {
		links = append(links, categoryLink{Name: name, Href: catalogHref(name, query), Active: name == active})
	}
	return links
}

func catalogHref(category, query string) string {
	values := url.Values{}
	if category != "" {
		values.Set("category", category)
	}
	if query != "" {
		values.Set("q", query)
	}
	if encoded := values.Encode(); encoded != "" {
		return "/?" + encoded
	}
	return "/"
}

func render(w http.ResponseWriter, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pages.ExecuteTemplate(w, "page.html", data); err != nil {
		http.Error(w, "页面渲染失败", http.StatusInternalServerError)
	}
}

func renderMissing(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_ = pages.ExecuteTemplate(w, "page.html", pageData{Title: "没有这件器物 · 南巷", Page: "missing"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func formatPrice(cents int) string {
	return fmt.Sprintf("¥%d.%02d", cents/100, cents%100)
}

func stockLabel(stock int) string {
	if stock <= 0 {
		return "暂时缺货"
	}
	return fmt.Sprintf("现货 %d", stock)
}

func markSVG(product Product) string {
	palette := [][2]string{
		{"#b84324", "#f3d7c4"},
		{"#3f5c4b", "#d7e3d6"},
		{"#a8843d", "#f4e4bf"},
		{"#2f4562", "#d5deea"},
		{"#6d3a49", "#f0d6de"},
		{"#3e4d34", "#e3edcc"},
	}
	pair := palette[product.Tone%len(palette)]
	ink, paper := pair[0], pair[1]
	var motif string
	switch product.Tone % 4 {
	case 0:
		motif = fmt.Sprintf(`<circle cx="100" cy="78" r="34" fill="none" stroke="%s" stroke-width="7"/><circle cx="100" cy="78" r="10" fill="%s"/>`, ink, ink)
	case 1:
		motif = fmt.Sprintf(`<path d="M28 96c24-28 40-28 64 0s40 28 80 0" fill="none" stroke="%s" stroke-width="7" stroke-linecap="round"/><path d="M28 112c24-28 40-28 64 0s40 28 80 0" fill="none" stroke="%s" stroke-width="7" stroke-linecap="round"/>`, ink, ink)
	case 2:
		motif = fmt.Sprintf(`<rect x="62" y="42" width="76" height="76" fill="none" stroke="%s" stroke-width="7"/><path d="M62 80h76M100 42v76" stroke="%s" stroke-width="7"/>`, ink, ink)
	default:
		motif = fmt.Sprintf(`<path d="M40 108 L100 40 L160 108Z" fill="none" stroke="%s" stroke-width="7" stroke-linejoin="round"/><path d="M70 108 L100 74 L130 108Z" fill="%s"/>`, ink, ink)
	}
	return fmt.Sprintf(`<svg viewBox="0 0 200 156" xmlns="http://www.w3.org/2000/svg" aria-hidden="true"><rect width="200" height="156" fill="%s"/>%s</svg>`, paper, motif)
}
