# Terraform/OpenTofu Configuration Reference for ApsaraStack

Complete reference for `provider_installation` configuration, plugin cache, and provider directory hierarchy.

## 1. Configuration File Locations

| Tool | macOS / Linux | Windows | Custom via env var |
|------|---------------|---------|-------------------|
| Terraform | `~/.terraformrc` | `%APPDATA%/terraform.rc` | `TF_CLI_CONFIG_FILE` |
| OpenTofu | `~/.tofurc` | `%APPDATA%/tofu.rc` | `TF_CLI_CONFIG_FILE` |

Custom env var path can be any file; Terraform/OpenTofu does not enforce a specific extension.

## 2. Registry Hostname Differences

| Tool | Official registry hostname |
|------|---------------------------|
| Terraform | `registry.terraform.io` |
| OpenTofu | `registry.opentofu.org` |

Use the hostname matching your tool for `dev_overrides` keys and `filesystem_mirror` directory trees.

`network_mirror` is the exception: the `include` pattern must name the hostname the mirror actually stores, and a request hostname the tool does not use never matches. `https://mirrors.aliyun.com/terraform/` mirrors only the `registry.terraform.io` tree, so OpenTofu (which resolves `aliyun/alibabacloudstack` as `registry.opentofu.org/...`) can never hit it. Measured: `tofu init` with either `include` variant reports `provider registry.opentofu.org/aliyun/alibabacloudstack was not found in any of the search locations`, while `terraform init` installs `v3.18.0 (verified checksum)`. For OpenTofu, choose `direct` or `filesystem_mirror`.

## 3. provider_installation Block

The `provider_installation` block controls where Terraform/OpenTofu finds provider plugins. Methods are evaluated in order; the first matching method wins.

### 3.1 network_mirror

Fetches providers from a mirror server instead of the official registry.

```hcl
provider_installation {
  network_mirror {
    url     = "https://mirrors.aliyun.com/terraform/"
    include = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
  direct {
    exclude = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
}
```

