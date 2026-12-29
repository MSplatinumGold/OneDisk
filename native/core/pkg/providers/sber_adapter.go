package providers

import (
	"context"
	"errors"
	"io"

	"onedisk/pkg/config"
	"onedisk/pkg/provider"
)

// SberAdapter isolates SberDisk (Sber ID browser-session auth) from the rest of the application.
// If Sber updates its internal web endpoints, only this adapter needs maintenance.
type SberAdapter struct {
	acct         config.AccountConfig
	sessionToken string
}

func NewSberAdapter(acct config.AccountConfig, sessionToken string) (provider.StorageProvider, error) {
	return &SberAdapter{acct: acct, sessionToken: sessionToken}, nil
}

func (s *SberAdapter) ID() string                    { return s.acct.ID }
func (s *SberAdapter) Service() provider.ServiceType { return provider.ServiceSber }

var errSberBeta = errors.New("адаптер СберДиск (бета): требуется вход через Сбер ID во встроенном окне браузера")

func (s *SberAdapter) Quota(context.Context) (provider.Quota, error) {
	return provider.Quota{}, errSberBeta
}
func (s *SberAdapter) List(context.Context, string) ([]provider.Entry, error) {
	return nil, errSberBeta
}
func (s *SberAdapter) Stat(context.Context, string) (provider.Entry, error) {
	return provider.Entry{}, errSberBeta
}
func (s *SberAdapter) Download(context.Context, string, int64, int64) (io.ReadCloser, error) {
	return nil, errSberBeta
}
func (s *SberAdapter) Upload(context.Context, string, io.Reader, int64, string) (provider.Entry, error) {
	return provider.Entry{}, errSberBeta
}
func (s *SberAdapter) Mkdir(context.Context, string) error         { return errSberBeta }
func (s *SberAdapter) Delete(context.Context, string, bool) error  { return errSberBeta }
func (s *SberAdapter) Rename(context.Context, string, string) error { return errSberBeta }
func (s *SberAdapter) RefreshAuth(context.Context) error           { return provider.ErrTokenExpired }
