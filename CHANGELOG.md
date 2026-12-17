# Changelog

## Unreleased

* Opt-in local prepared media and playback bookmarks, experimental early Original playback with a speed check and a two-minute initial content threshold for long films. Data Saver is shelved. A single reported edge disconnect no longer withdraws a tunnel with another registered connection. Partial recovery verifies identical split fragments and reruns FFmpeg from the beginning. See docs/PREPARATION.md for the measured scope.

## [FILM2GETHER 2.2.0](https://github.com/nousername451445/film2gether/releases/tag/v2.2.0)

* Cinelink is now FILM2GETHER. The Windows installer upgrades the previous per-user installation. Exit the old tray app before running Setup.
* Verified tools, environment settings and same-origin language preferences carry forward. Start a new screening and share a fresh invite after updating.

## [Cinelink 2.1.1](https://github.com/nousername451445/film2gether/releases/tag/v2.1.1) · 2026-12-15 (UTC)

* The lobby and settings show creator credit for Ashirwad Upadhyay. A plain-text guide explains the product, technical decisions, test results and limitations.

* Stopping sharing from the browser or Windows tray now disconnects guests, invalidates their access and clears chat. Selecting another movie also resets guest access. Temporary tunnel recovery preserves the room.
* Each new movie requires its own conversion confirmation. The host and guest entry screens have distinct headings. Preparation shows a time estimate once one is available.
* Command-line help keeps the passphrase supplied through the environment private.
* Windows picker tests use the installed Python interpreter. The frontend test suite uses Vitest 5.1.2.
* The desktop app, web UI and Windows packages use one product version. Version tags prepare a draft after the shared checks and Windows installer test pass.

## 2.1.0

* Added Windows setup and portable packages, a tray menu, native movie selection and optional verified tool downloads.
* Supports up to five viewers, co-host moderation, independent audio and subtitles, group calls, chat and synchronized playback.
