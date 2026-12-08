---
name: terraform-apsarastack-setup
version: 1.0.0
description: Initialize the Alibaba Cloud ApsaraStack Terraform runtime environment through conversational guidance. Configures provider installation source (Alibaba Cloud mirror, official registry, or local filesystem mirror), plugin cache directory, and temporary dev provider overrides. Trigger phrases: "initialize Terraform environment", "configure terraformrc", "setup tofu mirror", "install local provider", "dev_overrides", "configure provider cache", "Terraform environment preparation", "专有云 Terraform 初始化", "配置 terraform 镜像", "安装 provider 二进制".
---

# ApsaraStack Terraform Environment Setup

Conversational wizard to initialize the local Terraform/OpenTofu environment for Alibaba Cloud ApsaraStack. Covers provider source configuration, plugin cache directory setup, and temporary local provider installation for development debugging.

## Phase 1: Environment Detection

Run the detection script to gather environment information:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh detect
```

The script outputs a JSON summary. Parse and present to the user:

```json
{
  "os": "darwin|linux|windows",
  "terraform": {"installed": true, "version": "1.9.0"},
  "tofu": {"installed": false},
  "config_file": "/Users/xxx/.terraformrc",
  "config_exists": false,
  "plugin_dir": "/Users/xxx/.terraform.d/plugins",
  "plugin_dir_exists": true,
  "env_vars": {
    "TF_CLI_CONFIG_FILE": null,
    "TF_PLUGIN_CACHE_DIR": null
  }
}
```

**Decision branches based on detection results:**

- **Neither terraform nor tofu installed**: Inform the user and stop. Provide installation links:
  - Terraform: https://developer.hashicorp.com/terraform/install
  - OpenTofu: https://opentofu.org/docs/intro/install
- **Both installed**: Ask the user which one to use as the primary tool.
- **Only one installed**: Use the detected tool automatically, note it to the user.
- **Existing config file detected**: Note that a backup will be created before any modification.

## Phase 2: Provider Installation Source Configuration

### Step 2.1: Determine target tool

Ask the user:
> Which tool are you using? Terraform or OpenTofu?

This determines:
- Config file name: `.terraformrc` (Terraform) or `.tofurc` (OpenTofu)
- Registry hostname: `registry.terraform.io` (Terraform) or `registry.opentofu.org` (OpenTofu)

### Step 2.2: Choose provider source

Ask the user to select one of three mutually exclusive options:

**Option A: Alibaba Cloud mirror (`network_mirror`)**
- Best for: China mainland networks that cannot reach the upstream registry
- Mirror URL: `https://mirrors.aliyun.com/terraform/`
- Generated config includes `network_mirror` + `direct` with exclude

**Option B: Official registry (`direct`)**
- Best for: Networks with direct access to `registry.terraform.io` or `registry.opentofu.org`
- Generated config uses default direct installation

**Option C: Local filesystem mirror (`filesystem_mirror`)**
- Best for: Completely isolated networks without internet access
- Requires pre-populated plugin directory with standard hierarchy
- Ask the user for the filesystem mirror path (default: plugin cache directory)
- Pass the chosen path to the script via `--filesystem-mirror-path`

### Step 2.3: Configure global plugin download cache (`plugin_cache_dir`)

Ask the user:
> Enable global provider download cache? This speeds up repeated init across projects.

Default: **yes** (if not disabled).

Cache path resolution priority:
1. User-specified path
2. `TF_PLUGIN_CACHE_DIR` environment variable
3. OS default (`~/.terraform.d/plugin-cache` on macOS/Linux, `%APPDATA%/terraform.d/plugin-cache` on Windows)

**Clarify the distinction** (present to user if they ask):
- `plugin_cache_dir`: Cache for downloaded providers. Speeds up repeated `init`. Does not affect provider source.
- `filesystem_mirror`: Source for installing providers. Used when network is unavailable.

### Step 2.4: Generate and apply configuration

Run the script to generate the configuration:

