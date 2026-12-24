# Releases

Each section is the body of its GitHub release (`scripts/release-notes.sh`).
A release is a tag `vX.Y.Z` equal to `interop_version` in versions.yaml. Run
the Release workflow on `main` and pick the bump (`patch` by default, `minor`
or `major`), or push the tag: it builds and self-tests every image
natively on amd64 and arm64, pushes `<image>:vX.Y.Z-<arch>`, joins them into
the multi-arch `<image>:vX.Y.Z` and publishes the release with the digests.

## v0.4.2

**Date:** 2026-12-24
**Previous release:** v0.4.1

Container contract 1.2 unchanged: the images behave as in v0.4.1, on current base images.

### Changed

- The base images (`debian:bookworm-slim`, `python:3.12-slim-bookworm`, and the .NET SDK image that builds the CANopenNode object dictionary) are pinned to their current digests. python canopen, Lely and CANopenNode stay at the pins of v0.4.1.
- `own/go-canopen` (not in this release) builds against go-canopen v0.12.0 and go-canbus v0.15.0 locally; the image takes the latest go-canopen release, as before.

---
## v0.4.1

**Date:** 2026-11-16
**Previous release:** v0.4.0

Container contract 1.2 unchanged: the images behave as in v0.4.0. Their Python packages are now pinned by hash, they carry the licence texts in a second place as well, and two results in `results.json` say what they are.

### Changed

- The pythoncanopen and lely images install every Python package, the transitive ones included, only from an artefact whose SHA-256 `adapters/<name>/requirements.txt` lists (`pip install --require-hashes --only-binary=:all: --no-deps`): a wheel, and for empy, which publishes none, its source archive (`--no-binary=empy`). Before, the requirements named versions only. versions.yaml records `source_sha256` of the canopen wheel for pythoncanopen, so every implementation has one.
- `scripts/check-versions.sh` (`make validate`) also fails when an implementation has no `source_sha256`; a requirement has no `--hash=sha256:` or is not pinned to one version; a Python Dockerfile installs without `--require-hashes`, `--only-binary=:all:` or `--no-deps`; the `source_sha256` of a Python stack is not a hash of its package; or a workflow or the Makefile installs or runs a tool at another version than `tools` in versions.yaml. `scripts/test_check_versions.py` covers each case.
- Every image also carries its licence texts under `/licenses/<component>/` (LICENSE and THIRD_PARTY_NOTICES.md under `/licenses/canopen-interop/`); `/usr/share/doc/` keeps them as before. `scripts/smoke.sh` checks it in every image, `scripts/test_licenses.py` the Dockerfiles against THIRD_PARTY_NOTICES.md.
- jsonschema is installed at exactly 4.26.0 (`requirements-dev.txt`) by every workflow and by the container fallback of `make documents`, which now runs `python:3.12-slim-bookworm` by digest. `make lint` without a local shellcheck runs `koalaman/shellcheck:v0.11.0` by digest. versions.yaml records the tools under `tools`.
- `results.json`: two skips that are limits of the harness, not of a stack, are `not-tested` instead of `unsupported`: `lss-activate-on-waiting` with lely as LSS master (lely resets communication after the steps, so the activation cannot be observed) and `pdo-configure` when no adapter of the run has pdo-configure. `selftest.json` marks them `notTested`; their status stays `skip`.
- The manual Own stack (go-canopen) workflow pulls the reference images by the digests of the harness release's `manifest.json` (`scripts/reference-images.sh`), not by tag, and lists them in its summary. `own/go-canopen` builds against go-canopen v0.6.3 and go-canbus v0.11.0 locally; the image takes the latest go-canopen release, as before.

### Unchanged

- The exit codes of contract 1.2 (2 usage or unsupported, 3 timeout, 4 interface, 5 protocol); every image and `own/go-canopen` return them as the contract documents. Adopting the organisation exit codes is left to a later contract version.

---

## v0.4.0

**Date:** 2026-11-06
**Previous release:** v0.3.1

### Added

