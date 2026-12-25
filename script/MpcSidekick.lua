-----------------------------------------------------------------------------------------------
-- MpcSidekick.lua -- MPC OS 3.11 controller script (unsigned): mirrors the 16 Q-Links to the sidekick relay.
--
-- It owns no hardware controls. Every tick it reads each Q-Link's target name and value
-- string, and writes them as JSON to tmpfs for the sidekick relay to serve. It also reads a
-- command file the relay writes (new track).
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
local LIB = rawget(_G, "SIDEKICK_LIB") or "/data/mpc-addins/sidekick/bridge.bin" -- the addin folder
local START_RELAY = rawget(_G, "SIDEKICK_DIR") == nil
local TICK_MS = 50 -- same cadence as the Launch Control XL 3 script
local HEARTBEAT_MS = 1000 -- rewrite at least this often so the page can detect staleness

local H, lastLog = {}, {}
local lastJson, ticks, loaded = nil, 0, false
local lastTouchedQlink = nil
local nativeQlinks = false -- the Q-Links are bound to this script's MIDI port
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
local function currentPopup()
	local em = H.safeIndex(mpc, "engineMode")
	local p = H.prop(em, "CurrentPopup") or H.call(H.callable(em, "GetCurrentPopup"))
	p = tostring(p or "")
	if p == "" or p == "No Popup" then
		return nil
	end
	return p
end
local function popupOpen()
	return currentPopup() ~= nil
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
	-- GetValue is the normalized position, 0..1. (GetPosition is 0..127 and lags one change.)
	local pos = tonumber(H.call(H.callable(q, "GetValue")))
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

-- Popups under which the Q-Links are still read (only them: controlSurface, not the project).
-- Checked on the MPC one by one: turning Q-Links with it open for a minute, no abort.
local QLINKS_UNDER_POPUP = {
	["Mode Select"] = true, -- the Menu
	["Insert Effect Parameter Edit"] = true, -- an insert effect's screen (Trigger FX, ...), its own Q-Links
}
local lastTrack = '{"name":"","index":0,"count":0}'

-- qlinksOnly: under a popup, read the Q-Links and the mode, and keep the last track.
local function buildState(qlinksOnly)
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
	if not qlinksOnly then
		local tracks = H.safeIndex(mpc, "tracks")
		local cur = H.safeIndex(tracks, "currentTrack")
		local tname = H.prop(cur, "Name") or H.call(H.callable(cur, "GetName")) or ""
		local tidx = tonumber(H.prop(cur, "Index") or H.call(H.callable(cur, "GetIndex"))) or 0
		local tcount = tonumber(H.call(H.callable(tracks, "SizeNormalTracks"))) or 0
		lastTrack =
			string.format('{"name":%s,"index":%d,"count":%d}', jstr(tname), math.floor(tidx), math.floor(tcount))
	end
	return string.format(
		'{"mode":%s,"track":%s,"touched_qlink":%s,"last_touched_qlink":%s,"qlinks":[%s],"caps":{"native_qlinks":%s}}',
		jstr(mode),
		lastTrack,
		touchedQlink and tostring(touchedQlink) or "null",
		lastTouchedQlink and tostring(lastTouchedQlink) or "null",
		table.concat(parts, ","),
		nativeQlinks and "true" or "false"
	)
end

-------------------------------------------------------------------- native Q-Links ---
-- Bind the 16 Q-Links to CCs on this script's MIDI port ("MPC Sidekick", which the relay
-- owns): the MPC then applies those CCs exactly like its own knobs, in any bank. Relative
-- turns on channel 1, absolute positions on channel 2, CC 20+q for Q-Link q (relay/server.go).
-- The binding is fuzboxz's (mpc-launchcontrolxl-mk3) and JoeKays' (mpc-oxi-e16); the
-- functions are bound: call them without self, (channel, cc, qlink).
local NATIVE_CC0, TURN_CH, POS_CH = 20, 0, 1
local function qlinkMappings()
	return H.safeIndex(H.safeIndex(H.safeIndex(dev, "mappings"), "controlSurface"), "qlinks")
