-- Settings for the id_bogy export script. Restart DCS after changing them.
-- Standalone: use DCS Options > SPECIAL > Id_Bogy for everything but the interval.
return {
    interval = 0.5, -- seconds between updates

    -- Dedicated server only: false sends nothing to any player.
    forward = true,

    -- Dedicated server only: UDP port of every client (id_bogy -port).
    port = 13303,

    -- Dedicated server: list each player and the IP address or hostname of their
    -- id_bogy PC. Names must match the multiplayer names exactly. While this list
    -- has any entry, the SPECIAL options are ignored. Leave it empty for standalone.
    players = {
        -- ["Viper 1"] = "192.168.1.20",
        -- ["Viper 2"] = "viper2-pc.local",
    },
}
