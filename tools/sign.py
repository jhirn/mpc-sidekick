#!/usr/bin/env python3
"""Sign MpcSidekick for MPC 3.10.x: checksum = sha256(lua_bytes || salt).

  sign.py build   <out_dir>               write <out_dir>/MpcSidekick.{lua,ini}, signed
  sign.py verify  <shipped.lua> <shipped.ini>
                                           prove the salt by re-deriving the checksum
                                           of one of Akai's own shipped scripts
  sign.py write-config [--salt] <mise.local.toml>
                                           record MPC_BIN (or, with --salt, the decoded
                                           MPC_SALT) from the env into the gitignored
                                           config; never prints the value

Salt, first match wins (it is never printed or written to disk):
  1. MPC_SALT  - exactly 36 ASCII characters
  2. MPC_BIN   - path to YOUR OWN MPC 3.10.0.49 Gen2 binary (from the firmware
                 update image); the salt is decoded from it at run time

SIDEKICK_MIDI_PORT is optional (comma-separated candidates allowed). Without it the
.ini has no input/output lines, and the script loads with no controller attached.

Salt location, XOR key and checksum rule: fuzboxz/mpc-launchcontrolxl-mk3
tools/sign_script.py (MIT), proven there against Akai's shipped scripts.
"""

import hashlib
import os
import shutil
import sys

SALT_LEN = 36
SALT_OFFSET = 0x5287C10  # 3.10.0.49 Gen2 binary only
SALT_REGION_LEN = 0x25  # 36 chars + NUL
XOR_KEY = 0x5F694973D3C78945
BUILD_ID = b"2209920bc0a"

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
SCRIPT_DIR = os.path.join(ROOT, "script")


def die(msg: str, code: int = 1) -> None:
    print(f"sign: {msg}", file=sys.stderr)
    sys.exit(code)


def _binary_has_build_id(path: str) -> bool:
    tail = b""
    with open(path, "rb") as fh:
        while chunk := fh.read(1 << 20):
            window = tail + chunk
            if BUILD_ID in window:
                return True
            tail = window[-(len(BUILD_ID) - 1):]
    return False


def salt() -> bytes:
    env = os.environ.get("MPC_SALT")
    if env:
        if len(env) != SALT_LEN or not env.isascii():
            die(f"MPC_SALT must be {SALT_LEN} ASCII characters (got {len(env)})")
        return env.encode("ascii")
    binary = os.environ.get("MPC_BIN")
    if not binary:
        die("set MPC_SALT or MPC_BIN in mise.local.toml (see docs/signing.md)")
    if not os.path.isfile(binary):
        die(f"MPC_BIN not found: {binary}")
    if not _binary_has_build_id(binary):
        die(f"MPC_BIN is not the 3.10.0.49 Gen2 binary (build id {BUILD_ID.decode()} missing); use MPC_SALT")
    with open(binary, "rb") as fh:
        fh.seek(SALT_OFFSET)
        enc = fh.read(SALT_REGION_LEN)
    dec = bytes(b ^ ((XOR_KEY >> (8 * (i % 8))) & 0xFF) for i, b in enumerate(enc))
    s = dec.split(b"\x00")[0]
    if len(s) != SALT_LEN or not s.isascii():
        die("could not decode the salt from MPC_BIN; use MPC_SALT")
    return s


def checksum(lua_bytes: bytes) -> str:
    return hashlib.sha256(lua_bytes + salt()).hexdigest()


# The scripts to sign: the controller script (bound to Sidekick's MIDI port) and the startup
# notice (no port, so it loads on every app start).
SCRIPTS = ("MpcSidekick", "MpcSidekickBoot")


def build(out_dir: str) -> None:
    port = os.environ.get("SIDEKICK_MIDI_PORT", "").strip()
    if "\n" in port:
        die("SIDEKICK_MIDI_PORT must be a single line")
    os.makedirs(out_dir, exist_ok=True)
    for name in SCRIPTS:
        with open(os.path.join(SCRIPT_DIR, name + ".lua"), "rb") as fh:
            lua = fh.read()
        with open(os.path.join(SCRIPT_DIR, name + ".ini.in"), encoding="utf-8") as fh:
            ini_in = ini = fh.read()
        ports = f"input={port}\noutput={port}\n" if port else ""
        ini = ini.replace("@PORTS@\n", ports).replace("@CHECKSUM@", checksum(lua))
        shutil.copyfile(os.path.join(SCRIPT_DIR, name + ".lua"), os.path.join(out_dir, name + ".lua"))
        with open(os.path.join(out_dir, name + ".ini"), "w", encoding="utf-8", newline="\n") as fh:
            fh.write(ini)
        bound = port if "@PORTS@" in ini_in else ""
        print(f"signed {out_dir}/{name}.ini (port: {bound or 'none'})")


def verify(lua_path: str, ini_path: str) -> None:
    with open(lua_path, "rb") as fh:
        lua = fh.read()
    want = None
    with open(ini_path, encoding="utf-8", errors="replace") as fh:
        for line in fh:
            if line.strip().lower().startswith("checksum="):
                want = line.split("=", 1)[1].strip().lower()
    if not want:
        die(f"no checksum= line in {ini_path}")
    if checksum(lua) != want:
        die(f"salt does NOT reproduce {os.path.basename(ini_path)}; scripts signed with it will be ignored")
    print(f"salt OK: reproduces the checksum of {os.path.basename(ini_path)}")


def write_config(path: str, as_salt: bool = False) -> None:
    """Record MPC_BIN (a path), or MPC_SALT (36 chars), from the environment into
    a gitignored mise.local.toml, without ever printing the value. With as_salt,
    the salt is decoded from MPC_BIN and stored as MPC_SALT, so no binary is kept."""
    binary = os.environ.get("MPC_BIN")
    s = os.environ.get("MPC_SALT")
    if as_salt:
        s = salt().decode("ascii")  # from MPC_BIN or MPC_SALT; dies if neither works
        binary = None
    if binary:
        salt()  # dies unless the binary is the known build and decodes
        entry, what = f'MPC_BIN = "{binary}"', "MPC_BIN"
    elif s:
        if len(s) != SALT_LEN or not s.isascii():
            die(f"MPC_SALT must be {SALT_LEN} ASCII characters (got {len(s)})")
        entry, what = f'MPC_SALT = "{s}"', "MPC_SALT"
    else:
        die("set MPC_BIN or MPC_SALT in the environment first (see docs/signing.md)")
    text = ""
    if os.path.exists(path):
        text = open(path, encoding="utf-8").read()
        low = text.lower()
        if "mpc_salt" in low or "mpc_bin" in low:
            die(f"{path} already sets MPC_SALT or MPC_BIN; edit it by hand to change it")
    if "[env]" in text:
        text = text.replace("[env]", "[env]\n" + entry, 1)
    else:
        if text and not text.endswith("\n"):
            text += "\n"
        text += "[env]\n" + entry + "\n"
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)
    print(f"wrote {what} to {path}")


def main() -> None:
    args = sys.argv[1:]
    if len(args) == 2 and args[0] == "build":
        build(args[1])
    elif len(args) == 3 and args[0] == "verify":
        verify(args[1], args[2])
    elif len(args) in (2, 3) and args[0] == "write-config":
        rest = args[1:]
        as_salt = "--salt" in rest
        rest = [a for a in rest if a != "--salt"]
        if len(rest) != 1:
            die(__doc__.strip(), 2)
        write_config(rest[0], as_salt=as_salt)
    else:
        die(__doc__.strip(), 2)


if __name__ == "__main__":
    main()
