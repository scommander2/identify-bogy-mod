# DCS Identify Bogy Mod: Project Plan

Source: `doc/claude_design.txt`. Last updated: 2026-12-25.

**Goal:** a client that listens on UDP (port 13303 by default, changed with `-port`) and shows each DCS contact's type, bearing, range, altitude, IFF and coalition (blue or red). It can also read them aloud.

## Design

- **Client:** Go, table sorted by range, in a window or in text mode if no window can be opened (`-text` forces it). `id_bogy.exe` for Windows 10/11, `id_bogy` for Linux (Ubuntu, CentOS), both 64-bit x86. The Linux binary is static, so one build serves both distributions.
- **Window library:** `golang.org/x/exp/shiny`, pure Go, so each client stays one file with nothing to install. The Go project calls it experimental; versions are pinned in `go.mod`.
- **Network:** by default the client accepts data from any PC on its port. `-listen 127.0.0.1` limits it to its own PC. The data is not authenticated, so the firewall decides who can send.
- **Range filter:** `-range` shows or hides contacts by range, in the table and in speech. The default is all ranges.
- **Columns:** each kind shown gets its own column if the display is wide enough: 170 characters for four kinds, 84 for two, and in the window at least 9 pixels per character. Otherwise all share one table. Left/Right move between columns. `client/view.go` decides which contacts are in view, for the display and for speech.
- **Scrolling:** Up/Down, Page Up/Page Down, Home/End, or the mouse wheel in the window, show the contacts that do not fit. While the menu is open, Up/Down belong to it.
- **Marking:** the user can mark each unknown contact as neutral, friendly or hostile, by choosing it (Up/Down or a click) and pressing `N`, `F` or `H`; `U` undoes it. A `*` shows the mark. Filters and speech use it. It follows the contact ID, ends when the contact is lost, and gives way to an IFF from DCS.
- **Kind filter:** `-show-iff` shows any combination of hostile, unknown, neutral and friendly. The default is all. Speech covers only the contacts on the display, not those hidden or scrolled out of view, and `-speak-iff` can narrow it further.
- **Speech:** `-speak` reads each new contact, from the top of the table down, and repeats it. `-speak-update` chooses the type of report: `realtime` (non-stop), an interval per contact (default 30 seconds), or `change` (after 5 nm, 20 degrees or 3000 ft of change, or a new type or coalition). It says the values shown in the table, in the same order. `-speak-iff` chooses any combination of hostile, unknown, neutral and friendly. It uses the voice included in Windows, or `espeak-ng` on Linux. `-voice male` or `-voice female` chooses the voice.
- **Menu:** `M` opens a menu to change the port, range filter, speech, voice, updates, and the kinds shown and read aloud while the client runs. The window (keyboard or mouse) and text mode (keyboard) share it. Its Status shows the listening address and bad packets, and below them the version of the client and the operating system. The first line is no longer on the main display (except in text mode without a keyboard, where the menu cannot be opened). Changes apply at once and are not saved; the options set the starting values. If a new port cannot be opened, the old one stays in use. Text mode reads keys with `golang.org/x/term`.
- **Test program:** `fakesender.exe` for Windows and `fakesender` for Linux, built with the client. It sends moving contacts of random type, number and coalition, so the client can be tried without DCS. `-side` sets the tester's own side (red or blue, default random), `-mix` the exact combination of type, number and coalition, `-count` the number, `-iff` the combination of kinds (default all), and `-to` the address (default `127.0.0.1:13303`). `-version` shows its version.
- **DCS script:** `dcs/Scripts/IdBogy/IdBogyExport.lua`, loaded from `Export.lua`, with server settings in `IdBogyConfig.lua`. It chains existing export hooks so other tools keep working.
  - Standalone: measures from your own aircraft and sends to the address and port set in DCS.
  - Client addresses can be IP addresses or hostnames, looked up when a mission starts.
