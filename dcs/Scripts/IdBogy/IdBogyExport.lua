-- Sends DCS aircraft contacts to id_bogy.exe over UDP. See doc/protocol.md.
-- Works in a standalone game and on a dedicated server. Settings are in
-- DCS Options > SPECIAL > Id_Bogy and in IdBogyConfig.lua. See install_dcs_script.md.

local DEFAULT_HOST = "127.0.0.1"
local DEFAULT_PORT = "13303"
local SAVED_GAMES = require("lfs").writedir()
local config = dofile(SAVED_GAMES .. "Scripts/IdBogy/IdBogyConfig.lua")

local EARTH_RADIUS_NM = 3440.065
local FEET_PER_METRE = 3.28084

local socket, udp
local clientIp         -- standalone: resolved address of the client
local port             -- UDP port of the client or clients
local playerIps = {}   -- dedicated server: player name -> resolved address
local nextSend = 0
local failed = false
local reported = {} -- players already logged as missing from the config

local function logLine(text)
    if log and log.write then
        log.write("IDBOGY", log.INFO, text)
    end
end

-- Great-circle true bearing (degrees) and ground range (nm). Inputs in degrees.
local function bearingRange(lat1, lon1, lat2, lon2)
    local p1, p2 = math.rad(lat1), math.rad(lat2)
    local dp, dl = p2 - p1, math.rad(lon2 - lon1)
    local a = math.sin(dp / 2) ^ 2 + math.cos(p1) * math.cos(p2) * math.sin(dl / 2) ^ 2
    local range = 2 * EARTH_RADIUS_NM * math.asin(math.min(1, math.sqrt(a)))
    local y = math.sin(dl) * math.cos(p2)
    local x = math.cos(p1) * math.sin(p2) - math.sin(p1) * math.cos(p2) * math.cos(dl)
    -- Round before wrapping, so 359.97 becomes 0.0 rather than 360.0.
    local bearing = math.floor(math.deg(math.atan2(y, x)) * 10 + 0.5) / 10 % 360
    return bearing, range
end

local COALITIONS = { [0] = "neutral", [1] = "red", [2] = "blue" }

-- Which side the other aircraft is on, seen from our own.
local function iff(own, other)
    if other == 0 then return "neutral" end
    if not own or own == 0 or not other then return "unknown" end
    return own == other and "friendly" or "hostile"
end

local function jsonString(s)
    return '"' .. tostring(s):gsub('[%c"\\]', function(c)
        return string.format("\\u%04x", c:byte())
    end) .. '"'
end

-- Type.level1 == 1 means aircraft, including helicopters.
local function isAircraft(o)
    return o.Type and o.Type.level1 == 1 and o.LatLongAlt
end

-- Send every aircraft except ownId to host, measured from own.
local function sendFrom(own, ownId, world, host)
    for id, o in pairs(world) do
        if id ~= ownId and isAircraft(o) then
            local bearing, range = bearingRange(own.LatLongAlt.Lat, own.LatLongAlt.Long,
                o.LatLongAlt.Lat, o.LatLongAlt.Long)
            udp:sendto(string.format(
                '{"v":1,"id":"%s","type":%s,"bearing":%.1f,"range":%.2f,"altitude":%.0f,"iff":"%s","coalition":"%s"}',
                tostring(id), jsonString(o.Name or "unknown"), bearing, range,
                o.LatLongAlt.Alt * FEET_PER_METRE, iff(own.CoalitionID, o.CoalitionID),
                COALITIONS[o.CoalitionID] or "unknown"),
                host, port)
        end
    end
end

