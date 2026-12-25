# Changes in each version

The build makes the release note from the section named after the version in the `VERSION` file.
To release, set `VERSION` and add a section here with the same name, such as `## v0.0.1`.

## v0.0.1

First release.

### Client (Windows 10/11, Ubuntu and CentOS)

- Shows the type, bearing, range, altitude, IFF and coalition of each DCS contact, in a window or in text mode.
- Listens on UDP port 13303, or another port set with `-port`.
- Shows contacts within, beyond, between or outside chosen ranges, and any combination of hostile, unknown,
  neutral and friendly.
- Gives each kind of contact its own column if the display is wide enough, and scrolls if not all contacts fit.
- Lets you mark an unknown contact as neutral, friendly or hostile.
- Reads the contacts on the display aloud, in a male or female voice: non-stop, at an interval, or when they change.
- Has a menu to change these settings while it runs, with the listening address, bad packets, version and
  system under Status.

### DCS script (standalone and dedicated server)

- Exports all aircraft contacts, and tells the blue and red sides apart.
- Adds Options > SPECIAL > Id_Bogy, to set the client address and UDP port and to turn forwarding on or off.
- On a dedicated server, sends to each player listed in `IdBogyConfig.lua`.

### Known limits

- Not yet tested on a Windows PC or in a real DCS mission. The Linux client was tested, and the DCS script was
  tested against a simulated DCS.
- Contacts include aircraft that your own sensors have not detected.
- Nothing is sent while the player is not in an aircraft.
- Multiplayer servers can block object export; the client then shows no contacts.
