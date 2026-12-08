#!/bin/bash
# Build DEB package for HIVE
set -e

VERSION="${1:-1.1.1}"
ARCH="${2:-amd64}"

echo "Building DEB package for HIVE ${VERSION} (${ARCH})"

# Create package directory structure
PACKAGE_DIR="deb-package-hive-${VERSION}-${ARCH}"
mkdir -p "${PACKAGE_DIR}/DEBIAN"
mkdir -p "${PACKAGE_DIR}/usr/lib/hive"
mkdir -p "${PACKAGE_DIR}/usr/local/bin"
mkdir -p "${PACKAGE_DIR}/var/lib/hive/{data,logs,transcripts,evidence}"
mkdir -p "${PACKAGE_DIR}/var/log/hive"
mkdir -p "${PACKAGE_DIR}/etc/hive"
mkdir -p "${PACKAGE_DIR}/lib/systemd/system"

# Copy binary
if [ -f "dist/hive" ]; then
    cp dist/hive "${PACKAGE_DIR}/usr/lib/hive/"
else
    # Build the binary
    echo "Building binary..."
    CGO_ENABLED=0 GOOS=linux GOARCH=${ARCH} go build \
        -tags embedui \
        -trimpath \
        -ldflags "-s -w -buildid= -X main.Version=${VERSION}" \
        -o "${PACKAGE_DIR}/usr/lib/hive/hive" \
        ./cmd/hive
fi

# Copy skills directory
if [ -d "skills" ]; then
    cp -r skills "${PACKAGE_DIR}/usr/lib/hive/"
fi

# Copy config example
if [ -f "config.example.json" ]; then
    cp config.example.json "${PACKAGE_DIR}/etc/hive/config.example.json"
fi

# Create config.json placeholder
echo '{"skill_dir": "/usr/lib/hive/skills"}' > "${PACKAGE_DIR}/etc/hive/config.json"

# Copy wrapper scripts
if [ -f "start.sh" ]; then
    cp start.sh "${PACKAGE_DIR}/usr/local/bin/hive"
    chmod +x "${PACKAGE_DIR}/usr/local/bin/hive"
fi

# Copy DEBIAN control files from deb-package/
cp deb-package/DEBIAN/control "${PACKAGE_DIR}/DEBIAN/"
cp deb-package/DEBIAN/postinst "${PACKAGE_DIR}/DEBIAN/"
chmod 755 "${PACKAGE_DIR}/DEBIAN/postinst"

# Copy systemd service
if [ -f "deb-package/lib/systemd/system/hive.service" ]; then
    cp deb-package/lib/systemd/system/hive.service "${PACKAGE_DIR}/lib/systemd/system/"
fi

# Copy tunnel scripts
if [ -f "deb-package/usr/lib/hive/tunnel-setup.sh" ]; then
    cp deb-package/usr/lib/hive/tunnel-setup.sh "${PACKAGE_DIR}/usr/lib/hive/"
fi
if [ -f "deb-package/usr/lib/hive/tunnel-renew.sh" ]; then
    cp deb-package/usr/lib/hive/tunnel-renew.sh "${PACKAGE_DIR}/usr/lib/hive/"
fi

# Make tunnel scripts executable
chmod +x "${PACKAGE_DIR}/usr/lib/hive/"*.sh

# Create cron job for keepalive
mkdir -p "${PACKAGE_DIR}/etc/cron.d"
cat > "${PACKAGE_DIR}/etc/cron.d/hive-keepalive" << 'CRONEOF'
# Hive inference keepalive - runs every 5 minutes
*/5 * * * * root curl -fsS http://localhost:8787/api/health > /dev/null 2>&1 || true
CRONEOF
chmod 644 "${PACKAGE_DIR}/etc/cron.d/hive-keepalive"

# Build the DEB package
echo "Building DEB package..."
dpkg-deb --build "${PACKAGE_DIR}" "hive_${VERSION}_${ARCH}.deb"

# Verify the package
echo "Verifying package..."
dpkg-deb --info "hive_${VERSION}_${ARCH}.deb"

echo "DEB package created: hive_${VERSION}_${ARCH}.deb"

# Cleanup
rm -rf "${PACKAGE_DIR}"