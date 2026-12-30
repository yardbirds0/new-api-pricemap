package collectors

import (
	"fmt"
	"sync"
)

// ExtractedComponent represents one price dimension (e.g. input, output, cache_read, cache_write, input_offpeak, output_offpeak).
type ExtractedComponent struct {
	Dimension string `json:"dimension"`
	Amount    string `json:"amount"`
	UnitSize  string `json:"unit_size"`
	Unit      string `json:"unit"`
}

// ExtractedModel represents a normalized model and its official price components.
type ExtractedModel struct {
	ProviderModelID string               `json:"provider_model_id,omitempty"`
	ModelType       string               `json:"model_type,omitempty"`
	Conditions      map[string]any       `json:"conditions,omitempty"`
	Schedule        map[string]any       `json:"schedule,omitempty"`
	ExtendedPricing map[string]any       `json:"extended_pricing,omitempty"`
	Legacy          bool                 `json:"legacy,omitempty"`
	LegacyNote      string               `json:"legacy_note,omitempty"`
	ReleasedAt      string               `json:"released_at,omitempty"`
	OfficialID      string               `json:"official_id"`
	DisplayName     string               `json:"display_name"`
	Currency        string               `json:"currency"`
	Components      []ExtractedComponent `json:"components"`
}

// Provider represents a dedicated collector and parser for a specific AI vendor.
type Provider interface {
	ID() string
	Name() string
	DefaultURLs() []string
	AllowedHosts() []string
	Parse(body string, url string) ([]ExtractedModel, error)
}

// ReleaseDateProvider is optionally implemented by providers that expose
// official changelog, release-notes, or model-history endpoints for release dates.
type ReleaseDateProvider interface {
	DefaultReleaseURLs() []string
	ParseReleaseDates(body string, url string) (map[string]string, error)
}

// LinkDiscoverer is optionally implemented by providers whose pricing index page
// links out to per-model pricing documents on allowed hosts.
type LinkDiscoverer interface {
	DiscoverPricingURLs(body string, url string) []string
}

var (
	registryMu sync.RWMutex
	registry   = map[string]Provider{}
)

// Register registers a provider implementation.
func Register(p Provider) {
	registryMu.Lock()
	defer registryMu.Unlock()
	if p == nil || p.ID() == "" {
		panic("collectors: cannot register nil or empty provider")
	}
	registry[p.ID()] = p
}

// Get looks up a provider by ID.
func Get(id string) (Provider, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	p, ok := registry[id]
	return p, ok
}

// All returns a slice of all registered providers.
func All() []Provider {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]Provider, 0, len(registry))
	for _, p := range registry {
		out = append(out, p)
	}
	return out
}

// IDs returns a list of all registered provider IDs.
func IDs() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]string, 0, len(registry))
	for id := range registry {
		out = append(out, id)
	}
	return out
}

// FormatError formats a collector error for display.
func FormatError(providerID, message string) error {
	return fmt.Errorf("[%s] %s", providerID, message)
}
