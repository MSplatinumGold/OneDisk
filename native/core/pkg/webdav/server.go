package webdav

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"

	"onedisk/pkg/manager"
	"onedisk/pkg/provider"
)

// Server exposes a virtual OneDisk drive over local HTTP WebDAV (127.0.0.1 only).
// Uses streaming I/O (zero full-file RAM buffering) and supports Windows Explorer WebClient methods.
type Server struct {
	driveID string
	mgr     *manager.Manager
}

func NewServer(driveID string, mgr *manager.Manager) *Server {
	return &Server{driveID: driveID, mgr: mgr}
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("DAV", "1, 2")
			w.Header().Set("MS-Author-Via", "DAV")
			w.Header().Set("Allow", "OPTIONS, PROPFIND, PROPPATCH, GET, HEAD, PUT, DELETE, MKCOL, MOVE, COPY, LOCK, UNLOCK")
			w.WriteHeader(http.StatusOK)
		case "PROPFIND":
			s.handlePropfind(w, r)
		case "PROPPATCH":
			s.handleProppatch(w, r)
		case http.MethodGet, http.MethodHead:
			s.handleGet(w, r)
		case http.MethodPut:
			s.handlePut(w, r)
		case "MKCOL":
			s.handleMkcol(w, r)
		case http.MethodDelete:
			s.handleDelete(w, r)
		case "MOVE":
			s.handleMove(w, r)
		case "COPY":
			s.handleCopy(w, r)
		case "LOCK":
			s.handleLock(w, r)
		case "UNLOCK":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})
}

type multistatus struct {
	XMLName   xml.Name   `xml:"D:multistatus"`
	XmlnsD    string     `xml:"xmlns:D,attr"`
	Responses []response `xml:"D:response"`
}

type response struct {
	Href     string   `xml:"D:href"`
	Propstat propstat `xml:"D:propstat"`
}

type propstat struct {
	Prop   prop   `xml:"D:prop"`
	Status string `xml:"D:status"`
}

type collection struct{}

type resourceType struct {
	Collection *collection `xml:"D:collection,omitempty"`
}

type prop struct {
	DisplayName   string       `xml:"D:displayname"`
	ResourceType  resourceType `xml:"D:resourcetype"`
	ContentLength string       `xml:"D:getcontentlength,omitempty"`
	LastModified  string       `xml:"D:getlastmodified,omitempty"`
	ETag          string       `xml:"D:getetag,omitempty"`
}

