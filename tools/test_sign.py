"""Tests for tools/sign.py with a dummy salt (no firmware needed): python3 tools/test_sign.py"""

import hashlib
import os
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
SIGN = os.path.join(HERE, "sign.py")
DUMMY = "x" * 36


def run(*args, **env):
    e = {k: v for k, v in os.environ.items() if k not in ("MPC_SALT", "MPC_BIN", "SIDEKICK_MIDI_PORT")}
    e.update(env)
    return subprocess.run([sys.executable, SIGN, *args], capture_output=True, text=True, env=e)


class SignTest(unittest.TestCase):
    def test_build_writes_signed_pair(self):
        with tempfile.TemporaryDirectory() as out:
            r = run("build", out, MPC_SALT=DUMMY, SIDEKICK_MIDI_PORT="KL Essential 61 mk3 MIDI")
            self.assertEqual(r.returncode, 0, r.stderr)
            ini = open(os.path.join(out, "MpcSidekick.ini")).read()
            lua = open(os.path.join(out, "MpcSidekick.lua"), "rb").read()
            self.assertTrue(ini.startswith("[info]\n"), "loader needs [info] first")
            self.assertIn("input=KL Essential 61 mk3 MIDI\n", ini)
            self.assertIn("scriptVersion=1.0\n", ini)
            digest = hashlib.sha256(lua + DUMMY.encode()).hexdigest()
            self.assertIn(f"checksum={digest}\n", ini)
            self.assertNotIn("@", ini)
            self.assertNotIn(DUMMY, r.stdout + r.stderr, "salt must never be printed")

    def test_port_is_optional(self):
        with tempfile.TemporaryDirectory() as out:
            r = run("build", out, MPC_SALT=DUMMY)
            self.assertEqual(r.returncode, 0, r.stderr)
            with open(os.path.join(out, "MpcSidekick.ini")) as fh:
                ini = fh.read()
            self.assertNotIn("input=", ini)
            self.assertNotIn("output=", ini)
            self.assertNotIn("@", ini)

    def test_requires_salt(self):
        with tempfile.TemporaryDirectory() as out:
            self.assertNotEqual(run("build", out, SIDEKICK_MIDI_PORT="p").returncode, 0)
            self.assertNotEqual(run("build", out, MPC_SALT="short", SIDEKICK_MIDI_PORT="p").returncode, 0)

    def test_verify(self):
        with tempfile.TemporaryDirectory() as d:
            lua, ini = os.path.join(d, "a.lua"), os.path.join(d, "a.ini")
            open(lua, "wb").write(b"print('hi')")
            good = hashlib.sha256(b"print('hi')" + DUMMY.encode()).hexdigest()
            open(ini, "w").write(f"[info]\nchecksum={good}\n")
            self.assertEqual(run("verify", lua, ini, MPC_SALT=DUMMY).returncode, 0)
            self.assertNotEqual(run("verify", lua, ini, MPC_SALT="y" * 36).returncode, 0)


class ConfigTest(unittest.TestCase):
    def test_writes_salt_without_printing_it(self):
        with tempfile.TemporaryDirectory() as d:
            cfg = os.path.join(d, "mise.local.toml")
            r = run("write-config", cfg, MPC_SALT=DUMMY)
            self.assertEqual(r.returncode, 0, r.stderr)
            self.assertNotIn(DUMMY, r.stdout + r.stderr, "the salt must never be printed")
            body = open(cfg).read()
            self.assertIn("[env]", body)
            self.assertIn(f'MPC_SALT = "{DUMMY}"', body)

    def test_merges_into_existing_env(self):
        with tempfile.TemporaryDirectory() as d:
            cfg = os.path.join(d, "mise.local.toml")
            open(cfg, "w").write('[env]\nSIDEKICK_PORT = "6740"\n')
            self.assertEqual(run("write-config", cfg, MPC_SALT=DUMMY).returncode, 0)
            body = open(cfg).read()
            self.assertIn('SIDEKICK_PORT = "6740"', body)
            self.assertIn("MPC_SALT", body)

    def test_refuses_to_clobber(self):
        with tempfile.TemporaryDirectory() as d:
            cfg = os.path.join(d, "mise.local.toml")
            open(cfg, "w").write('[env]\nMPC_SALT = "old"\n')
            r = run("write-config", cfg, MPC_SALT=DUMMY)
            self.assertNotEqual(r.returncode, 0)
            self.assertIn('MPC_SALT = "old"', open(cfg).read())

    def test_needs_something(self):
        with tempfile.TemporaryDirectory() as d:
            self.assertNotEqual(run("write-config", os.path.join(d, "x.toml")).returncode, 0)

    def test_salt_flag_writes_decoded_value(self):
        with tempfile.TemporaryDirectory() as d:
            cfg = os.path.join(d, "mise.local.toml")
            r = run("write-config", "--salt", cfg, MPC_SALT=DUMMY)
            self.assertEqual(r.returncode, 0, r.stderr)
            self.assertNotIn(DUMMY, r.stdout + r.stderr)
            self.assertIn(f'MPC_SALT = "{DUMMY}"', open(cfg).read())


class UnpackTest(unittest.TestCase):
    def test_passthrough_non_image(self):
        unpack = os.path.join(HERE, "unpack_firmware.py")
        with tempfile.TemporaryDirectory() as d:
            src, out = os.path.join(d, "bin"), os.path.join(d, "out")
            open(src, "wb").write(b"\x7fELF not an AZ0x image")
            r = subprocess.run([sys.executable, unpack, src, out], capture_output=True, text=True)
            self.assertEqual(r.returncode, 0, r.stderr)
            self.assertEqual(open(out, "rb").read(), b"\x7fELF not an AZ0x image")


if __name__ == "__main__":
    unittest.main()
