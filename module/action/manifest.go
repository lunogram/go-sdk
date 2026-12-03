package action

import "github.com/lunogram/go-sdk/module"

// ActionManifest is the manifest for action modules.
type ActionManifest struct {
	Metadata  module.Metadata    `json:"metadata"`
	Version   string             `json:"version"`
	License   string             `json:"license"`
	Author    module.Author      `json:"author"`
	Config    *module.JSONSchema `json:"config,omitempty"` // shared module-level config (API keys, etc.)
	Functions []ActionFunction   `json:"functions"`        // required, at least one
}

// GetMetadata implements module.Manifest.
func (m ActionManifest) GetMetadata() module.Metadata {
	return m.Metadata
}

// ActionFunction declares a single callable operation within a module.
type ActionFunction struct {
	ID          string             `json:"id"`              // e.g. "get_account", "create_coupon"
	Title       string             `json:"title"`           // e.g. "Get Account"
	Description string             `json:"description"`     // e.g. "Retrieve a Stripe account by ID"
	Input       *module.JSONSchema `json:"input,omitempty"` // per-function input schema
}
