# DCS script installation guide (Windows)

The export script makes DCS send its contacts to the client. Install it on the Windows PC that runs DCS.
To install the client, see `install_client.md`.

**You need:** DCS World, or DCS World dedicated server. Nothing else: the script uses the LuaSocket library
that ships with DCS.

Install the script in **one** place: on your own PC (standalone), or on the dedicated server.

## 1. Copy the files

1. Close DCS or the server.
2. Right-click `id_bogy.zip`, choose "Extract All", and open the extracted `id_bogy\dcs` folder. It contains
   `Scripts` and `Mods`.
3. In a second File Explorer window, type `%USERPROFILE%\Saved Games` in the address bar and press Enter.
4. Open the DCS folder there. It is usually `DCS`; for a dedicated server it is often `DCS.server` or
   `DCS.release_server`. This is not the folder where the game itself is installed.
5. Copy these two folders into it. Create `Scripts`, `Mods` and `Services` if they are missing:

   | Copy from the package | To, inside the DCS folder |
   |---|---|
   | `dcs\Scripts\IdBogy` | `Scripts\IdBogy` |
   | `dcs\Mods\Services\Id_Bogy` | `Mods\Services\Id_Bogy` (the options page; not needed on a dedicated server) |

## 2. Turn the script on in Export.lua

Look for `Export.lua` in the `Scripts` folder of the DCS folder. File Explorer may show it as just `Export`.

- **It is not there:** copy `dcs\Scripts\Export.lua` from the package into `Scripts`.
- **It is there:** do not replace it, because other tools such as SRS or Tacview use it. Make a backup copy,
  open it in Notepad, add this as a new last line, and save:

      pcall(function() dofile(require("lfs").writedir() .. "Scripts/IdBogy/IdBogyExport.lua") end)

The result should look like this:

    Saved Games\DCS\
        Scripts\
            Export.lua
            IdBogy\
                IdBogyConfig.lua
                IdBogyExport.lua
        Mods\
            Services\
                Id_Bogy\
                    entry.lua
                    Options\
                    Theme\

Start DCS or the server again.

## 3. Settings: standalone

In DCS, open Options > SPECIAL > Id_Bogy:

| Setting | Meaning |
|---|---|
| Forward contacts to the client over UDP | On by default. Clear it to stop sending without uninstalling anything. |
| Client IP address or hostname | The PC running the client. The default, `127.0.0.1`, means this PC. |
| Client UDP port | 13303 by default. For any other port, start the client with the same one, such as `-port 14000`. |

Press OK. Changes take effect when the next mission starts.

To find the address of another Windows PC, run `ipconfig` in a Command Prompt on it and use the "IPv4 Address".

## 4. Settings: dedicated server

A dedicated server has no options screen and serves several players, so open `Scripts\IdBogy\IdBogyConfig.lua`
in Notepad instead:

- `players`: add each player with the IP address or hostname of their client PC. The name must match their
  multiplayer name exactly. For example:

      players = {
          ["Viper 1"] = "192.168.1.20",
          ["Viper 2"] = "viper2-pc.local",
      },

- `port`: the UDP port, 13303 by default. All players share it.
- `forward`: set it to `false` to stop sending to all players.

Restart the server after any change.

For a server reached over the internet, use the player's public IP address or DNS name. The player must also
forward the UDP port (13303) on their router to the client PC.

## 5. Check it

Start the client, then fly a mission containing other aircraft. They should appear within a second.

## No contacts?

- You must be in an aircraft: bearing and range are measured from it.
- Check that forwarding is turned on: in Options > SPECIAL > Id_Bogy, or `forward` on a dedicated server.
- Open `Logs\dcs.log` in the DCS folder with Notepad and search for `IDBOGY`. No such line means the script was
  not loaded: check sections 1 and 2. Otherwise it shows the mode and address in use, a hostname that cannot be
  found, an invalid port, any error, whether object export is blocked, and players missing from `players`.
- On someone else's server, object export may be blocked. Only its administrator can change that.
- If the log looks right, check the client: see "No contacts?" in `install_client.md`.

## Uninstall

Close DCS, remove the added line from `Scripts\Export.lua`, then delete `Scripts\IdBogy` and
`Mods\Services\Id_Bogy`.
