#!/bin/sh
# Run from the repository root after the web build.
set -eu
version=$(cat cmd/film2gether/VERSION)
sh packaging/windows/resources.sh
dest="$PWD/bin/windows"
mkdir -p "$dest"
for arch in amd64 arm64; do
  label=x64
  if [ "$arch" = arm64 ]; then label=arm64; fi
  dir="$dest/$label"
  mkdir -p "$dir"
  CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$dir/FILM2GETHER.exe" ./cmd/film2gether
  makensis -V2 "-DVERSION=$version" "-DBINARY=$dir/FILM2GETHER.exe" "-DOUTPUT=$dest/FILM2GETHER-Setup-$version-$label.exe" packaging/windows/setup.nsi
  archive="$dest/FILM2GETHER-Portable-$version-$label.zip"
  rm -f "$archive"
  zip -qj "$archive" "$dir/FILM2GETHER.exe" LICENSE THIRD_PARTY_NOTICES.txt README.md
  zip -q "$archive" "Start FILM2GETHER.cmd" SECURITY.md CONTRIBUTING.md docs/*.md docs/*.json docs/*.png docs/*.svg docs/*.txt
done
(cd "$dest" && sha256sum FILM2GETHER-Setup-"$version"-*.exe FILM2GETHER-Portable-"$version"-*.zip > Windows-SHA256.txt)
