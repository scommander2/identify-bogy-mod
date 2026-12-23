-- Loads the SPECIAL page files with stand-ins for the DCS functions they call, and
-- checks that the names linking them agree. It cannot check how DCS draws the page.
local MOD = "Mods/Services/Id_Bogy"
_ = function(s) return s end
current_mod_path = MOD
package.loaded["Options.DbOption"] = { new = function()
    return {
        setValue = function(self, v) self.value = v return self end,
        checkbox = function(self) self.kind = "Checkbox" return self end,
        editbox = function(self) self.kind = "EditBox" return self end,
    }
end }

local plugin, info, done
declare_plugin = function(name, t) plugin, info = name, t end
plugin_done = function() done = true end
dofile(MOD .. "/entry.lua")
assert(plugin == "Id_Bogy" and done)
local page = info.Options[1]
assert(page.name == "Id_Bogy" and page.nameId == "Id_Bogy")
assert(io.open(MOD .. "/" .. info.Skins[1].dir .. "/icon.png"))

local source = assert(io.open("Scripts/IdBogy/IdBogyExport.lua")):read("*a")
local db = dofile(MOD .. "/" .. page.dir .. "/optionsDb.lua")
dofile(MOD .. "/" .. page.dir .. "/optionsData.lua")
dofile(MOD .. "/" .. page.dir .. "/options.dlg")
local widgets = dialog.children.containerPlugin.children
assert(db.clientHost.value == "127.0.0.1" and db.clientPort.value == "13303")
assert(db.forwardEnabled.value == true and db.forwardEnabled.kind == "Checkbox")
for name, option in pairs(db) do
    assert(source:find("saved." .. name, 1, true), "exporter does not read " .. name)
    local w = assert(widgets[name .. option.kind], "no widget for " .. name)
    assert(w.type:lower() == option.kind:lower())
end
for name, w in pairs(widgets) do
    local key = w.params.text:match("^%$(.+)")
    assert(not key or cdata[key], name .. ": undefined text")
end

-- The exporter must read the same plugin and option names.
assert(source:find('plugins["' .. page.nameId .. '"]', 1, true))
print("options page tests passed")
