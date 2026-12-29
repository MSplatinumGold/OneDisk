package providers

import (
	"context"
	"errors"
	"io"

	"onedisk/pkg/config"
	"onedisk/pkg/provider"
)

// RcloneAdapter is the integration point for all clouds supported natively by rclone
// (Yandex Disk, Mail.ru Cloud, Google Drive, OneDrive, Dropbox, S3, WebDAV, FTP/SFTP, Nextcloud).
// Wire the concrete github.com/rclone/rclone/fs backend calls inside this adapter during Windows/Android build.
type RcloneAdapter struct {
	acct   config.AccountConfig
	secret string
}

func NewRcloneAdapter(acct config.AccountConfig, secret string) (provider.StorageProvider, error) {
	return &RcloneAdapter{acct: acct, secret: secret}, nil
}

func (r *RcloneAdapter) ID() string                    { return r.acct.ID }
func (r *RcloneAdapter) Service() provider.ServiceType { return r.acct.Service }

var errWireRclone = errors.New("подключите библиотеку rclone/fs при полной сборке")

func (r *RcloneAdapter) Quota(context.Context) (provider.Quota, error) {
	return provider.Quota{}, errWireRclone
}
func (r *RcloneAdapter) List(context.Context, string) ([]provider.Entry, error) {
	return nil, errWireRclone
}
func (r *RcloneAdapter) Stat(context.Context, string) (provider.Entry, error) {
	return provider.Entry{}, errWireRclone
}
func (r *RcloneAdapter) Download(context.Context, string, int64, int64) (io.ReadCloser, error) {
	return nil, errWireRclone
}
func (r *RcloneAdapter) Upload(context.Context, string, io.Reader, int64, string) (provider.Entry, error) {
	return provider.Entry{}, errWireRclone
}
func (r *RcloneAdapter) Mkdir(context.Context, string) error         { return errWireRclone }
func (r *RcloneAdapter) Delete(context.Context, string, bool) error  { return errWireRclone }
func (r *RcloneAdapter) Rename(context.Context, string, string) error { return errWireRclone }
func (r *RcloneAdapter) RefreshAuth(context.Context) error           { return errWireRclone }