end
local function bindNative(on)
	local m = qlinkMappings()
	local turn = H.callable(m, on and "AddInfiniteCCToQLink" or "RemoveInfiniteCCToQLink")
	local pos = H.callable(m, on and "AddAbsoluteCCToQLink" or "RemoveAbsoluteCCToQLink")
	local check = H.callable(m, "IsQLinkMappedInfinite")
	if not (turn and pos and check) then
		nativeQlinks = false
		return H.logOnce("native", "no native Q-Link bindings (mappings.controlSurface.qlinks)")
	end
	local all = true
	for i = 0, 15 do
		if on then
			pcall(turn, TURN_CH, NATIVE_CC0 + i, i)
			pcall(pos, POS_CH, NATIVE_CC0 + i, i)
			local ok, mapped = pcall(check, TURN_CH, NATIVE_CC0 + i)
			all = all and ok and mapped == true
		else
			pcall(turn, TURN_CH, NATIVE_CC0 + i)
			pcall(pos, POS_CH, NATIVE_CC0 + i)
		end
	end
	nativeQlinks = on and all
	if on then
		H.log("native Q-Link bindings: " .. (all and "16 bound" or "not all bound"))
	end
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
	for _, name in ipairs({ "write", "skip", "poll", "cpu", "start", "arg" }) do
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
-- The last polled command's numeric argument k (1-4, each 0-255). The bridge can only answer
-- with a count of values, so it gets 255 pads to return from.
local PADS = {}
for i = 1, 255 do
	PADS[i] = 0
end
local function cmdArg(k)
	return count(bridge.arg(tostring(k), table.unpack(PADS, 1, 255)))
end

-- Q-Link k (0-15) of the last polled command's first argument. The setters are bound
-- functions: call them without the Q-Link as self.
local function cmdQlink()
	local i = cmdArg(1)
	if i > 15 then
		return nil
	end
	return H.safeIndex(qlinks(), i), i
end

local ACTIONS = {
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
	-- qset <q> <hi> <lo>: set Q-Link q to (hi*256+lo)/1000 of its range.
	-- Not while a popup is open: native calls can then abort the MPC in ways pcall
	-- can't catch (JoeKays/mpc-oxi-e16 LIMITATIONS L8).
	qset = function()
		if popupOpen() then
			return H.logOnce("qset-popup", "Q-Link edits are ignored while a popup is open")
		end
		local q = cmdQlink()
		local set = H.callable(q, "SetValue")
		if set then
			set(math.min(1, (cmdArg(2) * 256 + cmdArg(3)) / 1000))
		end
	end,
	-- pair <a> <b> <c>: show pairing code a*65536 + b*256 + c (6 digits) on the MPC's screen.
	-- The relay sends it when a browser asks to pair; only someone at the MPC can read it.
	pair = function()
		local code = cmdArg(1) * 65536 + cmdArg(2) * 256 + cmdArg(3)
		local popups = H.safeIndex(H.safeIndex(mpc, "ui"), "popups")
		local show = H.callable(popups, "ShowInfoPopup")
		if not show then
			return H.logOnce("pair", "mpc.ui.popups.ShowInfoPopup missing: pairing codes can't be shown")
		end
		-- ShowInfoPopup(title, text): the code in the body, under a short title.
		local title = "Pairing request from MPC Sidekick"
		local body = string.format(
			"Code: %06d\n\nEnter it on the device you're pairing. Ignore this if you didn't ask to pair.",
			code
		)
		local ok, err = pcall(show, title, body)
		if not ok then -- a build that takes one string: everything in it
			ok, err = pcall(show, title .. "\n\n" .. body)
		end
		H.log("pairing code shown: " .. tostring(ok) .. (ok and "" or (" " .. tostring(err))))
	end,
	-- pairdone: close the pairing popup.
	pairdone = function()
		local popups = H.safeIndex(H.safeIndex(mpc, "ui"), "popups")
		H.call(H.callable(popups, "CloseCurrentPopup"))
	end,
	-- qtouch <q>: touch Q-Link q's knob once, as a finger does (Q-Link Learn takes it).
	qtouch = function()
		if popupOpen() then
			return H.logOnce("qset-popup", "Q-Link edits are ignored while a popup is open")
		end
		local q, i = cmdQlink()
		local touch = H.callable(q, "Touch")
		if not touch then
			return H.logOnce("qtouch", "Q-Link Touch() missing")
		end
		local ok, err = pcall(touch)
		if not ok then
			ok, err = pcall(touch, q)
		end
		H.log("qtouch " .. tostring(i) .. ": " .. tostring(ok) .. (ok and "" or (" " .. tostring(err))))
	end,
	-- qedit: open the Q-Link Edit screen.
	qedit = function()
		-- Under a popup, only from the Menu (Mode Select): leaving it for another screen is what it's for.
		local popup = currentPopup()
		if popup and popup ~= "Mode Select" then
			return H.log("qedit refused: popup open (" .. popup .. ")")
		end
		local em = H.safeIndex(mpc, "engineMode")
		local req = H.callable(em, "RequestModeChange")
		if not req then
			return H.logOnce("qedit", "engineMode.RequestModeChange missing")
		end
		local ok, err = pcall(req, "Q-Link Edit")
		if not ok then
			ok, err = pcall(req, em, "Q-Link Edit")
		end
		H.log("qedit: " .. tostring(ok) .. (ok and "" or (" " .. tostring(err))))
	end,
	-- qtwist <q> <steps+128>: turn Q-Link q by steps, like its knob.
	qtwist = function()
		if popupOpen() then
			return H.logOnce("qset-popup", "Q-Link edits are ignored while a popup is open")
		end
		local q = cmdQlink()
		local twist = H.callable(q, "Twist")
		if twist then
			twist(cmdArg(2) - 128)
		end
	end,
}

