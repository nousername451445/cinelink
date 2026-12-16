# Contributing

Run the frontend build before Go commands that compile the embedded server. Keep FFmpeg, test movies, generated packages, credentials and local binaries out of Git. The fixture generator uses synthetic inputs.

```sh
npm --prefix web ci
npm --prefix web run build
npm --prefix web run lint
npm --prefix web test
go vet ./...
go test ./...
go build -o bin/film2gether ./cmd/film2gether
```

Run Go’s race detector on a supported native toolchain with `go test -race ./...`. FFmpeg integration runs automatically when the executable is on PATH. CI installs FFmpeg and Python. Go source uses gofmt. Frontend source uses Prettier and the strict TypeScript compiler.

From `web`, run `npx playwright install chromium` and `npm run e2e`. The suite creates a temporary movie library, runs the compiled server, and opens isolated browser contexts with synthetic cameras and microphones. Use `FILM2GETHER_TEST_PORT` to select a free pair of adjacent local ports. Choose one of these optional modes before running the browser test.

* Set `FILM2GETHER_TEST_TLS=1` for local HTTPS and WSS. This requires OpenSSL 1.1.1 or newer. Only the temporary guest browser context accepts the self-signed loopback certificate. CI uses this mode.
* Set `FILM2GETHER_TEST_TUNNEL=cloudflared` to exercise a real public Quick Tunnel with the generated fixture. The browser checks for a ready guest API for up to 60 seconds after allocation. Public certificate validation stays enabled.

If the browser cannot use direct UDP, configure `FILM2GETHER_ICE_SERVERS` with a TURN server that supports TCP as described in [Setup](docs/SETUP.md). Set `FILM2GETHER_TEST_RELAY=1` to assert that both browsers display the relayed indicator. This checks the selected route without forcing the use of TURN.

## Release process

The product version lives in `cmd/film2gether/VERSION`. Set it before building the frontend or packaging binaries. The npm package is private and has its own development version.

1. On Linux, install NSIS and zip. Run `make check`, then `sh packaging/windows/build.sh` to generate the portable ZIPs and installers. Run `goreleaser release --snapshot --clean` to rehearse the cross-platform builds.
2. For a reviewed commit, push a version tag matching the file, with a leading `v`. The tag workflow runs the shared checks and verifies the Windows x64 installer in a clean runner.
3. Review the resulting draft and its SHA-256 manifest. The draft includes two Windows installers, two portable ZIPs, four macOS/Linux archives and a source ZIP. Publish the draft manually when ready.

Describe observable behavior, platform coverage and the tests you ran in each pull request. Changes to protocol messages should update the JSON schema, protocol guide and room tests together.
