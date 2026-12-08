# Frequently Asked Questions

## Platform Differences

### Windows

**Config file path:**
```powershell
$env:APPDATA\terraform.rc       # Terraform
$env:APPDATA\tofu.rc            # OpenTofu
```

Find the exact path:
```powershell
$env:APPDATA
```

**Plugin directory:**
```powershell
$env:APPDATA\terraform.d\plugins
```

**Create plugin directory:**
```powershell
New-Item -ItemType Directory -Force -Path "$env:APPDATA\terraform.d\plugins"
```

**Fix permissions:**
```powershell
# Grant current user full control
$path = "$env:APPDATA\terraform.d\plugins"
$acl = Get-Acl $path
$rule = New-Object System.Security.AccessControl.FileSystemAccessRule(
    $env:USERNAME, "FullControl", "ContainerInherit,ObjectInherit", "None", "Allow"
)
$acl.SetAccessRule($rule)
Set-Acl $path $acl
```

### macOS / Linux

**Config file path:**
```bash
~/.terraformrc      # Terraform
~/.tofurc           # OpenTofu
```

**Plugin directory:**
```bash
~/.terraform.d/plugins
```

**Create plugin directory:**
```bash
mkdir -p ~/.terraform.d/plugins
```

**Fix permissions:**
```bash
# Directory not writable
chmod 755 ~/.terraform.d/plugins

# Directory owned by another user
sudo chown $USER ~/.terraform.d/plugins
```

## Common Issues

### dev_overrides and .terraform.lock.hcl conflict

**Symptom:**
```
Error: Failed to install provider
Checksum list has no SHA-256 hash for ...
```

**Cause:** The lock file caches checksums from the official release. A locally built dev binary has different checksums.

**Fix:** Delete the lock file before init:
```bash
rm -f .terraform.lock.hcl
terraform init
```

**Prevention:** When using `dev_overrides`, Terraform/OpenTofu skips checksum validation for overridden providers, but an existing lock file from previous non-dev usage still triggers the error.

### Architecture mismatch

**Symptom:**
```
Error: Incompatible provider version
exec format error
```

**Identify host architecture:**
```bash
uname -m
# x86_64  -> amd64
# arm64   -> arm64 (Apple Silicon or ARM64 Linux)
# aarch64 -> arm64
```

**Identify binary architecture:**
```bash
file /path/to/terraform-provider-alibabacloudstack
# Output examples:
# Mach-O 64-bit executable arm64     -> darwin_arm64
# Mach-O 64-bit executable x86_64    -> darwin_amd64
# ELF 64-bit LSB executable, x86-64  -> linux_amd64
# ELF 64-bit LSB executable, ARM aarch64 -> linux_arm64
```

**Rebuild for correct architecture:**
```bash
# macOS Apple Silicon
go build -o terraform-provider-alibabacloudstack

# Cross-compile for Linux AMD64
GOOS=linux GOARCH=amd64 go build -o terraform-provider-alibabacloudstack

# Cross-compile for Linux ARM64
GOOS=linux GOARCH=arm64 go build -o terraform-provider-alibabacloudstack
```

### Rollback procedure

**List available backups:**
```bash
ls -la ~/.terraformrc.backup.*
```

**Restore from a specific backup:**
```bash
# Using the setup script
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh restore \
  --backup ~/.terraformrc.backup.20261203_143052

# Or manually
cp ~/.terraformrc.backup.20261203_143052 ~/.terraformrc
```

**Clean up dev provider files:**
```bash
# Remove the installed dev version
rm -rf ~/.terraform.d/plugins/registry.terraform.io/aliyun/alibabacloudstack/3.18.99

# For OpenTofu
rm -rf ~/.terraform.d/plugins/registry.opentofu.org/aliyun/alibabacloudstack/3.18.99
```

### Coexisting with other providers

The setup script merges at **list level**: it removes the `alibabacloudstack` entry from each `include`/`exclude` list inside `provider_installation`, then writes its own blocks. Indented blocks (leading spaces or tabs) are handled the same way.

**What happens to an existing block:**

