package scraper

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/dop251/goja"
)

func (s *DynamicScraper) injectStdlib(ctx context.Context, vm *goja.Runtime, cfg map[string]any) {
	vm.Set("log", func(level, msg string) {
		Log(ctx, level, msg)
	})

	vm.Set("console", map[string]any{
		"log": func(args ...any) {
			Log(ctx, "info", fmt.Sprint(args...))
		},
		"error": func(args ...any) {
			Log(ctx, "error", fmt.Sprint(args...))
		},
	})

	vm.Set("extractText", func(html string, selector string) string {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return ""
		}
		return doc.Find(selector).First().Text()
	})

	vm.Set("btoa", func(str string) string {
		return base64.StdEncoding.EncodeToString([]byte(str))
	})
	vm.Set("atob", func(encoded string) string {
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return ""
		}
		return string(decoded)
	})
	vm.Set("md5", func(input string) string {
		hash := md5.Sum([]byte(input))
		return hex.EncodeToString(hash[:])
	})

	vm.Set("sleep", func(ms int) {
		select {
		case <-time.After(time.Duration(ms) * time.Millisecond):
		case <-ctx.Done():
			vm.Interrupt("context cancelled")
		}
	})

	vm.Set("saveJob", func(job map[string]any) error {
		return s.parseAndSaveJob(ctx, job)
	})

	vm.Set("config", cfg)

	globalCfg := GetGlobalConfig(ctx)
	vm.Set("global", map[string]any{
		"keywords":         globalCfg.Keywords,
		"banned_keywords":  globalCfg.BannedKeywords,
		"banned_companies": globalCfg.BannedCompanies,
	})

	s.injectFetch(ctx, vm)
	s.injectDOM(vm)
	s.injectFilter(vm)
	s.injectBuiltins(vm)
}

var fetchClient = &http.Client{Timeout: 15 * time.Second}

func (s *DynamicScraper) injectFetch(ctx context.Context, vm *goja.Runtime) {
	vm.Set("fetch", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) == 0 {
			panic(vm.NewGoError(fmt.Errorf("fetch: url argument required")))
		}
		rawURL := call.Arguments[0].String()

		method := "GET"
		var body string
		headers := map[string]string{}

		if len(call.Arguments) > 1 && !goja.IsUndefined(call.Arguments[1]) && !goja.IsNull(call.Arguments[1]) {
			opts := call.Arguments[1].ToObject(vm)
			if m := opts.Get("method"); m != nil && !goja.IsUndefined(m) {
				method = m.String()
			}
			if b := opts.Get("body"); b != nil && !goja.IsUndefined(b) {
				body = b.String()
			}
			if h := opts.Get("headers"); h != nil && !goja.IsUndefined(h) {
				hobj := h.ToObject(vm)
				for _, k := range hobj.Keys() {
					headers[k] = hobj.Get(k).String()
				}
			}
		}

		var bodyReader io.Reader
		if body != "" {
			bodyReader = strings.NewReader(body)
		}

		req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
		if err != nil {
			panic(vm.NewGoError(err))
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := fetchClient.Do(req)
		if err != nil {
			panic(vm.NewGoError(err))
		}
		defer resp.Body.Close()

		limitReader := io.LimitReader(resp.Body, 5*1024*1024)
		bodyBytes, err := io.ReadAll(limitReader)
		if err != nil {
			panic(vm.NewGoError(err))
		}
		bodyStr := string(bodyBytes)

		respHeaders := map[string]any{}
		for k, vals := range resp.Header {
			respHeaders[strings.ToLower(k)] = strings.Join(vals, ", ")
		}

		result := map[string]any{
			"status": resp.StatusCode,
			"ok":     resp.StatusCode >= 200 && resp.StatusCode < 300,
			"url":    resp.Request.URL.String(),
			"headers": respHeaders,
			"text": func() string {
				return bodyStr
			},
			"json": func() (any, error) {
				var out any
				if jerr := json.Unmarshal([]byte(bodyStr), &out); jerr != nil {
					return nil, jerr
				}
				return out, nil
			},
		}

		return vm.ToValue(result)
	})
}

func (s *DynamicScraper) injectDOM(vm *goja.Runtime) {
	vm.Set("extractAll", func(html, selector string) []string {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return []string{}
		}
		var out []string
		doc.Find(selector).Each(func(_ int, s *goquery.Selection) {
			out = append(out, s.Text())
		})
		if out == nil {
			return []string{}
		}
		return out
	})

	vm.Set("extractAttr", func(html, selector, attr string) string {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return ""
		}
		val, _ := doc.Find(selector).First().Attr(attr)
		return val
	})

	vm.Set("extractAllAttrs", func(html, selector, attr string) []string {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return []string{}
		}
		var out []string
		doc.Find(selector).Each(func(_ int, s *goquery.Selection) {
			if val, exists := s.Attr(attr); exists {
				out = append(out, val)
			}
		})
		if out == nil {
			return []string{}
		}
		return out
	})

	vm.Set("extractLinks", func(html, selector, baseURL string) []string {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return []string{}
		}
		var base *url.URL
		if baseURL != "" {
			base, err = url.Parse(baseURL)
			if err != nil {
				base = nil
			}
		}
		var out []string
		doc.Find(selector).Each(func(_ int, s *goquery.Selection) {
			href, exists := s.Attr("href")
			if !exists {
				return
			}
			if base != nil {
				ref, err := url.Parse(href)
				if err != nil {
					return
				}
				out = append(out, base.ResolveReference(ref).String())
			} else {
				out = append(out, href)
			}
		})
		if out == nil {
			return []string{}
		}
		return out
	})
}
func (s *DynamicScraper) injectFilter(vm *goja.Runtime) {
	readStrings := func(key string) []string {
		globalObj := vm.Get("global").ToObject(vm)
		v, _ := globalObj.Get(key).Export().([]string)
		return v
	}

	matchesKeywords := func(text string) bool {
		keywords := readStrings("keywords")
		if len(keywords) == 0 {
			return false
		}
		lower := strings.ToLower(text)
		for _, kw := range keywords {
			if strings.Contains(lower, strings.ToLower(kw)) {
				return true
			}
		}
		return false
	}

	isBanned := func(title, company string) bool {
		lowerTitle := strings.ToLower(title)
		for _, kw := range readStrings("banned_keywords") {
			if strings.Contains(lowerTitle, strings.ToLower(kw)) {
				return true
			}
		}
		lowerCompany := strings.ToLower(company)
		for _, c := range readStrings("banned_companies") {
			if strings.Contains(lowerCompany, strings.ToLower(c)) {
				return true
			}
		}
		return false
	}

	vm.Set("matchesKeywords", matchesKeywords)
	vm.Set("isBanned", isBanned)
	vm.Set("shouldSaveJob", func(title, company string) bool {
		return matchesKeywords(title) && !isBanned(title, company)
	})
}
func (s *DynamicScraper) injectBuiltins(vm *goja.Runtime) {
	vm.Set("encodeURIComponent", func(str string) string {
		const unreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"
		var buf strings.Builder
		for _, b := range []byte(str) {
			if strings.IndexByte(unreserved, b) >= 0 {
				buf.WriteByte(b)
			} else {
				fmt.Fprintf(&buf, "%%%02X", b)
			}
		}
		return buf.String()
	})
	vm.Set("decodeURIComponent", func(encoded string) string {
		decoded, err := url.PathUnescape(encoded)
		if err != nil {
			return encoded
		}
		return decoded
	})
	vm.Set("sha256", func(input string) string {
		hash := sha256.Sum256([]byte(input))
		return hex.EncodeToString(hash[:])
	})
}
