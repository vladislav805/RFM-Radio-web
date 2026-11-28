# RFM Radio website

The Go server embeds `public/` and listens on port 8080. Run `go run .` for local development.

- `make build-debug` builds `build/debug/rfm-web` with optimizations and inlining disabled for debugging.
- `make build-release` builds the stripped binary at `build/release/rfm-web`. Docker uses this target.
- `make test` runs the HTTP and release-cache tests.

## Android update checks

Both endpoints share a one-hour cache of the public releases from `vladislav805/RFM-Radio` on GitHub.

- `/app_version.json` returns the newest published stable release under `latest`. Android uses its `version`, `build`, `changelog` and `url` fields.
- `/api/releases` returns the stable release under `release` and the latest published prerelease under `dev`. The `download_url` field points to the first APK asset. The `url` field opens the release page with all available architectures.

Drafts are skipped. On a GitHub error the server keeps its last successful result and retries after a minute. A cold cache returns HTTP 503 until it has a stable release.
