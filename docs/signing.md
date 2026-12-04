# Signing

On MPC 3.10, a controller script only loads if its `.ini` carries

```
checksum = sha256( <exact bytes of the .lua> || <36-character salt> )
```

If the checksum is wrong, the loader ignores the script **silently**: no log, no error. Any
edit to the `.lua` needs a re-sign, which `mise run build:script` does every time.

## What the salt is

- It's a 36-character string compiled into the MPC application binary, XOR-obfuscated.
- **It's not per-device.** The same salt reproduces the checksums of the scripts Akai ships
  to every unit (e.g. `mpkMiniMkIV`), on both 3.10.0.49 and 3.10.1.8. It's a firmware-wide
  "Akai-approved script" check, not a device identity or a cryptographic signature.
- It could change in a future firmware. After an update, re-run `mise run mpc:verify-salt`.
- The check is skipped when the hardware product code is 0 (MPC desktop software).

**Never commit, print or share the salt.** Users of this project sign with their own.

## Providing it

Put **one** of these in `mise.local.toml` (gitignored):

```toml
[env]
MPC_SALT = "<36 chars>"                          # if you already have it
# MPC_BIN = "/path/to/MPC-3.10.0.49-gen2/MPC"    # or: decode it from that binary
```

`MPC_BIN` must be the MPC application binary from the **3.10.0.49 Gen2** firmware update
image, because that's the only build whose salt location is known. The on-device binary
of later firmware hides it elsewhere but still accepts the same salt. The decode logic
follows [fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3)
`tools/sign_script.py`, and its `docs/INSTALL.md` explains where the image comes from.

## Check it before trusting it

```sh
mise run mpc:verify-salt
```

This copies Akai's shipped `mpkMiniMkIV.lua`/`.ini` off the MPC and checks that your salt
reproduces Akai's own checksum. If it does, scripts you sign will load.
