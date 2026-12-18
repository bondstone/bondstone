#!/bin/sh
# Installs one package of bondstone, the engine or the library, into a prefix.
#
#   install.sh [library] [--version <version>] [--from <folder>] [--prefix <folder>]
#
# Without library it installs the engine. Without --version it installs the highest version that
# is no pre-release, among the tags of the repository. Without --from it fetches the archive and
# SHA256SUMS from the version's GitHub release; with it, it takes both from that folder. Without
# --prefix it installs the library beside the bondstone that PATH finds, and otherwise into
# $HOME/.local. The archive is verified against SHA256SUMS before anything is changed.

# The repository whose releases this script reads. The release workflow sets it to the repository
# that it publishes into.
repository=bondstone/bondstone

set -eu

fail() {
  echo "install: $*" >&2
  exit 1
}

value() {
  [ "$1" -ge 2 ] || fail "$2 needs a value"
}

# latest gives the highest version without a pre-release part among the tags of the package.
latest() {
  command -v git >/dev/null 2>&1 || fail "git was not found on PATH; install it, or name a version with --version"
  tags=$(git ls-remote --tags --refs "https://github.com/$repository") ||
    fail "the versions of https://github.com/$repository cannot be listed; nothing was changed"
  found=$(printf '%s\n' "$tags" | sed -n "s|^.*refs/tags/$1\([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\)\$|\1|p" |
    sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)
  [ -n "$found" ] || fail "https://github.com/$repository has no tag $1<version> without a pre-release part"
  printf '%s\n' "$found"
}

# fetch puts a file of the release, or of the folder that --from names, into a folder.
fetch() {
  if [ -n "$from" ]; then
    [ -f "$from/$1" ] || fail "$from holds no $1; nothing was changed"
    cp "$from/$1" "$2/$1"
    return
  fi
  url="https://github.com/$repository/releases/download/$tags_prefix$version/$1"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL -o "$2/$1" "$url" || fail "$url cannot be fetched; nothing was changed"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$2/$1" "$url" || fail "$url cannot be fetched; nothing was changed"
  else
    fail "neither curl nor wget was found on PATH"
  fi
}

checksum() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum <"$1" | cut -d ' ' -f 1
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 <"$1" | cut -d ' ' -f 1
  else
    fail "neither sha256sum nor shasum was found on PATH, so the archive cannot be verified"
  fi
}

# replace_folder puts the folder $1 where the folder $2 belongs, as a whole, so that nothing of an
# earlier installation is left in it.
replace_folder() {
  mkdir -p "$(dirname "$2")"
  rm -rf "$2.new" "$2.old"
  cp -R "$1" "$2.new"
  if [ -e "$2" ] || [ -L "$2" ]; then
    mv "$2" "$2.old"
  fi
  mv "$2.new" "$2"
  rm -rf "$2.old"
}

package=engine
version=
from=
prefix=
while [ $# -gt 0 ]; do
  case $1 in
  library) package=library ;;
  --version) value $# "$1" && version=$2 && shift ;;
  --from) value $# "$1" && from=$2 && shift ;;
  --prefix) value $# "$1" && prefix=$2 && shift ;;
  *) fail "unknown argument $1; give [library] [--version <version>] [--from <folder>] [--prefix <folder>]" ;;
  esac
  shift
done

case $package in
engine)
  tags_prefix=v
  case $(uname -s) in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  MINGW* | MSYS* | CYGWIN*) fail "on Windows, install with install.ps1 in PowerShell" ;;
  *) fail "there is no archive for $(uname -s)" ;;
  esac
  case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) fail "there is no archive for $(uname -m)" ;;
  esac
  ;;
library)
  tags_prefix=library-v
  ;;
esac

[ -n "$version" ] || version=$(latest "$tags_prefix")
case $version in
*[!0-9A-Za-z.-]* | '') fail "$version is not a version, such as 1.0.0" ;;
esac
if [ $package = engine ]; then
  archive=bondstone-$version-$os-$arch.tar.gz
else
  archive=bondstone-library-$version.tar.gz
fi

if [ -z "$prefix" ]; then
  if [ $package = library ] && found=$(command -v bondstone 2>/dev/null); then
    # The prefix of the engine as it is started, links not resolved, which is where it looks.
    prefix=$(cd "$(dirname "$found")/.." && pwd)
  else
    [ -n "${HOME:-}" ] || fail "HOME is not set; name the folder to install into with --prefix"
    prefix=$HOME/.local
  fi
fi
case $prefix in
/*) ;;
*) prefix=$(pwd)/$prefix ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fetch "$archive" "$tmp"
fetch SHA256SUMS "$tmp"
# SHA256SUMS is read as if every line ended in LF and it had no byte-order mark, as a copy that
# passed through Windows may have them. The mark is compared as bytes here, since an awk that
# reads UTF-8, as macOS's does, takes \357\273\277 in a pattern for three characters.
if [ "$(od -An -tx1 -N3 "$tmp/SHA256SUMS" | tr -d ' \t\n')" = efbbbf ]; then
  tail -c +4 "$tmp/SHA256SUMS" >"$tmp/SHA256SUMS.new" && mv "$tmp/SHA256SUMS.new" "$tmp/SHA256SUMS"
fi
expected=$(tr '\r' '\n' <"$tmp/SHA256SUMS" | awk -v name="$archive" '$2 == name { print $1 }')
[ -n "$expected" ] || fail "SHA256SUMS lists no $archive; nothing was changed"
actual=$(checksum "$tmp/$archive")
[ "$actual" = "$expected" ] || fail "$archive does not match its checksum in SHA256SUMS; nothing was changed"

mkdir "$tmp/unpacked"
tar -xzf "$tmp/$archive" -C "$tmp/unpacked" || fail "$archive cannot be unpacked; nothing was changed"

# Only from here on is the prefix touched: the archive is verified and unpacked.
# bondstone: REQ-SET-005
install_package() {
  new=$tmp/unpacked
  if [ $package = engine ]; then
    mkdir -p "$prefix/bin"
    # A new file moved into place, so that a bondstone that is running is not written over.
    cp "$new/bin/bondstone" "$prefix/bin/.bondstone.new"
    chmod 755 "$prefix/bin/.bondstone.new"
    mv -f "$prefix/bin/.bondstone.new" "$prefix/bin/bondstone"
    replace_folder "$new/share/bondstone/skill" "$prefix/share/bondstone/skill"
    replace_folder "$new/share/doc/bondstone" "$prefix/share/doc/bondstone"
  else
    replace_folder "$new/share/bondstone/library" "$prefix/share/bondstone/library"
    replace_folder "$new/share/doc/bondstone-library" "$prefix/share/doc/bondstone-library"
  fi
}
install_package

echo "installed $package $version into $prefix"
case ":${PATH:-}:" in
*":$prefix/bin:"*) ;;
*) echo "Add $prefix/bin to PATH, such as with: export PATH=\"$prefix/bin:\$PATH\"" ;;
esac