| Existing block | Result |
|---|---|
| `include`/`exclude` covers `hashicorp/*` and `alibabacloudstack` | Kept, with only `alibabacloudstack` removed |
| `include`/`exclude` covers `alibabacloudstack` only | Removed entirely, so no list-less mirror is left behind |
| `direct { exclude = [...] }` | Folded into the single generated `direct` block |
| `direct` using `include` | Left untouched (turning an include into an exclude would invert its meaning) |

Running `generate` or `install-dev` repeatedly does not grow the config.

**Never modified:**
- Blocks for other providers
- User comments outside `provider_installation`
- Custom settings in the config file

### Custom mirror URL

The public Alibaba Cloud mirror is the default. For a self-hosted mirror tree:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh generate \
  --source network_mirror \
  --mirror-url "https://tfmirror.internal.example.com/terraform/"
```

`install-dev` and `generate` reuse the `url`/`path` of the `alibabacloudstack` block they replace, so an existing internal mirror is not rewritten to the public one.

### `init` fails with "could not retrieve authentication checksums"

The ApsaraStack provider is published without registry GPG keys, so both engines verify it against `terraform-provider-alibabacloudstack_<ver>_SHA256SUMS` on GitHub releases. A `direct` install therefore needs `github.com` even when the registry itself answers:

```
Error while installing aliyun/alibabacloudstack v3.18.0: could not query provider registry for
registry.opentofu.org/aliyun/alibabacloudstack: failed to retrieve authentication checksums for provider:
request failed after 2 attempts: Get "https://github.com/aliyun/...": context deadline exceeded
```

Switch to `network_mirror` with Terraform, or to a populated `filesystem_mirror`, which skips that fetch.

### `generate` reports provider_source "none"

An existing block already resolves the provider through a wildcard, for example:

```hcl
network_mirror {
  url     = "https://mirror.internal.example.com/terraform/"
  include = ["registry.terraform.io/aliyun/*"]
}
```

The script leaves that block and its paired `direct` alone rather than adding a duplicate with a narrower pattern. Nothing is wrong; report the `note` field to the user.

### Missing paths reported as warnings

If the user's config already references a `filesystem_mirror` path or `plugin_cache_dir` that does not exist, the write still succeeds and the JSON carries:

```json
{"status":"success","warnings":["Missing paths in existing configuration: /srv/user-mirror "]}
```

Relay that to the user: `init` will fail on those paths later, and only they know whether the directory should be created or the config line removed.

### Auto-creating plugin directories

`validate-plugin-dir` creates the directory when it is missing:

```bash
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh validate-plugin-dir \
  --dir "$HOME/.terraform.d/plugins" \
  --create-if-missing
```

### Read-only config file

If the config file is read-only, `generate` and `install-dev` return a JSON error instead of crashing:

```json
{"status":"error","error":"Failed to write config file: /path/to/.terraformrc"}
```

Fix the permissions before retrying:
```bash
chmod 644 ~/.terraformrc
```

### Provider not found in filesystem_mirror

**Symptom:**
```
Error: Failed to query available provider packages
Could not retrieve the list of available versions for provider ...
```

**Checklist:**
1. Directory hierarchy matches the standard structure (see `terraformrc-config-guide.md` section 5)
2. Filename is exactly `terraform-provider-alibabacloudstack_v<version>` (no extra suffixes)
3. `include` in `filesystem_mirror` uses the correct hostname (`registry.terraform.io` vs `registry.opentofu.org`)
4. The `exclude` in `direct` covers the same provider address

**Debug command:**
```bash
# List all provider binaries found in the mirror
find ~/.terraform.d/plugins -name "terraform-provider-alibabacloudstack*" -type f
```

### Network mirror not working

**Check mirror accessibility:**
```bash
curl -I https://mirrors.aliyun.com/terraform/
```

**Verify config syntax:**
- `url` must end with trailing slash: `https://mirrors.aliyun.com/terraform/` (correct)
- `include` must use full provider address: `registry.terraform.io/aliyun/alibabacloudstack` (correct)
- Do not use short form like `aliyun/alibabacloudstack` in `include`/`exclude`

### Multiple backups accumulating

Backups are automatically created before every write operation. There is no automatic cleanup. To manage disk space:

```bash
# Keep only the 10 most recent backups
ls -t ~/.terraformrc.backup.* | tail -n +11 | xargs rm -f
```
