-----------------------------------------------------------------------------------------------
-- MpcSidekick.lua -- MPC 3.10.x controller script: mirrors the 16 Q-Links to the sidekick relay.
--
-- It owns no hardware controls. Every tick it reads each Q-Link's target name and value
-- string, and writes them as JSON to tmpfs for the sidekick relay to serve. It also reads a
-- command file the relay writes (bank-next / bank-prev / new track).
--
-- UNTESTED ON HARDWARE. API calls follow the device-verified contract in
-- fuzboxz/mpc-launchcontrolxl-mk3 docs/API-CONTRACT.md (MPC 3.10.1.8, Live III), except:
--   * The native file bridge (bridge/bridge.c). The MPC's Lua has no `io` or `os`, so
--     files go through it. Never use `io` or `os` here: the tests hide them too.
--   * mpc.tracks.CreateTrack: listed in the API dump, never verified. "new" may do nothing.
-- Every call is guarded, so a missing API logs once and never touches the host app.
-----------------------------------------------------------------------------------------------

local deviceName = "MpcSidekick" -- must match the file name
local dev = MpcSidekick

-- SIDEKICK_DIR is only ever set by the test harness and simulator; on the MPC it is nil.
local DIR = rawget(_G, "SIDEKICK_DIR") or "/dev/shm/mpc-sidekick"
local LIB = rawget(_G, "SIDEKICK_LIB") or "/data/mpc-sidekick/bridge.so"
local START_RELAY = rawget(_G, "SIDEKICK_DIR") == nil
local TICK_MS = 50 -- same cadence as the Launch Control XL 3 script
local HEARTBEAT_MS = 1000 -- rewrite at least this often so the page can detect staleness

local H, lastLog = {}, {}
local lastJson, ticks, loaded = nil, 0, false
local lastTouchedQlink = nil
local bridge = {} -- functions loaded from LIB

-- Self-timing: measure how much THREAD CPU each tick costs (the bridge reads a
-- thread CPU clock; Lua has none, and wall-clock would count time the low-priority
-- timer thread spends descheduled, not real work). If most ticks in a window burn
-- over half the budget of CPU, slow the timer down (50 -> 100 -> 200 ms).
local PERF_EVERY = 200
local MAX_TICK_MS = 200
local tickMs = TICK_MS
local ticks200, busy200 = 0, 0

function H.log(msg)
	pcall(function()
		print(deviceName .. ": " .. tostring(msg))
	end)
end
function H.logOnce(key, msg)
	if not lastLog[key] then
		lastLog[key] = true
		H.log(msg)
	end
end
function H.call(f, ...)
	if type(f) ~= "function" then
		return nil
	end
	local ok, r = pcall(f, ...)
	if ok then
		return r
	end
	return nil
end
function H.safeIndex(obj, key)
	if obj == nil then
		return nil
	end
	local ok, v = pcall(function()
		return obj[key]
	end)
	if ok then
		return v
	end
	return nil
end
function H.callable(obj, key)
	local v = H.safeIndex(obj, key)
	if type(v) == "function" then
		return v
	end
	return nil
end
function H.prop(obj, name) -- mpc state properties are sol2 userdata with .value
	local p = H.safeIndex(obj, name)
	if p == nil then
		return nil
	end
	local ok, v = pcall(function()
		return p.value
	end)
	if ok then
		return v
	end
	return nil
end

-- popups own the UI; project-scoped native calls can abort the app while one is open
local function popupOpen()
	local em = H.safeIndex(mpc, "engineMode")
	local p = H.prop(em, "CurrentPopup") or H.call(H.callable(em, "GetCurrentPopup"))
	p = tostring(p or "")
	return p ~= "" and p ~= "No Popup"
end

---------------------------------------------------------------------------------- JSON ---
local function jstr(s)
	s = tostring(s or "")
	s = s:gsub('[%c"\\]', function(c)
		if c == '"' then
			return '\\"'
		elseif c == "\\" then
			return "\\\\"
		elseif c == "\n" then
			return "\\n"
		end
		return string.format("\\u%04x", c:byte())
	end)
	return '"' .. s .. '"'
end

------------------------------------------------------------------------------- Q-Links ---
local function qlinks()
	return H.safeIndex(H.safeIndex(mpc, "controlSurface"), "qlinks")
