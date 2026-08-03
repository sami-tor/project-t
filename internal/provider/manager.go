package provider

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	liberrors "github.com/project-t/projectt/internal/errors"
)

// ManifestFileName is the default file name the Manager looks for inside each
// provider plugin directory.
const ManifestFileName = "provider.yaml"

// ProviderFactory creates a Provider instance from a parsed Manifest. The
// Manager uses a factory to stay decoupled from the concrete plugin execution
// mechanism (in-process, subprocess, gRPC, etc.).
type ProviderFactory func(manifest *Manifest) (Provider, error)

// ManagerConfig configures a Manager supervision behavior.
type ManagerConfig struct {
	// HealthCheckInterval is how often the supervisor polls each provider
	// Health. Defaults to 30 seconds when zero.
	HealthCheckInterval time.Duration

	// WatchInterval is how often the Watch loop rescans the plugin directory
	// for new, changed, or removed manifests. Defaults to 10 seconds when
	// zero.
	WatchInterval time.Duration
}

// DefaultManagerConfig returns a ManagerConfig with sensible defaults.
func DefaultManagerConfig() ManagerConfig {
	return ManagerConfig{
		HealthCheckInterval: 30 * time.Second,
		WatchInterval:       10 * time.Second,
	}
}

// Manager discovers providers from a plugin directory, registers them in a
// Registry, supervises their health, and supports hot-swapping by periodically
// rescanning the directory for manifest changes.
type Manager struct {
	registry *Registry
	factory  ProviderFactory
	config   ManagerConfig
	logger   *slog.Logger

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup

	// manifests tracks the last-loaded manifest per provider ID so that the
	// Watch loop can detect changes (by file modification time).
	manifests map[string]manifestEntry
}

// manifestEntry records a loaded manifest and its source file modification
// time so the Watch loop can detect changes.
type manifestEntry struct {
	manifest *Manifest
	modTime  time.Time
}

// NewManager creates a Manager that uses the given factory to instantiate
// providers and registers them in a fresh Registry. When logger is nil a
// default text logger writing to stderr is used.
func NewManager(factory ProviderFactory, config ManagerConfig, logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	if config.HealthCheckInterval <= 0 {
		config.HealthCheckInterval = 30 * time.Second
	}
	if config.WatchInterval <= 0 {
		config.WatchInterval = 10 * time.Second
	}
	return &Manager{
		registry:  NewRegistry(),
		factory:   factory,
		config:    config,
		logger:    logger,
		manifests: make(map[string]manifestEntry),
	}
}

// Registry returns the Registry that the Manager populates. Callers may use it
// to look up or route to providers after LoadFromDir has been called.
func (m *Manager) Registry() *Registry {
	return m.registry
}

// LoadFromDir discovers and loads all providers found in dir. The directory is
// expected to contain one subdirectory per provider, each holding a
// provider.yaml manifest. A provider is skipped (with a warning log) when its
// manifest is invalid or its factory returns an error; other providers are
// still loaded.
func (m *Manager) LoadFromDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return liberrors.Wrap(liberrors.CodeInvalidInput, fmt.Sprintf("read plugin dir %q", dir), err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := filepath.Join(dir, entry.Name(), ManifestFileName)
		if _, err := os.Stat(manifestPath); err != nil {
			// No manifest in this subdirectory; skip silently.
			continue
		}
		if err := m.loadOne(manifestPath); err != nil {
			m.logger.Warn("failed to load provider", "path", manifestPath, "error", err)
		}
	}

	return nil
}

// loadOne parses the manifest at path, instantiates a provider via the
// factory, and registers it. It records the manifest and its modification time
// for hot-swap detection.
func (m *Manager) loadOne(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return liberrors.Wrap(liberrors.CodeInvalidInput, fmt.Sprintf("stat manifest %q", path), err)
	}

	manifest, err := ParseManifest(path)
	if err != nil {
		return err
	}

	p, err := m.factory(manifest)
	if err != nil {
		return liberrors.Wrap(liberrors.CodeProviderError, fmt.Sprintf("instantiate provider %q", manifest.ID), err)
	}

	// If a provider with this ID is already registered, hot-swap it.
	if _, getErr := m.registry.Get(manifest.ID); getErr == nil {
		if replaceErr := m.registry.Replace(manifest.ID, p); replaceErr != nil {
			return replaceErr
		}
	} else {
		if regErr := m.registry.Register(p); regErr != nil {
			return regErr
		}
	}

	m.mu.Lock()
	m.manifests[manifest.ID] = manifestEntry{
		manifest: manifest,
		modTime:  info.ModTime(),
	}
	m.mu.Unlock()

	m.logger.Info("loaded provider", "id", manifest.ID, "version", manifest.Version, "path", path)
	return nil
}

