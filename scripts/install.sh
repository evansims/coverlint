#!/usr/bin/env bash
# COVERLINT_VERSION and the COVERLINT_SHA256_* digests are stamped by
# release.sh at release time, so a release commit installs exactly its own
# binaries whether it is referenced by tag or by SHA.
COVERLINT_VERSION="v1.6.1"
COVERLINT_SHA256_LINUX_AMD64="3680b0c66a1acc4596268780649cea35c524e6fbf7b6db946487f58339525b94"
COVERLINT_SHA256_LINUX_ARM64="d07316f16c8092345ad3e61df07262a110558850749ed6b02f4bf73fb5f80c44"
COVERLINT_SHA256_DARWIN_AMD64="6a5e31a88c03eb89496cb7f09aa737af418f364889c2687d5f3ba72f1b51d2bb"
COVERLINT_SHA256_DARWIN_ARM64="1d0457103cbe85717e0e3904ce9d5852c7a00d4fcb3d118a556579d55e90d13b"
COVERLINT_SHA256_WINDOWS_AMD64="9a1c95140a23c4340e21183ae47c0b00a479b28d5e80af82b1c4097f1e98b931"
COVERLINT_SHA256_WINDOWS_ARM64="5eb7e38197258357e898332e1a3658b4cdbeb8231761ec2169eba0c6affd8981"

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
