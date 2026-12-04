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

## You need the 3.10.0.49 Gen2 binary

The salt's location is only known in the **3.10.0.49 Gen2** `MPC` binary. Later firmware
(this project's device runs 3.10.1.12) keeps the *same* salt but relocates and re-obfuscates
it, and nobody has located it there yet — a scan of the on-device binary, the MPC 3 desktop
binary and the 3.9.1 image finds no 36-char value that reproduces Akai's shipped checksum. So
the salt can't be harvested from a current device; you need that one older binary.

Get it from the **3.10.0.49 Gen2 firmware update image** (`MPC-3.10.0-Gen2-update.img`, from
the inMusic Software Center under your account). It's an `AZ0x` container; the binary lives in
an xz-compressed ext root filesystem inside it.

## Providing it

Point the bootstrap task at that image. It unpacks the binary, proves the salt against your
own MPC's shipped `mpkMiniMkIV` checksum, and writes the 36-char salt to `mise.local.toml`:

```sh
mise run mpc:bootstrap /path/to/MPC-3.10.0-Gen2-update.img
```

Then you can delete the image. Unpacking uses Python's `lzma` and the `7z` CLI
(`brew install p7zip`); the salt decode follows
[fuzboxz/mpc-launchcontrolxl-mk3](https://github.com/fuzboxz/mpc-launchcontrolxl-mk3)
`tools/sign_script.py`. The result in `mise.local.toml` (gitignored) is:

```toml
[env]
MPC_SALT = "<36 chars>"
```

If you'd rather not store the value, point `MPC_BIN` at the extracted binary instead — the
salt is then decoded at build time and never written to a file. `mise run mpc:bootstrap` also
accepts an already-extracted `usr/bin/MPC` in place of the image. Never commit either.

## Check it before trusting it

```sh
mise run mpc:verify-salt
```

This copies Akai's shipped `mpkMiniMkIV.lua`/`.ini` off the MPC and checks that your salt
reproduces Akai's own checksum. If it does, scripts you sign will load.
