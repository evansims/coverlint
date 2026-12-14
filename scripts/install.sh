#!/usr/bin/env bash
# COVERLINT_VERSION and the COVERLINT_SHA256_* digests are stamped by
# release.sh at release time, so a release commit installs exactly its own
# binaries whether it is referenced by tag or by SHA.
COVERLINT_VERSION="v1.5.0"
COVERLINT_SHA256_LINUX_AMD64="16ee6f790181fa87b1cef2277a3bf3b1b079f2db1024814239b24a854e790d2b"
COVERLINT_SHA256_LINUX_ARM64="972704acd5a3f9d4c2243c3d5ea74d708bd67c6166ecdf5b259147e4cf0f1c41"
COVERLINT_SHA256_DARWIN_AMD64="d310db0ee5b8b3b72f805f04499298c23c355cb9a17bc4cde5b8e1685c2fc428"
COVERLINT_SHA256_DARWIN_ARM64="8c599c2ad8b10866be62b8dea025ffadf818a4446367597b117983398b63f2fd"
COVERLINT_SHA256_WINDOWS_AMD64="69e7f97151403a84c150ca11c6c2782bc0639ae541e3830249ddce26e42a7ed1"
COVERLINT_SHA256_WINDOWS_ARM64="3c134829ec47d336c57593016176078d72fc83eceb79f3fd33e16a83543318b7"

set -eo pipefail

if [[ -n "${COVERLINT_TEST_BINARY:-}" ]]; then
  if [[ ! -x "$COVERLINT_TEST_BINARY" ]]; then
    echo "::error::COVERLINT_TEST_BINARY is not an executable file: ${COVERLINT_TEST_BINARY}"
    exit 1
  fi
  echo "Using local binary ${COVERLINT_TEST_BINARY}"
  echo "binary=${COVERLINT_TEST_BINARY}" >> "$GITHUB_OUTPUT"
  echo "version=dev" >> "$GITHUB_OUTPUT"
  exit 0
fi

version="${COVERLINT_TEST_VERSION:-$COVERLINT_VERSION}"
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "::error::This ref of evansims/coverlint is not a release (version ${version}). Use a release tag such as @v1, or the commit SHA of a release."
  exit 1
fi

case "$RUNNER_OS" in
  Linux)   os="linux" ;;
  macOS)   os="darwin" ;;
  Windows) os="windows" ;;
  *)
    echo "::error::Unsupported runner OS: ${RUNNER_OS}"
    exit 1
    ;;
esac

case "$RUNNER_ARCH" in
  X64)   arch="amd64" ;;
  ARM64) arch="arm64" ;;
  *)
    echo "::error::Unsupported runner architecture: ${RUNNER_ARCH}"
    exit 1
    ;;
esac

binary="coverlint_${os}_${arch}"
if [[ "$os" == "windows" ]]; then binary="${binary}.exe"; fi

if [[ -n "${COVERLINT_TEST_VERSION:-}" ]]; then
  expected="${COVERLINT_TEST_SHA256:-}"
else
  digest_var="COVERLINT_SHA256_$(echo "${os}_${arch}" | tr '[:lower:]' '[:upper:]')"
  expected="${!digest_var:-}"
fi
if [[ ! "$expected" =~ ^[0-9a-f]{64}$ ]]; then
  echo "::error::This ref of evansims/coverlint has no pinned SHA-256 for ${binary}."
  exit 1
fi

url="https://github.com/evansims/coverlint/releases/download/${version}/${binary}"
temp_root="${RUNNER_TEMP:-${TMPDIR:-/tmp}}"
install_dir=$(mktemp -d "${temp_root//\\//}/coverlint.XXXXXX")
cd "$install_dir"

echo "Downloading ${url}"
if ! curl -fsSL --retry 3 --retry-connrefused -o "$binary" "$url"; then
  echo "::error::Failed to download ${url}"
  exit 1
fi

if command -v sha256sum &>/dev/null; then
  actual=$(sha256sum "$binary" | cut -d' ' -f1)
elif command -v shasum &>/dev/null; then
  actual=$(shasum -a 256 "$binary" | cut -d' ' -f1)
else
  echo "::error::No sha256sum or shasum available — cannot verify the binary"
  exit 1
fi
if [[ "$actual" != "$expected" ]]; then
  echo "::error::SHA-256 mismatch for ${binary}: expected ${expected}, got ${actual}"
  exit 1
fi
echo "${binary}: OK (sha256 ${actual})"

chmod +x "$binary"
echo "binary=${install_dir}/${binary}" >> "$GITHUB_OUTPUT"
echo "version=${version}" >> "$GITHUB_OUTPUT"
