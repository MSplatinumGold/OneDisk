package webdav

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"onedisk/pkg/manager"
	"onedisk/pkg/provider"
)

// Server exposes a virtual OneDisk drive over local HTTP WebDAV (127.0.0.1 only).
// Works on Windows Explorer out of the box when WinFsp is not installed.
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
			w.Header().Set("Allow", "OPTIONS, PROPFIND, GET, HEAD, PUT, DELETE, MKCOL, LOCK, UNLOCK")
			w.WriteHeader(http.StatusOK)
		case "PROPFIND":
			s.handlePropfind(w, r)
		case http.MethodGet, http.MethodHead:
			s.handleGet(w, r)
		case http.MethodPut:
			s.handlePut(w, r)
		case "MKCOL":
			s.handleMkcol(w, r)
		case http.MethodDelete:
			s.handleDelete(w, r)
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
}

func (s *Server) handleLock(w http.ResponseWriter, r *http.Request) {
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

func (s *Server) handlePropfind(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	depth := r.Header.Get("Depth")
	if depth == "" {
		depth = "1"
	}

	ms := multistatus{XmlnsD: "DAV:"}
	ms.Responses = append(ms.Responses, response{
		Href: encodeHref(reqPath, true),
		Propstat: propstat{
			Prop: prop{
				DisplayName:  displayLabel(reqPath),
				ResourceType: resourceType{Collection: &collection{}},
			},
			Status: "HTTP/1.1 200 OK",
		},
	})

	if depth != "0" {
		if reqPath == "/" {
			for _, e := range s.mgr.ListRoot(s.driveID) {
				ms.Responses = append(ms.Responses, response{
					Href: encodeHref("/"+e.Name, e.IsDir),
					Propstat: propstat{
						Prop: prop{
							DisplayName:  e.Name,
							ResourceType: resourceType{Collection: &collection{}},
						},
						Status: "HTTP/1.1 200 OK",
					},
				})
			}
		} else {
			entries, err := s.mgr.ListDir(r.Context(), reqPath)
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
						},
						Status: "HTTP/1.1 200 OK",
					},
				})
			}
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

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	if reqPath == "/" {
		w.WriteHeader(http.StatusOK)
		return
	}
	entry, data, err := s.mgr.ReadFile(r.Context(), reqPath)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	// http.ServeContent handles HTTP Range requests natively for instant video streaming and seeking.
	w.Header().Set("Accept-Ranges", "bytes")
	http.ServeContent(w, r, entry.Name, entry.ModTime, bytes.NewReader(data))
}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}
	if _, err := s.mgr.WriteFile(r.Context(), reqPath, data); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleMkcol(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	if err := s.mgr.Mkdir(r.Context(), reqPath); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	reqPath := path.Clean("/" + strings.TrimSpace(r.URL.Path))
	if err := s.mgr.DeleteFile(r.Context(), reqPath); err != nil {
		writeProviderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeProviderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, provider.ErrRootWriteBlock), errors.Is(err, provider.ErrReadOnly):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, provider.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, provider.ErrTokenExpired):
		http.Error(w, err.Error(), http.StatusUnauthorized)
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
