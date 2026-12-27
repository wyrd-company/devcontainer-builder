#!/usr/bin/env bash
set -euo pipefail

version="${1:?version is required}"
checksums="${2:?checksums file is required}"
output="${3:?output path is required}"
release="${4:-$version}"
repository_url="${GITHUB_SERVER_URL:-https://github.com}/${GITHUB_REPOSITORY:-wyrd-company/devcontainer-builder}"
base_url="$repository_url/releases/download/$release"

sha_for() {
  local filename="dcbuild_${version}_$1.tar.gz"
  local digest
  digest="$(awk -v filename="$filename" '$2 == filename { print $1 }' "$checksums")"
  if [[ ! "$digest" =~ ^[[:xdigit:]]{64}$ ]]; then
    echo "Missing or invalid checksum for $filename" >&2
    exit 1
  fi
  printf '%s' "$digest"
}

mac_intel="$(sha_for darwin_x86_64)"
mac_arm="$(sha_for darwin_aarch64)"
linux_intel="$(sha_for linux_x86_64)"
linux_arm="$(sha_for linux_aarch64)"

cat > "$output" <<FORMULA
class Dcbuild < Formula
  desc "Build and run development containers"
  homepage "$repository_url"
  license "MIT"
  version "$version"

  on_macos do
    on_intel do
      url "$base_url/dcbuild_${version}_darwin_x86_64.tar.gz"
      sha256 "$mac_intel"
    end
    on_arm do
      url "$base_url/dcbuild_${version}_darwin_aarch64.tar.gz"
      sha256 "$mac_arm"
    end
  end

  on_linux do
    on_intel do
      url "$base_url/dcbuild_${version}_linux_x86_64.tar.gz"
      sha256 "$linux_intel"
    end
    on_arm do
      url "$base_url/dcbuild_${version}_linux_aarch64.tar.gz"
      sha256 "$linux_arm"
    end
  end

  def install
    bin.install "dcbuild"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/dcbuild version")
  end
end
FORMULA