end

local function readQlink(i)
	local q = H.safeIndex(qlinks(), i)
	if q == nil then
		return "", "", nil, false
	end
	local name = H.call(H.callable(q, "GetTargetName"))
	if type(name) ~= "string" then
		name = H.prop(q, "TargetName")
	end
	local val = H.call(H.callable(q, "GetValueString"))
	if type(val) ~= "string" then
		val = H.prop(q, "ValueString")
	end
	-- GetPosition lags one change (known); range assumed 0..1, clamped.
	local pos = tonumber(H.call(H.callable(q, "GetPosition")))
	if pos then
		pos = math.max(0, math.min(1, pos))
	end
	local isTouched = H.callable(q, "IsTouched")
	if not isTouched then
		H.logOnce("qlink-touch", "Q-Link IsTouched() missing; bank highlighting will use page taps only")
	end
	local touched = H.call(isTouched) == true
	return tostring(name or ""), tostring(val or ""), pos, touched
end

local function buildState()
	local parts, touchedQlink = {}, nil
	for i = 0, 15 do
		local n, v, p, touched = readQlink(i)
		if touched then
			lastTouchedQlink = i
			touchedQlink = i
		end
		parts[#parts + 1] =
			string.format('{"n":%s,"v":%s,"p":%s}', jstr(n), jstr(v), p and string.format("%.3f", p) or "null")
	end
	local em = H.safeIndex(mpc, "engineMode")
	local mode = H.prop(em, "CurrentMode") or H.call(H.callable(em, "GetCurrentMode")) or ""
	local tracks = H.safeIndex(mpc, "tracks")
	local cur = H.safeIndex(tracks, "currentTrack")
	local tname = H.prop(cur, "Name") or H.call(H.callable(cur, "GetName")) or ""
	local tidx = tonumber(H.prop(cur, "Index") or H.call(H.callable(cur, "GetIndex"))) or 0
	local tcount = tonumber(H.call(H.callable(tracks, "SizeNormalTracks"))) or 0
	return string.format(
		'{"mode":%s,"track":{"name":%s,"index":%d,"count":%d},"touched_qlink":%s,"last_touched_qlink":%s,"qlinks":[%s]}',
		jstr(mode),
		jstr(tname),
		math.floor(tidx),
		math.floor(tcount),
		touchedQlink and tostring(touchedQlink) or "null",
		lastTouchedQlink and tostring(lastTouchedQlink) or "null",
		table.concat(parts, ",")
	)
end

-- The bridge answers by how many values it returns (see bridge/bridge.c).
local function count(...)
	return select("#", ...)
end

local function loadBridge()
	if _VERSION ~= "Lua 5.4" then
		return false, "the bridge reads Lua 5.4 memory, this is " .. tostring(_VERSION)
	end
	if type(package) ~= "table" or type(package.loadlib) ~= "function" then
		return false, "no package.loadlib"
	end
	for _, name in ipairs({ "write", "skip", "poll", "cpu", "start" }) do
		local fn, err = package.loadlib(LIB, "sidekick_" .. name)
		if not fn then
			return false, err
		end
		bridge[name] = fn
	end
	return true
end

local function writeState(json)
	if count(bridge.write(DIR, json)) == 1 then
		return true
	end
	H.logOnce("nodir", "cannot write to " .. DIR .. " (is the sidekick relay running?)")
	return false
end

------------------------------------------------------------------------------ commands ---
local function pressButton(name)
	local btn = H.safeIndex(H.safeIndex(mpc, "controlSurface"), name)
	if btn == nil then
		H.logOnce("btn" .. name, "controlSurface." .. name .. " missing")
		return
	end
	H.call(H.callable(btn, "Press"))
	H.call(H.callable(btn, "Release"))
end

local function pressShiftedButton(name)
	local surface = H.safeIndex(mpc, "controlSurface")
	local shift = H.safeIndex(surface, "shift")
	local btn = H.safeIndex(surface, name)
	local shiftPress, shiftRelease = H.callable(shift, "Press"), H.callable(shift, "Release")
	local btnPress, btnRelease = H.callable(btn, "Press"), H.callable(btn, "Release")
	if not shiftPress or not shiftRelease or not btnPress or not btnRelease then
		H.logOnce("shiftbtn" .. name, "controlSurface.shift/" .. name .. " Press/Release missing")
		return
	end
	local ok, err = pcall(shiftPress)
	if not ok then
		error(err)
	end
	local pressOk, pressErr = pcall(btnPress)
	local releaseOk, releaseErr = pcall(btnRelease)
	local shiftReleaseOk, shiftReleaseErr = pcall(shiftRelease)
	if not pressOk then
		error(pressErr)
	end
	if not releaseOk then
		error(releaseErr)
	end
	if not shiftReleaseOk then
		error(shiftReleaseErr)
	end
end

local ACTIONS = {
	["bank-next"] = function()
		pressButton("qlink")
	end,
	["bank-prev"] = function()
		pressShiftedButton("qlink")
	end,
	new = function()
		if popupOpen() then
			H.log("new track refused: popup open")
			return
		end
		local fn = H.callable(H.safeIndex(mpc, "tracks"), "CreateTrack")
		if fn == nil then
			H.logOnce("create", "mpc.tracks.CreateTrack missing")
			return
		end
		local ok, err = pcall(fn)
		H.log("CreateTrack() -> " .. tostring(ok) .. " " .. tostring(err))
	end,
}

-- Order must match names[] in bridge/bridge.c (bridge.poll returns an index into this).
local POLL = { "bank-next", "bank-prev", "new" }

local function runCommands()
	for _ = 1, 32 do -- the relay keeps at most 32
		local action = POLL[count(bridge.poll(DIR, 0, 0, 0))]
		if not action then
			return
		end
		H.log("cmd " .. action)
		local ok, err = pcall(ACTIONS[action])
		if not ok then
			H.log("cmd " .. action .. " failed: " .. tostring(err))
		end
	end
end

---------------------------------------------------------------------------- callbacks ---
function dev.OnLoad()
	local ok, err = loadBridge()
	H.log("loaded; bridge=" .. tostring(ok) .. " qlinks=" .. tostring(qlinks() ~= nil))
	if not ok then
		H.log("cannot load " .. LIB .. ": " .. tostring(err))
		return
	end
	if START_RELAY then
		local relayScript = LIB:gsub("/bridge%.so$", "/relay.sh")
		if count(bridge.start(relayScript)) ~= 1 then
			H.log("relay startup failed: " .. relayScript)
		end
	end
	bridge.skip(DIR) -- ignore anything queued before this load
	loaded = true
	H.call(dev.timer and dev.timer.Start, TICK_MS)
end

function dev.OnUnload()
	H.call(dev.timer and dev.timer.Stop)
	loaded = false
	H.log("unloaded")
end

-- busy: did the last tick's CPU exceed half the budget (the bridge's verdict)?
local function recordPerf(busy)
	ticks200 = ticks200 + 1
	if busy then
		busy200 = busy200 + 1
	end
	if ticks200 < PERF_EVERY then
		return
	end
	H.log(string.format("perf: %d/%d ticks over half the %d ms CPU budget", busy200, ticks200, tickMs))
	if busy200 * 2 > ticks200 and tickMs < MAX_TICK_MS then
		tickMs = tickMs * 2
		H.call(dev.timer and dev.timer.Stop)
		H.call(dev.timer and dev.timer.Start, tickMs)
		H.log("perf: CPU over budget, slowing timer to " .. tickMs .. " ms")
	end
	ticks200, busy200 = 0, 0
end

local tick -- defined below
function dev.HandleTimer()
	if not loaded then
		return
	end
	tick()
	recordPerf(count(bridge.cpu(tostring(tickMs))) == 1)
end

tick = function()
	ticks = ticks + 1
	runCommands()
	if popupOpen() then
		return -- don't poke project state under a popup
	end
	local ok, json = pcall(buildState)
	if not ok then
		H.logOnce("build", "buildState failed: " .. tostring(json))
		return
	end
	if json ~= lastJson or ticks % math.max(1, HEARTBEAT_MS // tickMs) == 0 then
		if writeState(json) then
			lastJson = json
		end
	end
end

-- No MIDI handled: nothing is registered with dev.mappings, so these never fire.
function dev.HandleMIDICC() end
function dev.HandleMIDINoteOn() end
function dev.HandleMIDINoteOff() end
function dev.HandleMIDISysex() end
