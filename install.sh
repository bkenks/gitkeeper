#!/usr/bin/env bash
set -euo pipefail

readonly REPO="bkenks/gitkeeper"
readonly RELEASES_URL="https://github.com/${REPO}/releases"
readonly INSTALL_DIR="${HOME}/.local/bin"
tmp_dir=""

fail() {
  echo "gitkeeper install: $*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || fail "$1 is required but not installed"
}

detect_os() {
  case "$(uname -s)" in
  Darwin) echo darwin ;;
  Linux) echo linux ;;
  *) fail "unsupported OS $(uname -s); download a binary from ${RELEASES_URL}" ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
  x86_64 | amd64) echo amd64 ;;
  arm64 | aarch64) echo arm64 ;;
  *) fail "unsupported CPU $(uname -m); download a binary from ${RELEASES_URL}" ;;
  esac
}

get_latest_tag() {
  local release_url
  # GitHub redirects /releases/latest to /releases/tag/<tag>.
  release_url="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "${RELEASES_URL}/latest")" ||
    fail "couldn't reach GitHub to look up the latest release"
  [[ "$release_url" == */releases/tag/* ]] || fail "couldn't find a release at ${RELEASES_URL}"
  echo "${release_url##*/}"
}

verify_checksum() {
  local dir="$1" artifact="$2" expected actual
  expected="$(awk -v name="$artifact" '$2 == name || $2 == "*" name { print $1 }' "$dir/checksums.txt")"
  [ -n "$expected" ] || fail "checksums.txt has no entry for $artifact"
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$dir/$artifact" | awk '{ print $1 }')"
  else
    actual="$(shasum -a 256 "$dir/$artifact" | awk '{ print $1 }')"
  fi
  [ "$expected" = "$actual" ] || fail "checksum mismatch for $artifact; not installing it"
}

main() {
  require_command curl
  require_command awk
  require_command tar
  command -v sha256sum >/dev/null 2>&1 || require_command shasum

  local os arch tag artifact download_url
  os="$(detect_os)"
  arch="$(detect_arch)"
  tag="$(get_latest_tag)"
  artifact="gitkeeper_${os}_${arch}.tar.gz"
  download_url="${RELEASES_URL}/download/${tag}"

  tmp_dir="$(mktemp -d)"
  trap 'rm -r "$tmp_dir"' EXIT

  echo "Downloading gitkeeper ${tag} for ${os}/${arch}..."
  curl -fsSL -o "$tmp_dir/$artifact" "$download_url/$artifact" ||
    fail "couldn't download $download_url/$artifact"
  curl -fsSL -o "$tmp_dir/checksums.txt" "$download_url/checksums.txt" ||
    fail "couldn't download $download_url/checksums.txt"
  verify_checksum "$tmp_dir" "$artifact"
  tar -xzf "$tmp_dir/$artifact" -C "$tmp_dir" gitkeeper ||
    fail "couldn't unpack $artifact"

  mkdir -p "$INSTALL_DIR"
  install -m 0755 "$tmp_dir/gitkeeper" "$INSTALL_DIR/gitkeeper"
  echo "Installed gitkeeper ${tag} to ${INSTALL_DIR}/gitkeeper"

  case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "Add ${INSTALL_DIR} to your PATH to run gitkeeper." ;;
  esac
}

main "$@"
