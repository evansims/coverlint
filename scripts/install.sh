#!/usr/bin/env bash
# COVERLINT_VERSION and the COVERLINT_SHA256_* digests are stamped by
# release.sh at release time, so a release commit installs exactly its own
# binaries whether it is referenced by tag or by SHA.
COVERLINT_VERSION="v1.6.0"
COVERLINT_SHA256_LINUX_AMD64="88a89c39602d2e8659e6d58447e4bbdcadd8ae8331d8376d6a0f545c8e376df8"
COVERLINT_SHA256_LINUX_ARM64="a189e37d8d479186d7d525f070a7b0c2236a29ca8e3781d00907a99e32d4d83f"
COVERLINT_SHA256_DARWIN_AMD64="b57b0f2f6382dc785fdaeda2347f9455a676be8ae3cc1f4a21dee530e255a1b1"
COVERLINT_SHA256_DARWIN_ARM64="a4add9e7baad154cc06258c531f00c43ae8e503af143cb09c5a68465fce2815f"
COVERLINT_SHA256_WINDOWS_AMD64="8ccfea3a46042922922aa3b94e84ab9c5b1a40566ad8ddb34a06c49195c0db5f"
COVERLINT_SHA256_WINDOWS_ARM64="9bf9fbcd370b81efa658b1caee0570194703c382674dd3fe0442ff7f3be97aa7"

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
