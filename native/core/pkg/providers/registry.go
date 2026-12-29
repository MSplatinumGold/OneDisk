package providers

import (
	"errors"
	"sync"

	"onedisk/pkg/config"
	"onedisk/pkg/provider"
)

// Factory constructs a concrete StorageProvider from account config and resolved secret.
type Factory func(acct config.AccountConfig, secret string) (provider.StorageProvider, error)

// Registry keeps all supported cloud plugins decoupled from the core manager.
type Registry struct {
	mu        sync.RWMutex
	factories map[provider.ServiceType]Factory
}

func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[provider.ServiceType]Factory),
	}
}

func (r *Registry) Register(service provider.ServiceType, factory Factory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[service] = factory
}

func (r *Registry) Build(acct config.AccountConfig, secret string) (provider.StorageProvider, error) {
	r.mu.RLock()
	factory, ok := r.factories[acct.Service]
	r.mu.RUnlock()
	if !ok {
		return nil, errors.New("провайдер для сервиса пока не зарегистрирован: " + string(acct.Service))
	}
	return factory(acct, secret)
}
