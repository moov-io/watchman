---
layout: page
title: Addresses
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

## Address Parsing and Normalization

Watchman parses free-text addresses on ingest and on `/v2/search`.

- **Default Docker images** (`moov/watchman` on Docker Hub) are built with [libpostal](https://github.com/openvenues/libpostal) and use the Senzing libpostal models (`build/Dockerfile`). Address parse is in-process libpostal (~3GB RAM for models).
- **OpenShift images** (`quay.io/moov/watchman`) are built with libpostal and use the default models of the openvenues/libpostal project (version v1.0.0). `build/Dockerfile.openshift` downloads them with `libpostal_data download all`.
- **GitHub release binaries for Linux and macOS** are built with libpostal. To install libpostal and its models, refer to [Build from source: libpostal](/watchman/build-from-source/#libpostal).
- **The slim Docker image** (`moov/watchman:slim`) is built without libpostal and parses addresses with `usaddress`. It can use [deepparse](https://github.com/GRAAL-Research/deepparse) as a remote sidecar so those models stay off the image.
- **Any build** can use deepparse: set `Watchman.Deepparse.Enabled: true` and run the HTTP sidecar.
- **Otherwise** (Windows GitHub `.exe`, `go build` / `go run` without `-tags libpostal`) Watchman uses the built-in US-oriented parser (`usaddress`).

libpostal settings are under `Watchman.PostalPool` in the [config file](/watchman/config/#libpostal). Leave `Enabled: false` for in-process parse in Docker. Set `Enabled: true` if you need extra libpostal worker processes.

### Deepparse (optional)

[GRAAL-Research/deepparse](https://github.com/GRAAL-Research/deepparse) is a multinational neural address parser that runs as an HTTP sidecar. Watchman calls it with [deepparse-go](https://github.com/adamdecaf/deepparse-go). `make setup-deepparse` runs `ghcr.io/graal-research/deepparse:1.0.0` and loads BPEmb only.

Start a local instance from this repo:

```
make setup-deepparse   # docker compose --profile deepparse up -d
```

Then enable it in config (`Watchman.Deepparse.Enabled: true`, `BaseURL: http://localhost:8000`). See [Configuration](/watchman/config/#deepparse). When Deepparse is enabled, Watchman uses it instead of libpostal or usaddress.
