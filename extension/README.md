# AdhamGet browser extension

Sends the link you right-click (or the current page) to the AdhamGet app running on the same computer.
It talks to `http://127.0.0.1:6412` only. Start the AdhamGet app first.

## Chrome, Edge, Brave
1. Open `chrome://extensions` (or `edge://extensions`, `brave://extensions`).
2. Turn on Developer mode.
3. Load unpacked, choose this `extension` folder.

## Firefox
Firefox needs `manifest.firefox.json` as the manifest:
1. Copy this folder, and in the copy replace `manifest.json` with the contents of `manifest.firefox.json`.
2. Open `about:debugging#/runtime/this-firefox`, click Load Temporary Add-on, pick the copied `manifest.json`.

A temporary add-on is removed when Firefox closes. A permanent Firefox install needs the add-on to be signed by Mozilla, which this project does not do.
The release zip already contains the two ready-made folders (`Extension\Chrome-Edge-Brave` and `Extension\Firefox`).

## Use
Right-click a link, image, video or page and choose "Download with AdhamGet", or click the toolbar icon and paste a link.
