#!/bin/sh
set -eu
version=$(cat cmd/cinelink/VERSION)
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64,arm64 \
  --out cmd/cinelink/rsrc --icon packaging/windows/cinelink.ico \
  --manifest gui --file-version "$version" --product-version "$version" \
  --file-description "Cinelink screening room" --product-name Cinelink \
  --original-filename Cinelink.exe
