# Changelog

What changed in each version and why. Dates come from the git history. Anything not tested is said so.

## Unreleased (2026-12-03, source only)

Added
- "Problem? Email" with Adham's address in the app footer and in the download window when a download fails, in Arabic and English. The installer README has it too.

Tested: `go vet`, `go test`, a Linux build, a Windows cross compile, and headless Chrome screenshots of both pages (Arabic). Not tested on Windows. The installer and release zip were not rebuilt, so released builds do not have this yet.

## Extension 1.1.0 (2026-12-03)

Adham reported that the extension sometimes shows an error. He did not have the error text, so these fixes come from reading the code, not from reproducing his case.

Fixed
- Every failure said "Start the AdhamGet app first", even when the app was running and refused the link. Now there are separate messages: app not running, link not supported, app rejected the request, app not responding.
- Links that are not http or https (chrome://, blob:, data:, javascript:) are no longer sent to the app. The extension says so instead.
- Requests had no time limit and could hang. They now time out after 5 seconds and retry once.
- The popup used callbacks on the `browser` namespace, which Firefox does not support, so the status line and buttons could fail there. The popup and background script now use promises.
- Unchecked errors from the context menu and notification calls are now handled.

Tested: a Node script runs `background.js` against a mock server (bad scheme, HTTP 400, a 500 then success, a hang, app down). All cases pass.
Not tested: a real browser (Chrome, Edge, Brave, Firefox) or the real app. The installer and release zip still contain extension 1.0.0 until they are rebuilt.

## App 1.2.0 (2026-12-01)

Added
- A window for each download with size, downloaded amount, speed, time left, a map of the file parts and one row per connection. A Settings option turns it off.

Fixed
- Numbers in the Arabic download table showed in the wrong order (2026-11-30).

Tested on Linux only (`go test -race`, headless Chrome screenshots). Not tried on Windows.

## 1.0.0 (2026-11-30)

First version: segmented downloads, pause and resume, queue, Arabic and English interface, Windows installer, and the browser extension for Chrome, Edge, Brave and Firefox. Not tested on a real Windows machine.
