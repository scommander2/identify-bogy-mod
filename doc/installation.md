# Installation guide

There are two parts: the export script, on the PC running DCS, and the client, on that PC or another one.

Unpack `id_bogy.zip` first. It contains:

| Path | Contents |
|---|---|
| `windows/id_bogy.exe` | client for Windows |
| `linux/id_bogy` | client for Linux |
| `dcs/` | export script and options page for DCS |
| `installation.md` | this guide |
| `licenses.txt` | the MIT license of id_bogy, copyright notices for DCS World, Windows and Ubuntu, and licenses of the open-source software in the client |

## Dependencies

| Where | Needed |
|---|---|
| Windows client | 64-bit Windows 10 or 11. Nothing else to install. |
| Linux client | 64-bit x86 Ubuntu or CentOS. Nothing else to install: the binary is static. |
| Window on Linux | A desktop: X11, or Wayland with XWayland (included in Ubuntu and CentOS desktops). Without one, the client uses text mode. |
| Spoken contacts (`-speak`) | Windows: nothing, it uses the voice included in Windows. Linux: `espeak-ng`, see section 3. |
| Export script | DCS World or DCS World dedicated server. It uses the LuaSocket library that ships with DCS. |

UDP port 13303 must be free on the client PC, or choose another: see "Use another port".

## 1. Export script

Install it in **one** place: on your own PC (standalone), or on the dedicated server.

1. Open the DCS folder in `Saved Games`. It is usually `DCS`; for a dedicated server it is often
   `DCS.server` or `DCS.release_server`.
2. Copy these folders into it, creating the parent folders if they are missing:
   - `dcs/Scripts/IdBogy` to `Scripts\IdBogy`
   - `dcs/Mods/Services/Id_Bogy` to `Mods\Services\Id_Bogy` (the options page; not needed on a dedicated server)
3. If there is no `Scripts\Export.lua`, copy `dcs/Scripts/Export.lua` there. If there is one, add the
   line from ours at its end. Do not replace the file: other tools use it.
4. Restart DCS or the server.

### Set the client address and port: standalone

In DCS, open Options > SPECIAL > Id_Bogy, enter the IP address or hostname of the PC running the
client, and press OK. The default, `127.0.0.1`, is right when the client runs on the same PC. Leave
the UDP port at 13303 unless you need another one.

To stop sending without uninstalling anything, clear "Forward contacts to the client over UDP" on the
same page. It is on by default. All changes on the page take effect when the next mission starts.

### Set the client addresses: dedicated server

A dedicated server has no options screen and serves several players, so edit
`Scripts\IdBogy\IdBogyConfig.lua` instead. Add each player to `players` with the IP address or hostname
of their client PC. The name must match their multiplayer name exactly. To stop sending to all
players, set `forward = false`. Restart the server after any change.

For a dedicated server reached over the internet, use the player's public IP address or DNS name. The player must
also forward UDP 13303 on their router to the client PC.

## 2. Client on Windows 10/11

Copy `windows/id_bogy.exe` to any folder and start it. It opens in a window, which you can resize;
the text grows with it. Close the window to quit. The program is not signed, so Windows may
warn the first time: choose "More info", then "Run anyway".

The client accepts data from any PC that can reach its port. If Windows asks whether to allow network
access, allow it only if DCS runs on another PC or a server. You can also open the firewall yourself,
once, as administrator:

    netsh advfirewall firewall add rule name="id_bogy" dir=in action=allow protocol=UDP localport=13303

## 3. Client on Linux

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

## 4. Use another port (optional)

The port is 13303 unless you change it. To use 14000, for example, change it in both places:

1. Start the client with `-port 14000`.
2. Tell DCS:
   - **Standalone:** set the UDP port in Options > SPECIAL > Id_Bogy, then start a mission.
   - **Dedicated server:** set `port = 14000` in `Scripts\IdBogy\IdBogyConfig.lua`, then restart the server.

Use the new number in any firewall and router rules too. On a dedicated server, all players share one port.

## 5. Spoken contacts (optional)

Start the client with `-speak`:

    id_bogy.exe -speak

Contacts are read through the default audio device, for example "MiG-29S, bearing 0 4 7,
range 22.4 miles, altitude 18520 feet, hostile, red". These are the values in the table, in
the same order, at the moment the reading starts. A contact is read out:

- when it appears, or when its IFF changes;
- as an "Update", when it has moved 5 nm in range, 20 degrees in bearing or 3000 feet in altitude since
  it was last read out. This happens at most every 15 seconds per contact.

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

Start the client, then fly a mission containing other aircraft. They should appear within a second.

## No contacts?

- You must be in an aircraft: bearing and range are measured from it.
- If you use `-range`, the client shows how many contacts it hides.
- Check that forwarding is turned on: in Options > SPECIAL > Id_Bogy, or `forward` on a dedicated server.
- Search for `IDBOGY` in `Logs\dcs.log` inside the DCS folder. No such line means the script was not
  loaded. Otherwise it shows the mode and address in use, a hostname that cannot be found, an invalid port, any error,
  whether object export is blocked, and players missing from `players`.
- On someone else's server, object export may be blocked. Only its administrator can change that.
- Contacts you do not expect: any PC that can reach the port can send data. Start the client with
  `-listen 127.0.0.1` to accept data only from its own PC.
- "Cannot listen" means the port is in use, usually by another copy of the client.
- The client and DCS must use the same port.

## Uninstall

Remove the added line from `Export.lua`, then delete `Scripts\IdBogy`, `Mods\Services\Id_Bogy` and the client. Remove the
firewall rule if you added one.
