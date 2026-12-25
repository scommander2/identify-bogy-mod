# id_bogy

Shows DCS World aircraft contacts (type, bearing, range, altitude, IFF, coalition) in a window on
Windows or Linux, or in text mode where no window can be opened. A Lua script in DCS, standalone or dedicated server, sends them over UDP, port 13303 by default.

- **Build:** `./build.sh`. Needs only Docker with BuildKit (the default since Docker 23); runs the tests and
  writes everything to `dist/`.
- **Package for users:** `dist/id_bogy.zip`, with the clients, DCS scripts and installation guides. It leaves
  out the tester, source code and build scripts. Git ignores all of `dist/`.
- **Try it without DCS:** use the tester, see below.
- **Install:** see [doc/install_client.md](doc/install_client.md) for the client on Windows or Linux, and
  [doc/install_dcs_script.md](doc/install_dcs_script.md) for the DCS script on Windows.
  The package has both as PDF too, made from the Markdown files by the build.
- **Release note:** the build makes `dist/release_note.md` and `dist/release_note.pdf`, also in the package, from the version in `VERSION` and
  its section in [doc/changes.md](doc/changes.md).
- **Message format:** see [doc/protocol.md](doc/protocol.md).
- **Plan and status:** see [doc/project_plan.md](doc/project_plan.md).
- **License:** MIT, see [LICENSE](LICENSE).

The client address and port are set in DCS under Options > SPECIAL > Id_Bogy, where forwarding can also be turned off.

If the window or terminal is wide enough, each kind (hostile, unknown, neutral, friendly) has its own column.

If not all contacts fit, scroll with Up/Down (which also choose a contact), Page Up/Page Down, Home/End or the mouse wheel.

To mark an unknown contact, choose it with Up/Down or a click, then press `H` (hostile), `N` (neutral), `F` (friendly) or `U` (unknown again).

Press `M` in the client for a menu that changes the port, the contacts shown and speech while it runs, and shows its status (listening address, bad packets, version and system).

Client options: `-port` (default 13303), `-listen` (default `0.0.0.0`, any PC; `127.0.0.1` accepts only this PC), `-range` (show or hide contacts by range, default all), `-show-iff` (kinds of contact to show, such as `hostile,unknown`, default all), `-speak` (read contacts aloud, only those shown), `-voice male` or `-voice female` (choose the voice), `-speak-iff` (kinds of contact to read aloud, such as `hostile,unknown`), `-speak-update` (type of report: `realtime`, `change`, or an interval such as `30s`, the default), `-expire` (default `5s`), `-text` (use text mode), `-rows` (text mode only, default 20). Close the window to quit, or press Ctrl+C in text mode.

Contacts include aircraft your own sensors have not detected. IFF comes from DCS coalitions.

## Tester

`dist/windows/fakesender.exe` and `dist/linux/fakesender` simulate DCS sending contacts. Start the client,
then the tester in a terminal:

    fakesender.exe                            random contacts to this PC, port 13303
    fakesender.exe -count 20                  20 contacts
    fakesender.exe -iff hostile,unknown       only these kinds
    fakesender.exe -side red                  you are on the red side: friendly is red, hostile is blue
    fakesender.exe -mix MiG-29S:3:hostile,F-16C_50:2:friendly
                                              exactly these contacts, as type:number:coalition
    fakesender.exe -to 192.168.1.20:14000     client on another PC or port
    fakesender.exe -version                   show the version and exit

In `-mix`, the coalition is `hostile`, `unknown`, `neutral`, `friendly`, `red` or `blue`. Any part can be left out,
or written as `random`: `MiG-29S` sends 1 to 4 of them with random coalitions, and `random:5:red` sends 5 red aircraft of random
types. `-mix` has its own numbers, so it cannot be used with `-count`. `-iff` limits only its random coalitions.

You can combine the other options. Without them, your own side and the type, number (4 to 12), position and
coalition of the contacts are random, and all four kinds are included. The tester prints how many of each it sends, so you
can compare that with the client. Press Ctrl+C to stop it; the contacts disappear after 5 seconds.
