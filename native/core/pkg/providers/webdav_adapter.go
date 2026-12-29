package providers

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"onedisk/pkg/config"
	"onedisk/pkg/provider"
)

// PresetEndpoint returns the official WebDAV endpoint for services that support
// simple login + app-password access without custom OAuth app keys.
func PresetEndpoint(service provider.ServiceType) string {
	switch service {
	case provider.ServiceYandex:
		return "https://webdav.yandex.ru"
	case provider.ServiceMailRu:
		return "https://webdav.cloud.mail.ru"
	case provider.ServiceKoofr:
		return "https://app.koofr.net/dav/Koofr"
	case provider.ServicePCloud:
		return "https://webdav.pcloud.com"
	case provider.ServiceBox:
		return "https://dav.box.com/dav"
	default:
		return ""
	}
}

// WebDAVAdapter connects directly to real WebDAV-compatible cloud storages
// (Yandex Disk, Mail.ru Cloud, Koofr, pCloud, Box, Nextcloud, ownCloud, custom servers)
// using only Go stdlib. Zero external servers, zero telemetry.
type WebDAVAdapter struct {
	acct     config.AccountConfig
	endpoint string
	username string
	password string
	client   *http.Client
}

func NewWebDAVAdapter(acct config.AccountConfig, secret string) (provider.StorageProvider, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(acct.Endpoint), "/")
	if endpoint == "" {
		endpoint = PresetEndpoint(acct.Service)
	}
	if endpoint == "" {
		return nil, errors.New("укажите адрес WebDAV-сервера")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return nil, errors.New("некорректный URL сервера (нужен https:// или http://)")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext
	transport.TLSHandshakeTimeout = 15 * time.Second
	transport.ResponseHeaderTimeout = 30 * time.Second
	transport.IdleConnTimeout = 90 * time.Second

	if acct.Proxy.Enabled && strings.TrimSpace(acct.Proxy.Address) != "" {
		scheme := strings.ToLower(strings.TrimSpace(acct.Proxy.Protocol))
		if scheme == "" {
			scheme = "http"
		}
		proxyURL := &url.URL{
			Scheme: scheme,
			Host:   strings.TrimSpace(acct.Proxy.Address),
		}
		if acct.Proxy.Username != "" {
			proxyURL.User = url.UserPassword(acct.Proxy.Username, acct.Proxy.Password)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	username := strings.TrimSpace(acct.Username)
	if username == "" {
		username = strings.TrimSpace(acct.LoginHint)
	}

	return &WebDAVAdapter{
		acct:     acct,
		endpoint: endpoint,
		username: username,
		password: secret,
		// Без общего Timeout на http.Client, чтобы большие загрузки/скачивания не обрывались через 60 сек.
		client: &http.Client{
			Transport: transport,
		},
	}, nil
}

func (w *WebDAVAdapter) ID() string                    { return w.acct.ID }
func (w *WebDAVAdapter) Service() provider.ServiceType { return w.acct.Service }

func (w *WebDAVAdapter) fullURL(remotePath string) string {
	cleaned := strings.Trim(path.Clean("/"+strings.TrimSpace(remotePath)), "/")
	if cleaned == "" {
		return w.endpoint + "/"
	}
	parts := strings.Split(cleaned, "/")
	for i, seg := range parts {
		parts[i] = url.PathEscape(seg)
	}
	return w.endpoint + "/" + strings.Join(parts, "/")
}

func (w *WebDAVAdapter) newRequest(ctx context.Context, method string, targetURL string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, err
	}
	if w.username != "" || w.password != "" {
		req.SetBasicAuth(w.username, w.password)
	}
	req.Header.Set("User-Agent", "OneDisk/1.0")
	return req, nil
}

func mapHTTPStatus(status int, body string) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return provider.ErrTokenExpired
	case http.StatusNotFound:
		return provider.ErrNotFound
	case http.StatusTooManyRequests:
		return provider.ErrRateLimited
	case http.StatusRequestEntityTooLarge, http.StatusInsufficientStorage:
		return provider.ErrFileTooLarge
	case http.StatusConflict, http.StatusPreconditionFailed:
		return provider.ErrConflict
	default:
		msg := strings.TrimSpace(body)
		if len(msg) > 160 {
			msg = msg[:160]
		}
		if msg != "" {
			return fmt.Errorf("сервер вернул HTTP %d: %s", status, msg)
		}
		return fmt.Errorf("сервер вернул HTTP %d", status)
	}
}

type davMultiStatus struct {
	Responses []davResponse `xml:"response"`
}

type davResponse struct {
	Href     string        `xml:"href"`
	Propstat []davPropstat `xml:"propstat"`
}

type davPropstat struct {
	Prop   davProp `xml:"prop"`
	Status string  `xml:"status"`
}

