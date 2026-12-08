# TEST_REPORT — terraform-apsarastack-setup

**Version:** 1.0.0
**Last updated:** 2026-12-08 (gate round R6)
**Branch:** feat/terraform-setup-skill

## Summary

| Result | Count |
|--------|-------|
| PASS | 24 |
| FAIL | 0 |
| Not executed | 3 |

Harness: `scripts/verify-skill.sh`. It builds a throwaway `HOME` so the operator's real `~/.terraformrc` is never touched, fetches a real provider package when none is supplied, and exits non-zero on any failure. Cases needing the public mirror, OpenTofu, or a Linux artifact report `SKIP` instead of `FAIL` when that input is missing.

```bash
bash scripts/verify-skill.sh
```

## Automated cases

| ID | Scenario | Expected | Result |
|----|----------|----------|--------|
| 0 | `bash -n` on the script under bash 3.2 | no parse error | PASS |
| 1 | fresh host, `generate --source network_mirror --plugin-cache-dir <missing>` | `status:success`, cache directory created | PASS |
| 2 | `generate` run 5x | block count stays at 2 | PASS |
| 3 | `terraform init` with the generated config | installs `v3.18.0 (verified checksum)` from the mirror | PASS |
| 4 | old `network_mirror { include=[hashicorp/*, alibabacloudstack] }`, apsara-only `filesystem_mirror`, old `direct { exclude=[hashicorp/*] }` | hashicorp entry kept, apsara-only block dropped, single merged `direct` | PASS |
| 5 | mirror url held by a block that does not target alibabacloudstack | not inherited; generated url stays the requested mirror | PASS |
| 6 | single-line `direct { exclude=[apsara] }` | block removed, no `exclude = []` residue | PASS |
| 7 | old `direct { include=[...] }` | left untouched, since an include cannot become an exclude | PASS |
| 8 | pre-existing `filesystem_mirror.path` missing on disk | write succeeds and `warnings` names the path | PASS |
| 9 | `generate --filesystem-mirror-path <missing>` | exit 1, no config written | PASS |
| 10 | `install-dev` over a config that already has methods | `dev_overrides` is the first method | PASS |
| 11 | `terraform plan` with that config | no `Invalid provider_installation`, dev-override warning present | PASS |
| 12 | `restore --backup` | `dev_overrides` gone | PASS |
| 13 | `verify-binary` on a linux x86-64 provider | `valid:false`, arch and OS mismatch reported | PASS |
| 14 | linux aarch64 provider on an arm64/darwin host | refused by `verify-binary` and by `install-dev` | PASS |
| 15 | `install-dev` with an existing apsara `filesystem_mirror` | binary and `filesystem_mirror.path` resolve to the same directory | PASS |
| 16 | `install-dev` run 3x | block count stays constant | PASS |
| 17 | `generate --tool tofu --source network_mirror` | exit 1 carrying the `registry.opentofu.org` explanation | PASS |
| 18 | `tofu init` with `--source direct` | installs `v3.18.0` from the official registry | PASS |
| 19 | `tofu init` with `--source filesystem_mirror` | installs `v3.18.0` from the local mirror tree | PASS |
| 20 | `detect` / `validate-plugin-dir` / `check-mirror` / `verify-binary` | stdout parses as JSON | PASS |
| 21 | any command against a read-only config file | one JSON error, no shell message, no stray backup | PASS |
| 22 | existing `include = ["registry.terraform.io/aliyun/*"]` | nothing added, paired `direct` kept, `note` explains the wildcard | PASS |
| 23 | mirror `path` containing the word `alibabacloudstack` but serving hashicorp | block left alone, requested path used for the new entry | PASS |

## Notes found while testing

- `include = ["registry.terraform.io/aliyun/alibabacloudstack"]` does **not** make the mirror usable from OpenTofu. Measured: `tofu init` reports `provider registry.opentofu.org/aliyun/alibabacloudstack was not found in any of the search locations`, while `terraform init` installs `v3.18.0 (verified checksum)`. A config that also carries a bare `direct {}` hides this, because OpenTofu silently falls back to `registry.opentofu.org` and the install still succeeds — the success message reads `Signature validation was skipped due to the registry not containing GPG keys for this provider`, which is registry output, not mirror output. Case 17 therefore keeps the explicit rejection.
- `direct` is not a network-only concern for this provider: both engines fetch `..._SHA256SUMS` from GitHub releases because the registry carries no GPG keys for it. Observed on a throttled network as `failed to retrieve authentication checksums for provider ... context deadline exceeded`. Harness case 18 reports `SKIP` rather than `FAIL` when GitHub is unreachable, and the failure is documented in the FAQ.
- Terraform evaluates `provider_installation` as a merged set of methods rather than strict first-match, so ordering alone does not protect other providers. A list-less mirror block is what breaks them, which is why trimming now drops such blocks instead of emptying their lists (cases 4, 6).
- `plugin_cache_dir` must exist before any command runs, otherwise both engines emit a CLI configuration error on every invocation, so `generate` creates it before validating paths (cases 1, 8).

## Not executed

| Item | Reason |
|------|--------|
| Windows and Linux branches of `detect_os` / `get_config_file` | only macOS arm64 was available |
| Mach-O fat (`lipo`) binary through `verify-binary` | no universal provider artifact to feed it |
| `install-dev` on a host where neither engine is installed | both engines are present here |

## Gate items

| Item | Severity | Status | Evidence |
|------|----------|--------|----------|
| N-1 shared include block destroyed other providers | Blocker | Fixed | cases 4, 6 |
| N-2 self-hosted mirror url overwritten | High | Fixed | cases 4, 5, plus `--mirror-url` |
| N-3 install-dev lost the inherited mirror path | Medium | Fixed | case 15 |
| N-4 OS not checked, install-dev skipped validation | Medium | Fixed | cases 13, 14 |
| N-5 install-dev created missing mirror dirs | Low | Fixed | case 9 pattern also applied in `install-dev` |
| B-2 pre-existing bad path failed silently at init | Blocker | Fixed | cases 8, 9 |
| BLK-1 path validation blocked the documented fresh-host flow | Blocker | Fixed | cases 1, 3 |
| Duplicate `direct {}` blocks | Low | Fixed | case 4 |
| Read-only config leaked a shell line before JSON | Low | Fixed | case 21 |

## Test environment

- **OS**: macOS (darwin arm64)
- **Terraform**: 1.5.7
- **OpenTofu**: 1.12.6
- **Shell**: GNU bash 3.2.57 (macOS system bash)
- **Provider artifacts**: 3.18.0 darwin_arm64, linux_amd64, linux_arm64 from the public mirror