OpenTofu cannot use this mirror. Point it at the official registry, or at a local mirror tree:

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/mnt/terraform-plugins"
    include = ["registry.opentofu.org/aliyun/alibabacloudstack"]
  }
  direct {
    exclude = ["registry.opentofu.org/aliyun/alibabacloudstack"]
  }
}
```

**Fields:**
- `url` (required): Base URL of the mirror
- `include` (optional): List of provider source addresses to route through this mirror
- `exclude` (optional): List of provider source addresses to exclude from this mirror

Entries are glob patterns. `registry.terraform.io/aliyun/*` already covers `alibabacloudstack`, so a config that has such a block needs no additional mirror entry; the setup script detects this and adds nothing. A directory name containing `alibabacloudstack` is not a selector — only `include`/`exclude` entries are read.

OpenTofu cannot use a mirror whose tree is keyed to another hostname. Measured against `https://mirrors.aliyun.com/terraform/`:

```
tofu init     → provider registry.opentofu.org/aliyun/alibabacloudstack
                was not found in any of the search locations
terraform init → Installed aliyun/alibabacloudstack v3.18.0 (verified checksum)
```

### 3.2 filesystem_mirror

Installs providers from a local directory with standard hierarchy. Used in air-gapped environments.

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/Users/xxx/.terraform.d/plugins"
    include = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
  direct {
    exclude = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
}
```

**Fields:**
- `path` (required): Absolute path to the plugin directory root
- `include` / `exclude`: Same semantics as `network_mirror`

### 3.3 direct

Installs providers directly from the official registry (default behavior).

```hcl
provider_installation {
  direct {}
}
```

When combined with other methods, use `exclude` to prevent direct installation of specific providers:

```hcl
direct {
  exclude = ["registry.terraform.io/aliyun/alibabacloudstack"]
}
```

### 3.4 dev_overrides

**For development only.** Overrides a specific provider with a local binary, bypassing version constraints and lock files.

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/aliyun/alibabacloudstack" = "/Users/xxx/dev-provider"
  }
  direct {}
}
```

**Critical behavior:**
- `dev_overrides` is evaluated **before** all other methods
- The directory path must contain the provider binary directly (Terraform/OpenTofu does not search subdirectories for `dev_overrides`)
- Version constraints in `required_providers` are **ignored** for dev-overridden providers
- `.terraform.lock.hcl` checksums are **ignored** for dev-overridden providers
- `terraform init` still creates/updates the lock file but skips checksum validation for overridden providers

**Priority order:**
```
dev_overrides > network_mirror > filesystem_mirror > direct
```

## 4. plugin_cache_dir (Global Download Cache)

Top-level setting that caches provider downloads across projects.

```hcl
plugin_cache_dir = "/Users/xxx/.terraform.d/plugin-cache"
```

**Behavior:**
- Every `terraform init` copies downloaded providers into this directory
- Subsequent `init` in other projects reuses cached files instead of re-downloading
- Does **not** affect provider source resolution (unlike `filesystem_mirror`)
- Can be set via `TF_PLUGIN_CACHE_DIR` environment variable (overrides config file)

**Difference from filesystem_mirror:**

| Aspect | plugin_cache_dir | filesystem_mirror |
|--------|-----------------|-------------------|
| Purpose | Speed up repeated downloads | Source providers in air-gapped networks |
| Init behavior | Cache after download | Primary source, no network needed |
| Directory hierarchy | Flat (internal) | Standard hostname/namespace/name/version/arch |
| Required for operation | No | Yes (if no network) |

Both can be configured simultaneously.

## 5. Provider Directory Hierarchy

Standard structure for `filesystem_mirror` and manual plugin installation:

```
<plugin_dir>/
└── <hostname>/
    └── <namespace>/
        └── <provider_name>/
            └── <version>/
                └── <os_arch>/
                    └── terraform-provider-<name>_v<version>
```

**Example (Terraform, macOS ARM64):**

```
~/.terraform.d/plugins/
└── registry.terraform.io/
    └── aliyun/
        └── alibabacloudstack/
            └── 3.18.33/
                └── darwin_arm64/
                    └── terraform-provider-alibabacloudstack_v3.18.33
```

**Example (OpenTofu, Linux AMD64):**

```
~/.terraform.d/plugins/
└── registry.opentofu.org/
    └── aliyun/
        └── alibabacloudstack/
            └── 3.18.33/
                └── linux_amd64/
                    └── terraform-provider-alibabacloudstack_v3.18.33
```

**OS_ARCH values:**
- `darwin_amd64` — macOS Intel
- `darwin_arm64` — macOS Apple Silicon
- `linux_amd64` — Linux x86_64
- `linux_arm64` — Linux ARM64
- `windows_amd64` — Windows x86_64

## 6. Complete Configuration Example

Terraform with Alibaba Cloud mirror, plugin cache, and dev override:

```hcl
plugin_cache_dir = "/Users/xxx/.terraform.d/plugin-cache"

provider_installation {
  dev_overrides {
    "registry.terraform.io/aliyun/alibabacloudstack" = "/Users/xxx/.terraform.d/plugins/registry.terraform.io/aliyun/alibabacloudstack/3.18.99/darwin_arm64"
  }

  network_mirror {
    url     = "https://mirrors.aliyun.com/terraform/"
    include = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }

  direct {
    exclude = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
}
```

OpenTofu equivalent:

```hcl
plugin_cache_dir = "/Users/xxx/.terraform.d/plugin-cache"

provider_installation {
  dev_overrides {
    "registry.opentofu.org/aliyun/alibabacloudstack" = "/Users/xxx/.terraform.d/plugins/registry.opentofu.org/aliyun/alibabacloudstack/3.18.99/darwin_arm64"
  }

  network_mirror {
    url     = "https://mirrors.aliyun.com/terraform/"
    include = ["registry.opentofu.org/aliyun/alibabacloudstack"]
  }

  direct {
    exclude = ["registry.opentofu.org/aliyun/alibabacloudstack"]
  }
}
```