type davProp struct {
	DisplayName   string          `xml:"displayname"`
	ContentLength string          `xml:"getcontentlength"`
	LastModified  string          `xml:"getlastmodified"`
	ETag          string          `xml:"getetag"`
	ResourceType  davResourceType `xml:"resourcetype"`
	QuotaUsed     string          `xml:"quota-used-bytes"`
	QuotaAvail    string          `xml:"quota-available-bytes"`
}

type davResourceType struct {
	Collection *struct{} `xml:"collection"`
}

func (w *WebDAVAdapter) propfind(ctx context.Context, remotePath string, depth string, body string) (*davMultiStatus, error) {
	req, err := w.newRequest(ctx, "PROPFIND", w.fullURL(remotePath), strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Depth", depth)
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")

	resp, err := w.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", provider.ErrNetworkOffline, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusMultiStatus && resp.StatusCode != http.StatusOK {
		return nil, mapHTTPStatus(resp.StatusCode, string(raw))
	}
	var ms davMultiStatus
	if err := xml.Unmarshal(raw, &ms); err != nil {
		return nil, fmt.Errorf("ошибка разбора ответа WebDAV: %w", err)
	}
	return &ms, nil
}

func extractOKProp(r davResponse) (davProp, bool) {
	for _, ps := range r.Propstat {
		if strings.Contains(ps.Status, " 200 ") || ps.Status == "" {
			return ps.Prop, true
		}
	}
	return davProp{}, false
}

func decodeHrefPath(href string) string {
	// url.Parse уже декодирует percent-encoding в u.Path ровно один раз.
	if u, err := url.Parse(href); err == nil {
		return path.Clean("/" + strings.TrimPrefix(u.Path, "/"))
	}
	decoded, err := url.PathUnescape(href)
	if err != nil {
		decoded = href
	}
	return path.Clean("/" + strings.TrimPrefix(decoded, "/"))
}

func endpointBasePath(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return ""
	}
	return strings.TrimRight(u.Path, "/")
}

func relativeFromHref(endpoint string, href string) string {
	full := decodeHrefPath(href)
	base := endpointBasePath(endpoint)
	if base != "" {
		if full == base {
			return "/"
		}
		if strings.HasPrefix(full, base+"/") {
			return path.Clean("/" + strings.TrimPrefix(full, base+"/"))
		}
	}
	return full
}

func parseDAVTime(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	if t, err := http.ParseTime(raw); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t
	}
	return time.Time{}
}

func (w *WebDAVAdapter) Quota(ctx context.Context) (provider.Quota, error) {
	const quotaXML = `<?xml version="1.0" encoding="utf-8"?>
<D:propfind xmlns:D="DAV:">
  <D:prop>
    <D:quota-available-bytes/>
    <D:quota-used-bytes/>
  </D:prop>
</D:propfind>`
	ms, err := w.propfind(ctx, "/", "0", quotaXML)
	if err != nil {
		return provider.Quota{}, err
	}
	var q provider.Quota
	if len(ms.Responses) > 0 {
		if prop, ok := extractOKProp(ms.Responses[0]); ok {
			used, _ := strconv.ParseInt(strings.TrimSpace(prop.QuotaUsed), 10, 64)
			free, _ := strconv.ParseInt(strings.TrimSpace(prop.QuotaAvail), 10, 64)
			if used < 0 {
				used = 0
			}
			if free < 0 {
				free = 0
			}
			q.UsedBytes = used
			q.FreeBytes = free
			q.TotalBytes = used + free
		}
	}
	return q, nil
}

func (w *WebDAVAdapter) List(ctx context.Context, remotePath string) ([]provider.Entry, error) {
	const listXML = `<?xml version="1.0" encoding="utf-8"?>
<D:propfind xmlns:D="DAV:">
  <D:prop>
    <D:displayname/>
    <D:getcontentlength/>
    <D:getlastmodified/>
    <D:getetag/>
    <D:resourcetype/>
  </D:prop>
</D:propfind>`
	target := path.Clean("/" + strings.TrimSpace(remotePath))
	ms, err := w.propfind(ctx, target, "1", listXML)
	if err != nil {
		return nil, err
	}
	entries := make([]provider.Entry, 0, len(ms.Responses))
	for _, r := range ms.Responses {
		rel := relativeFromHref(w.endpoint, r.Href)
		if rel == target {
			continue
		}
		prop, ok := extractOKProp(r)
		if !ok {
			continue
		}
		name := strings.TrimSpace(prop.DisplayName)
		if name == "" {
			name = path.Base(rel)
		}
		if name == "" || name == "/" || name == "." {
			continue
		}
		size, _ := strconv.ParseInt(strings.TrimSpace(prop.ContentLength), 10, 64)
		isDir := prop.ResourceType.Collection != nil
		if isDir {
			size = 0
		}
		entries = append(entries, provider.Entry{
			Name:      name,
			Path:      rel,
			IsDir:     isDir,
			Size:      size,
			ModTime:   parseDAVTime(prop.LastModified),
			ETag:      strings.TrimSpace(prop.ETag),
			AccountID: w.acct.ID,
		})
	}
	return entries, nil
}

