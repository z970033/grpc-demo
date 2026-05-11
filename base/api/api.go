package api

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"grpc-demo/base/log"
	"grpc-demo/pkg/apperr"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/trace"
)

type (
	// BaseAPIConf 定義 API 基礎設定
	BaseAPIConf struct {
		Name string
		URL  string
		Host string
		//nolint:staticcheck // optional、default 是 go-zero 框架使用
		Port string `json:",optional,default="`
		//nolint:staticcheck // 同上
		Timeout time.Duration `json:",default=30s"`
		Headers map[string]string
		//nolint:staticcheck // 同上
		Proxy string `json:",optional,default="` // 預設空字串，不走 proxy
		//nolint:staticcheck // 同上
		TLSInsecure bool `json:",default=true"` // 預設跳過憑證驗證
		//nolint:staticcheck // 同上
		SlowLogThreshold time.Duration `json:",default=1s"` // 慢請求閾值，超過此時間記錄 slow log
	}

	// BaseClient 封裝 resty.Client，提供統一的 API 呼叫介面與設定
	BaseClient struct {
		client *resty.Client
		name   string
	}

	// Client 定義 API 呼叫介面
	Client interface {
		SetHeader(key, value string)
		Get(ctx context.Context, targetURL string, query map[string]any, opts ...RequestOption) (*resty.Response, error)
		PostRaw(ctx context.Context, url string, body any, opts ...RequestOption) (*resty.Response, error)
		PostForm(ctx context.Context, url string, form map[string]string, opts ...RequestOption) (*resty.Response, error)
		PutRaw(ctx context.Context, url string, body any, opts ...RequestOption) (*resty.Response, error)
		PutForm(ctx context.Context, url string, form map[string]string, opts ...RequestOption) (*resty.Response, error)
		DeleteRaw(ctx context.Context, url string, body any, opts ...RequestOption) (*resty.Response, error)
		DeleteForm(ctx context.Context, url string, form map[string]string, opts ...RequestOption) (*resty.Response, error)
	}

	// RespBody 回傳資料
	RespBody interface {
		IsSuccess() bool
		ErrCode() string
		ErrMsg() string
	}

	// ErrorHandler 定義了檢查 API Response 的自訂錯誤處理函式類型
	ErrorHandler func(body RespBody) error

	// RequestOption 定義「單次 request 的客製化行為」
	RequestOption func(*resty.Request)
)

var (
	_ Client = (*BaseClient)(nil)

	// headerMaskList 需要遮罩的 header 白名單
	headerMaskList = map[string]struct{}{}
)

// NewBase 建立新的 BaseClient 實例，並依據 BaseAPIConf 初始化連線與設定
//
//nolint:gocritic // cfg 為設定檔，刻意使用值傳遞確保不可變
func NewBase(cfg BaseAPIConf) *BaseClient {
	// Transport 配置
	transport := &http.Transport{
		Proxy: func(_ *http.Request) (*url.URL, error) {
			if cfg.Proxy != "" {
				return url.Parse(cfg.Proxy)
			}
			return nil, nil
		},
		// #nosec G402 // 允許測試環境跳過憑證驗證
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.TLSInsecure, // 是否跳過憑證驗證
		},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2: true,
		MaxIdleConns:      100,
		IdleConnTimeout:   90 * time.Second,
	}

	// 自訂 http.Client
	hc := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
	}

	baseURL := cfg.URL

	// 如果有 port，就補上
	if cfg.Port != "" && !strings.Contains(baseURL, ":"+cfg.Port) {
		baseURL = fmt.Sprintf("%s:%s", baseURL, cfg.Port)
	}

	// 建立 Resty client
	client := resty.NewWithClient(hc).
		SetBaseURL(baseURL).
		SetHeaders(cfg.Headers)

	// 如果 cfg.Host 有值，每個 request 都覆寫 req.Host
	if cfg.Host != "" {
		client.OnBeforeRequest(func(_ *resty.Client, r *resty.Request) error {
			r.SetHeader("Host", cfg.Host)
			return nil
		})
	}

	client.OnAfterResponse(func(_ *resty.Client, r *resty.Response) error {
		ctx := r.Request.Context()

		cost := time.Since(r.Request.Time) // 請求花費時間

		params, encryptErr := log.EncryptData(extractParams(r), []byte(log.EncryptKey))
		if encryptErr != nil {
			logc.Error(ctx, "Api參數加密失敗：", encryptErr)
		}

		u := *r.Request.RawRequest.URL
		u.RawQuery = "" // 抹除參數，防止加密前的參數外洩
		u.Fragment = ""

		// slow log 不受 AutoTrace 控制，直接記錄
		threshold := log.GetSlowLogThreshold(ctx, cfg.Name+":"+r.Request.RawRequest.URL.Path, cfg.SlowLogThreshold)
		if threshold > 0 && cost >= threshold {
			slowEntry := log.APISlowLogEntry{
				BaseSlowLogEntry: log.BaseSlowLogEntry{
					Type:    "Api",
					Content: fmt.Sprintf("耗時: %.3fs (閾值: %.3fs)", cost.Seconds(), threshold.Seconds()),
				},
				Name:   cfg.Name,
				Method: r.Request.Method,
				URL:    u.String(), // 乾淨的 URL (只有 Scheme + Host + Path),
				Params: params,
			}

			log.AddSlowLog(ctx, slowEntry)
		}

		// 未開啟自動流線記錄，跳過所有計算
		if !log.IsAutoTrace(ctx) {
			return nil
		}

		// 這邊取 Content-Type header
		contentType := r.Request.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "(none)"
		}

		_, file, line, ok := runtime.Caller(6)
		caller := "unknown:0"

		if ok {
			caller = fmt.Sprintf("%s:%d", file, line)
		}

		entry := &log.APIEntry{
			BaseLogEntry: log.BaseLogEntry{
				Type:        "Api",
				Content:     fmt.Sprintf("[Method] %s | [Content-Type] %s", r.Request.Method, contentType),
				Timestamp:   time.Now(),
				DurationSec: cost.Seconds(),
			},
			Name:    cfg.Name,
			URL:     u.String(), // 乾淨的 URL (只有 Scheme + Host + Path)
			Status:  r.StatusCode(),
			Param:   params,
			Caller:  caller,
			Headers: buildHeaders(r.Request.Header),
		}

		log.AddLog(ctx, entry)

		return nil
	})

	return &BaseClient{
		client: client,
		name:   cfg.Name,
	}
}

