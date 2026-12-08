# TEST_REPORT — terraform-apsarastack-setup

**Version:** 1.0.0
**Date:** 2026-12-07
**Branch:** feat/terraform-setup-skill

## Summary

| Result | Count |
|--------|-------|
| PASS | 22 |
| FAIL | 0 |

All acceptance criteria from the gate review report (MR 1782149) have been addressed.

## Test Matrix

### Clean Environment Scenarios

| ID | Scenario | Expected | Result |
|----|----------|----------|--------|
| T1 | generate network_mirror (clean) | `plugin_cache_dir` + `network_mirror` + `direct{exclude}` | PASS |
| T3 | generate direct (clean) | Empty `direct{}` | PASS |
| T4 | generate filesystem_mirror + custom path | `filesystem_mirror.path = "/custom/path"` | PASS |
| T6 | install-dev (clean, no history) | `backup_file: null`, restore = `rm -f config` + `rm -rf plugins` | PASS |
| T10 | plugin_cache_dir auto-creation | Missing directory created via `mkdir -p` | PASS |
| T12 | install-dev --filesystem-mirror-path | Binary installed to custom path, config reflects it | PASS |
| T13 | validate-plugin-dir --create-if-missing | Auto-creates missing directory | PASS |
| T16 | OpenTofu generate | Hostname = `registry.opentofu.org` | PASS |

### Existing Configuration Scenarios

| ID | Scenario | Expected | Result |
|----|----------|----------|--------|
| T2 | generate + existing hashicorp mirror | New apsara blocks first, old hashicorp blocks preserved | PASS |
| T5 | generate + existing catch-all `direct{}` | New blocks before old catch-all, no shadowing | PASS |
| T7 | install-dev + existing catch-all + other provider | `dev_overrides` on top, new `direct{}` before catch-all | PASS |
| T8 | install-dev then generate (preserve dev_overrides) | Existing `dev_overrides` retained, new blocks added | PASS |
| T9 | Indented config + single-line block | Indented `plugin_cache_dir` replaced, single-line block filtered | PASS |
| T11 | restore (with backup) | Full restore to original config | PASS |
| T17 | install-dev + existing apsara network_mirror | `dev_overrides` on top, old `network_mirror` preserved | PASS |
| T18 | generate replaces existing apsara network_mirror | Old apsara block replaced with new `filesystem_mirror` | PASS |
| T19 | Single-line block detect_source_for_provider | Single-line `direct{exclude=apsara}` correctly filtered | PASS |
| T20 | Full cycle: generate -> install-dev -> restore | Each phase correct, restore perfectly rolls back | PASS |

### Edge & Error Scenarios

| ID | Scenario | Expected | Result |
|----|----------|----------|--------|
| T14 | detect (both terraform and tofu installed) | Detects both, defaults to terraform | PASS |
| T15 | generate on read-only config | JSON error returned | PASS |
| T21 | SKILL.md / FAQ path check | No `provider-apsarastack/skills` residual paths | PASS |
| T22 | bash -n syntax check | Syntax valid | PASS |

## Gate Review Items Verified

| Item | Severity | Status | Verification |
|------|----------|--------|-------------|
| B-1 | Blocker | Fixed | `dev_overrides` placed at top; `terraform plan` works with dev binary |
| B-2 | Blocker | Fixed | `filesystem_mirror` path existence validated; new blocks placed before catch-all |
| H-1 | High | Fixed | `install-dev --filesystem-mirror-path` updates both install location and config path |
| H-2 | High | Fixed | `generate --plugin-cache-dir` auto-creates directory |
| H-3 | High | Fixed | Phase 5 uses `terraform init` + `terraform plan`; dev_overrides warning line added |
| M-1 | Medium | Fixed | Single-line `network_mirror`/`direct` blocks with apsara correctly removed |
| M-2 | Medium | Fixed | `generate` preserves existing apsara `dev_overrides` (extracted and re-placed at top) |
| M-3 | Medium | Fixed | `provider-apsarastack/...` residual paths: 0 occurrences |
| M-4 | Medium | Fixed | No-backup restore command changed to `rm -f <config>` |
| L-1 | Low | Fixed | `verify-binary` sets `valid=false` when `arch_match=false`; adds `warning` field |
| L-2 | Low | Fixed | `detect` correctly reports `.tofurc` when terraform is removed |
| L-3 | Low | Fixed | Removed "must end with .tfrc" claim; corrected to "any file path" |
| L-4/L-5 | Low | Retained | Indented blocks and read-only errors handled correctly |
| NEW | Blocker | Fixed | OpenTofu + `network_mirror` rejected with clear error message |
| G-1 | Gate | Fixed | Added `README.md`, `README_zh-Hans.md`, frontmatter `version: 1.0.0` |

## Known Limitations

1. **Multiple empty `direct{}` blocks**: When `install-dev` is run on a config that already contains an empty `direct{}`, the old block is preserved alongside the new one. Terraform/OpenTofu accepts this, but the config is not minimal.
2. **Read-only file stderr**: When writing to a read-only config file, the bash `Permission denied` message may appear before the JSON error output. The JSON error is still correctly returned.

## Test Environment

- **OS**: macOS 26.5.1 (darwin arm64)
- **Terraform**: 1.5.7
- **OpenTofu**: 1.13.1
- **Shell**: zsh / bash
