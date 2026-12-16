#!/bin/sh
set -eu
version=$(cat cmd/film2gether/VERSION)
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64,arm64 \
  --out cmd/film2gether/rsrc --icon packaging/windows/film2gether.ico \
  --manifest gui --file-version "$version" --product-version "$version" \
  --file-description "FILM2GETHER screening room" --product-name FILM2GETHER \
  --original-filename FILM2GETHER.exe
