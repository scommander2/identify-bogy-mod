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

## 3. Change settings while it runs

Press `M` to open the menu, or click `[M] Menu` in the window. Changes apply at once, to the table and to speech.

| Setting | Choices |
|---|---|
| UDP port | 1 to 65535. Set the same port in DCS. If the new port cannot be used, the old one stays in use. |
| Show contacts | all ranges; within or beyond a limit; between or outside two limits |
| Read aloud | on or off |
| Voice | system default, male or female |
| Report | realtime, at an interval that you set in seconds, or on change; see section 5 |
| Read hostile, unknown, neutral, friendly | on or off for each. At least one stays on. |

The **Status** line in the menu shows the address and port the client listens on, the number of contacts in the table, and
"bad packets": data it received but could not read.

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

To choose which kinds of contact are read out, list any of `hostile`, `unknown`, `neutral` and `friendly`
after `-speak-iff`, separated by commas and without spaces. This also turns speech on:

    id_bogy.exe -speak-iff hostile
    id_bogy.exe -speak-iff hostile,unknown

The table still shows every kind.

To choose the voice, use `-voice`, which also turns speech on:

    id_bogy.exe -voice female
    id_bogy.exe -voice male

Without it, the system's default voice is used. On Windows, a voice of that kind must be installed;
US English includes both. If the client shows `no female voice is installed` or similar, add one in
Windows Settings under Time & Language > Speech.

## 6. Filter by range (optional)

All contacts are shown unless you add `-range`, in nautical miles:

| Option | Shows |
|---|---|
| `-range 40` | contacts within 40 nm |
| `-range 10-40` | contacts from 10 to 40 nm |
| `-range out:40` | contacts beyond 40 nm |
| `-range out:10-40` | contacts closer than 10 nm or beyond 40 nm |

The filter applies to spoken contacts too. A contact is read out when it first comes into the chosen
range. If it leaves and comes back, it is read again only if it has an update.

## 7. Check it

Install the export script, start the client, then fly a mission containing other aircraft. They should
appear within a second.

## No contacts?

- If you use `-range`, the client shows how many contacts it hides.
- Open the menu and look at Status: the port must be the same as in DCS. If "bad packets" goes up, something else is
  sending to that port.
- If DCS runs on another PC or a server, check the firewall on this PC.
- "Cannot listen" means the port is in use, usually by another copy of the client.
- Contacts you do not expect: any PC that can reach the port can send data. Start the client with
  `-listen 127.0.0.1` to accept data only from its own PC.
- Otherwise check the DCS side: see "No contacts?" in `install_dcs_script.md`.

## Uninstall

Delete the client, and remove the firewall rule if you added one.