- **Options page:** `dcs/Mods/Services/Id_Bogy` adds Options > SPECIAL > Id_Bogy, with the client IP address or hostname, the UDP port, and a check box to turn forwarding on or off (on by default). DCS saves them in `Config\options.lua`, where the export script reads them.
- **Dedicated server mode** (`forward`, `port` and `players` in the config): measures from each player listed in the config and sends to that player's client.
- **Message format:** one JSON datagram per contact; see `doc/protocol.md`.
- **Build:** `./build.sh`, which tests and compiles in Docker containers. Tests and platform builds run in parallel.
- **Package:** `dist/id_bogy.zip`, made by `./build.sh` after all tests pass. It holds the clients, DCS scripts, both installation guides, the release note and `licenses.txt` (the MIT license of id_bogy from `LICENSE`, copyright notices for DCS World, Windows and Ubuntu, and the open-source licenses), without the tester, source code or build scripts. The whole `dist` folder is listed in `.gitignore`.
- **Release note:** `VERSION` holds the version. The build takes the section for it from `doc/changes.md` and writes `release_note.md` and `release_note.pdf` to `dist` and the package. It fails if the section is missing. It also puts the version in the client, the tester and the packaged `entry.lua`, so `VERSION` is the only place to set it.
- **Installation:** `doc/install_client.md` covers the client on Windows and Linux; `doc/install_dcs_script.md` covers the DCS script, for a Windows user. The build makes a PDF of each from the Markdown, styled by `doc/guide.css`; the package has both versions.

## Status

- [x] Client: listener, validation, contact table, expiry after 5 seconds
- [x] Window display, with text mode as the fallback, on Linux
- [x] Client `-port` option
- [x] Client accepts data from other PCs by default
- [x] Coalition identified by the DCS script and shown as blue or red
- [x] Range filter (`-range`)
- [x] Choice of which kinds of contact are shown (`-show-iff`), also in the menu; speech follows it
- [x] Spoken contacts (`-speak`) on Linux
- [x] Three types of spoken report: realtime, interval and change (`-speak-update`)
- [x] Choice of which kinds of contact are read out (`-speak-iff`)
- [x] Speech matches the table, and covers only the contacts on the display
- [x] Male or female voice (`-voice`) on Linux
- [x] Menu to change settings at runtime, on Linux
- [x] Scrolling through the contacts, on Linux
- [x] Marking single unknown contacts as neutral, friendly or hostile, on Linux
- [x] A column for each coalition on a wide display, on Linux
- [x] Status in the menu, with version and system
- [x] Client unit tests passing in the container
- [x] DCS export script, tested against a simulated DCS API
- [x] Test program `fakesender` for Windows and Linux, with random contacts, `-side`, `-mix`, `-count` and `-iff`
- [x] Dedicated server support, tested against a simulated DCS API
- [x] SPECIAL options page (forwarding on/off, address, hostname, port), tested outside DCS
- [x] README and protocol document
- [x] Client installation guide for Windows and Linux
- [x] DCS script installation guide for Windows
- [x] PDF versions of both guides
- [x] Zip package for users
- [x] Release note generated from the `VERSION` file, in Markdown and PDF
- [x] id_bogy under the MIT license
- [x] Copyright notices for Eagle Dynamics, Microsoft and Canonical (Ubuntu) in `licenses.txt`
- [x] Container build producing `dist/windows` and `dist/linux`
- [x] Linux client run on Ubuntu and CentOS images
- [x] Export script and client tested together
- [ ] Client run on Windows 10/11, including `-speak`, `-voice`, the menu, scrolling and marking (needs a Windows PC)
- [ ] Test in a real DCS mission (needs DCS)

## Limits

- Bearing and range are measured from a player's aircraft, so nothing is sent while the player is not in one.
- On a dedicated server, players are matched by name, and only listed players receive data.
- Multiplayer servers can block object export; the client then shows no contacts.
- All aircraft are exported, including those your sensors have not detected.
- IFF comes from DCS coalitions, not a simulated transponder.

## To confirm in DCS

- That coalition IDs 1 and 2 mean red and blue in the export data.
- That the Id_Bogy page appears under SPECIAL, looks right and saves its values.
- That the export functions run on a dedicated server, particularly with rendering turned off.
- That a player's aircraft carries the player's multiplayer name (`UnitName`), which the server mode relies on.
