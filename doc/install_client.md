# Client installation guide (Windows and Linux)

The client, `id_bogy`, shows the contacts that DCS sends. It can run on the PC that runs DCS or on another one.
DCS also needs the export script: see `install_dcs_script.md`.

Unpack `id_bogy.zip` first. The client is `windows/id_bogy.exe` or `linux/id_bogy`.

## Dependencies

| Where | Needed |
|---|---|
| Windows | 64-bit Windows 10 or 11. Nothing else to install. |
| Linux | 64-bit x86 Ubuntu or CentOS. Nothing else to install: the binary is static. |
| Window on Linux | A desktop: X11, or Wayland with XWayland (included in Ubuntu and CentOS desktops). Without one, the client uses text mode. |
| Spoken contacts (`-speak`) | Windows: nothing, it uses the voice included in Windows. Linux: `espeak-ng`, see section 2. |

UDP port 13303 must be free on this PC, or choose another: see section 4.

## 1. Windows 10/11

Copy `windows/id_bogy.exe` to any folder and start it. It opens in a window, which you can resize;
the text grows with it. Close the window to quit. The program is not signed, so Windows may
warn the first time: choose "More info", then "Run anyway".

The client accepts data from any PC that can reach its port. If Windows asks whether to allow network
access, allow it only if DCS runs on another PC or a server. You can also open the firewall yourself,
once, as administrator:

    netsh advfirewall firewall add rule name="id_bogy" dir=in action=allow protocol=UDP localport=13303

## 2. Linux

    sudo install -m 755 linux/id_bogy /usr/local/bin/id_bogy
    id_bogy

The client opens in a window. Without a desktop, for example over SSH, it shows the same table in the
terminal instead; press Ctrl+C to quit. Add `-text` to use the terminal anyway, on Windows too.

If DCS runs on another PC or a server, open the firewall if it is active:

    # Ubuntu
    sudo ufw allow 13303/udp
    # CentOS
    sudo firewall-cmd --permanent --add-port=13303/udp && sudo firewall-cmd --reload

To hear contacts read aloud, install a speech program and add `-speak`:

    # Ubuntu
    sudo apt install espeak-ng
    # CentOS
    sudo dnf install espeak-ng

`espeak` or `spd-say` is used instead if `espeak-ng` is not installed.

## 3. Scroll, mark unknown contacts and change settings

If there are more contacts than fit, the last line shows how many, for example "... and 7 more". To see them:

- **Keyboard:** Up and Down move from contact to contact and scroll when needed, Page Up and Page Down by a page. Home and End go to the nearest and
  farthest contacts. While the menu is open, Up and Down move in the menu; the other keys still scroll.
- **Mouse (window only):** turn the wheel.

### A column for each coalition

If the display is wide enough, hostile, unknown, neutral and friendly contacts are shown side by side, each in its own
column, with the number of contacts at the top. Otherwise they share one table. The client changes between the two by
itself when you resize it. Fewer kinds need less width, so hiding some helps:

| Kinds shown | Window width | Terminal width |
|---|---|---|
| 4 | 1566 pixels | 170 characters |
| 3 | 1179 pixels | 127 characters |
| 2 | 792 pixels | 84 characters |

In the columns, RNG is in nautical miles, ALT in feet, and SIDE is the coalition from DCS. Long aircraft names can be cut
off. Left and Right move to the next column. All columns scroll together, and a short one keeps its last contacts in view.

### Mark an unknown contact

If you find out what an unknown contact is, you can mark it as neutral, friendly or hostile:

1. Choose it with Up and Down, or click it. It is highlighted, and stays chosen when the table changes order.
2. Press `H` for hostile, `N` for neutral or `F` for friendly. `U` makes it unknown again. With the mouse, click
   `[H] hostile`, `[N] neutral`, `[F] friendly` or `[U] unknown` in the top line. In the single table you can also click
   the IFF of the chosen contact to go through the four.

A `*` shows that you chose the IFF, for example `HOSTILE*`. In the columns it is in front of the aircraft type. Speech, `-show-iff` and `-speak-iff` use it too, so a contact
that you mark can disappear from the table if its new kind is hidden. The COALITION column still shows what DCS sent.

Only contacts that DCS sends as unknown can be marked, with the menu closed for the keys. Marks are only in this client. A
mark ends when the contact is lost, or when DCS sends its IFF. Escape ends the choice.

### Change settings

Press `M` to open the menu, or click `[M] Menu` in the window. Changes apply at once, to the table and to speech.