- OT Fabric's own stack: `own/go-canopen/` puts go-canopen behind the container contract, and the manual workflow "Own stack (go-canopen)" builds it from the latest go-canopen release, tests it on a vcan interface against the references of the latest release (CANopenNode, Lely, python canopen) on amd64 and arm64, and publishes it from `main` as `ghcr.io/otfabric/canopen-interop-otfabric:<go-canopen version>` and `:latest`. Not an independent implementation, not a reference, and not part of this or any release (otfabric/engineering ADR-0012).
- Container contract 1.2: the capability document may carry `upstream` (`name`, `version`, `revision`, `independentEngine`); without it an image is independent, and `results.json` takes `independent` from it. The three reference images are unchanged.
- `scripts/interop.sh <adapters…>` (`make interop`): the self-test between exactly those adapters. `scripts/lib.sh`: `ADAPTER_IMAGE_<adapter>` names the image of an adapter, for `scripts/smoke.sh` and `scripts/selftest.py` too.
- `REQUIREMENTS.md` (R1: nothing outside `own/` names a library under test, checked in CI).

### Changed

- CI runs the self-test through `make interop`; `make selftest` stays as its alias.

---

## v0.3.1

**Date:** 2026-11-01
**Previous release:** v0.3.0

### Changed

- Policy 1.2: build output in `bin/` and `release/`, and shared CI at v3.3.0.

---

## v0.3.0

**Date:** 2026-10-31
**Previous release:** v0.2.0

### Added

- Adds `results.json` in the interop-result-v1 format.
- Policy 1.2: build output in `bin/` and `release/`, and shared CI at v3.3.0.

---

## v0.2.0

**Date:** 2026-10-29
**Previous release:** v0.1.0

Container contract 1.1: additions only, so that CANopen software such as
go-canopen can be cross-checked on LSS, multiplexed PDOs, the CiA 302
boot-up with concise DCFs and the SYNC window. Every 1.0 command, flag and
document is unchanged; documents still carry `"schemaVersion": "1.0"`.

