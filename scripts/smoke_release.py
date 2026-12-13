#!/usr/bin/env python3
"""Verify the exact Flashcards archive and exercise its offline CLI entry points."""

import argparse
import filecmp
import os
import platform
import shutil
import stat
import struct
import subprocess
import tarfile
import tempfile
from pathlib import Path


def verify_architecture(binary, target):
    with binary.open("rb") as file:
        header = file.read(20)
    if len(header) < 20:
        raise ValueError(f"{binary.name} has an incomplete executable header")
    os_name, arch = target
    if os_name == "linux":
        machine = {"amd64": 62, "arm64": 183}[arch]
        if header[:6] != b"\x7fELF\x02\x01" or struct.unpack_from("<H", header, 18)[0] != machine:
            raise ValueError(f"{binary.name} is not a Linux ELF executable for {arch}")
    else:
        cpu = {"amd64": 0x01000007, "arm64": 0x0100000C}[arch]
        if header[:4] != b"\xcf\xfa\xed\xfe" or struct.unpack_from("<I", header, 4)[0] != cpu:
            raise ValueError(f"{binary.name} is not a macOS Mach-O executable for {arch}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("--os", required=True, choices=["linux", "darwin"])
    parser.add_argument("--arch", required=True, choices=["amd64", "arm64"])
    parser.add_argument("--allow-cross", action="store_true", help="explicitly verify cross-built artifacts without executing them")
    args = parser.parse_args()
    arch = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}
    host = (platform.system().lower(), arch.get(platform.machine().lower()))
    target = (args.os, args.arch)
    if host != target and (not args.allow_cross or host[0] != args.os):
        parser.error(f"{target[0]}/{target[1]} requires a native runner, got {host[0]}/{host[1]}")

    name = f"flashcards-{args.os}-{args.arch}"
    archive = args.archive.resolve()
    raw = archive.with_name(name)
    if archive.name != f"{name}.tar.gz" or not raw.is_file():
        parser.error(f"expected matching raw binary and {name}.tar.gz")

    try:
        with tempfile.TemporaryDirectory(prefix="flashcards-smoke-") as workdir:
            unpacked = Path(workdir) / name
            with tarfile.open(archive, "r:gz") as package:
                entries = package.getmembers()
                if len(entries) != 1 or entries[0].name != name or not entries[0].isfile():
                    raise ValueError(f"archive must contain only the regular file {name}")
                member = entries[0]
                if not (member.mode & stat.S_IXUSR) or member.size != raw.stat().st_size:
                    raise ValueError(f"archive executable mode or member size does not match {name}")
                # Copy only the expected member; never extract archive-controlled paths.
                with package.extractfile(member) as source, unpacked.open("wb") as target_file:
                    shutil.copyfileobj(source, target_file)
            if not filecmp.cmp(unpacked, raw, shallow=False):
                raise ValueError(f"archive and raw release binary differ for {name}")
            verify_architecture(unpacked, target)
            if host != target:
                print(f"{name}: archive and architecture verified; cannot execute natively on {host[0]}/{host[1]}")
                return
            unpacked.chmod(stat.S_IRUSR | stat.S_IXUSR)
            clean_env = {
                "HOME": workdir,
                "TMPDIR": workdir,
                "XDG_CONFIG_HOME": workdir,
                "XDG_DATA_HOME": workdir,
                "PATH": os.defpath,
                "LC_ALL": "C",
            }
            for flag, expected in (("--help", "Usage:"), ("--version", "flashcards version ")):
                result = subprocess.run(
                    [str(unpacked), flag],
                    cwd=workdir,
                    env=clean_env,
                    stdin=subprocess.DEVNULL,
                    capture_output=True,
                    text=True,
                    timeout=10,
                    check=True,
                )
                if expected not in result.stdout:
                    raise ValueError(f"{name} {flag} did not emit the expected CLI output")
                print(f"{name} {flag} passed")
    except (OSError, ValueError, tarfile.TarError, subprocess.SubprocessError) as err:
        parser.exit(1, f"Smoke check failed: {err}\n")


if __name__ == "__main__":
    main()
