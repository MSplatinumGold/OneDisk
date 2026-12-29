package webdav_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"onedisk/pkg/config"
	"onedisk/pkg/manager"
	"onedisk/pkg/mockcloud"
	"onedisk/pkg/provider"
	"onedisk/pkg/webdav"
)

func encodeTarget(rawPath string) string {
	parts := strings.Split(strings.TrimPrefix(rawPath, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return "/" + strings.Join(parts, "/")
}

func setupServer(t *testing.T) (*webdav.Server, *manager.Manager) {
	t.Helper()
	cfg := config.DefaultConfig()
	cfg.Hierarchy = config.HierarchyFlat
	mgr := manager.New(cfg, nil)
	ya := mockcloud.New("ya-1", provider.ServiceYandex, 10*1024*1024)
	mgr.RegisterAccount(config.AccountConfig{
		ID:         "ya-1",
		Service:    provider.ServiceYandex,
		FolderName: "Яндекс Фото",
		DriveID:    "drv-z",
		Enabled:    true,
	}, ya)
	return webdav.NewServer("drv-z", mgr), mgr
}

func TestWebDAVRootIsReadOnly(t *testing.T) {
	srv, _ := setupServer(t)
	req := httptest.NewRequest(http.MethodPut, encodeTarget("/нельзя.txt"), bytes.NewReader([]byte("test")))
	res := httptest.NewRecorder()
	srv.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("ожидали 403 Forbidden для записи в корень, получили %d", res.Code)
	}
}

func TestWebDAVPropfindListsCyrillicFolder(t *testing.T) {
	srv, _ := setupServer(t)
	req := httptest.NewRequest("PROPFIND", "/", nil)
	req.Header.Set("Depth", "1")
	res := httptest.NewRecorder()
	srv.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusMultiStatus {
		t.Fatalf("ожидали 207 Multi-Status, получили %d", res.Code)
	}
	body := res.Body.String()
	if !strings.Contains(body, "Яндекс Фото") {
		t.Fatalf("ожидали папку с кириллицей в ответе PROPFIND, получили: %s", body)
	}
	if !strings.Contains(body, "<D:collection></D:collection>") {
		t.Fatalf("ожидали вложенный тег RFC 4918 D:collection, получили: %s", body)
	}
}

func TestWebDAVPutAndRangeStreaming(t *testing.T) {
	srv, _ := setupServer(t)
	payload := []byte("0123456789ABCDEF-video-chunk")
	target := encodeTarget("/Яндекс Фото/клип.mp4")

	putReq := httptest.NewRequest(http.MethodPut, target, bytes.NewReader(payload))
	putRes := httptest.NewRecorder()
	srv.Handler().ServeHTTP(putRes, putReq)
	if putRes.Code != http.StatusCreated {
		t.Fatalf("ожидали 201 Created, получили %d", putRes.Code)
	}

	// Запрос диапазона байт для перемотки видео без полного скачивания.
	getReq := httptest.NewRequest(http.MethodGet, target, nil)
	getReq.Header.Set("Range", "bytes=10-15")
	getRes := httptest.NewRecorder()
	srv.Handler().ServeHTTP(getRes, getReq)
	if getRes.Code != http.StatusPartialContent {
		t.Fatalf("ожидали 206 Partial Content для Range-запроса, получили %d", getRes.Code)
	}
	chunk, _ := io.ReadAll(getRes.Body)
	if string(chunk) != "ABCDEF" {
		t.Fatalf("ожидали фрагмент ABCDEF, получили %q", string(chunk))
	}
}
