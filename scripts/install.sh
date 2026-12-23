#!/bin/bash

set -e

get_os() {
    case "$(uname -s)" in
        Linux*)     OS=linux;;
        Darwin*)    OS=darwin;;
        MINGW*|MSYS*|CYGWIN*) OS=windows;;
        *)          echo "Unsupported operating system"; exit 1;;
    esac
    echo "$OS"
}

get_arch() {
    case "$(uname -m)" in
        x86_64) ARCH=amd64;;
        arm64)  ARCH=arm64;;
        *)      echo "Unsupported architecture"; exit 1;;
    esac
    echo "$ARCH"
}

get_latest_version() {
    curl -s "https://api.github.com/repos/$OWNER/$NAME/releases/latest" | grep -o '"tag_name": ".*"' | sed 's/"tag_name": "//;s/"//'
}

sha256() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | awk '{print $1}'
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1" | awk '{print $1}'
    else
        echo "sha256sum or shasum is required to verify the download" >&2
        exit 1
    fi
}

# Writable dir is enough to replace a file via mv; a missing dir needs a writable parent.
needs_sudo() {
    dir="$1"
    while [ ! -d "$dir" ]; do
        dir=$(dirname "$dir")
    done
    [ ! -w "$dir" ]
}

OWNER="flowexec"
NAME="flow"
BINARY="flow"

OS=$(get_os)
ARCH=$(get_arch)
if [ -z "$VERSION" ]; then
    VERSION=$(get_latest_version)
fi
if [ -z "$VERSION" ]; then
    echo "Could not determine the latest $BINARY version; set VERSION (e.g. VERSION=v2.5.2)"
    exit 1
fi
VERSION="v${VERSION#v}"

if [ "$OS" = "windows" ]; then
    EXT="zip"
    BINARY_NAME="${BINARY}.exe"
    INSTALL_DIR="${FLOW_INSTALL_DIR:-$HOME/bin}"
else
    EXT="tar.gz"
    BINARY_NAME="${BINARY}"
    INSTALL_DIR="${FLOW_INSTALL_DIR:-/usr/local/bin}"
fi

ARCHIVE="${BINARY}_${VERSION}_${OS}_${ARCH}.${EXT}"
BASE_URL="https://github.com/${OWNER}/${NAME}/releases/download/${VERSION}"
CHECKSUMS="${BINARY}_${VERSION#v}_checksums.txt"
TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT
DOWNLOAD_PATH="${TMP_DIR}/${ARCHIVE}"

echo "Downloading $BINARY $VERSION for $OS/$ARCH..."
if ! curl -fsSL "${BASE_URL}/${ARCHIVE}" -o "$DOWNLOAD_PATH"; then
    echo "Failed to download ${BASE_URL}/${ARCHIVE}"
    exit 1
fi
if ! curl -fsSL "${BASE_URL}/${CHECKSUMS}" -o "${TMP_DIR}/${CHECKSUMS}"; then
    echo "Failed to download ${BASE_URL}/${CHECKSUMS}"
    exit 1
fi

EXPECTED=$(awk -v f="$ARCHIVE" '$2 == f {print $1}' "${TMP_DIR}/${CHECKSUMS}")
ACTUAL=$(sha256 "$DOWNLOAD_PATH")
if [ -z "$EXPECTED" ]; then
    echo "No checksum for $ARCHIVE in $CHECKSUMS"
    exit 1
fi
if [ "$EXPECTED" != "$ACTUAL" ]; then
    echo "Checksum mismatch for $ARCHIVE"
    echo "  expected: $EXPECTED"
    echo "  actual:   $ACTUAL"
    exit 1
fi
echo "Verified checksum for $ARCHIVE"

echo "Installing $BINARY $VERSION to $INSTALL_DIR..."
if [ "$OS" = "windows" ]; then
    if command -v unzip >/dev/null 2>&1; then
        unzip -o -q "$DOWNLOAD_PATH" -d "$TMP_DIR"
    else
        # Git Bash ships without unzip, and its GNU tar can't read zip files.
        powershell.exe -NoProfile -NonInteractive -Command \
            "Expand-Archive -LiteralPath '$(cygpath -w "$DOWNLOAD_PATH")' -DestinationPath '$(cygpath -w "$TMP_DIR")' -Force"
    fi
    mkdir -p "$INSTALL_DIR"
    mv "$TMP_DIR/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
else
    tar -xzf "$DOWNLOAD_PATH" -C "$TMP_DIR"
    chmod +x "$TMP_DIR/$BINARY_NAME"
    if needs_sudo "$INSTALL_DIR"; then
        echo "$INSTALL_DIR is not writable; using sudo"
        sudo mkdir -p "$INSTALL_DIR"
        sudo mv "$TMP_DIR/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
    else
        mkdir -p "$INSTALL_DIR"
        mv "$TMP_DIR/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
    fi
fi

echo "$BINARY was installed successfully to $INSTALL_DIR/$BINARY_NAME"
if command -v $BINARY >/dev/null; then
    echo "Run '$BINARY --help' to get started"
else
    echo "Manually add the directory to your \$HOME/.bash_profile (or similar)"
    echo "  export PATH=$INSTALL_DIR:\$PATH"
fi

exit 0