```bash
# network_mirror example
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh generate \
  --tool terraform \
  --source network_mirror \
  --plugin-cache-dir "$HOME/.terraform.d/plugin-cache" \
  --dry-run

# filesystem_mirror example with custom path
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh generate \
  --tool terraform \
  --source filesystem_mirror \
  --filesystem-mirror-path "/mnt/terraform-plugins" \
  --dry-run
```

**Important constraints:**
- `--dry-run` first: Output the generated config to stdout without writing
- Show the user the diff or full config content
- Ask for explicit confirmation before applying
- On confirmation, re-run without `--dry-run`

The script guarantees:
- Backup created before any write: `<config_file>.backup.<YYYYMMDD_HHMMSS>`
- Incremental merge: Only modifies `alibabacloudstack`-related blocks inside `provider_installation`, preserves all other provider configs and user custom content (including indented blocks)
- `plugin_cache_dir` is added as a top-level setting if not already present

## Phase 3: Plugin Cache Directory Validation

Run the validation script:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh validate-plugin-dir \
  --dir "$HOME/.terraform.d/plugins" \
  --create-if-missing
```

The script returns JSON:

```json
{
  "valid": true,
  "exists": true,
  "writable": true,
  "dir": "/Users/xxx/.terraform.d/plugins",
  "error": "",
  "warning": "",
  "fix_cmd": ""
}
```

**Handle each case:**

| `valid` | `exists` | `writable` | Action |
|---------|----------|------------|--------|
| true | true | true | Proceed to Phase 4 |
| false | false | - | If `--create-if-missing` was passed, the directory is created automatically. Otherwise, ask user to create. |
| false | true | false | Show error + `fix_cmd` (e.g., `chmod 755 <dir>`). Ask user to fix manually or auto-fix |

If Phase 2 selected `filesystem_mirror`, additionally check:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh check-mirror \
  --dir "$HOME/.terraform.d/plugins" \
  --hostname registry.terraform.io
```

Warn the user if no provider files are found under the expected hierarchy.

## Phase 4: Temporary Dev Provider Installation (Optional)

Ask the user:
> Do you need to load a locally built provider binary for development/debugging?

If **no**: Skip to Phase 5.

If **yes**, proceed:

### Step 4.1: Collect binary path

Ask for the absolute path to the provider binary (e.g., `/Users/xxx/terraform-provider-alibabacloudstack_v3.18.99`).

### Step 4.2: Validate binary

Run:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh verify-binary \
  --path "/path/to/binary" \
  --hostname registry.terraform.io
```

The script validates:
- File exists and is executable
- Filename matches `terraform-provider-alibabacloudstack[_v<VERSION>]`
- Architecture matches host (`file` command vs `uname -m`)

Returns JSON:

```json
{
  "valid": true,
  "version": "3.18.99",
  "binary_arch": "arm64",
  "host_arch": "arm64",
  "arch_match": true
}
```

**If validation fails**, present the error and stop. Common failures:
- `file not found`: Check the path
- `not executable`: Run `chmod +x <path>`
- `arch mismatch`: Binary built for wrong architecture, rebuild with `GOOS=<os> GOARCH=<arch> go build`

### Step 4.3: Install to standard hierarchy

Run:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh install-dev \
  --binary "/path/to/binary" \
  --plugin-dir "$HOME/.terraform.d/plugins" \
  --hostname registry.terraform.io \
  --version "3.18.99"
```

The script:
1. Creates the standard directory structure:
   ```
   <plugin_dir>/<hostname>/aliyun/alibabacloudstack/<version>/<os_arch>/
   ```
2. Copies the binary with canonical name: `terraform-provider-alibabacloudstack_v<version>`
3. Appends `dev_overrides` to the config file, pointing to:
   ```
   <plugin_dir>/<hostname>/aliyun/alibabacloudstack/<version>/<os_arch>
   ```
   (Terraform/OpenTofu scans this directory for the matching binary)
4. Creates a backup before modifying the config

Returns JSON:

