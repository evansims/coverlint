#!/usr/bin/env bash
# COVERLINT_VERSION and the COVERLINT_SHA256_* digests are stamped by
# release.sh at release time, so a release commit installs exactly its own
# binaries whether it is referenced by tag or by SHA.
COVERLINT_VERSION="v1.7.0"
COVERLINT_SHA256_LINUX_AMD64="d83f18902642eed154b3b1dbd31723b784a8f06251301a65ca1275b1329eec32"
COVERLINT_SHA256_LINUX_ARM64="c915d96c2c782a181dc0c2fe28210453022265498a7d12af128b256ea020fb22"
COVERLINT_SHA256_DARWIN_AMD64="3d0c2763c2aeb075cfb57d483551f802bb968210cf391ef4f94eaa524cbf3da9"
COVERLINT_SHA256_DARWIN_ARM64="5bc98471eb6264f131f8044e10ce2bd16a40eede2d437e61d1b0ebe49590933d"
COVERLINT_SHA256_WINDOWS_AMD64="20d964bf3f657d7f488cb0a322b636a547e1dbbef36d94032a0ef9e90b4dad4c"
COVERLINT_SHA256_WINDOWS_ARM64="26d5d8c244db1fc25daed4dae4f7c96ec03fe1165446cd318edce3a54c1da369"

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
  echo "::error::No sha256sum or shasum available, so the binary cannot be verified"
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
