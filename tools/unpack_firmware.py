#!/usr/bin/env python3
"""Extract usr/bin/MPC from an Akai 'AZ0x' Gen2 firmware update image.

  unpack_firmware.py <image.img | mpc_binary> <out_path>

The image is an AZ0x container whose root filesystem is an ext image inside an
xz stream. We decompress each xz stream and let 7z lift usr/bin/MPC out of the
ext. If the input is already a plain binary (not AZ0x), it is passed through.

Prints only the output path. Needs Python's lzma and the `7z` CLI (p7zip).
"""

import lzma
import os
import re
import shutil
import subprocess
import sys
import tempfile

MEMBER = "usr/bin/MPC"


def die(msg):
    print(f"unpack_firmware: {msg}", file=sys.stderr)
    sys.exit(1)


def extract(image, out):
    data = open(image, "rb").read()
    if data[:4] != b"AZ0x":
        # already a binary (or some other file); hand it back untouched
        if image != out:
            shutil.copyfile(image, out)
        return
    if not shutil.which("7z"):
        die("need the `7z` CLI (brew install p7zip) to read the firmware's filesystem")
    streams = [m.start() for m in re.finditer(b"\xfd7zXZ\x00", data)]
    if not streams:
        die("no xz stream found in the image")
    with tempfile.TemporaryDirectory() as tmp:
        ext = os.path.join(tmp, "rootfs.ext")
        for off in streams:
            dec = lzma.LZMADecompressor()
            buf = data[off:]
            with open(ext, "wb") as fh:
                while not dec.eof:
                    chunk = dec.decompress(buf, max_length=64 << 20)
                    buf = b""
                    if not chunk:
                        break
                    fh.write(chunk)
            listing = subprocess.run(["7z", "l", ext], capture_output=True, text=True)
            if MEMBER not in listing.stdout:
                continue
            with open(out, "wb") as fh:
                r = subprocess.run(["7z", "e", "-so", ext, MEMBER], stdout=fh, stderr=subprocess.DEVNULL)
            if r.returncode == 0 and os.path.getsize(out) > 0:
                return
        die(f"{MEMBER} not found in any filesystem in the image")


def main():
    if len(sys.argv) != 3:
        die(__doc__.strip())
    extract(sys.argv[1], sys.argv[2])
    print(sys.argv[2])


if __name__ == "__main__":
    main()
