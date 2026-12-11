#!/usr/bin/env sh
set -eu

# This release is tied to pkg/protocol.MTANeon202608. Updating the binary
# without updating and testing the Go packet codecs is a protocol error.
NEON_RELEASE="$SAO_RELEASE"
SLIPE_COMMIT=90a10d4ebd87e2b3a7de4701c452d67a399cbf6f
SLIPE_ARCHIVE_SHA=c997ea77a72834380508ab6973982c20ddc4f82add9dc46d4267a8555edb6f38
ARCH=$(uname -m)

case "$ARCH" in
    x86_64|amd64)
        PACKAGE_ARCH=x64
        ARCHIVE=MTA-Neon-Linux-Server-x64.tar.gz
        ARCHIVE_SHA="$SAO_SHA"
        ;;
    aarch64|arm64)
        PACKAGE_ARCH=arm64
        ARCHIVE=MTA-Neon-Linux-Server-arm64.tar.gz
        ARCHIVE_SHA="$SAO_SHA"
        ;;
    *)
        echo "MTANeon $NEON_RELEASE has no supported Linux package for: $ARCH" >&2
        exit 1
        ;;
esac

PROJECT_ROOT=$(pwd)
TARGET="$PROJECT_ROOT/runtime"
mkdir -p "$TARGET"
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT INT TERM
URL="$SAO_URL"
SLIPE_ARCHIVE="Slipe-Server-$SLIPE_COMMIT.tar.gz"
SLIPE_URL="https://github.com/mta-slipe/Slipe-Server/archive/$SLIPE_COMMIT.tar.gz"

curl -fL "$URL" -o "$TEMP_DIR/$ARCHIVE"
printf '%s  %s\n' "$ARCHIVE_SHA" "$TEMP_DIR/$ARCHIVE" | sha256sum -c -
tar -xzf "$TEMP_DIR/$ARCHIVE" -C "$TEMP_DIR" "./$PACKAGE_ARCH/net.so"

curl -fL "$SLIPE_URL" -o "$TEMP_DIR/$SLIPE_ARCHIVE"
printf '%s  %s\n' "$SLIPE_ARCHIVE_SHA" "$TEMP_DIR/$SLIPE_ARCHIVE" | sha256sum -c -
tar -xzf "$TEMP_DIR/$SLIPE_ARCHIVE" -C "$TEMP_DIR"

WRAPPER_SOURCE="$TEMP_DIR/Slipe-Server-$SLIPE_COMMIT/NetModuleWrapper"
BITSTREAM_HEADER="$WRAPPER_SOURCE/mta/sdk/net/bitstream.h"

# Server ABI 0x0ad removed this compatibility conversion virtual from the
# bitstream interface. Leaving it in shifts every later vtable call by one.
grep -Fq 'virtual operator NetBitStreamInterface&() = 0;' "$BITSTREAM_HEADER"
grep -Fq 'operator NetBitStreamInterface&() { return *this; }' "$BITSTREAM_HEADER"
sed -i '/virtual operator NetBitStreamInterface&() = 0;/d' "$BITSTREAM_HEADER"
sed -i '/operator NetBitStreamInterface&() { return \*this; }/d' "$BITSTREAM_HEADER"

# Initialize the wrapper state deterministically and honor the configured key
# path instead of relying solely on the process working directory.
sed -i 's/NetWrapper::NetWrapper() {/NetWrapper::NetWrapper() : running(false), registeredCallback(nullptr), network(nullptr) {/' "$WRAPPER_SOURCE/NetWrapper.cpp"
sed -i 's/InitServerId("server-id.keys")/InitServerId(idFile)/' "$WRAPPER_SOURCE/NetWrapper.cpp"
sed -i '/void NetWrapper::stop()/,/^}/ s/binThread = std::thread(&NetWrapper::binPulseLoop, this);/network->StopNetwork();/' "$WRAPPER_SOURCE/NetWrapper.cpp"
grep -Fq 'NetWrapper::NetWrapper() : running(false), registeredCallback(nullptr), network(nullptr)' "$WRAPPER_SOURCE/NetWrapper.cpp"
grep -Fq 'network->InitServerId(idFile)' "$WRAPPER_SOURCE/NetWrapper.cpp"
grep -Fq 'network->StopNetwork();' "$WRAPPER_SOURCE/NetWrapper.cpp"

BUILD_DIR="$TEMP_DIR/wrapper-build"
mkdir -p "$BUILD_DIR"
export CCACHE_DIR="$TEMP_DIR/ccache"
g++ -std=c++17 -fPIC -pthread -c "$WRAPPER_SOURCE/wrapperFunctions.cpp" -I"$WRAPPER_SOURCE" -o "$BUILD_DIR/wrapperFunctions.o"
g++ -std=c++17 -fPIC -pthread -c "$WRAPPER_SOURCE/NetWrapper.cpp" -I"$WRAPPER_SOURCE" -o "$BUILD_DIR/NetWrapper.o"
g++ -std=c++17 -fPIC -pthread -c "$WRAPPER_SOURCE/mta/core/CDynamicLibrary.cpp" -I"$WRAPPER_SOURCE" -o "$BUILD_DIR/CDynamicLibrary.o"
g++ -std=c++17 -fPIC -c "$MARKER_SOURCE" -o "$BUILD_DIR/neon_wrapper_marker.o"
g++ -shared -pthread "$BUILD_DIR/wrapperFunctions.o" "$BUILD_DIR/NetWrapper.o" "$BUILD_DIR/CDynamicLibrary.o" "$BUILD_DIR/neon_wrapper_marker.o" -ldl -o "$BUILD_DIR/NetModuleWrapper-neon.so"

install -m 0755 "$TEMP_DIR/$PACKAGE_ARCH/net.so" "$TARGET/net-neon.so"
install -m 0755 "$BUILD_DIR/NetModuleWrapper-neon.so" "$TARGET/NetModuleWrapper-neon.so"

echo "Installed MTANeon $NEON_RELEASE net module into $TARGET/net-neon.so"
echo "Built the matching bitstream-ABI wrapper at $TARGET/NetModuleWrapper-neon.so"
echo "Client protocol compatibility must be verified for this release."
