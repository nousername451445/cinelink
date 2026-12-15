#!/bin/sh
# Run from the repository root after the web build.
set -eu
version=$(cat cmd/cinelink/VERSION)
sh packaging/windows/resources.sh
dest="$PWD/bin/windows"
mkdir -p "$dest"
for arch in amd64 arm64; do
  label=x64
  if [ "$arch" = arm64 ]; then label=arm64; fi
  dir="$dest/$label"
  mkdir -p "$dir"
  CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$dir/Cinelink.exe" ./cmd/cinelink
  makensis -V2 "-DVERSION=$version" "-DBINARY=$dir/Cinelink.exe" "-DOUTPUT=$dest/Cinelink-Setup-$version-$label.exe" packaging/windows/setup.nsi
  archive="$dest/Cinelink-Portable-$version-$label.zip"
  rm -f "$archive"
  zip -qj "$archive" "$dir/Cinelink.exe" LICENSE THIRD_PARTY_NOTICES.txt README.md
  zip -q "$archive" SECURITY.md CONTRIBUTING.md docs/*.md docs/*.json docs/*.png docs/*.txt
done
(cd "$dest" && sha256sum Cinelink-Setup-"$version"-*.exe Cinelink-Portable-"$version"-*.zip > Windows-SHA256.txt)
