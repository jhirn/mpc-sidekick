-- A stateful fake of the slice of the MPC 3.10 controller-script API that
-- MpcSidekick.lua touches. Shapes follow fuzboxz/mpc-launchcontrolxl-mk3
-- docs/API-CONTRACT.md: state properties are tables with .value, methods are
-- called with a dot (no self), Q-Links are 0-indexed.
--
-- Used by tests/run.lua and tools/sim.lua. Never shipped to the MPC.

local M = {}
local ORIGINAL_PRINT = print

local function prop(v)
	return { value = v }
end

-- opts.pages: { {mode=..., names={16 names}} , ... }
function M.new(opts)
	opts = opts or {}
	local world = {
		calls = {}, -- log of side effects, e.g. "qlink", "CreateTrack"
		tracks = { "Drums", "Bass", "Keys" },
		current = 1, -- 1-based into world.tracks
		popup = "No Popup",
		mode = "Main",
		qlinks = {}, -- [0..15] = {name=, value=, pos=}
	}
	for i = 0, 15 do
		world.qlinks[i] = { name = "Param " .. (i + 1), value = tostring(i), pos = i / 15 }
	end

	local function record(name)
		world.calls[#world.calls + 1] = name
	end

	local qlinks = {}
	for i = 0, 15 do
		local q = world.qlinks[i]
		qlinks[i] = {
			GetTargetName = function()
				return q.name
			end,
			GetValueString = function()
				return q.value
			end,
			GetPosition = function()
				return math.floor(q.pos * 127)
			end,
			GetValue = function()
				return q.pos
			end,
			SetValue = function(v)
				q.pos = v
				q.value = string.format("%.2f", v)
			end,
			Twist = function(steps)
				q.pos = math.max(0, math.min(1, q.pos + steps / 128))
				q.value = string.format("%.2f", q.pos)
			end,
			IsTouched = function()
				return q.touched == true
			end,
		}
	end
	qlinks.GetNumQLinks = function()
		return 16
	end

	local function button(name, fn)
		return {
			Press = function()
				record(name)
				if fn then
					fn()
				end
			end,
			Release = function()
				record(name .. "Release")
			end,
		}
	end

	local currentTrack = setmetatable({}, {
		__index = function(_, k)
			if k == "Name" then
				return prop(world.tracks[world.current])
			elseif k == "Index" then
				return prop(world.current - 1)
			end
		end,
	})

	local mpc = {
		controlSurface = {
			qlinks = qlinks,
			trackInc = button("trackInc", function()
				world.current = math.min(#world.tracks, world.current + 1)
			end),
			trackDec = button("trackDec", function()
				world.current = math.max(1, world.current - 1)
			end),
			shift = button("shift"),
			qlink = button("qlink"),
		},
		engineMode = setmetatable({}, {
			__index = function(_, k)
				if k == "CurrentMode" then
					return prop(world.mode)
				elseif k == "CurrentPopup" then
					return prop(world.popup)
				end
			end,
		}),
		tracks = {
			currentTrack = currentTrack,
			SizeNormalTracks = function()
				return #world.tracks
			end,
			CreateTrack = function()
				record("CreateTrack")
				world.tracks[#world.tracks + 1] = "Track " .. (#world.tracks + 1)
				world.current = #world.tracks
			end,
		},
	}

	local logs = {}
	local bound = {} -- "ch:cc" -> qlink, for the native bindings
	local device = {
		mappings = {
			controlSurface = {
				qlinks = {
					AddInfiniteCCToQLink = function(ch, cc, q)
						bound["i" .. ch .. ":" .. cc] = q
					end,
					RemoveInfiniteCCToQLink = function(ch, cc)
						bound["i" .. ch .. ":" .. cc] = nil
					end,
					AddAbsoluteCCToQLink = function(ch, cc, q)
						bound["a" .. ch .. ":" .. cc] = q
					end,
					RemoveAbsoluteCCToQLink = function(ch, cc)
						bound["a" .. ch .. ":" .. cc] = nil
					end,
					IsQLinkMappedInfinite = function(ch, cc)
						return bound["i" .. ch .. ":" .. cc] ~= nil
					end,
				},
			},
		},
		timer = {
			Start = function(ms)
				world.timerMs = ms
			end,
			Stop = function()
				world.timerMs = nil
			end,
		},
	}
	world.bound = bound
	if opts and opts.noMappings then
		device.mappings = nil
	end
	return { mpc = mpc, device = device, world = world, logs = logs }
end

-- Load script/MpcSidekick.lua against a fresh fake. dir = tmp folder for the bridge files.
function M.loadScript(dir, opts)
	local fake = M.new(opts)
	_G.mpc = fake.mpc
	_G.MpcSidekick = fake.device
	_G.SIDEKICK_DIR = dir

	_G.print = function(...)
		local parts = {}
		for i = 1, select("#", ...) do
			parts[#parts + 1] = tostring((select(i, ...)))
		end
		fake.logs[#fake.logs + 1] = table.concat(parts, " ")
		if os.getenv("SIDEKICK_VERBOSE") then
			ORIGINAL_PRINT(...)
		end
	end
	-- The MPC's Lua has no io or os, so hide them. The file bridge is the real one.
	_G.SIDEKICK_LIB = opts and opts.lib or "tmp/bridge-host.so"
	local env = {}
	for k, v in pairs(_G) do
		env[k] = v
	end
	env._G, env.io, env.os = env, nil, nil
	-- Real bridge for write/skip/poll; the CPU meter is faked from world.cpuMs so
	-- tests can make ticks "expensive" deterministically (no real CPU clock).
	local realloadlib = package.loadlib
	env.package = {
		loadlib = function(path, sym)
			if sym == "sidekick_cpu" then
				return function(budget)
					if (fake.world.cpuMs or 0) * 2 > (tonumber(budget) or 0) then
						return 1
					end
				end
			end
			if sym == "sidekick_start" then
				return function(script)
					fake.world.calls[#fake.world.calls + 1] = "relayStart:" .. script
					return 1
				end
			end
			return realloadlib(opts and opts.hostLib or path, sym)
		end,
	}
	local chunk = assert(loadfile("script/MpcSidekick.lua", "t", env))
	chunk()
	return fake
end

return M
