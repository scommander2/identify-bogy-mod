-- Runs the exporter against a mocked DCS API and checks the datagrams sent.
local socket = require("socket")
local rx = assert(socket.udp())
assert(rx:setsockname("127.0.0.1", 13303))
rx:settimeout(0.3)

local logs, previousCalls = {}, 0
log = { INFO = 1, write = function(_, _, text) logs[#logs + 1] = text end }
function LuaExportStart() previousCalls = previousCalls + 1 end
function LuaExportAfterNextFrame() previousCalls = previousCalls + 1 end

local function obj(name, level1, coalition, lat, lon, alt)
    return { Name = name, Type = { level1 = level1 }, CoalitionID = coalition,
             LatLongAlt = { Lat = lat, Long = lon, Alt = alt } }
end
local own = obj("F-16C_50", 1, 2, 42, 41, 5000)
local world = {
    [1] = own,
    [2] = obj("MiG-29S", 1, 1, 43, 41, 1000),       -- 1 degree north: 60 nm
    [3] = obj('Odd"\\\nname', 1, 2, 42, 42, 1000),  -- east
    [4] = obj("T-72B", 2, 1, 42, 41.1, 0),          -- ground unit, skipped
    [5] = obj("Yak-40", 1, 0, 43, 40.9999, 1000),   -- just west of north
}
function LoGetSelfData() return own end
function LoGetPlayerPlaneId() return 1 end
function LoGetWorldObjects() return world end

local function receiveAll()
    local got, n = {}, 0
    while true do
        local d = rx:receive()
        if not d then return got, n end
        got[d:match('"id":"(%d+)"')] = d
        n = n + 1
    end
end

local saved = os.tmpname()
os.remove(saved)
os.execute("mkdir -p " .. saved .. "/Config && cp -r Scripts " .. saved)
package.loaded.lfs = { writedir = function() return saved .. "/" end }
dofile(saved .. "/Scripts/Export.lua") -- the real loader line, with the shipped config
LuaExportStart()
LuaExportAfterNextFrame()
LuaExportAfterNextFrame() -- within the interval: must not send again
local got, n = receiveAll()
for _, d in pairs(got) do print(d) end

assert(previousCalls == 3, "existing hooks not chained")
assert(n == 3, "expected 3 datagrams, got " .. n)
assert(got["2"] == '{"v":1,"id":"2","type":"MiG-29S","bearing":0.0,"range":60.04,"altitude":3281,"iff":"hostile","coalition":"red"}')
assert(got["3"]:find('Odd\\u0022\\u005c\\u000aname', 1, true) and got["3"]:find('"iff":"friendly"', 1, true))
assert(got["3"]:find('"coalition":"blue"', 1, true) and got["5"]:find('"coalition":"neutral"', 1, true))
assert(tonumber(got["3"]:match('"bearing":([%d.]+)')) == 89.7)
assert(got["5"]:find('"bearing":0.0,', 1, true) and got["5"]:find('"iff":"neutral"', 1, true))

-- An API failure is logged and does not escape into DCS.
LoGetWorldObjects = function() error("boom") end
socket.sleep(0.6)
LuaExportAfterNextFrame()
assert(logs[#logs]:find("boom"), "failure not logged")

-- A new mission recovers.
LuaExportStop()
LoGetWorldObjects = function() return world end
LuaExportStart()
LuaExportAfterNextFrame()
local _, again = receiveAll()
assert(again == 3, "no recovery after restart")
LuaExportStop()

-- Red and blue are identified even when our own side is not known.
own.CoalitionID = nil
LuaExportStart()
LuaExportAfterNextFrame()
LuaExportStop()
local sides = receiveAll()
own.CoalitionID = 2
assert(sides["2"]:find('"iff":"unknown","coalition":"red"', 1, true), "red not identified")
assert(sides["3"]:find('"iff":"unknown","coalition":"blue"', 1, true), "blue not identified")

-- The address saved by the SPECIAL page is used from the next mission start.
local function setOption(text)
    local f = assert(io.open(saved .. "/Config/options.lua", "w"))
    f:write(text)
    f:close()
end
local function modeAfterStart()
    logs = {}
    LuaExportStart()
    LuaExportStop()
    return table.concat(logs, "|")
end
local function option(host)
    return 'options = { ["plugins"] = { ["Id_Bogy"] = { ["clientHost"] = "' .. host .. '" } } }'
end
setOption(option(" 127.0.0.2 "))
assert(modeAfterStart():find("sending to 127.0.0.2 (127.0.0.2)", 1, true), "IP option not used")
setOption(option("localhost"))
assert(modeAfterStart():find("sending to localhost (127.0.0.1)", 1, true), "hostname not resolved")
for _, text in ipairs({ option("  "), 'options = { ["plugins"] = {} }', "options = {", "error('x')" }) do
    setOption(text)
    assert(modeAfterStart():find("sending to 127.0.0.1 ", 1, true), "no default for: " .. text)
end
assert(options == nil, "options file leaked a global")

-- Port option: text or number, blank means the default, anything else is refused.
local function portOption(value)
    return 'options = { ["plugins"] = { ["Id_Bogy"] = { ["clientPort"] = ' .. value .. ' } } }'
end
for value, want in pairs({ ['" 14000 "'] = "14000", ["14000"] = "14000", ['""'] = "13303", ['"65535"'] = "65535" }) do
    setOption(portOption(value))
    local text = modeAfterStart()
    assert(text:find("port " .. want .. "$"), value .. " gave: " .. text)
end
for _, value in ipairs({ '"0"', '"65536"', '"abc"', '"-1"', '"13303.5"', '"0x10"' }) do
    setOption(portOption(value))
    local text = modeAfterStart()
    assert(text:find("invalid UDP port") and not text:find("sending"), value .. " gave: " .. text)
end

-- Contacts arrive on the chosen port and not on the default one.
local rx3 = assert(socket.udp())
assert(rx3:setsockname("127.0.0.1", 14000))
rx3:settimeout(0.3)
setOption(portOption('"14000"'))
LuaExportStart()
LuaExportAfterNextFrame()
LuaExportStop()
local _, onDefault = receiveAll()
rx, rx3 = rx3, rx
local _, onChosen = receiveAll()
rx, rx3 = rx3, rx
rx3:close()
assert(onDefault == 0 and onChosen == 3, "port option not used for sending")

-- Forward option: only false stops sending, and turning it on again resumes.
for value, want in pairs({ ["false"] = 0, ["true"] = 3, ["nil"] = 3 }) do
    setOption('options = { ["plugins"] = { ["Id_Bogy"] = { ["forwardEnabled"] = ' .. value .. ' } } }')
    logs = {}
    LuaExportStart()
    LuaExportAfterNextFrame()
    LuaExportStop()
    local _, sent = receiveAll()
    assert(sent == want, "forward " .. value .. ": sent " .. sent)
    assert((logs[1]:find("turned off") ~= nil) == (want == 0), "forward " .. value .. ": " .. logs[1])
end

-- An unknown hostname is logged and nothing is sent.
setOption(option("no-such-host.invalid"))
logs = {}
LuaExportStart()
LuaExportAfterNextFrame()
local _, none = receiveAll()
assert(none == 0 and logs[1]:find('cannot find client "no-such-host.invalid"', 1, true), "bad host")
LuaExportStop()

-- Dedicated server: no own aircraft; each listed player gets their own picture.
local rx2 = assert(socket.udp())
assert(rx2:setsockname("127.0.0.2", 13303))
rx2:settimeout(0.3)
world[1].UnitName, world[2].UnitName, world[3].UnitName = "Blue 1", "Red 1", "Guest"
world[3].Flags = { Human = true }
LoGetSelfData = function() return nil end
LoGetPlayerPlaneId = function() return nil end
LuaExportStart, LuaExportAfterNextFrame, LuaExportStop = nil, nil, nil
local realDofile, forward = dofile, nil
dofile = function(path)
    local result = realDofile(path)
    if path:find("Config") then
        if forward ~= nil then result.forward = forward end
        result.players = { ["Blue 1"] = "127.0.0.1", ["Red 1"] = "127.0.0.2", ["Lost"] = "no-such-host.invalid" }
    end
    return result
end
dofile(saved .. "/Scripts/Export.lua")
LuaExportStart()
LuaExportAfterNextFrame()
local blue, nBlue = receiveAll()
rx:close()
rx = rx2
local red, nRed = receiveAll()
assert(nBlue == 3 and nRed == 3, "wrong counts: " .. nBlue .. ", " .. nRed)
assert(not blue["1"] and not red["2"], "a player was sent their own aircraft")
assert(blue["2"]:find('"bearing":0.0,"range":60.04', 1, true) and blue["2"]:find("hostile"))
assert(red["1"]:find('"bearing":180.0,"range":60.04', 1, true) and red["1"]:find("hostile"))
assert(logs[#logs]:find('"Guest" is not in', 1, true), "unlisted player not logged")
LuaExportStop()

-- The server setting stops it for every player; the SPECIAL option does not apply there.
setOption('options = { ["plugins"] = { ["Id_Bogy"] = { ["forwardEnabled"] = false } } }')
for _, case in ipairs({ { true, 3 }, { false, 0 } }) do
    forward = case[1]
    LuaExportStart, LuaExportAfterNextFrame, LuaExportStop = nil, nil, nil
    dofile(saved .. "/Scripts/Export.lua")
    LuaExportStart()
    LuaExportAfterNextFrame()
    LuaExportStop()
    local _, sent = receiveAll()
    assert(sent == case[2], "server forward " .. tostring(forward) .. ": sent " .. sent)
end
os.execute("rm -r " .. saved)
print("exporter tests passed")