func (s *Server) handleLock(w http.ResponseWriter, _ *http.Request) {
	token := "opaquelocktoken:onedisk-local"
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Lock-Token", "<"+token+">")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `<?xml version="1.0" encoding="utf-8"?>
<D:prop xmlns:D="DAV:"><D:lockdiscovery><D:activelock>
<D:locktype><D:write/></D:locktype><D:lockscope><D:exclusive/></D:lockscope>
<D:depth>Infinity</D:depth><D:timeout>Second-3600</D:timeout>
<D:locktoken><D:href>%s</D:href></D:locktoken>
</D:activelock></D:lockdiscovery></D:prop>`, token)
}

func (s *Server) handleProppatch(w http.ResponseWriter, r *http.Request) {
	// Windows Explorer sends PROPPATCH after PUT to set timestamps/attributes.
	// Returning 207 Multi-Status prevents Explorer from aborting the copy.
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 64*1024))
	ms := multistatus{
		XmlnsD: "DAV:",
		Responses: []response{
			{
				Href: encodeHref(reqPath, false),
				Propstat: propstat{
					Prop:   prop{DisplayName: displayLabel(reqPath)},
					Status: "HTTP/1.1 200 OK",
				},
			},
		},
	}
	raw, err := xml.MarshalIndent(ms, "", "  ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(raw)
}

func (s *Server) handlePropfind(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	depth := r.Header.Get("Depth")
	if depth == "" {
		depth = "1"
	}

	selfEntry, err := s.mgr.StatForDrive(r.Context(), s.driveID, reqPath)
	if err != nil {
		writeProviderError(w, err)
		return
	}

	selfProp := prop{
		DisplayName: displayLabel(reqPath),
	}
	if selfEntry.IsDir {
		selfProp.ResourceType = resourceType{Collection: &collection{}}
	} else {
		selfProp.ContentLength = strconv.FormatInt(selfEntry.Size, 10)
		if !selfEntry.ModTime.IsZero() {
			selfProp.LastModified = selfEntry.ModTime.UTC().Format(http.TimeFormat)
		}
		selfProp.ETag = selfEntry.ETag
	}

	ms := multistatus{XmlnsD: "DAV:"}
	ms.Responses = append(ms.Responses, response{
		Href: encodeHref(reqPath, selfEntry.IsDir),
		Propstat: propstat{
			Prop:   selfProp,
			Status: "HTTP/1.1 200 OK",
		},
	})

	if depth != "0" && selfEntry.IsDir {
		entries, err := s.mgr.ListDirForDrive(r.Context(), s.driveID, reqPath)
		if err != nil {
			writeProviderError(w, err)
			return
		}
		for _, e := range entries {
			resType := resourceType{}
			length := strconv.FormatInt(e.Size, 10)
			if e.IsDir {
				resType = resourceType{Collection: &collection{}}
				length = ""
			}
			modTime := ""
			if !e.ModTime.IsZero() {
				modTime = e.ModTime.UTC().Format(http.TimeFormat)
			}
			ms.Responses = append(ms.Responses, response{
				Href: encodeHref(path.Join(reqPath, e.Name), e.IsDir),
				Propstat: propstat{
					Prop: prop{
						DisplayName:   e.Name,
						ResourceType:  resType,
						ContentLength: length,
						LastModified:  modTime,
						ETag:          e.ETag,
					},
					Status: "HTTP/1.1 200 OK",
				},
			})
		}
	}

	raw, err := xml.MarshalIndent(ms, "", "  ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(raw)
}

func parseByteRange(header string, size int64) (int64, int64, bool, error) {
	if header == "" || !strings.HasPrefix(header, "bytes=") {
		return 0, 0, false, nil
	}
	spec := strings.TrimSpace(strings.TrimPrefix(header, "bytes="))
	if strings.Contains(spec, ",") {
		return 0, 0, false, errors.New("множественные диапазоны не поддерживаются")
	}
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return 0, 0, false, errors.New("некорректный Range")
	}
	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])
	if startStr == "" {
		suffix, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, false, errors.New("некорректный Range")
		}
		if suffix > size {
			suffix = size
		}
		return size - suffix, suffix, true, nil
	}
	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, 0, false, errors.New("диапазон вне размера файла")
	}
	end := size - 1
	if endStr != "" {
		parsedEnd, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || parsedEnd < start {
			return 0, 0, false, errors.New("некорректный Range")
		}
		if parsedEnd < size {
			end = parsedEnd
		}
	}
	return start, end - start + 1, true, nil
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	if reqPath == "/" {
		w.WriteHeader(http.StatusOK)
		return
	}

	entry, err := s.mgr.StatForDrive(r.Context(), s.driveID, reqPath)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	if entry.IsDir {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Accept-Ranges", "bytes")
	if !entry.ModTime.IsZero() {
		w.Header().Set("Last-Modified", entry.ModTime.UTC().Format(http.TimeFormat))
	}
	if entry.ETag != "" {
		w.Header().Set("ETag", entry.ETag)
	}

	offset, length, isRange, err := parseByteRange(r.Header.Get("Range"), entry.Size)
	if err != nil {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", entry.Size))
		http.Error(w, err.Error(), http.StatusRequestedRangeNotSatisfiable)
		return
	}

	if r.Method == http.MethodHead {
		if isRange {
			w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", offset, offset+length-1, entry.Size))
			w.WriteHeader(http.StatusPartialContent)
		} else {
			w.Header().Set("Content-Length", strconv.FormatInt(entry.Size, 10))
			w.WriteHeader(http.StatusOK)
		}
		return
	}

	_, rc, err := s.mgr.ReadFileStream(r.Context(), s.driveID, reqPath, offset, length)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	defer rc.Close()

	if isRange {
		w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", offset, offset+length-1, entry.Size))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.Header().Set("Content-Length", strconv.FormatInt(entry.Size, 10))
		w.WriteHeader(http.StatusOK)
	}
	_, _ = io.Copy(w, rc)
}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	// Блокируем запись в корень сразу до приёма тела запроса.
	if path.Dir(reqPath) == "/" {
		writeProviderError(w, provider.ErrRootWriteBlock)
		return
	}

	// Потоково буферизуем на диск (не в ОЗУ), считая SHA-256 на лету для журнала восстановления.
	tmp, err := os.CreateTemp("", "onedisk-put-*")
	if err != nil {
		http.Error(w, "ошибка создания временного файла", http.StatusInternalServerError)
		return
	}
	tmpPath := tmp.Name()
	keepTmp := false
	defer func() {
		_ = tmp.Close()
		if !keepTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hasher), r.Body)
	if err != nil {
		http.Error(w, "ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "ошибка подготовки файла", http.StatusInternalServerError)
		return
	}
	sum := hex.EncodeToString(hasher.Sum(nil))

	if _, err := s.mgr.WriteFileStreamForDrive(r.Context(), s.driveID, reqPath, tmp, written, sum, tmpPath); err != nil {
		// Если сбой сети — оставляем временный файл на диске для восстановления после перезапуска.
		if !errors.Is(err, provider.ErrRootWriteBlock) && !errors.Is(err, provider.ErrReadOnly) {
			keepTmp = true
		}
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleMkcol(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	if err := s.mgr.MkdirForDrive(r.Context(), s.driveID, reqPath); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	if err := s.mgr.DeleteFileForDrive(r.Context(), s.driveID, reqPath); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseDestination(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("отсутствует заголовок Destination")
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	p := u.Path
	if strings.HasPrefix(p, "/dav/") {
		p = strings.TrimPrefix(p, "/dav")
	} else if p == "/dav" {
		p = "/"
	}
	return path.Clean("/" + strings.TrimSpace(p)), nil
}

func (s *Server) handleMove(w http.ResponseWriter, r *http.Request) {
	srcPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	dstPath, err := parseDestination(r.Header.Get("Destination"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.mgr.MoveFile(r.Context(), s.driveID, srcPath, dstPath); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleCopy(w http.ResponseWriter, r *http.Request) {
	srcPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	dstPath, err := parseDestination(r.Header.Get("Destination"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := s.mgr.TransferBetweenClouds(r.Context(), srcPath, dstPath); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func writeProviderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, provider.ErrRootWriteBlock), errors.Is(err, provider.ErrReadOnly):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, provider.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, provider.ErrTokenExpired):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, provider.ErrConflict):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		http.Error(w, fmt.Sprintf("ошибка облака: %v", err), http.StatusBadGateway)
	}
}

func displayLabel(p string) string {
	if p == "/" {
		return "Единый Диск"
	}
	return path.Base(p)
}

func encodeHref(p string, isDir bool) string {
	trimmed := strings.Trim(path.Clean("/"+p), "/")
	if trimmed == "" {
		return "/"
	}
	parts := strings.Split(trimmed, "/")
	for i, seg := range parts {
		parts[i] = url.PathEscape(seg)
	}
	out := "/" + strings.Join(parts, "/")
	if isDir {
		out += "/"
	}
	return out
}
