package provider

import (
	"fmt"
	"sync"

	liberrors "github.com/project-t/projectt/internal/errors"
)

// Registry is a concurrency-safe registry of providers. It supports
// registration, lookup by ID, listing, capability-based routing, and
// hot-swapping of providers at runtime.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]Provider),
	}
}

// Register adds a provider to the registry. The provider Capabilities().ID
// is used as the key. It returns an error if the ID is empty or a provider
// with the same ID is already registered.
func (r *Registry) Register(p Provider) error {
	if p == nil {
		return liberrors.New(liberrors.CodeInvalidInput, "registry: cannot register nil provider")
	}

	caps := p.Capabilities()
	id := caps.ID
	if id == "" {
		return liberrors.New(liberrors.CodeInvalidInput, "registry: provider has empty ID")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.providers[id]; exists {
		return liberrors.New(liberrors.CodeConflict, fmt.Sprintf("registry: provider %q already registered", id))
	}

	r.providers[id] = p
	return nil
}

// Get returns the provider registered under the given ID. It returns an error
// when no provider with that ID is registered.
func (r *Registry) Get(id string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.providers[id]
	if !ok {
		return nil, liberrors.New(liberrors.CodeNotFound, fmt.Sprintf("registry: provider %q not found", id))
	}
	return p, nil
}

// List returns all registered providers. The order of the returned slice is
// not guaranteed to be stable.
func (r *Registry) List() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers := make([]Provider, 0, len(r.providers))
	for _, p := range r.providers {
		providers = append(providers, p)
	}
	return providers
}

// Route returns the providers that can handle the given IOC type and
// operation, in registration order. A provider is included when its
// Capabilities report support for both the type and the operation.
func (r *Registry) Route(iocType IOCType, op Operation) []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matched []Provider
	for _, p := range r.providers {
		if p.Capabilities().Supports(iocType, op) {
			matched = append(matched, p)
		}
	}
	return matched
}

// Replace hot-swaps the provider registered under id with replacement. It
// returns an error when id is not registered or when replacement has a
// different ID. The old provider is not shut down; the caller is responsible
// for calling Shutdown on it if appropriate.
func (r *Registry) Replace(id string, replacement Provider) error {
	if replacement == nil {
		return liberrors.New(liberrors.CodeInvalidInput, "registry: cannot replace with nil provider")
	}

	caps := replacement.Capabilities()
	if caps.ID != id {
		return liberrors.New(
			liberrors.CodeInvalidInput,
			fmt.Sprintf("registry: replacement provider ID %q does not match target %q", caps.ID, id),
		)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.providers[id]; !exists {
		return liberrors.New(liberrors.CodeNotFound, fmt.Sprintf("registry: provider %q not found", id))
	}

	r.providers[id] = replacement
	return nil
}

// Unregister removes the provider registered under the given ID. It returns an
// error when the ID is not registered. The provider is not shut down; the
// caller is responsible for releasing its resources.
func (r *Registry) Unregister(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.providers[id]; !exists {
		return liberrors.New(liberrors.CodeNotFound, fmt.Sprintf("registry: provider %q not found", id))
	}

	delete(r.providers, id)
	return nil
}

// Count returns the number of registered providers.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.providers)
}
