// Package plugins provides a plugin registry and versioned plugin API.
// MVP: compile-time registry with null plugins only. Future: dynamic loading.
package plugins

import (
	"context"
	"errors"
	"fmt"
)

// APIVersion is the plugin API version.
type APIVersion string

const (
	// APIVersionV1 is version 1 of the plugin API.
	APIVersionV1 APIVersion = "v1"
)

// ErrPluginNotFound is returned when a plugin is not found.
var ErrPluginNotFound = errors.New("plugin not found")

// PluginID is a unique identifier for a plugin.
type PluginID string

// Plugin is the interface for Jetpack plugins.
type Plugin interface {
	// ID returns the plugin ID.
	ID() PluginID

	// Name returns the human-readable plugin name.
	Name() string

	// Version returns the plugin version.
	Version() string

	// APIVersion returns the plugin API version.
	APIVersion() APIVersion

	// Initialize initializes the plugin with the given configuration.
	Initialize(ctx context.Context, config map[string]interface{}) error

	// Shutdown shuts down the plugin.
	Shutdown(ctx context.Context) error
}

// Registry manages registered plugins.
type Registry struct {
	plugins map[PluginID]Plugin
}

// NewRegistry creates a new plugin registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[PluginID]Plugin),
	}
}

// Register registers a plugin.
func (r *Registry) Register(plugin Plugin) error {
	if plugin == nil {
		return errors.New("plugin is nil")
	}

	id := plugin.ID()
	if _, exists := r.plugins[id]; exists {
		return fmt.Errorf("plugin %s already registered", id)
	}

	r.plugins[id] = plugin
	return nil
}

// Get retrieves a plugin by ID.
func (r *Registry) Get(id PluginID) (Plugin, error) {
	plugin, exists := r.plugins[id]
	if !exists {
		return nil, ErrPluginNotFound
	}
	return plugin, nil
}

// List returns all registered plugins.
func (r *Registry) List() []Plugin {
	plugins := make([]Plugin, 0, len(r.plugins))
	for _, p := range r.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

// NullPlugin is a no-op plugin for testing and MVP.
type NullPlugin struct {
	id      PluginID
	name    string
	version string
}

// NewNullPlugin creates a new null plugin.
func NewNullPlugin(id PluginID, name string, version string) *NullPlugin {
	return &NullPlugin{
		id:      id,
		name:    name,
		version: version,
	}
}

// ID returns the plugin ID.
func (n *NullPlugin) ID() PluginID {
	return n.id
}

// Name returns the plugin name.
func (n *NullPlugin) Name() string {
	return n.name
}

// Version returns the plugin version.
func (n *NullPlugin) Version() string {
	return n.version
}

// APIVersion returns the plugin API version.
func (n *NullPlugin) APIVersion() APIVersion {
	return APIVersionV1
}

// Initialize does nothing.
func (n *NullPlugin) Initialize(ctx context.Context, config map[string]interface{}) error {
	return nil
}

// Shutdown does nothing.
func (n *NullPlugin) Shutdown(ctx context.Context) error {
	return nil
}


