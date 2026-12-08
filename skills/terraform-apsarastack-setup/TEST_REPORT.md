# TEST_REPORT — terraform-apsarastack-setup

**Version:** 1.0.0
**Last updated:** 2026-12-08 (gate round R6)
**Branch:** feat/terraform-setup-skill

## Summary

| Result | Count |
|--------|-------|
| PASS | 25 |
| FAIL | 0 |
| Not executed | 3 |

Harness: `mktemp -d` sandbox per case, `HOME` redirected so the operator's real `~/.terraformrc` is never touched. Provider packages come from the real Alibaba Cloud mirror, so install cases run against actual provider artifacts.

## Automated cases

| ID | Scenario | Expected | Result |
|----|----------|----------|--------|
| 0 | `bash -n` under bash 3.2 | no parse error | PASS |
| 1 | fresh host, `generate --source network_mirror --plugin-cache-dir <missing>` | `status:success`, directory created | PASS |
| 2 | `generate` run 5x | block count stays at 2 | PASS |
| 3 | `terraform init` with generated config | installs `v3.18.0 (verified checksum)` from mirror | PASS |
| 4 | old block `include=[hashicorp/*, alibabacloudstack]` | `hashicorp/*` kept, apsara entry dropped | PASS |
| 5 | old block `include=[alibabacloudstack]` only, plus apsara-only `filesystem_mirror` | both dropped, no list-less block left | PASS |
| 6 | old `direct { exclude=[hashicorp/*] }` | folded into the single generated `direct` block | PASS |
| 7 | old `direct { include=[...] }` | left untouched (KEEP rule) | PASS |
| 8 | mirror url of a non-apsara block | not inherited; generated url stays the requested mirror | PASS |
| 9 | single-line `direct { exclude=[apsara] }` | block removed, no `exclude = []` residue | PASS |
| 10 | pre-existing `filesystem_mirror.path` missing on disk | write succeeds, `warnings` lists the path | PASS |
| 11 | one successful write | exactly one backup file | PASS |
| 12 | `generate --filesystem-mirror-path <missing>` | exit 1, config file not created | PASS |
| 13 | `install-dev` over a config with other methods | `dev_overrides` is the first method | PASS |
| 14 | `terraform plan` with that config | no `Invalid provider_installation`, prints dev-override warning, provider executes | PASS |
| 15 | `restore --backup` | `dev_overrides` gone | PASS |
| 16 | `verify-binary` on linux x86-64 | `valid:false`, arch and OS mismatch reported | PASS |
| 17 | `verify-binary` on linux aarch64 (host arm64/darwin) | `valid:false` for OS mismatch | PASS |
| 18 | `install-dev` with that binary | refused, config untouched, `--force` documented | PASS |
| 19 | `install-dev --filesystem-mirror-path` / inherited path | binary and `filesystem_mirror.path` point to the same directory | PASS |
| 20 | `install-dev` run 3x | block count stays constant | PASS |
| 21 | `generate --tool tofu --source network_mirror` | exit 1 with the `registry.opentofu.org` explanation | PASS |
| 22 | `tofu init` with `--source direct` and with a local mirror tree | installs `v3.18.0` both ways | PASS |
| 23 | `detect` / `validate-plugin-dir` / `check-mirror` / `verify-binary` stdout | parseable JSON | PASS |
| 24 | `generate` on a read-only config file | single JSON error, no shell message, no backup left behind | PASS |
| 25 | `install-dev` on a read-only config file | JSON error names the copied binary to remove | PASS |

## Notes found while testing

- `include = ["registry.terraform.io/aliyun/alibabacloudstack"]` does **not** make the mirror usable from OpenTofu. Measured: `tofu init` reports `provider registry.opentofu.org/aliyun/alibabacloudstack was not found in any of the search locations`, while `terraform init` installs `v3.18.0 (verified checksum)`. A config that also carries a bare `direct {}` hides this, because OpenTofu silently falls back to `registry.opentofu.org` and the install still succeeds. Case 21 therefore keeps the explicit rejection.
- Terraform evaluates `provider_installation` as a merged set of methods rather than strict first-match, so ordering alone does not protect other providers. A list-less mirror block is what breaks them, which is why trimming now drops such blocks instead of emptying their lists (cases 5, 9).
- `plugin_cache_dir` must exist before any command runs, otherwise both engines emit a CLI configuration error on every invocation, so `generate` creates it before validating paths.

## Not executed

| Item | Reason |
|------|--------|
| Windows and Linux code paths in `detect_os` / `get_config_file` | only macOS arm64 was available |
| Mach-O fat (`lipo`) binary through `verify-binary` | no universal provider artifact to feed it |
| `check-mirror` against a populated OpenTofu mirror tree | local mirror was exercised through `tofu init` instead |

## Gate items

| Item | Severity | Status | Evidence |
|------|----------|--------|----------|
| N-1 shared include block destroyed other providers | Blocker | Fixed | cases 4, 5, 9 |
| N-2 self-hosted mirror url overwritten | High | Fixed | cases 6, 8, plus `--mirror-url` |
| N-3 install-dev lost the inherited mirror path | Medium | Fixed | case 19 |
| N-4 OS not checked, install-dev skipped validation | Medium | Fixed | cases 16, 17, 18 |
| N-5 install-dev created missing mirror dirs | Low | Fixed | case 12 pattern applied in `install-dev` |
| B-2 pre-existing bad path failed silently at init | Blocker | Fixed | cases 10, 12 |
| BLK-1 path validation blocked the documented fresh-host flow | Blocker | Fixed | cases 1, 3 |
| Duplicate `direct {}` blocks | Low | Fixed | case 6 |
| Read-only config leaks a shell line before JSON | Low | Fixed | cases 24, 25 |

## Test environment

- **OS**: macOS (darwin arm64)
- **Terraform**: 1.5.7
- **OpenTofu**: 1.12.6
- **Shell**: GNU bash 3.2.57 (macOS system bash)
- **Provider artifacts**: 3.18.0 darwin_arm64, linux_amd64, linux_arm64 from the public mirror
