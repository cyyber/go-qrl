#!/usr/bin/env python3
"""Rebuild the pinned migration artifact with a Hyperion compiler (not solc)."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def check_storage_hashes(runtime):
    """Require SHA3_512 for all mapping slots in the migration contract.

    Explicit legacy address hashes use the SHA-256 precompile. The compiler
    emits the remaining hash instructions for storage slots. Skip PUSH data
    when inspecting the metadata-free runtime.
    """
    code = bytes.fromhex(runtime)
    end = len(code)
    pc = 0
    sha3_512 = 0
    while pc < end:
        opcode = code[pc]
        if opcode in (0x20, 0x21):
            raise SystemExit("legacy Keccak storage hash; use a Hyperion that emits SHA3_512")
        sha3_512 += opcode == 0x22
        pc += 1 + (opcode - 0x5F if 0x60 <= opcode <= 0x9F else 0)
    if pc != end:
        raise ValueError("truncated PUSH in contract runtime")
    if sha3_512 == 0:
        raise SystemExit("no SHA3_512 in the contract runtime; review the storage hash check")
    return runtime


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--hypc", required=True, help="path to Hyperion hypc")
args = parser.parse_args()
directory = Path(__file__).resolve().parent
source = (directory / "LegacyQRLMigration.hyp").read_text()
request = {
    "language": "Hyperion",
    "sources": {"LegacyQRLMigration.hyp": {"content": source}},
    "settings": {
        "optimizer": {"enabled": True, "runs": 200},
        "qrvmVersion": "zond",
        "metadata": {"bytecodeHash": "none", "appendCBOR": False},
        "outputSelection": {"*": {"*": ["abi", "storageLayout", "qrvm.deployedBytecode.object", "qrvm.methodIdentifiers"]}},
    },
}
result = subprocess.run([args.hypc, "--standard-json"], input=json.dumps(request), text=True, capture_output=True, check=True)
output = json.loads(result.stdout)
errors = [error for error in output.get("errors", []) if error["severity"] == "error"]
if errors:
    raise SystemExit("\n".join(error["formattedMessage"] for error in errors))
contract = output["contracts"]["LegacyQRLMigration.hyp"]["LegacyQRLMigration"]
selectors = contract["qrvm"]["methodIdentifiers"]
if not selectors or any(
    selector != hashlib.sha3_512(signature.encode()).hexdigest()[:8]
    for signature, selector in selectors.items()
):
    raise SystemExit("use a Hyperion compiler that derives method selectors with SHA3-512")
expected = ["snapshotHeight", "snapshotBlockHash", "snapshotCommitment", "targetChainId", "totalUnclaimed", "remaining", "accountKind", "usedOTS", "treeHeight", "threshold", "weight"]
actual = contract["storageLayout"]["storage"]
word = "t_uint512"
mapping = "t_mapping(t_uint512,t_uint512)"
nested = "t_mapping(t_uint512,t_mapping(t_uint512,t_uint512))"
expected_types = [word] * 5 + [mapping, mapping, nested, mapping, mapping, nested]
types = contract["storageLayout"]["types"]
if (
    len(actual) != len(expected)
    or any(
        entry["label"] != name
        or int(entry["slot"]) != slot
        or entry["offset"] != 0
        or entry["type"] != expected_types[slot]
        for slot, (name, entry) in enumerate(zip(expected, actual))
    )
    or types[word] != {"encoding": "inplace", "label": "uint512", "numberOfBytes": "64"}
    or any(
        types[name]["encoding"] != "mapping"
        or types[name]["key"] != word
        or types[name]["value"] != value
        or types[name]["numberOfBytes"] != "64"
        for name, value in [(mapping, word), (nested, mapping)]
    )
):
    raise SystemExit("contract storage layout changed; update and test the genesis builder first")
artifact = {
    "compiler": subprocess.check_output([args.hypc, "--version"], text=True).strip(),
    "source_sha3_512": hashlib.sha3_512(source.encode()).hexdigest(),
    "settings": request["settings"],
    "abi": contract["abi"],
    "runtime": check_storage_hashes(contract["qrvm"]["deployedBytecode"]["object"]),
    "storage_hash": "sha3-512",
    "storageLayout": contract["storageLayout"],
}
(directory / "LegacyQRLMigration.json").write_text(json.dumps(artifact, indent=2) + "\n")
print(f"Wrote LegacyQRLMigration.json ({len(artifact['runtime']) // 2} runtime bytes)")
