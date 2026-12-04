-- Simulator: runs the REAL script/MpcSidekick.lua against the fake MPC, ticking
-- every 50 ms, so the relay and page can be developed with no hardware.
--   mise run dev     (starts this plus a local relay on :6740)
-- Values drift, and the Q-Link page changes every ~6 s, the way switching screens does.
-- An occasional simulated knob touch exercises the bank highlight.
package.path = "./tests/?.lua;" .. package.path
local mock = require("mock_mpc")

io.stdout:setvbuf("line")
local DIR = arg[1] or "tmp/sim"
os.execute('mkdir -p "' .. DIR .. '"')

local pages = {
	{
		"Mixer",
		{
			"Vol T1",
			"Vol T2",
			"Vol T3",
			"Vol T4",
			"Pan T1",
			"Pan T2",
			"Pan T3",
			"Pan T4",
			"Send 1 T1",
			"Send 1 T2",
			"Send 1 T3",
			"Send 1 T4",
			"Send 2 T1",
			"Send 2 T2",
			"Send 2 T3",
			"Send 2 T4",
		},
	},
	{
		"Program Edit",
		{
			"Tune",
			"Fine",
			"Cutoff",
			"Resonance",
			"Env Amt",
			"Attack",
			"Decay",
			"Release",
			"Layer 1 Lvl",
			"Layer 2 Lvl",
			"Layer 3 Lvl",
			"Layer 4 Lvl",
			"Pan",
			"Velo Sens",
			"Send 1",
			"Send 2",
		},
	},
	{
		"Insert FX",
		{
			"Comp Thresh",
			"Comp Ratio",
			"Comp Attack",
			"Comp Release",
			"Low Gain",
			"Mid Gain",
			"Mid Freq",
			"High Gain",
			"Rev Size",
			"Rev Mix",
			"Dly Time",
			"Dly Feedback",
			"Dly Mix",
			"Drive",
			"Width",
			"Output",
		},
	},
}

local function fmt(name, x)
	if name:find("Vol") or name:find("Gain") or name:find("Lvl") or name:find("Output") or name:find("Thresh") then
		return x < 0.01 and "-inf" or string.format("%.1f dB", 40 * math.log(x, 10) + 6)
	elseif name:find("Pan") or name:find("Width") then
		if math.abs(x - 0.5) < 0.02 then
			return "C"
		end
		return (x < 0.5 and "L" or "R") .. math.floor(math.abs(x - 0.5) * 200 + 0.5)
	end
	return string.format("%d%%", math.floor(x * 100 + 0.5))
end

local fake = mock.loadScript(DIR)
math.randomseed(os.time())
local page, vals = 1, {}

local function applyPage()
	fake.world.mode = pages[page][1]
	for i = 0, 15 do
		vals[i] = vals[i] or math.random()
		local n = pages[page][2][i + 1]
		fake.world.qlinks[i].name = n
		fake.world.qlinks[i].value = fmt(n, vals[i])
		fake.world.qlinks[i].pos = vals[i]
	end
end

applyPage()
MpcSidekick.OnLoad()
print("sim: writing " .. DIR .. "/state.json every 50 ms (Ctrl-C to stop)")
local seen, tick = 0, 0
while true do
	tick = tick + 1
	local touchedQlink = tick % 60 == 1 and math.random(0, 15) or nil
	for i = 0, 15 do
		fake.world.qlinks[i].touched = i == touchedQlink
	end
	if tick % 120 == 0 then
		page = page % #pages + 1
		for i = 0, 15 do
			vals[i] = math.random()
		end
	else
		local i = math.random(0, 15)
		vals[i] = math.max(0, math.min(1, vals[i] + (math.random() - 0.5) * 0.15))
	end
	applyPage()
	MpcSidekick.HandleTimer()
	for k = seen + 1, #fake.logs do
		print(fake.logs[k])
	end
	seen = #fake.logs
	if not os.execute("sleep 0.05") then
		break -- Ctrl-C
	end
end
