# terraform-apsarastack-setup

A Qoder Skill for initializing the Alibaba Cloud ApsaraStack Terraform/OpenTofu runtime environment.

## Overview

This Skill provides a conversational wizard that guides users through:

1. **Environment Detection** — Detect installed Terraform/OpenTofu versions, existing configuration files, and plugin directories.
2. **Provider Source Configuration** — Configure `provider_installation` blocks for:
   - Alibaba Cloud mirror (`network_mirror`)
   - Official registry (`direct`)
   - Local filesystem mirror (`filesystem_mirror`)
3. **Plugin Cache Setup** — Configure `plugin_cache_dir` for faster subsequent installs.
4. **Dev Provider Installation** — Temporarily install a local provider binary via `dev_overrides` for development and debugging.
5. **Configuration Restore** — Roll back changes using automatic backups.

## Project Structure

```
terraform-apsarastack-setup/
├── SKILL.md                          # Skill definition for Qoder
├── README.md                         # This file
├── README_zh-Hans.md                 # Chinese README
├── scripts/
│   └── setup-terraformrc.sh          # Core Bash automation script
├── references/
│   ├── terraformrc-config-guide.md   # HCL configuration reference
│   └── faq.md                        # Frequently asked questions
└── TEST_REPORT.md                    # Acceptance test report
```

## Installation

Copy this directory into a skill root; the agent picks it up by `SKILL.md`.

```bash
# Qoder
cp -r skills/terraform-apsarastack-setup ~/.qoder/skills/
# or Claude Code
cp -r skills/terraform-apsarastack-setup ~/.claude/skills/
```

## Quick Start

Set `SKILL_DIR` to wherever the skill lives, then call the script from it. All examples in `SKILL.md` assume the same variable.

```bash
SKILL_DIR="$HOME/.qoder/skills/terraform-apsarastack-setup"
# when running straight from the repository, use:
# SKILL_DIR="$PWD/skills/terraform-apsarastack-setup"

# 1. Detect environment
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" detect

# 2. Generate configuration (Alibaba Cloud mirror)
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" generate \
  --tool terraform --source network_mirror --plugin-cache-dir ~/.terraform.d/plugin-cache

# 3. Install a local dev provider
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" install-dev \
  --binary /path/to/terraform-provider-alibabacloudstack --version 3.18.0

# 4. Restore from backup
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" restore \
  --backup ~/.terraformrc.backup.20261203_143052
```

## Supported Commands

| Command | Description |
|---------|-------------|
| `detect` | Detect environment and output JSON summary |
| `generate` | Generate or update `.terraformrc` / `.tofurc`; `--mirror-url`, `--filesystem-mirror-path`, `--plugin-cache-dir` |
| `validate-plugin-dir` | Validate plugin directory permissions; `--create-if-missing` |
| `check-mirror` | Check filesystem mirror for provider files |
| `verify-binary` | Verify provider binary name, CPU architecture and operating system |
| `install-dev` | Install dev provider binary and update config; `--force` skips validation |
| `restore` | Restore config from backup |

## Testing

`scripts/verify-skill.sh` runs the acceptance matrix against the current script. It builds a temporary sandbox `HOME`, downloads a real provider package when one is not supplied, and exits non-zero on any failure.

```bash
bash scripts/verify-skill.sh                                   # auto-fetch provider packages
PROVIDER_ZIP=/path/to/provider_darwin_arm64.zip \
  bash scripts/verify-skill.sh                                 # offline-friendly
SKIP_NETWORK=1 PROVIDER_BINARY=/path/to/binary bash scripts/verify-skill.sh
```

Cases that need the public mirror, OpenTofu, or a Linux artifact are reported as `SKIP` rather than `FAIL` when that input is unavailable.

## Limitations

- `network_mirror` applies to Terraform only. The Alibaba Cloud mirror stores the `registry.terraform.io` tree, while OpenTofu resolves this provider under `registry.opentofu.org`, so the script rejects `--tool tofu --source network_mirror`; use `direct` or `filesystem_mirror` with OpenTofu.

## Compatibility

- **Terraform** >= 0.13
- **OpenTofu** >= 1.6
- **macOS** / **Linux** / **Windows**

## License

Same as the parent project `terraform-provider-apsarastack`.