| Setting | Choices |
|---|---|
| UDP port | 1 to 65535. Set the same port in DCS. If the new port cannot be used, the old one stays in use. |
| Show contacts | all ranges; within or beyond a limit; between or outside two limits |
| Read aloud | on or off |
| Voice | system default, male or female |
| Report | realtime, at an interval that you set in seconds, or on change; see section 5 |
| Hostile, Unknown, Neutral, Friendly | shown or hidden for each; while reading aloud is on, also read aloud. A hidden kind is never read. At least one kind stays shown, and one read aloud while that is on. |

The **Status** line in the menu shows the address and port the client listens on, and
"bad packets": data it received but could not read. The line below it shows the version of the client and
your operating system.

- **Keyboard:** Up and Down choose a setting, Left and Right change it. For a number you can also type it and
  press Enter. `M` or Escape closes the menu.
- **Mouse (window only):** click `<` or `>` to change a setting.

Settings that do not apply are hidden: the limits while all ranges are shown, and the speech settings while reading aloud is off.
The menu does not save anything. To start with the same settings every time, use the options in the next sections,
for example in a Windows shortcut.

## 4. Use another port (optional)

The port is 13303 unless you change it. To use 14000, for example:

    id_bogy.exe -port 14000

Set the same port in DCS (see `install_dcs_script.md`), and use it in any firewall and router rules too.

## 5. Spoken contacts (optional)

Start the client with `-speak`:

    id_bogy.exe -speak

Contacts are read through the default audio device, for example "MiG-29S, bearing 0 4 7,
range 22.4 miles, altitude 18520 feet, hostile, red". These are the values in the table, in
the same order, at the moment the reading starts. A contact is read out:

- when it appears, or when its IFF changes;
- again as an "Update". By default, each contact is repeated every 30 seconds.

There are three types of report. Choose one with `-speak-update`, which also turns speech on:

| Option | Reads a contact again |
|---|---|
| `-speak-update realtime` | non-stop: the contacts are read in turn, always with their current values |
| `-speak-update 10s` | every 10 seconds, changed or not; 1 to 3600 seconds |
| `-speak-update change` | only when its information has changed: 5 nm in range, 20 degrees in bearing, 3000 feet in altitude, or its type or coalition |

One contact is read at a time, so with many contacts an interval can take longer than you set. `change` is the
quietest.

New contacts come before updates, and are read from the top of the table down. The client shows `voice on`, or
the reason speech failed.

Only contacts shown in the table are read out. Contacts that are scrolled out of view, counted
as "... and 5 more", are not read either: scroll to them, make the window larger, or close the menu.

To choose which kinds of contact are read out, list any of `hostile`, `unknown`, `neutral` and `friendly`
after `-speak-iff`, separated by commas and without spaces. This also turns speech on:

    id_bogy.exe -speak-iff hostile
    id_bogy.exe -speak-iff hostile,unknown

The table still shows the other kinds. To hide them, use `-show-iff`: see section 6. Kinds that are hidden
are never read out.

To choose the voice, use `-voice`, which also turns speech on:

    id_bogy.exe -voice female
    id_bogy.exe -voice male

Without it, the system's default voice is used. On Windows, a voice of that kind must be installed;
US English includes both. If the client shows `no female voice is installed` or similar, add one in
Windows Settings under Time & Language > Speech.

## 6. Choose which contacts to show (optional)

### By range

All contacts are shown unless you add `-range`, in nautical miles:

| Option | Shows |
|---|---|
| `-range 40` | contacts within 40 nm |
| `-range 10-40` | contacts from 10 to 40 nm |
| `-range out:40` | contacts beyond 40 nm |
| `-range out:10-40` | contacts closer than 10 nm or beyond 40 nm |

The filter applies to spoken contacts too. A contact is read out when it first comes into the chosen
range. If it leaves and comes back, it is read again only if it has an update.

### By kind

To show only some kinds of contact, list any of `hostile`, `unknown`, `neutral` and `friendly` after
`-show-iff`, separated by commas and without spaces. The default is all four:

    id_bogy.exe -show-iff hostile
    id_bogy.exe -show-iff hostile,unknown -range 40

Only contacts in the table are read out. You can use `-speak-iff` as well, to read out only some of the kinds shown.

## 7. Check it

Install the export script, start the client, then fly a mission containing other aircraft. They should
appear within a second.

## No contacts?

- If you use `-range` or `-show-iff`, the client shows how many contacts it hides.
- Open the menu and look at Status: the port must be the same as in DCS. If "bad packets" goes up, something else is
  sending to that port.
- If DCS runs on another PC or a server, check the firewall on this PC.
- "Cannot listen" means the port is in use, usually by another copy of the client.
- Contacts you do not expect: any PC that can reach the port can send data. Start the client with
  `-listen 127.0.0.1` to accept data only from its own PC.
- Otherwise check the DCS side: see "No contacts?" in `install_dcs_script.md`.

## Uninstall

Delete the client, and remove the firewall rule if you added one.
