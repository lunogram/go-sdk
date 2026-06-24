// Package module defines the authoring contract (ABI) for Lunogram
// integration modules: the manifest, metadata, capability declarations,
// configuration JSON Schema, and lifecycle request/response types shared
// between the Lunogram platform host and the WASM modules it loads.
//
// Modules are compiled to WebAssembly and export a "manifest" function that
// returns an IntegrationManifest describing the module's metadata and
// capabilities. Each capability has a dedicated sub-package:
//
//   - module/provider — delivery providers (email, SMS, push, inbox).
//   - module/action   — callable operations invoked from journeys.
//
// This package is the versioned public surface third parties build against;
// it intentionally depends only on the standard library and google/uuid.
package module
