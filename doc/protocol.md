# Message format

UDP, port 13303 by default. One JSON object per datagram, one datagram per contact, about twice a second.

```json
{"v":1,"id":"16777472","type":"MiG-29S","bearing":47.3,"range":22.41,"altitude":18500,"iff":"hostile","coalition":"red"}
```

| Field | Meaning |
|---|---|
| `v` | Protocol version, always `1` |
| `id` | DCS object ID, as a string; identifies the contact between updates |
| `type` | DCS type name |
| `bearing` | True bearing from the player's aircraft in degrees, 0 to below 360 |
| `range` | Distance over the ground in nautical miles |
| `altitude` | Feet above mean sea level |
| `iff` | `friendly`, `hostile`, `neutral` or `unknown`: friendly is the player's own side, hostile is the other side |
| `coalition` | `red`, `blue`, `neutral` or `unknown`. Optional; missing means `unknown` |

All other fields are required. The client counts invalid datagrams as "bad packets" (menu, Status) and ignores them.
There is no "contact lost" message: a contact not updated for 5 seconds is removed.

`iff` compares DCS coalitions. It does not simulate a transponder.