* **LSS (CiA 305)**: `lss --step ...` runs LSS master steps in one run
  (switch global/selective, configure node-ID, configure and activate bit
  timing, store, inquire identity and node-ID, fastscan, assign-all) with
  the masters of all three stacks: CANopenNode's CiA 309-3 gateway
  (`lss_switch_glob`, `lss_switch_sel`, `lss_set_node`, `lss_conf_bitrate`,
  `lss_activate_bitrate`, `lss_store`, `lss_inquire_addr`, `lss_get_node`,
  `_lss_fastscan`, `lss_allnodes`), lely's coapp `LssMaster` (in the CiA 302
  boot-up) and python canopen's `network.lss`. `device --node-id 255
  --serial N` starts an unconfigured LSS slave (CANopenNode, lely) that
  reports the node-ID it takes (`node-id` events, `nodeId` in the result)
  and the bit rate it is asked to activate (`bit-rate`).
* **RPDO sender and SYNC window**: `rpdo-send` (python canopen) packs and
  sends a device's RPDO, optionally between two SYNCs; devices declare
  `syncWindowRpdo` (lely discards a synchronous RPDO received after the
  window 0x1007, CANopenNode does not; CiA 301 allows both).
* **MPDO**: `mpdo-send` / `mpdo-receive` (lely): DAM- and SAM-MPDO
  producer and consumer, with the object scanner (0x1FA0) and dispatching
  (0x1FD0) lists.
* **CiA 302 boot-up**: `boot` (lely) boots a network from the slaves' DCFs
  with a concise DCF per slave (0x1F22, written by Lely's dcfgen) and
  reports each 'boot slave' result with the CiA 302-2 error status.
* **Concise DCF**: `cdcf` writes lely's concise DCF of a DCF, from dcfgen
  (configuration entries) or `co_dev_write_dcf` (every sub-object of a
  range), for byte-for-byte comparisons.
* **Fixtures** (schema 1.1): 0x1007 and `LSS_Supported=1` in the shared
  device, `mpdo-device.eds`, `interop-device-other-product.eds`.
* **Self-test**: suites rpdo, lss (every LSS master × every LSS slave), mpdo,
  boot (a network of all three devices), cdcf: 54 pass, 6 known, 14 skip of
  the new suites; 389 pass, 15 known, 32 skip in all, no failure (Linux 7.0,
  arm64; CI on amd64 and arm64). New known
  differences: lely's LSS slave activates a configured node-ID only at NMT
  reset communication and answers fastscan whatever its node-ID, so
  CANopenNode's `lss_allnodes` keeps assigning node-IDs to the first lely
  slave.
* **Images**: CANopenNode v4.1 with the upstream fix for
  `lss_activate_bitrate` (commit cf85a4c, not in a release yet); lely with
  dcfgen (PyYAML, empy); the python canopen device processes NMT resets
  before the next NMT command (a master's start right after its reset was
  undone before). Upstream pins unchanged: v4.1, v2.3.5 and 2.4.1 are the
  latest releases.
* **Not covered**: CANopen FD (CiA 1301, USDO) — none of the pinned stacks,
  nor their development branches, implements it
  ([LIMITATIONS.md](LIMITATIONS.md)).

---

## v0.1.0

**Date:** 2026-10-29
**Previous release:** none (first release)

First release: CANopen reference implementations in containers behind one
contract, for interoperability testing of CANopen software such as
go-canopen.

* **Container contract 1.0** ([docs/CONTAINER_CONTRACT.md](docs/CONTAINER_CONTRACT.md))
  and JSON Schemas: `device`, `sdo-upload`, `sdo-download` (expedited,
  segmented, `--block`), `nmt`, `listen` (boot-up, heartbeat state changes,
  EMCY), `pdo-configure`, `pdo-receive`, `sync`, `eds-check`, `cia402`;
  JSON Lines output, exit codes 0–5 with SDO abort codes.
* **Images** `ghcr.io/otfabric/canopen-interop-<adapter>` for linux/amd64 and
  linux/arm64:
  * `canopennode`: CANopenNode v4.1 with CANopenLinux `canopend`; the device's
    object dictionary is generated from the shared EDS by CANopenEditor
    v4.2.3; the master uses canopend's CiA 309-3 ASCII gateway.
  * `lely`: Lely CANopen lely-core v2.3.5 through a C++ helper on
    liblely-coapp (BasicSlave, AsyncMaster, Sdo) and liblely-co; Lely's
    dcf-tools for `eds-check`.
  * `pythoncanopen`: python canopen 2.4.1 on python-can 4.6.1 (LocalNode,
    RemoteNode, SYNC producer, BaseNode402, EDS importer).
* **Fixtures**: the shared test device `fixtures/eds/interop-device.eds`
  (CiA 301 communication objects, four RPDOs/TPDOs, test objects 0x2000–0x200A
  of every basic type, string, DOMAIN, read-only, write-only, range-limited)
  and EDS/DCF fixtures for CompactSubObj, ObjectLinks, DCF ParameterValue and
  an invalid file.
* **Self-test** on vcan, every master × every device: object dictionary,
  SDO (incl. block transfer and aborts) with the device's own view of the
  written values, NMT and heartbeat, EMCY, event-driven, configured and
  SYNC-driven TPDOs, EDS checkers. Stack differences found and documented in
  [tests/known-differences.tsv](tests/known-differences.tsv), among them:
  lely's SDO server rejects a DOMAIN download without size indication (as
  CANopenNode's gateway sends long data), CANopenNode's SDO server cannot
  upload 0 bytes, python canopen's LocalNode ignores the sub-index of a VAR,
  and the checkers disagree on CompactSubObj and ObjectLinks.
* **Not in v0.1.0** ([LIMITATIONS.md](LIMITATIONS.md)): lely `sync` and
  `pdo-configure`, canopennode PDO/SYNC/EDS operations, a CiA 402 drive to
  verify `cia402` against, RPDO senders.

---