// Start begins supervision: a background goroutine periodically polls each
// registered provider Health and logs degraded/unhealthy providers. Start is
// idempotent; calling it when already running is a no-op.
func (m *Manager) Start(ctx context.Context) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return nil
	}
	runCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.running = true
	m.mu.Unlock()

	m.wg.Add(1)
	go m.supervise(runCtx)

	return nil
}

// supervise periodically checks the health of all registered providers until
// the context is cancelled.
func (m *Manager) supervise(ctx context.Context) {
	defer m.wg.Done()

	ticker := time.NewTicker(m.config.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.checkHealth(ctx)
		}
	}
}

// checkHealth polls every registered provider and logs any that are not
// healthy.
func (m *Manager) checkHealth(ctx context.Context) {
	for _, p := range m.registry.List() {
		status, err := p.Health(ctx)
		id := p.Capabilities().ID
		if err != nil {
			m.logger.Warn("provider health check failed", "provider_id", id, "error", err)
			continue
		}
		if status != nil && status.Status != HealthStatusHealthy {
			m.logger.Warn("provider not healthy",
				"provider_id", id,
				"status", status.Status,
				"message", status.Message,
			)
		}
	}
}

// Stop signals the supervision goroutine to exit and waits for it to drain.
// It is idempotent and safe to call when not running.
func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return nil
	}
	m.cancel()
	m.running = false
	m.mu.Unlock()

	m.wg.Wait()
	return nil
}

// Watch periodically rescans dir for new, changed, or removed manifests and
// hot-swaps providers accordingly. It blocks until ctx is cancelled. Watch is
// intended to be run in its own goroutine; for a non-blocking variant call it
// with a derived context and cancel when done.
//
// When a manifest modification time changes the corresponding provider is
// reloaded. When a manifest is removed the provider is unregistered and shut
// down.
func (m *Manager) Watch(ctx context.Context, dir string) error {
	ticker := time.NewTicker(m.config.WatchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := m.rescan(ctx, dir); err != nil {
				m.logger.Warn("watch rescan failed", "dir", dir, "error", err)
			}
		}
	}
}

// rescan compares the current state of dir against the last-loaded manifests
// and applies additions, changes, and removals.
func (m *Manager) rescan(ctx context.Context, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	// Build the set of currently visible manifest paths and mod times.
	visible := make(map[string]manifestEntry, len(entries))
	paths := make(map[string]string, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := filepath.Join(dir, entry.Name(), ManifestFileName)
		info, err := os.Stat(manifestPath)
		if err != nil {
			continue
		}
		// Parse to get the ID for change detection.
		manifest, err := ParseManifest(manifestPath)
		if err != nil {
			m.logger.Warn("watch: invalid manifest", "path", manifestPath, "error", err)
			continue
		}
		visible[manifest.ID] = manifestEntry{
			manifest: manifest,
			modTime:  info.ModTime(),
		}
		paths[manifest.ID] = manifestPath
	}

	// Detect changes and additions.
	for id, entry := range visible {
		m.mu.Lock()
		prev, exists := m.manifests[id]
		m.mu.Unlock()

		if !exists || !entry.modTime.Equal(prev.modTime) {
			manifestPath := paths[id]
			if manifestPath == "" {
				continue
			}
			if err := m.loadOne(manifestPath); err != nil {
				m.logger.Warn("watch: reload failed", "provider_id", id, "error", err)
			}
		}
	}

	// Detect removals.
	m.mu.Lock()
	for id := range m.manifests {
		if _, stillVisible := visible[id]; stillVisible {
			continue
		}
		m.mu.Unlock()
		if p, err := m.registry.Get(id); err == nil {
			_ = p.Shutdown(ctx)
		}
		_ = m.registry.Unregister(id)
		m.mu.Lock()
		delete(m.manifests, id)
		m.logger.Info("watch: removed provider", "provider_id", id)
	}
	m.mu.Unlock()

	return nil
}