// SetHeader 設定 BaseClient 的預設 HTTP Header
func (b *BaseClient) SetHeader(key, value string) {
	if b == nil || b.client == nil {
		return
	}

	b.client.SetHeader(key, value)
}

func (b *BaseClient) newRequest(ctx context.Context, opts ...RequestOption) *resty.Request {
	req := b.client.R().
		SetContext(context.WithoutCancel(ctx)).
		SetHeader("trace", trace.TraceIDFromContext(ctx))

	for _, opt := range opts {
		opt(req)
	}

	return req
}

// Get 封裝 GET 請求（支援 array query）
func (b *BaseClient) Get(ctx context.Context, targetURL string, query map[string]any, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...)

	if len(query) > 0 {
		values := url.Values{}

		for key, val := range query {
			if val == nil {
				continue
			}

			switch v := val.(type) {
			case string:
				values.Add(key, v)

			case int, int32, int64:
				values.Add(key, fmt.Sprint(v))

			case uint, uint32, uint64:
				values.Add(key, fmt.Sprint(v))

			case []string:
				for _, item := range v {
					values.Add(key+"[]", item)
				}

			case []int:
				for _, item := range v {
					values.Add(key+"[]", strconv.Itoa(item))
				}

			case []int64:
				for _, item := range v {
					values.Add(key+"[]", strconv.FormatInt(item, 10))
				}

			case []uint64:
				for _, item := range v {
					values.Add(key+"[]", strconv.FormatUint(item, 10))
				}

			default:
				values.Add(key, fmt.Sprint(v))
			}
		}

		if len(values) > 0 {
			req.SetQueryParamsFromValues(values)
		}
	}

	resp, err := req.Get(targetURL)

	return resp, err
}

// PostRaw 發送 JSON (raw body)
func (b *BaseClient) PostRaw(ctx context.Context, targetURL string, body any, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...).
		SetHeader("Content-Type", "application/json").
		SetBody(body)

	return req.Post(targetURL)
}

// PostForm 發送 x-www-form-urlencoded 表單
func (b *BaseClient) PostForm(ctx context.Context, targetURL string, form map[string]string, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetFormData(form)

	return req.Post(targetURL)
}

// PutRaw 執行 PUT 請求，傳送原始 JSON 或字串內容
func (b *BaseClient) PutRaw(ctx context.Context, targetURL string, body any, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...).
		SetBody(body)

	return req.Put(targetURL)
}

// PutForm 執行 PUT 請求，使用表單格式傳送資料
func (b *BaseClient) PutForm(ctx context.Context, targetURL string, form map[string]string, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetFormData(form)

	return req.Put(targetURL)
}

// DeleteRaw 執行 DELETE 請求，傳送原始 JSON 或字串內容
func (b *BaseClient) DeleteRaw(ctx context.Context, targetURL string, body any, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...)
	if body != nil {
		req.SetBody(body)
	}

	return req.Delete(targetURL)
}

// DeleteForm 執行 DELETE 請求，使用表單格式傳送資料
func (b *BaseClient) DeleteForm(ctx context.Context, targetURL string, form map[string]string, opts ...RequestOption) (*resty.Response, error) {
	req := b.newRequest(ctx, opts...).
		SetHeader("Content-Type", "application/x-www-form-urlencoded")
	if form != nil {
		req.SetFormData(form)
	}

	return req.Delete(targetURL)
}

