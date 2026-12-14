-- MPC Sidekick: startup notice. Binds no MIDI port, so the MPC loads it on every start, like
-- Open MPC's Addin Restore. After a cold boot the MPC app first starts without add-ins (their
-- LD_PRELOAD drop-in lives in /run, which a reboot clears); Addin Restore puts it back and
-- restarts the app about ten seconds later. This says so, so nobody starts working in the
-- start that is about to be thrown away. On the start with Sidekick's add-in loaded it does
-- nothing. Without Sidekick installed its bridge is gone, and it does nothing either.

local LIB = rawget(_G, "SIDEKICK_LIB") or "/data/mpc-addins/sidekick/bridge.so"
local MESSAGE = "MPC Sidekick: the MPC restarts once in a few seconds to load its add-ins. "
	.. "Wait for it before you start working."

local function log(msg)
	pcall(print, "MpcSidekickBoot: " .. msg)
end

-- Whether this app start has Sidekick's add-in loaded (the bridge reads LD_PRELOAD).
local function addinLoaded()
	if type(package) ~= "table" or type(package.loadlib) ~= "function" then
		return nil
	end
	local fn = package.loadlib(LIB, "sidekick_preloaded")
	if not fn then
		return nil -- Sidekick isn't installed
	end
	return select("#", fn()) == 1
end

-- mpc.ui.popups.ShowInfoPopup, called as a bound function (no self).
local function showPopup(text)
	local ui = rawget(_G, "mpc") and mpc.ui
	local popups = ui and ui.popups
	local show = popups and popups.ShowInfoPopup
	if type(show) ~= "function" then
		return false, "mpc.ui.popups.ShowInfoPopup missing"
	end
	return pcall(show, text)
end

local function check()
	local loaded = addinLoaded()
	if loaded == nil then
		return log("Sidekick isn't installed; nothing to do")
	end
	if loaded then
		return
	end
	local ok, err = showPopup(MESSAGE)
	log("restart notice: " .. (ok and "shown" or ("not shown: " .. tostring(err))))
end

local self = rawget(_G, "MpcSidekickBoot")
if type(self) == "table" then
	function self.OnLoad()
		check()
	end
	function self.OnUnload() end
end