-- Order must match names[] in bridge/bridge.c (bridge.poll returns an index into this).
local POLL = { "new", "qset", "qtwist", "pair", "pairdone", "qtouch", "qedit" }

local function runCommands()
	for _ = 1, 32 do -- the relay keeps at most 32
		local action = POLL[count(bridge.poll(DIR, 0, 0, 0, 0, 0, 0, 0))] -- up to 8 answers
		if not action then
			return
		end
		if action == "new" then
			H.log("cmd " .. action)
		end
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
		local relayScript = LIB:gsub("/bridge%.bin$", "/relay.sh")
		if count(bridge.start(relayScript)) ~= 1 then
			H.log("relay startup failed: " .. relayScript)
		end
	end
	bridge.skip(DIR) -- ignore anything queued before this load
	bindNative(true)
	loaded = true
	H.call(dev.timer and dev.timer.Start, TICK_MS)
end

function dev.OnUnload()
	H.call(dev.timer and dev.timer.Stop)
	bindNative(false)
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

local shownPopup = nil
tick = function()
	ticks = ticks + 1
	runCommands()
	local popup = currentPopup()
	if popup and QLINKS_UNDER_POPUP[popup] then
		local ok, json = pcall(buildState, true)
		if ok then
			json = json:gsub("^{", '{"popup":' .. jstr(popup) .. ",", 1)
			if json ~= lastJson or ticks % math.max(1, HEARTBEAT_MS // tickMs) == 0 then
				if writeState(json) then
					lastJson, shownPopup = json, popup
				end
			end
			return
		end
		H.logOnce("build-popup", "buildState under " .. popup .. " failed: " .. tostring(json))
	end
	if popup then
		-- Don't poke project state under a popup. Say which one is open on the last state:
		-- the panel add-in waits for the Q-Link overlay before it taps the screen. Keep the
		-- heartbeat going, or a long popup (holding Q-Link) reads as a dead script.
		local beat = ticks % math.max(1, HEARTBEAT_MS // 2 // tickMs) == 0 -- the timer slows under some popups
		if (popup ~= shownPopup or beat) and lastJson then
			local marked = lastJson:gsub("^{", '{"popup":' .. jstr(popup) .. ",", 1)
			if writeState(marked) then
				shownPopup = popup
			end
		end
		return
	end
	if shownPopup then
		shownPopup = nil
		lastJson = nil -- rewrite without the popup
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
