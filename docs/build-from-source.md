---
layout: page
title: Build from source
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Build from source

To build Watchman from source, do these steps:

1. Run `make setup-webui` one time. This command installs the `fyne` tool.
2. Add the directory of the `fyne` tool to `PATH`. `make setup-webui` runs `go install`. If `GOBIN` is set, the `fyne` tool is in that directory. If `GOBIN` is empty, the `fyne` tool is in the `bin` directory of the first GOPATH entry.
3. Add the directory of `python3` to `PATH`.
4. Run `make build`. `make build` runs `build-webui` first, then `build-server` and `postal-server`. The server embeds the generated web UI, so `build-webui` must run first. `build-webui` uses the `fyne` tool and `python3`. If `GOTAGS` has no value, `make build` does not use `-tags libpostal`.
5. Run `make check`. On Linux, install the graphics development packages first: `sudo apt-get install -y libgl1-mesa-dev libwayland-dev libxkbcommon-dev xorg-dev`. `make check` compiles the Fyne GUI packages, which need these headers. On Linux and macOS, install `wget` first if it is not on `PATH`. `make check` uses `wget` to get a lint script. The script runs the linters and the tests. On Windows, `make check` runs `go test ./... -short`.

`go run ./cmd/server` and `go build` without `-tags libpostal` use [usaddress](https://github.com/moov-io/watchman/tree/master/pkg/usaddress) for address parsing. See [Go library](/watchman/usage-go/).

## libpostal

Linux and macOS GitHub release binaries are built with [libpostal](https://github.com/openvenues/libpostal). They need `libpostal.so.1` (or `libpostal.dylib`) and the libpostal address-parsing models (about 3GB) at runtime. Without the library the binary fails at startup. On Linux the error is `libpostal.so.1: cannot open shared object file`.

These steps are for Linux. They use Debian or Ubuntu package names. They install libpostal in `/usr/local`.

```
sudo apt-get install -y build-essential autoconf automake libtool pkg-config git curl
git clone https://github.com/openvenues/libpostal.git
cd libpostal
./bootstrap.sh
./configure --disable-data-download
make -j"$(nproc)"
sudo make install
sudo ldconfig
cd ..
```

On macOS, install [Homebrew](https://brew.sh/), then run `make install` from a clone of this repository, or use Docker. `make install` uses Homebrew to install the build tools. `make install` downloads the default openvenues models (see [Other model sources](#other-model-sources)). To use the Senzing models on macOS, do the model download below after `make install`, or use Docker.

`--disable-data-download` stops libpostal from downloading its own models during the build. The next step downloads the Senzing models.

### Senzing models

Watchman uses the Senzing libpostal models, not the default models of the libpostal project. `build/Dockerfile`, which builds the `moov/watchman` image on Docker Hub, downloads these three archives from the Senzing data bucket and extracts them into `/usr/local/share/libpostal`:

- `v1.2.0/parser.tar.gz`
- `v1.1.0/libpostal_data.tar.gz`
- `v1.1.0/language_classifier.tar.gz`

To use the same models, create a private directory, download the three archives into it, and extract them. `mktemp -d` makes the directory in the default temporary directory of the system. If that directory is small, for example a tmpfs, give a template in a directory that has enough space, for example `mktemp -d /var/tmp/libpostal.XXXXXX`:

```
workdir=$(mktemp -d) && cd "$workdir" && \
curl -fsSLO https://public-read-libpostal-data.s3.amazonaws.com/v1.2.0/parser.tar.gz && \
curl -fsSLO https://public-read-libpostal-data.s3.amazonaws.com/v1.1.0/libpostal_data.tar.gz && \
curl -fsSLO https://public-read-libpostal-data.s3.amazonaws.com/v1.1.0/language_classifier.tar.gz && \
sudo mkdir -p /usr/local/share/libpostal && \
( for f in parser.tar.gz libpostal_data.tar.gz language_classifier.tar.gz; do
    sudo tar -xzf "$f" -C /usr/local/share/libpostal || exit 1
  done ); rc=$?
cd -
[ -n "$workdir" ] && rm -rf -- "$workdir"
( exit $rc )
```

The download is about 1.4GB, and the models use about 3GB of disk space. `mktemp -d` makes a directory that only you can write to. The download and the extraction are in one `&&` chain, so the extraction does not start if the directory setup or a download fails. The extraction stops at the first error. After extraction, the commands remove the temporary directory. The last line returns the status of the download and extraction steps, so the block returns a failure status if one of them fails. The temporary directory must have about 1.4GB of free space for the archives.

### Other model sources

- The `make install` target in this repository builds libpostal without `--disable-data-download` and without `MODEL=senzing`. libpostal then downloads its own default models (version v1.0.0) from the openvenues/libpostal releases. If you use `make install`, the models can differ from the Senzing models, and address scores can differ from Docker.
- The OpenShift image (`build/Dockerfile.openshift`, `quay.io/moov/watchman`) runs `libpostal_data download all`, which also downloads the default openvenues models.

### Other directories

If you install libpostal in another directory, set `LIBPOSTAL_DATA_DIR` to the models directory. Also set the library search path to its `lib` directory: `LD_LIBRARY_PATH` on Linux, or `DYLD_LIBRARY_PATH` on macOS.

See also [Addresses](/watchman/addresses/).
