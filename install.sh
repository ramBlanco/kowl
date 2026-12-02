#!/bin/sh

# Install kowl from GitHub Releases.
# Usage: ./install.sh [--install-dir DIR] [--version vX.Y.Z]

set -eu

REPOSITORY="ramBlanco/kowl"
RELEASES_URL="https://github.com/${REPOSITORY}/releases"
DEFAULT_INSTALL_DIR="${HOME}/.local/bin"
INSTALL_DIR="${KOWL_INSTALL_DIR:-${DEFAULT_INSTALL_DIR}}"
VERSION="${KOWL_VERSION:-}"
TMP_DIR=""

usage() {
	cat <<'EOF'
Usage: install.sh [--install-dir DIR] [--version vX.Y.Z]

Options:
  --install-dir DIR  Installation directory (default: ~/.local/bin)
  --version VERSION  Install a specific release (default: latest)
  -h, --help         Show this help

Environment:
  KOWL_INSTALL_DIR   Installation directory
  KOWL_VERSION       Release version to install
EOF
}

fail() {
	printf 'kowl installer: %s\n' "$*" >&2
	exit 1
}

cleanup() {
	if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
		rm -rf "$TMP_DIR"
	fi
}

trap cleanup EXIT HUP INT TERM

while [ "$#" -gt 0 ]; do
	case "$1" in
		--install-dir)
			[ "$#" -ge 2 ] || fail "--install-dir necesita una ruta"
			INSTALL_DIR=$2
			shift 2
			;;
		--version)
			[ "$#" -ge 2 ] || fail "--version necesita una versión"
			VERSION=$2
			shift 2
			;;
		-h|--help)
			usage
			exit 0
			;;
		*)
			fail "opción desconocida: $1 (usa --help)"
			;;
	esac
done

case "$(uname -s)" in
	Linux) OS=linux ;;
	Darwin) OS=darwin ;;
	*) fail "sistema operativo no soportado: $(uname -s)" ;;
esac

case "$(uname -m)" in
	x86_64|amd64) ARCH=amd64 ;;
	aarch64|arm64) ARCH=arm64 ;;
	*) fail "arquitectura no soportada: $(uname -m)" ;;
esac

command -v curl >/dev/null 2>&1 || fail "se requiere curl"
command -v tar >/dev/null 2>&1 || fail "se requiere tar"
command -v awk >/dev/null 2>&1 || fail "se requiere awk"
command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 ||
	fail "se requiere sha256sum o shasum"

if [ -z "$VERSION" ]; then
	# Resolve latest via GitHub's HTTPS redirect and validate its tag before use.
	LATEST_URL=$(curl --fail --silent --show-error --location \
		--proto '=https' --proto-redir '=https' --max-redirs 5 \
		--output /dev/null --write-out '%{url_effective}' \
		"${RELEASES_URL}/latest") || fail "no se pudo consultar la última release"
	VERSION=${LATEST_URL##*/}
fi

case "$VERSION" in
	v[0-9]*.[0-9]*.[0-9]*) ;;
	*) fail "versión no válida: $VERSION (esperada: vX.Y.Z)" ;;
esac
case "$VERSION" in
	*[!v0-9.]*)
		fail "versión no válida: $VERSION"
		;;
esac

ASSET="kowl_${VERSION}_${OS}_${ARCH}.tar.gz"
BASE_URL="${RELEASES_URL}/download/${VERSION}"
TMP_DIR=$(mktemp -d "${TMPDIR:-/tmp}/kowl-install.XXXXXX") ||
	fail "no se pudo crear el directorio temporal"

printf 'Descargando kowl %s para %s/%s...\n' "$VERSION" "$OS" "$ARCH"
curl --fail --silent --show-error --location \
	--proto '=https' --proto-redir '=https' --max-redirs 5 \
	--output "${TMP_DIR}/${ASSET}" "${BASE_URL}/${ASSET}" ||
	fail "no se pudo descargar ${ASSET}"
curl --fail --silent --show-error --location \
	--proto '=https' --proto-redir '=https' --max-redirs 5 \
	--output "${TMP_DIR}/checksums.txt" "${BASE_URL}/checksums.txt" ||
	fail "no se pudo descargar checksums.txt"

EXPECTED=$(awk -v asset="$ASSET" '
	$2 == asset || $2 == "*" asset {
		print $1
		count++
	}
	END {
		if (count != 1) exit 1
	}
' "${TMP_DIR}/checksums.txt") || fail "no hay un checksum único para ${ASSET}"

case "$EXPECTED" in
	*[!0-9a-fA-F]*|'') fail "checksum inválido en checksums.txt" ;;
esac
[ "${#EXPECTED}" -eq 64 ] || fail "longitud de checksum inválida"

if command -v sha256sum >/dev/null 2>&1; then
	ACTUAL=$(sha256sum "${TMP_DIR}/${ASSET}" | awk '{print $1}')
else
	ACTUAL=$(shasum -a 256 "${TMP_DIR}/${ASSET}" | awk '{print $1}')
fi
[ "$ACTUAL" = "$EXPECTED" ] || fail "el checksum no coincide; archivo rechazado"
printf 'Checksum SHA-256 verificado.\n'

# Accept only the exact expected regular file from the archive; reject paths
# that could escape the temporary extraction directory.
EXPECTED_BINARY="kowl_${VERSION}_${OS}_${ARCH}"
[ "$OS" = "windows" ] && EXPECTED_BINARY="${EXPECTED_BINARY}.exe"
tar -tzf "${TMP_DIR}/${ASSET}" > "${TMP_DIR}/archive.list" ||
	fail "el paquete descargado no es un tar.gz válido"
[ "$(wc -l < "${TMP_DIR}/archive.list" | tr -d ' ')" -eq 1 ] ||
	fail "el paquete contiene una estructura inesperada"
[ "$(cat "${TMP_DIR}/archive.list")" = "$EXPECTED_BINARY" ] ||
	fail "el paquete contiene un archivo inesperado"
tar -xzf "${TMP_DIR}/${ASSET}" -C "$TMP_DIR" "$EXPECTED_BINARY" ||
	fail "no se pudo extraer el binario"
[ -f "${TMP_DIR}/${EXPECTED_BINARY}" ] ||
	fail "el binario no está presente tras extraer el paquete"

mkdir -p "$INSTALL_DIR" || fail "no se pudo crear el directorio ${INSTALL_DIR}"
chmod 755 "$INSTALL_DIR" || fail "no se pudieron establecer permisos del directorio"
install -m 755 "${TMP_DIR}/${EXPECTED_BINARY}" "${INSTALL_DIR}/kowl" ||
	fail "no se pudo instalar en ${INSTALL_DIR}"

printf 'kowl %s instalado en %s/kowl\n' "$VERSION" "$INSTALL_DIR"
case ":${PATH}:" in
	*":${INSTALL_DIR}:"*) ;;
	*)
		printf 'Añade esta ruta a tu PATH para ejecutarlo desde cualquier directorio:\n  %s\n' "$INSTALL_DIR"
		;;
esac
printf 'Verifica la instalación con: %s/kowl --version\n' "$INSTALL_DIR"
