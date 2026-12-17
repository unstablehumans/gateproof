#!/usr/bin/env python3
"""Build the deterministic S02 checkouts and smart HTTP response bodies."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import zlib


KIB = 1024
MIB = 1024 * KIB
SEED = b"gateproof-s02-fixtures-v1"

GATE = """\
  - name: {name}
    executable: s02gate
    args: []
    scope: "."
    adapter: pattern
    pattern: '(?P<file>[^:]+):(?P<line>[0-9]+): (?P<rule>[A-Z]+-[0-9]+): (?P<message>.*)'
    findings: stdout
    timeout: 2m
    success: {{exit_codes: [0]}}
    blocking: {{exit_codes: [1]}}
"""
CONFIG = (
    "version: 1\nlocale: en\ngates:\n"
    + GATE.format(name="first")
    + GATE.format(name="second")
    + """\
selection:
  profile: standard
  include: {categories: [], ids: [REL-001, REL-002]}
  exclude: {categories: [], ids: []}
limits: {timeout: 15m, output_bytes: 1048576}
report: {format: terminal}
"""
).encode()


def shapes():
    yield "many-small", [4 * KIB] * 1024
    yield "few-large", [4 * MIB] * 4
    yield "monorepo", [4 * MIB] * 4
    for label, size in (("128k", 128 * KIB), ("1m", MIB), ("2m", 2 * MIB)):
        yield f"bytes-{label}", [size] * 15 + [2 * MIB]
    for count in (64, 256, 1024):
        yield f"metadata-{count}", [4 * MIB // count] * count


def object_id(kind, data):
    return hashlib.sha1(f"{kind} {len(data)}\0".encode() + data).digest()


def object_header(kind, size):
    prefix = (kind << 4) | (size & 15)
    size >>= 4
    data = bytearray()
    while size:
        data.append(prefix | 128)
        prefix = size & 127
        size >>= 7
    data.append(prefix)
    return data


def distance(value):
    encoded = [value & 127]
    while value >> 7:
        value = (value >> 7) - 1
        encoded.append((value & 127) | 128)
    return bytes(reversed(encoded))


def varint(value):
    encoded = bytearray()
    while value > 127:
        encoded.append((value & 127) | 128)
        value >>= 7
    encoded.append(value)
    return encoded


def copy_command(offset, size):
    command = 128
    args = bytearray()
    fields = (*offset.to_bytes(4, "little"), *size.to_bytes(3, "little"))
    for bit, field in enumerate(fields):
        if field:
            command |= 1 << bit
            args.append(field)
    return bytes([command]) + args


def delta(data):
    """Reuse the base payload and supply exactly one differing byte."""
    size = len(data)
    return varint(size) + varint(size) + copy_command(0, size - 1) + bytes([1, data[-1]])


class Pack:
    def __init__(self):
        self.body = bytearray(12)
        self.count = 0
        self.expanded = 0

    def append(self, kind, body, base=b"", result_size=0):
        pos = len(self.body)
        self.count += 1
        self.expanded += len(body) + result_size
        self.body.extend(object_header(kind, len(body)))
        self.body.extend(base)
        self.body.extend(zlib.compress(body))
        return pos

    def finish(self):
        self.body[:12] = struct.pack(">4sII", b"PACK", 2, self.count)
        return self.body + hashlib.sha1(self.body).digest()


def git_tree(pack, files):
    direct = {}
    nested = {}
    for path, data in files.items():
        name, sep, rest = path.partition("/")
        if sep:
            nested.setdefault(name, {})[rest] = data
        else:
            direct[name] = b"100644 " + name.encode() + b"\0" + object_id("blob", data)
    for name, children in nested.items():
        direct[name + "/"] = b"40000 " + name.encode() + b"\0" + git_tree(pack, children)
    data = b"".join(direct[key] for key in sorted(direct))
    pack.append(2, data)
    return object_id("tree", data)


def frame(payload):
    return f"{len(payload) + 4:04x}".encode() + payload


def write_fixture(output, shape, sizes):
    destination = output / shape
    checkout = destination / "checkout"
    checkout.mkdir(parents=True)
    target = "services/example/" if shape == "monorepo" else ""
    payload_dir = "sibling" if target else "payload"
    payload_paths = [f"{payload_dir}/chunk-{i:04d}.bin" for i in range(len(sizes))]

    base = hashlib.shake_256(SEED + b"/" + shape.encode() + b"/base").digest(sizes[0])
    ref = base[:-1] + bytes([base[-1] ^ 1])
    ofs = base[:-1] + bytes([base[-1] ^ 2])
    if len(set(sizes[:3])) != 1:
        raise ValueError(f"{shape}: delta chain requires three equally sized files")

    files = {
        ".gateproof.yaml": CONFIG,
        target + "go.mod": b"module example.org/s02\n\ngo 1.26.0\n",
        target + "project.go": b"package project\n\nfunc Value() int { return 7 }\n",
        payload_paths[0]: base,
        payload_paths[1]: ref,
        payload_paths[2]: ofs,
    }
    for path, size in zip(payload_paths[3:], sizes[3:]):
        files[path] = hashlib.shake_256(SEED + b"/" + shape.encode() + b"/" + path.encode()).digest(size)

    pack = Pack()
    ref_position = pack.append(7, delta(ref), object_id("blob", base), len(ref))
    pack.append(6, delta(ofs), distance(len(pack.body) - ref_position), len(ofs))
    for path, data in sorted(files.items()):
        if path not in payload_paths[1:3]:
            pack.append(3, data)

    root = git_tree(pack, files)
    commit = (
        f"tree {root.hex()}\n"
        "author S02 Fixture <fixture@example.org> 946684800 +0000\n"
        "committer S02 Fixture <fixture@example.org> 946684800 +0000\n"
        "\nS02 deterministic fixture\n"
    ).encode()
    pack.append(1, commit)
    revision = object_id("commit", commit).hex()
    refs = (
        frame(b"# service=git-upload-pack\n")
        + b"0000"
        + frame(f"{revision} HEAD\0shallow\n".encode())
        + frame(f"{revision} refs/heads/main\n".encode())
        + b"0000"
    )
    upload = b"0000" + frame(b"NAK\n") + pack.finish()

    local = hashlib.sha256()
    file_meta = {}
    for name, data in sorted(files.items()):
        path = checkout / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)
        for part in (name.encode(), data):
            local.update(struct.pack(">Q", len(part)))
            local.update(part)
        file_meta[name] = {"size": len(data), "sha256": hashlib.sha256(data).hexdigest()}

    directory_count = sum(path.is_dir() for path in checkout.rglob("*"))
    transfer = len(refs) + len(upload)
    selected = sum(len(data) for data in files.values())
    expanded = pack.expanded + selected
    entries = len(files) + directory_count
    if max(entries, pack.count) > 10_000 or transfer > 64 * MIB or expanded > 128 * MIB:
        raise ValueError(f"{shape}: fixture exceeds source bounds")
    (destination / "info-refs").write_bytes(refs)
    (destination / "git-upload-pack").write_bytes(upload)
    manifest = {
        "shape": shape,
        "git_revision": revision,
        "local_revision": local.hexdigest(),
        "target": target.rstrip("/") or ".",
        "selected_paths": sorted(files),
        "files": file_meta,
        "checkout_entries": entries,
        "object_count": pack.count,
        "transfer_bytes": transfer,
        "expansion_bytes": expanded,
        "selected_bytes": selected,
        "info_refs_sha256": hashlib.sha256(refs).hexdigest(),
        "git_upload_pack_sha256": hashlib.sha256(upload).hexdigest(),
    }
    (destination / "manifest.json").write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n")
    return manifest


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, help="directory where per-shape fixtures will be created")
    args = parser.parse_args()
    for shape, sizes in shapes():
        manifest = write_fixture(args.output, shape, sizes)
        print(f"{shape}: {manifest['selected_bytes']} selected bytes, "
              f"{manifest['transfer_bytes']} transfer bytes, "
              f"{manifest['expansion_bytes']} cumulative expanded bytes")


if __name__ == "__main__":
    main()