func (w *WebDAVAdapter) Stat(ctx context.Context, remotePath string) (provider.Entry, error) {
	const statXML = `<?xml version="1.0" encoding="utf-8"?>
<D:propfind xmlns:D="DAV:">
  <D:prop>
    <D:displayname/>
    <D:getcontentlength/>
    <D:getlastmodified/>
    <D:getetag/>
    <D:resourcetype/>
  </D:prop>
</D:propfind>`
	target := path.Clean("/" + strings.TrimSpace(remotePath))
	ms, err := w.propfind(ctx, target, "0", statXML)
	if err != nil {
		return provider.Entry{}, err
	}
	if len(ms.Responses) == 0 {
		return provider.Entry{}, provider.ErrNotFound
	}
	prop, ok := extractOKProp(ms.Responses[0])
	if !ok {
		return provider.Entry{}, provider.ErrNotFound
	}
	name := strings.TrimSpace(prop.DisplayName)
	if name == "" {
		name = path.Base(target)
	}
	size, _ := strconv.ParseInt(strings.TrimSpace(prop.ContentLength), 10, 64)
	isDir := prop.ResourceType.Collection != nil
	if isDir {
		size = 0
	}
	return provider.Entry{
		Name:      name,
		Path:      target,
		IsDir:     isDir,
		Size:      size,
		ModTime:   parseDAVTime(prop.LastModified),
		ETag:      strings.TrimSpace(prop.ETag),
		AccountID: w.acct.ID,
	}, nil
}

func (w *WebDAVAdapter) Download(ctx context.Context, remotePath string, offset int64, length int64) (io.ReadCloser, error) {
	req, err := w.newRequest(ctx, http.MethodGet, w.fullURL(remotePath), nil)
	if err != nil {
		return nil, err
	}
	if offset > 0 || length > 0 {
		if length > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", offset, offset+length-1))
		} else {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
		}
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", provider.ErrNetworkOffline, err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		return nil, mapHTTPStatus(resp.StatusCode, string(raw))
	}
	return resp.Body, nil
}

func (w *WebDAVAdapter) Upload(ctx context.Context, remotePath string, r io.Reader, size int64, expectedSHA256 string) (provider.Entry, error) {
	var body io.Reader = r
	if size < 0 {
		buf, err := io.ReadAll(r)
		if err != nil {
			return provider.Entry{}, err
		}
		body = bytes.NewReader(buf)
		size = int64(len(buf))
	}
	req, err := w.newRequest(ctx, http.MethodPut, w.fullURL(remotePath), body)
	if err != nil {
		return provider.Entry{}, err
	}
	req.ContentLength = size
	resp, err := w.client.Do(req)
	if err != nil {
		return provider.Entry{}, fmt.Errorf("%w: %v", provider.ErrNetworkOffline, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return provider.Entry{}, mapHTTPStatus(resp.StatusCode, string(raw))
	}
	target := path.Clean("/" + strings.TrimSpace(remotePath))
	return provider.Entry{
		Name:      path.Base(target),
		Path:      target,
		IsDir:     false,
		Size:      size,
		ModTime:   time.Now().UTC(),
		SHA256:    expectedSHA256,
		AccountID: w.acct.ID,
	}, nil
}

func (w *WebDAVAdapter) Mkdir(ctx context.Context, remotePath string) error {
	req, err := w.newRequest(ctx, "MKCOL", w.fullURL(remotePath), nil)
	if err != nil {
		return err
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", provider.ErrNetworkOffline, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return mapHTTPStatus(resp.StatusCode, string(raw))
	}
	return nil
}

func (w *WebDAVAdapter) Delete(ctx context.Context, remotePath string, _ bool) error {
	req, err := w.newRequest(ctx, http.MethodDelete, w.fullURL(remotePath), nil)
	if err != nil {
		return err
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", provider.ErrNetworkOffline, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return mapHTTPStatus(resp.StatusCode, string(raw))
	}
	return nil
}

func (w *WebDAVAdapter) Rename(ctx context.Context, oldPath string, newPath string) error {
	req, err := w.newRequest(ctx, "MOVE", w.fullURL(oldPath), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Destination", w.fullURL(newPath))
	req.Header.Set("Overwrite", "F")
	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", provider.ErrNetworkOffline, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return mapHTTPStatus(resp.StatusCode, string(raw))
	}
	return nil
}

func (w *WebDAVAdapter) RefreshAuth(ctx context.Context) error {
	_, err := w.Quota(ctx)
	return err
}
