# Spec source

`spec/client.yaml` is **vendored** (committed) from a Lunogram platform
**release**. The SDK's low-level layer (`gen/client.gen.go`) is generated from
it via `make generate` (`go generate ./...`). Do not hand-edit either file.

| Field       | Value                                |
| ----------- | ------------------------------------ |
| Source repo | https://github.com/lunogram/platform |
| Pinned tag  | `v0.1.0-rc.1`                        |
| Spec asset  | `client.yaml`                        |

Release asset URL used by `spec-sync.yml` to re-fetch:

```
https://github.com/lunogram/platform/releases/download/v0.1.0-rc.1/client.yaml
```

## About the pin

The SDK pins a specific platform **release tag**. Every tagged platform release
publishes the client OpenAPI spec as a `client.yaml` asset (see the platform's
`.github/workflows/release.yml` → `openapi-specs` job), so the spec is fetched
from a stable, versioned, immutable source — no platform checkout or branch pin
required.

## How to bump the pin

1. Update the **Pinned tag** value above and the release asset URL to the new tag.
2. Run `make generate` to regenerate `gen/client.gen.go`.
3. Commit `spec/` and `gen/` together.

The `spec-sync.yml` workflow re-fetches at the current pin weekly and opens a PR
if the vendored spec or generated output drifts from the released asset; bumping
the pin itself is a manual edit to this file.
