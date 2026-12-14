-- Script tests: run MpcSidekick.lua against tests/mock_mpc.lua and check the
-- files it exchanges with the relay. Run from the repo root: `mise run test:script`.
package.path = "./tests/?.lua;" .. package.path
local mock = require("mock_mpc")

local TMP = os.getenv("SIDEKICK_TEST_DIR") or "tmp/test"
os.execute('mkdir -p "' .. TMP .. '"')

local function readFile(p)
	local f = io.open(p, "r")
	if not f then
		return nil
	end
	local s = f:read("a")
	f:close()
	return s
end
local function writeFile(p, s)
	local f = assert(io.open(p, "w"))
	f:write(s)
	f:close()
end
local function reset()
	os.remove(TMP .. "/state.json")
	os.remove(TMP .. "/cmd")
end
local function contains(hay, needle)
	return hay ~= nil and hay:find(needle, 1, true) ~= nil
end
local function has(list, item)
	for _, v in ipairs(list) do
		if v == item then
			return true
		end
	end
	return false
end
local function count(list, item)
	local n = 0
	for _, v in ipairs(list) do
		if v == item then
			n = n + 1
		end
	end
	return n
end

local tests, failures = {}, 0
local function test(name, fn)
	tests[#tests + 1] = { name = name, fn = fn }
end

------------------------------------------------------------------------------- tests ---

test("OnLoad reports the bridge and starts the 50 ms timer", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	assert(f.world.timerMs == 50, "timer not started at 50 ms")
	assert(contains(f.logs[1], "loaded; bridge=true"), "load line missing: " .. tostring(f.logs[1]))
	assert(not contains(table.concat(f.world.calls, ","), "relayStart:"), "test mode must not start the relay")
end)

test("MPC startup starts the relay through its launcher", function()
	reset()
	local f = mock.loadScript(nil, {
		lib = "/data/mpc-sidekick/bridge.so",
		hostLib = "tmp/bridge-host.so",
	})
	MpcSidekick.OnLoad()
	assert(has(f.world.calls, "relayStart:/data/mpc-sidekick/relay.sh"), "relay startup not requested")
end)

test("first tick writes state with mode, track and 16 Q-Links", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	local s = readFile(TMP .. "/state.json")
	assert(s, "state.json not written")
	assert(contains(s, '"mode":"Main"'), "mode missing")
	assert(contains(s, '"track":{"name":"Drums","index":0,"count":3}'), "track missing: " .. s)
	assert(contains(s, '{"n":"Param 1","v":"0","p":0.000}'), "Q1 missing")
	assert(contains(s, '{"n":"Param 16","v":"15","p":1.000}'), "Q16 missing")
	local _, n = s:gsub('"n":', "")
	assert(n == 16, "want 16 qlinks, got " .. n)
end)

test("state retains the last touched Q-Link and updates it on a later touch", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	f.world.qlinks[9].touched = true
	MpcSidekick.HandleTimer()
	assert(contains(readFile(TMP .. "/state.json"), '"last_touched_qlink":9'), "touched Q-Link missing")
	assert(contains(readFile(TMP .. "/state.json"), '"touched_qlink":9'), "current touch missing")
	f.world.qlinks[9].touched = false
	MpcSidekick.HandleTimer()
	assert(contains(readFile(TMP .. "/state.json"), '"touched_qlink":null'), "touch release not reported")
	assert(contains(readFile(TMP .. "/state.json"), '"last_touched_qlink":9'), "touch release cleared bank")
	f.world.qlinks[2].touched = true
	MpcSidekick.HandleTimer()
	assert(contains(readFile(TMP .. "/state.json"), '"last_touched_qlink":2'), "later touch did not update bank")
end)

test("names are JSON-escaped", function()
	reset()
	local f = mock.loadScript(TMP)
	f.world.qlinks[0].name = 'Say "hi"\\now\n'
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	local s = readFile(TMP .. "/state.json")
	assert(contains(s, '"n":"Say \\"hi\\"\\\\now\\n"'), "bad escaping: " .. s)
end)

test("value changes are written on the next tick", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	f.world.qlinks[5].value = "-6.0 dB"
	MpcSidekick.HandleTimer()
	assert(contains(readFile(TMP .. "/state.json"), '"v":"-6.0 dB"'), "change not written")
end)

test("commands queued before load are skipped", function()
	reset()
	writeFile(TMP .. "/cmd", "100 bank-next\n101 bank-next\n")
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	assert(#f.world.calls == 0, "stale commands replayed")
end)

test("only supported commands execute", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	writeFile(TMP .. "/cmd", "200 bank-next\n201 bank-prev\n202 new\n")
	MpcSidekick.HandleTimer()
	assert(table.concat(f.world.calls, ",") == "CreateTrack", table.concat(f.world.calls, ","))
	MpcSidekick.HandleTimer()
	assert(#f.world.calls == 1, "commands replayed on the next tick")
	writeFile(TMP .. "/cmd", "200 bank-next\n201 bank-prev\n202 new\n203 bank-next\n204 new\n")
	MpcSidekick.HandleTimer()
	assert(count(f.world.calls, "CreateTrack") == 2, "appended command not run exactly once")
end)

test("qset and qtwist change a Q-Link's value", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	-- qset 3 to 500/1000 (1*256 + 244); qtwist 7 by +4 (132 - 128)
	writeFile(TMP .. "/cmd", "600 qset 3 1 244\n601 qtwist 7 132\n")
	MpcSidekick.HandleTimer()
	assert(f.world.qlinks[3].pos == 0.5, "qset: " .. tostring(f.world.qlinks[3].pos))
	local want = 7 / 15 + 4 / 128
	assert(math.abs(f.world.qlinks[7].pos - want) < 1e-9, "qtwist: " .. tostring(f.world.qlinks[7].pos))
	-- an out-of-range Q-Link and a near-miss name change nothing; too-big numbers clamp
	writeFile(TMP .. "/cmd", "602 qset 16 3 232\n603 qsetx 0 3 232\n604 qset 0 999 999\n")
	MpcSidekick.HandleTimer()
	assert(f.world.qlinks[0].pos == 1, "qset clamps to 1: " .. tostring(f.world.qlinks[0].pos))
	assert(f.world.qlinks[15].pos == 1, "Q-Link 16 untouched")
end)

test("binds the 16 Q-Links to its MIDI port and reports it", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	assert(f.world.bound["i0:20"] == 0 and f.world.bound["i0:35"] == 15, "relative bindings")
	assert(f.world.bound["a1:27"] == 7, "absolute bindings")
	assert(contains(readFile(TMP .. "/state.json"), '"caps":{"native_qlinks":true}'), readFile(TMP .. "/state.json"))
	MpcSidekick.OnUnload()
	assert(next(f.world.bound) == nil, "bindings left after unload")
end)

test("without the mappings API it reports no native Q-Links", function()
	reset()
	mock.loadScript(TMP, { noMappings = true })
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	assert(contains(readFile(TMP .. "/state.json"), '"caps":{"native_qlinks":false}'), readFile(TMP .. "/state.json"))
end)

test("Q-Link edits are ignored while a popup is open", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	f.world.popup = "Q-Links"
	writeFile(TMP .. "/cmd", "700 qset 3 1 244\n701 qtwist 7 132\n")
	MpcSidekick.HandleTimer()
	assert(f.world.qlinks[3].pos == 3 / 15 and f.world.qlinks[7].pos == 7 / 15, "edited under a popup")
end)

test("the state's p is the Q-Link's normalized value", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	f.world.qlinks[2].pos = 0.25
	MpcSidekick.HandleTimer()
	assert(contains(readFile(TMP .. "/state.json"), '"p":0.250'), readFile(TMP .. "/state.json"))
end)

test("unknown actions are ignored", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	writeFile(TMP .. "/cmd", "300 reboot\n301 bank-next\n")
	MpcSidekick.HandleTimer()
	assert(#f.world.calls == 0, "unsupported commands should be ignored")
end)

test("new track is refused while a popup is open", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	f.world.popup = "Save Project"
	writeFile(TMP .. "/cmd", "400 new\n")
	MpcSidekick.HandleTimer()
	assert(not has(f.world.calls, "CreateTrack"), "CreateTrack ran under a popup")
end)

test("state is not touched while a popup is open", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	f.world.popup = "Save Project"
	MpcSidekick.HandleTimer()
	assert(readFile(TMP .. "/state.json") == nil, "state written under a popup")
end)

test("an open popup is named once on the last state, then cleared", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	f.world.popup = "QLinks"
	f.world.qlinks[0].value = "changed under the popup"
	MpcSidekick.HandleTimer()
	local s = readFile(TMP .. "/state.json")
	assert(contains(s, '{"popup":"QLinks",'), "popup not named: " .. s)
	assert(not contains(s, "changed under the popup"), "project state read under a popup")
	os.remove(TMP .. "/state.json")
	for _ = 1, 25 do -- a heartbeat's worth of ticks
		MpcSidekick.HandleTimer()
	end
	assert(contains(readFile(TMP .. "/state.json") or "", '{"popup":"QLinks",'), "no heartbeat under a popup")
	f.world.popup = "No Popup"
	MpcSidekick.HandleTimer()
	s = readFile(TMP .. "/state.json")
	assert(not contains(s, '"popup"'), "popup not cleared: " .. s)
	assert(contains(s, "changed under the popup"), "state not refreshed after the popup")
end)

test("missing APIs degrade without errors", function()
	reset()
	local f = mock.loadScript(TMP)
	f.mpc.controlSurface.qlinks = nil
	f.mpc.controlSurface.qlink = nil
	f.mpc.controlSurface.shift = nil
	f.mpc.tracks.CreateTrack = nil
	MpcSidekick.OnLoad()
	writeFile(TMP .. "/cmd", "500 bank-next\n501 bank-prev\n502 new\n")
	MpcSidekick.HandleTimer()
	local s = readFile(TMP .. "/state.json")
	assert(contains(s, '{"n":"","v":"","p":null}'), "empty Q-Links not written: " .. tostring(s))
end)

test("a missing bridge library is logged and stops the script", function()
	reset()
	local f = mock.loadScript(TMP, { lib = "tmp/missing.so" })
	MpcSidekick.OnLoad()
	assert(contains(f.logs[1], "bridge=false"), tostring(f.logs[1]))
	assert(f.world.timerMs == nil, "timer must not start")
	MpcSidekick.HandleTimer()
end)

test("another Lua version is refused", function()
	local real = _VERSION
	_G._VERSION = "Lua 5.5"
	local f = mock.loadScript(TMP)
	_G._VERSION = real
	MpcSidekick.OnLoad()
	assert(contains(f.logs[1], "bridge=false") and f.world.timerMs == nil, tostring(f.logs[1]))
end)

test("a missing relay folder is logged, not fatal", function()
	local f = mock.loadScript("tmp/no-such-dir")
	MpcSidekick.OnLoad()
	MpcSidekick.HandleTimer()
	assert(contains(f.logs[#f.logs], "cannot write"), tostring(f.logs[#f.logs]))
end)

test("the bridge refuses bad arguments", function()
	reset()
	local write = assert(package.loadlib("tmp/bridge-host.so", "sidekick_write"))
	local function n(...)
		return select("#", ...)
	end
	assert(n(write()) == 0 and n(write(TMP)) == 0 and n(write(TMP, 5)) == 0 and n(write({}, "x")) == 0)
	assert(n(write(TMP, "x", "extra")) == 0 and n(write(("d"):rep(300), "x")) == 0)
	assert(readFile(TMP .. "/state.json") == nil)
	local long = ("0123456789"):rep(3000)
	assert(n(write(TMP, "short")) == 1 and readFile(TMP .. "/state.json") == "short")
	assert(n(write(TMP, long)) == 1 and readFile(TMP .. "/state.json") == long)
end)

test("logs CPU cost every 200 ticks", function()
	reset()
	local f = mock.loadScript(TMP)
	MpcSidekick.OnLoad()
	for _ = 1, 200 do
		MpcSidekick.HandleTimer()
	end
	local found = false
	for _, l in ipairs(f.logs) do
		found = found or contains(l, "ticks over half the")
	end
	assert(found, "no perf line after 200 ticks")
	assert(f.world.timerMs == 50, "cheap ticks must not slow the timer")
end)

test("CPU over half the budget slows the timer down, up to 200 ms", function()
	reset()
	local f = mock.loadScript(TMP)
	f.world.cpuMs = 30 -- 30 ms CPU per tick: > half of 50, but < half of 100
	MpcSidekick.OnLoad()
	for _ = 1, 200 do
		MpcSidekick.HandleTimer()
	end
	assert(f.world.timerMs == 100, "want back-off to 100 ms, got " .. tostring(f.world.timerMs))
	for _ = 1, 600 do
		MpcSidekick.HandleTimer()
	end
	assert(f.world.timerMs == 100, "30 ms CPU fits a 100 ms budget; must stay at 100")
end)

test("the bridge's CPU meter compares against the budget", function()
	local cpu = assert(package.loadlib("tmp/bridge-host.so", "sidekick_cpu"))
	local function n(...)
		return select("#", ...)
	end
	assert(n(cpu("50", "30")) == 1, "30 ms > half of 50: busy")
	assert(n(cpu("50", "20")) == 0, "20 ms < half of 50: idle")
	assert(n(cpu("100", "40")) == 0, "40 ms < half of 100: idle")
end)

test("startup notice: a popup when the add-in isn't loaded, nothing without Sidekick", function()
	local shown = {}
	local function load(lib)
		shown = {}
		_G.SIDEKICK_LIB = lib
		_G.mpc = { ui = { popups = {
			ShowInfoPopup = function(text)
				shown[#shown + 1] = text
			end,
		} } }
		_G.MpcSidekickBoot = {}
		dofile("script/MpcSidekickBoot.lua")
		MpcSidekickBoot.OnLoad()
	end
	-- The tests run without LD_PRELOAD: like the MPC's first start after a cold boot.
	load("tmp/bridge-host.so")
	assert(#shown == 1 and shown[1]:find("restarts once"), "popup: " .. tostring(shown[1]))
	load("tmp/no-such-bridge.so") -- Sidekick uninstalled
	assert(#shown == 0, "no popup without Sidekick")
	local preloaded = assert(package.loadlib("tmp/bridge-host.so", "sidekick_preloaded"))
	assert(select("#", preloaded()) == 0, "LD_PRELOAD here has no panel.so")
end)

-------------------------------------------------------------------------------- run ---
for _, t in ipairs(tests) do
	local ok, err = pcall(t.fn)
	if ok then
		io.write("ok   ", t.name, "\n")
	else
		failures = failures + 1
		io.write("FAIL ", t.name, "\n     ", tostring(err), "\n")
	end
end
io.write(string.format("\n%d passed, %d failed\n", #tests - failures, failures))
if failures > 0 then
	os.exit(1)
end
