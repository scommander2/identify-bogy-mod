-- Adds the "Id_Bogy" page to DCS Options > SPECIAL.
-- The export itself is Scripts\IdBogy\IdBogyExport.lua, which reads the saved value.
declare_plugin("Id_Bogy", {
    installed = true,
    dirName = current_mod_path,
    developerName = _("Id_Bogy"),
    displayName = _("Id_Bogy"),
    version = "0.0.1", -- the build replaces this with the version in VERSION
    state = "installed",
    info = _("Sends aircraft contacts to the id_bogy client over UDP.\n\nSet the client address and port in Options > SPECIAL > Id_Bogy."),
    Skins = {
        { name = "Id_Bogy", dir = "Theme" },
    },
    Options = {
        { name = "Id_Bogy", nameId = "Id_Bogy", dir = "Options" },
    },
})

plugin_done()