// ParseResponse 解析 HTTP 回應內容，並可將 JSON 反序列化成指定結構
func (b *BaseClient) ParseResponse(resp *resty.Response, out any) error {
	if resp == nil {
		return fmt.Errorf("nil response")
	}

	if err := json.Unmarshal(resp.Body(), out); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}

// ResultToJSONLog 將任意資料轉成單行 JSON 並用 logc.Info 輸出
func (b *BaseClient) ResultToJSONLog(ctx context.Context, v any) {
	jsonData, err := json.Marshal(v)
	if err != nil {
		logc.Errorf(ctx, "failed to marshal: %v", err)
		return
	}

	logc.Info(ctx, string(jsonData))
}

// CheckResponse 解析並檢查 API Response
func (b *BaseClient) CheckResponse(resp *resty.Response, body RespBody, handler ...ErrorHandler) error {
	if resp == nil {
		return fmt.Errorf("nil response")
	}

	// 取得請求與回應的詳細資訊
	req := resp.Request
	reqURL := req.URL
	method := req.Method
	duration := resp.Time() // 取得耗時
	reqBody := req.Body

	if !resp.IsSuccess() {
		logc.Errorf(req.Context(),
			"[API Error - Http] Method: %s | URL: %s | Status: %d | Duration: %v | Request: %v | Response: %s",
			method, reqURL, resp.StatusCode(), duration, reqBody, resp.String(),
		)

		return fmt.Errorf("http code is %d", resp.StatusCode())
	}

	if err := json.Unmarshal(resp.Body(), body); err != nil {
		logc.Errorf(req.Context(),
			"[API Error - Unmarshal] Method: %s | URL: %s | Status: %d | Duration: %v | Request: %v | Response: %s",
			method, reqURL, resp.StatusCode(), duration, reqBody, resp.String(),
		)

		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !body.IsSuccess() {
		if len(handler) > 0 && handler[0] != nil {
			return handler[0](body) // 使用 handler 判斷
		}

		return apperr.TargetCodeReplMsg(body.ErrCode(), body.ErrMsg())
	}

	return nil
}

// GetWithQueryString 封裝 GET 請求 (map key 可帶入多個value)
func (b *BaseClient) GetWithQueryString(ctx context.Context, targetURL, queryString string) (*resty.Response, error) {
	req := b.newRequest(ctx)

	if queryString != "" {
		req.SetQueryString(queryString) // 將 map key 內 多個value，轉成 ?key[]=value&key[]=value2...
	}

	resp, err := req.Get(targetURL)

	//nolint:wrapcheck // 我需要保留原始錯誤以供上層判斷
	return resp, err
}

// WithSlowLogThreshold 設定此次請求的 slow log 閾值
func (b *BaseClient) WithSlowLogThreshold(ctx context.Context, path string, threshold time.Duration) context.Context {
	return log.WithSlowLogThreshold(ctx, b.name+":"+path, threshold)
}

// WithHeader 設定單一 Header（只影響當次 request）
func WithHeader(key, value string) RequestOption {
	return func(r *resty.Request) {
		r.SetHeader(key, value)
	}
}

// WithHeaders 批次設定多個 Header（只影響當次 request）
func WithHeaders(headers map[string]string) RequestOption {
	return func(r *resty.Request) {
		r.SetHeaders(headers)
	}
}

// maskHeader 將 header 值保留前三碼，其餘以 ****** 遮罩
// 例如：12345678 → 123***
// 例如：ab       → ****** （小於三碼全部遮罩）
func maskHeader(value string) string {
	runes := []rune(value)
	if len(runes) <= 3 {
		return "******"
	}

	return string(runes[:3]) + "***"
}

// buildHeaders 整理 header，白名單內的值進行遮罩
func buildHeaders(header http.Header) map[string]string {
	result := make(map[string]string, len(header))
	for k, v := range header {
		if len(v) == 0 {
			continue
		}

		if _, ok := headerMaskList[k]; ok {
			result[k] = maskHeader(v[0])
		} else {
			result[k] = v[0]
		}
	}

	return result
}

// extractParams 從 resty request 取出請求參數
func extractParams(r *resty.Response) string {
	if r.Request.Method == http.MethodGet {
		return r.Request.RawRequest.URL.RawQuery
	}

	// POST/PUT/PATCH 的 body
	if r.Request.Body != nil {
		switch b := r.Request.Body.(type) {
		case []byte:
			return string(b)
		case string:
			return b
		default:
			// 嘗試轉 JSON
			if jsonBytes, err := json.Marshal(b); err == nil {
				return string(jsonBytes)
			}
		}
	}

	// 當使用 SetFormData() 時
	if len(r.Request.FormData) > 0 {
		formMap := make(map[string]string, len(r.Request.FormData))
		for k, v := range r.Request.FormData {
			if len(v) > 0 {
				formMap[k] = v[0]
			}
		}

		if jsonBytes, err := json.Marshal(formMap); err == nil {
			return string(jsonBytes)
		}
	}

	return ""
}
