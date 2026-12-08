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

## Quick Start

```bash
# 1. Detect environment
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh detect

# 2. Generate configuration (Alibaba Cloud mirror)
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh generate \
  --tool terraform --source network_mirror --plugin-cache-dir ~/.terraform.d/plugin-cache

# 3. Install a local dev provider
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh install-dev \
  --binary /path/to/terraform-provider-alibabacloudstack --version 3.18.0

# 4. Restore from backup
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh restore \
  --backup ~/.terraformrc.backup.20261203_143052
```

## Supported Commands

| Command | Description |
|---------|-------------|
| `detect` | Detect environment and output JSON summary |
| `generate` | Generate or update `.terraformrc` / `.tofurc` |
| `validate-plugin-dir` | Validate plugin directory permissions |
| `check-mirror` | Check filesystem mirror for provider files |
| `verify-binary` | Verify provider binary architecture and format |
| `install-dev` | Install dev provider binary and update config |
| `restore` | Restore config from backup |

## Compatibility

- **Terraform** >= 0.13
- **OpenTofu** >= 1.6
- **macOS** / **Linux** / **Windows**

## License

Same as the parent project `terraform-provider-apsarastack`.
