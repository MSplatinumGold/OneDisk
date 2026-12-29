package provider

import (
	"context"
	"errors"
	"io"
	"time"
)

// Standard errors used to isolate account failures without crashing the mount.
var (
	ErrTokenExpired   = errors.New("токен авторизации истёк")
	ErrRateLimited    = errors.New("превышен лимит запросов сервиса")
	ErrFileTooLarge   = errors.New("превышен максимальный размер файла для тарифа")
	ErrReadOnly       = errors.New("папка доступна только для чтения")
	ErrRootWriteBlock = errors.New("нельзя создавать файлы прямо в корне диска")
	ErrNotFound       = errors.New("файл или папка не найдены")
	ErrConflict       = errors.New("обнаружен конфликт версий файла")
	ErrNetworkOffline = errors.New("нет подключения к сети")
)

type ServiceRegion string

const (
	RegionRU     ServiceRegion = "ru"
	RegionGlobal ServiceRegion = "global"
	RegionCustom ServiceRegion = "custom"
)

type ServiceType string

const (
	ServiceYandex    ServiceType = "yandex"
	ServiceMailRu    ServiceType = "mailru"
	ServiceSber      ServiceType = "sber"
	ServiceMTS       ServiceType = "mts"
	ServiceGoogle    ServiceType = "google"
	ServiceOneDrive  ServiceType = "onedrive"
	ServiceDropbox   ServiceType = "dropbox"
	ServiceMEGA      ServiceType = "mega"
	ServicePCloud    ServiceType = "pcloud"
	ServiceKoofr     ServiceType = "koofr"
	ServiceBox       ServiceType = "box"
	ServiceTeraBox   ServiceType = "terabox"
	ServiceS3        ServiceType = "s3"
	ServiceWebDAV    ServiceType = "webdav"
	ServiceFTP       ServiceType = "ftp"
	ServiceNextcloud ServiceType = "nextcloud"
)

type AuthMode string

const (
	AuthOAuthBrowser AuthMode = "oauth_browser"
	AuthAppPassword  AuthMode = "app_password"
	AuthAPIKey       AuthMode = "api_key"
	AuthSession      AuthMode = "browser_session"
)

type ConflictPolicy string

const (
	ConflictAsk         ConflictPolicy = "ask"
	ConflictKeepLocal   ConflictPolicy = "keep_local"
	ConflictKeepRemote  ConflictPolicy = "keep_remote"
	ConflictRenameCopy  ConflictPolicy = "rename_copy"
)

type DeletePolicy string

const (
	DeleteAsk   DeletePolicy = "ask"
	DeleteTrash DeletePolicy = "trash"
	DeletePurge DeletePolicy = "purge"
)

type Entry struct {
	Name        string
	Path        string
	IsDir       bool
	Size        int64
	ModTime     time.Time
	SHA256      string
	ETag        string
	HasThumb    bool
	AccountID   string
	AccountName string
}

type Quota struct {
	TotalBytes   int64
	UsedBytes    int64
	FreeBytes    int64
	MaxFileBytes int64 // 0 means no known limit
}

type ProxyConfig struct {
	Enabled  bool   `json:"enabled"`
	Protocol string `json:"protocol"` // http | socks5
	Address  string `json:"address"`  // host:port
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// StorageProvider is the plugin contract implemented by rclone wrappers
// and custom adapters (e.g. SberDisk).
type StorageProvider interface {
	ID() string
	Service() ServiceType
	Quota(ctx context.Context) (Quota, error)
	List(ctx context.Context, remotePath string) ([]Entry, error)
	Stat(ctx context.Context, remotePath string) (Entry, error)
	Download(ctx context.Context, remotePath string, offset int64, length int64) (io.ReadCloser, error)
	Upload(ctx context.Context, remotePath string, r io.Reader, size int64, expectedSHA256 string) (Entry, error)
	Mkdir(ctx context.Context, remotePath string) error
	Delete(ctx context.Context, remotePath string, moveToTrash bool) error
	Rename(ctx context.Context, oldPath string, newPath string) error
	RefreshAuth(ctx context.Context) error
}