```json
{
  "installed": true,
  "version": "3.18.99",
  "install_path": "/Users/xxx/.terraform.d/plugins/registry.terraform.io/aliyun/alibabacloudstack/3.18.99/darwin_arm64/terraform-provider-alibabacloudstack_v3.18.99",
  "dev_override_dir": "/Users/xxx/.terraform.d/plugins/registry.terraform.io/aliyun/alibabacloudstack/3.18.99/darwin_arm64",
  "config_file": "/Users/xxx/.terraformrc",
  "backup_file": "/Users/xxx/.terraformrc.backup.20261203_143052",
  "restore_commands": [
    "bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh restore --backup /Users/xxx/.terraformrc.backup.20261203_143052",
    "rm -rf /Users/xxx/.terraform.d/plugins/registry.terraform.io/aliyun/alibabacloudstack/3.18.99"
  ]
}
```

### Step 4.4: Lock file conflict advisory

Inform the user:
> Temporary provider binaries have different checksums from official releases. If `.terraform.lock.hcl` exists in your project, delete it before running `terraform init`, or the init will fail with checksum mismatch.

Provide the command:
```bash
rm -f .terraform.lock.hcl
```

### Step 4.5: Display restore commands

Store the restore commands in the session context. Present them to the user clearly:

```
To restore the official provider version later, run:
1. <restore command 1>
2. <restore command 2>
```

## Phase 5: Verification

### Step 5.1: Create temporary verification directory

```bash
VERIFY_DIR="/tmp/tf-verify-$(date +%s)"
mkdir -p "$VERIFY_DIR"
cat > "$VERIFY_DIR/main.tf" << 'EOF'
terraform {
  required_providers {
    alibabacloudstack = {
      source  = "aliyun/alibabacloudstack"
      version = "< 3.19.0"
    }
  }
}

provider "alibabacloudstack" {
  region = "cn-hangzhou"
}
EOF
```

### Step 5.2: Run init and plan to verify provider loading

```bash
cd "$VERIFY_DIR"
terraform init -no-color 2>&1
terraform plan -input=false -no-color 2>&1 || true
```

(Use `tofu init` / `tofu plan` if OpenTofu was selected in Phase 2.)

**Analyze the output:**

| Output signature | Meaning | Action |
|------------------|---------|--------|
| `Provider development overrides are in effect` | Dev binary is correctly loaded and overriding the official release | Verification passed (dev provider) |
| `Terraform has been successfully initialized` | Provider downloaded/resolved successfully | Verification passed (official provider) |
| `connection refused` / `TLS handshake timeout` / `context deadline exceeded` | Network issue | Check mirror configuration or network connectivity |
| `provider registry.terraform.io/aliyun/alibabacloudstack` not found | Provider not found in mirror/filesystem | Check mirror URL or filesystem_mirror directory structure |
| `checksum list has no SHA-256 hash` / `locked` | Lock file conflict with dev provider | Advise deleting `.terraform.lock.hcl` |
| `exec format error` / architecture mismatch | Wrong binary architecture | Rebuild for correct architecture |

### Step 5.3: Cleanup and summary

```bash
rm -rf "$VERIFY_DIR"
```

Present the final summary to the user:

```
=== ApsaraStack Terraform Environment Setup Summary ===
Tool:               terraform
Config file:        /Users/xxx/.terraformrc
Backup:             /Users/xxx/.terraformrc.backup.20261203_143052
Provider source:    network_mirror (https://mirrors.aliyun.com/terraform/)
Plugin cache dir:   /Users/xxx/.terraform.d/plugin-cache
Plugin install dir: /Users/xxx/.terraform.d/plugins
Dev provider:       3.18.99 (installed at ...)

Verification:       PASSED

Restore commands (save these):
  <command 1>
  <command 2>
```

## References

- `references/terraformrc-config-guide.md` — Complete `provider_installation` syntax, Terraform vs OpenTofu differences, provider directory hierarchy
- `references/faq.md` — Windows/macOS/Linux differences, permission fixes, lock file conflicts, architecture mismatch, rollback procedures
- `scripts/setup-terraformrc.sh` — Utility script for all configuration operations