local function sendContacts()
    local world = LoGetWorldObjects() or {}
    if next(config.players) == nil then
        local own = LoGetSelfData()
        if clientIp and own and own.LatLongAlt then -- nil while not in an aircraft
            sendFrom(own, LoGetPlayerPlaneId(), world, clientIp)
        end
        return
    end
    -- Dedicated server: a player's aircraft carries the player's name.
    for id, o in pairs(world) do
        if isAircraft(o) and o.UnitName then
            local ip = playerIps[o.UnitName]
            if ip then
                sendFrom(o, id, world, ip)
            elseif not config.players[o.UnitName] and o.Flags and o.Flags.Human and not reported[o.UnitName] then
                reported[o.UnitName] = true
                logLine('player "' .. o.UnitName .. '" is not in IdBogyConfig.lua')
            end
        end
    end
end

-- The values saved by the SPECIAL options page, in Saved Games\DCS\Config\options.lua.
local function savedOptions()
    local chunk = loadfile(SAVED_GAMES .. "Config/options.lua")
    if not chunk then return {} end
    local env = {}
    setfenv(chunk, env) -- the file assigns a global "options"; keep it out of ours
    if not pcall(chunk) then return {} end
    local plugins = type(env.options) == "table" and env.options.plugins
    local saved = type(plugins) == "table" and plugins["Id_Bogy"]
    return type(saved) == "table" and saved or {}
end

-- An option as trimmed text, or the default if it is missing or blank.
local function optionText(value, default)
    local text = value ~= nil and tostring(value):match("^%s*(.-)%s*$") or ""
    return text ~= "" and text or default
end

local function validPort(text)
    local n = tostring(text):match("^%d+$") and tonumber(text)
    if n and n >= 1 and n <= 65535 then return n end
    logLine('invalid UDP port "' .. tostring(text) .. '": use 1 to 65535')
end

-- Name lookups can block, so they happen only while a mission starts.
local function resolve(host)
    local ip, err = socket.dns.toip(host)
    if not ip then
        logLine('cannot find client "' .. host .. '": ' .. tostring(err))
    end
    return ip
end

local function start()
    local dedicated = next(config.players) ~= nil
    local saved = dedicated and {} or savedOptions()
    -- Only an explicit "off" stops forwarding, so older settings keep working.
    if saved.forwardEnabled == false or (dedicated and config.forward == false) then
        logLine("forwarding is turned off, sending nothing")
        return -- without a socket, frame() does nothing
    end
    package.path = package.path .. ";.\\LuaSocket\\?.lua"
    package.cpath = package.cpath .. ";.\\LuaSocket\\?.dll"
    socket = require("socket")
    udp = assert(socket.udp())
    udp:settimeout(0) -- never block the simulator
    nextSend, failed = 0, false
    clientIp, port, playerIps = nil, nil, {}
    if not dedicated then
        local host = optionText(saved.clientHost, DEFAULT_HOST)
        port = validPort(optionText(saved.clientPort, DEFAULT_PORT))
        clientIp = port and resolve(host)
        if clientIp then
            logLine("standalone mode, sending to " .. host .. " (" .. clientIp .. "), port " .. port)
        end
    else
        port = validPort(config.port)
        if not port then return end
        logLine("dedicated server mode, sending to the players in IdBogyConfig.lua, port " .. port)
        for name, host in pairs(config.players) do
            playerIps[name] = resolve(host)
        end
    end
    if LoIsObjectExportAllowed and not LoIsObjectExportAllowed() then
        logLine("this server blocks object export; no contacts will be available")
    end
end

local function frame()
    if not udp or failed then return end
    local now = socket.gettime()
    if now < nextSend then return end
    nextSend = now + config.interval
    sendContacts()
end

local function stop()
    if udp then udp:close() end
    udp = nil
end

-- Run after any hook already installed (SRS, Tacview...). Our own errors are
-- logged and never reach DCS or the other tools.
local function chain(name, ours)
    local previous = _G[name]
    _G[name] = function(...)
        if previous then previous(...) end
        local ok, err = pcall(ours)
        if not ok then
            failed = true
            logLine(name .. " failed, export stopped: " .. tostring(err))
        end
    end
end

chain("LuaExportStart", start)
chain("LuaExportAfterNextFrame", frame)
chain("LuaExportStop", stop)
