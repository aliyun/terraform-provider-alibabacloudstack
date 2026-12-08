#!/usr/bin/env bash
set -euo pipefail

# ApsaraStack Terraform Environment Setup Script
# Usage: setup-terraformrc.sh <command> [options]
#
# Commands:
#   detect            Detect environment and output JSON summary
#   generate          Generate/update terraformrc config
#   validate-plugin-dir  Validate plugin directory
#   check-mirror      Check filesystem mirror for provider files
#   verify-binary     Verify provider binary architecture and format
#   install-dev       Install dev provider binary and update config
#   restore           Restore config from backup

# ---------------------------------------------------------------------------
# Utility functions
# ---------------------------------------------------------------------------

json_escape() {
  local str="$1"
  str="${str//\\/\\\\}"
  str="${str//\"/\\\"}"
  str="${str//$'\n'/\\n}"
  str="${str//$'\r'/}"
  str="${str//$'\t'/\\t}"
  printf '%s' "$str"
}

detect_os() {
  case "$(uname -s)" in
    Darwin*) echo "darwin" ;;
    Linux*)  echo "linux" ;;
    CYGWIN*|MINGW*|MSYS*) echo "windows" ;;
    *)       echo "unknown" ;;
  esac
}

get_config_file() {
  local tool="${1:-terraform}"
  if [[ -n "${TF_CLI_CONFIG_FILE:-}" ]]; then
    echo "$TF_CLI_CONFIG_FILE"
    return
  fi
  local os
  os=$(detect_os)
  if [[ "$os" == "windows" ]]; then
    if [[ "$tool" == "tofu" ]]; then
      echo "${APPDATA:-$HOME/AppData/Roaming}/tofu.rc"
    else
      echo "${APPDATA:-$HOME/AppData/Roaming}/terraform.rc"
    fi
  else
    if [[ "$tool" == "tofu" ]]; then
      echo "$HOME/.tofurc"
    else
      echo "$HOME/.terraformrc"
    fi
  fi
}

get_default_plugin_dir() {
  local os
  os=$(detect_os)
  if [[ "$os" == "windows" ]]; then
    echo "${APPDATA:-$HOME/AppData/Roaming}/terraform.d/plugins"
  else
    echo "$HOME/.terraform.d/plugins"
  fi
}

get_registry_hostname() {
  local tool="${1:-terraform}"
  if [[ "$tool" == "tofu" ]]; then
    echo "registry.opentofu.org"
  else
    echo "registry.terraform.io"
  fi
}

get_os_arch() {
  local os arch
  os=$(detect_os)
  arch=$(uname -m)
  case "$arch" in
    x86_64)  arch="amd64" ;;
    aarch64) arch="arm64" ;;
    arm64)   arch="arm64" ;;
  esac
  echo "${os}_${arch}"
}

# Extract just the provider_installation block from a config file.
# Returns empty if not found.
extract_provider_installation() {
  local file="$1"
  if [[ ! -f "$file" ]]; then
    return
  fi
  awk '
    /^[[:space:]]*provider_installation[[:space:]]*\{/ { in_block=1; depth=1; next }
    in_block {
      for (i=1; i<=NF; i++) {
        if ($i ~ /\{/) depth++
        if ($i ~ /\}/) depth--
      }
      if (depth <= 0) { in_block=0; next }
      print
    }
  ' "$file"
}

# Remove the provider_installation block from config content.
remove_provider_installation() {
  awk '
    /^[[:space:]]*provider_installation[[:space:]]*\{/ { in_block=1; depth=1; next }
    in_block {
      for (i=1; i<=NF; i++) {
        if ($i ~ /\{/) depth++
        if ($i ~ /\}/) depth--
      }
      if (depth <= 0) { in_block=0; next }
      next
    }
    { print }
  '
}

# Backup config file before modification.
backup_config() {
  local config_file="$1"
  if [[ ! -f "$config_file" ]]; then
    echo ""
    return
  fi
  local backup_file="${config_file}.backup.$(date +%Y%m%d_%H%M%S)"
  cp "$config_file" "$backup_file"
  echo "$backup_file"
}

# POSIX awk program that reports each install-method block resolving the
# ApsaraStack provider, one TSV row per block:
#   kind <TAB> covered <TAB> exact <TAB> url <TAB> path
# covered means some include/exclude entry resolves the provider, including
# wildcards such as registry.terraform.io/aliyun/*; exact means an entry names the
# provider outright. url and path are read from the block itself. Only list text is
# examined, so a mirror directory whose name merely contains alibabacloudstack is
# not mistaken for a provider selector.
AWK_SCAN_BLOCKS='
BEGIN {
  A1 = "registry.terraform.io/aliyun/alibabacloudstack"
  A2 = "registry.opentofu.org/aliyun/alibabacloudstack"
  in_block = 0
  depth = 0
  buf = ""
  kind = ""
  covered = 0
  exact = 0
}

function toregex(pat,   re) {
  re = pat
  gsub(/[\\.[+?(){}|^$]/, "\\\\&", re)
  gsub(/\*/, ".*", re)
  return "^" re "$"
}

function entry_covers(e,   re) {
  gsub(/"/, "", e)
  gsub(/^[ \t]+/, "", e)
  gsub(/[ \t]+$/, "", e)
  if (e == "") return 0
  re = toregex(e)
  if (A1 ~ re) return 1
  if (A2 ~ re) return 1
  return 0
}

function value(block, key,   v) {
  if (match(block, key "[ \t]*=[ \t]*\"[^\"]*\"")) {
    v = substr(block, RSTART, RLENGTH)
    sub(/^[a-z]+[ \t]*=[ \t]*"/, "", v)
    sub(/"$/, "", v)
    return v
  }
  return ""
}

function flush(   rest, listtxt, e) {
  if (!in_block) return
  rest = buf
  while (match(rest, /(include|exclude)[ \t]*=[ \t]*\[[^]]*\]/)) {
    listtxt = substr(rest, RSTART, RLENGTH)
    rest = substr(rest, RSTART + RLENGTH)
    while (match(listtxt, /"[^"]*"/)) {
      e = substr(listtxt, RSTART, RLENGTH)
      listtxt = substr(listtxt, RSTART + RLENGTH)
      if (entry_covers(e)) covered = 1
      if (e == "\"" A1 "\"" || e == "\"" A2 "\"") exact = 1
    }
  }
  if (covered) printf "%s\t%d\t%d\t%s\t%s\n", kind, covered, exact, value(buf, "url"), value(buf, "path")
  in_block = 0
  buf = ""
  kind = ""
  covered = 0
  exact = 0
}

function scan(   i, c) {
  for (i = 1; i <= length($0); i++) {
    c = substr($0, i, 1)
    if (c == "{") depth++
    if (c == "}") depth--
  }
}

function begin_block(t) {
  flush()
  in_block = 1
  kind = t
  buf = $0
  depth = 0
  scan()
  if (depth <= 0) flush()
}

/^[ \t]*network_mirror[ \t]*\{/ { begin_block("network_mirror"); next }
/^[ \t]*filesystem_mirror[ \t]*\{/ { begin_block("filesystem_mirror"); next }
/^[ \t]*direct[ \t]*\{/ { begin_block("direct"); next }
in_block { buf = buf "\n" $0; scan(); if (depth <= 0) flush(); next }
END { flush() }
'

# Input: provider_installation inner content. Output: TSV rows, see AWK_SCAN_BLOCKS.
scan_install_blocks() {
  awk "$AWK_SCAN_BLOCKS"
}

# Report how the provider is currently installed: a line "kind<TAB>url-or-path",
# where kind is network_mirror, filesystem_mirror, direct or none, plus the covered
# mode "exact" or "glob". Prints "direct<TAB><TAB>none" when nothing matches.
apsara_install_mode() {
  local records kind value mode
  records=$(printf '%s\n' "$1" | scan_install_blocks)
  if [[ -z "$records" ]]; then
    printf 'direct\t\tnone\n'
    return 0
  fi
  kind=$(printf '%s\n' "$records" | awk -F'\t' '$1!="direct" && $3==1 {print $1; exit}')
  mode=exact
  if [[ -z "$kind" ]]; then
    kind=$(printf '%s\n' "$records" | awk -F'\t' '$1!="direct" {print $1; exit}')
    mode=glob
  fi
  if [[ -z "$kind" ]]; then
    printf 'direct\t\tnone\n'
    return 0
  fi
  if [[ "$kind" = network_mirror ]]; then
    value=$(printf '%s\n' "$records" | awk -F'\t' -v k="$kind" '$1==k {print $4; exit}')
  else
    value=$(printf '%s\n' "$records" | awk -F'\t' -v k="$kind" '$1==k {print $5; exit}')
  fi
  printf '%s\t%s\t%s\n' "$kind" "$value" "$mode"
}

# Generate provider_installation block.
generate_provider_installation() {
  local source="$1"
  local hostname="$2"
  local plugin_dir="${3:-}"
  local dev_override_dir="${4:-}"
  local mirror_url="${5:-}"
  local extra_excludes="${6:-}"

  local provider_addr="${hostname}/aliyun/alibabacloudstack"
  local mirror_addr="registry.terraform.io/aliyun/alibabacloudstack"
  local other_addr="registry.opentofu.org/aliyun/alibabacloudstack"
  local default_url="https://mirrors.aliyun.com/terraform/"
  local url="${mirror_url:-$default_url}"

  local exclude_list="\"${provider_addr}\""
  if [[ "$provider_addr" != "$mirror_addr" ]]; then
    exclude_list="${exclude_list}, \"${mirror_addr}\""
  fi
  if [[ "$provider_addr" != "$other_addr" ]]; then
    exclude_list="${exclude_list}, \"${other_addr}\""
  fi
  if [[ -n "$extra_excludes" ]]; then
    exclude_list="${exclude_list}, ${extra_excludes}"
  fi

  cat <<EOF
provider_installation {
EOF

  if [[ -n "$dev_override_dir" ]]; then
    cat <<EOF
  dev_overrides {
    "${provider_addr}" = "${dev_override_dir}"
  }
EOF
  fi

  case "$source" in
    network_mirror)
      cat <<EOF
  network_mirror {
    url     = "${url}"
    include = ["${mirror_addr}"]
  }
  direct {
    exclude = [${exclude_list}]
  }
EOF
      ;;
    filesystem_mirror)
      local mirror_path="${plugin_dir:-$(get_default_plugin_dir)}"
      cat <<EOF
  filesystem_mirror {
    path    = "${mirror_path}"
    include = ["${provider_addr}"]
  }
  direct {
    exclude = [${exclude_list}]
  }
EOF
      ;;
    direct)
      if [[ -n "$extra_excludes" ]]; then
        cat <<EOF
  direct {
    exclude = [${extra_excludes}]
  }
EOF
      else
        cat <<EOF
  direct {}
EOF
      fi
      ;;
    none)
      if [[ -n "$extra_excludes" ]]; then
        cat <<EOF
  direct {
    exclude = [${extra_excludes}]
  }
EOF
      fi
      ;;
  esac

  cat <<EOF
}
EOF
}

# Trim alibabacloudstack entries from a single install-method block.
# Input: block content (with wrapping braces)
# Output: trimmed block, or nothing when no include/exclude list survives -
# a method without a list matches every provider and would hijack other installs.
# A broad pattern such as registry.terraform.io/aliyun/* stays put because dropping
# it would widen or change the user's scope for unrelated providers.
trim_apsara_from_block() {
  local block="$1"

  APSARA_EXACT="registry.terraform.io/aliyun/alibabacloudstack
registry.opentofu.org/aliyun/alibabacloudstack" \
  export APSARA_EXACT
  printf '%s\n' "$block" | perl -0777 -ne '
    my %drop = map { $_ => 1 } split /\n/, $ENV{APSARA_EXACT};
    my $t = $_;
    $t =~ s{\[([^\]]*)\]}{
      my @keep;
      for my $e (split /,/, $1) {
        $e =~ s/^\s+|\s+$//g;
        next unless $e =~ /^"[^"]+"$/;
        (my $bare = $e) =~ s/^"|"$//g;
        next if $drop{$bare};
        push @keep, $e;
      }
      scalar(@keep) ? "[" . join(", ", @keep) . "]" : "[]";
    }ge;
    print $t if $t =~ /(include|exclude)\s*=\s*\[[^\]]+\]/;
  '
}

# Remove every direct block from provider_installation inner content.
strip_direct_blocks() {
  awk '
    function scan(   i, c) {
      for (i = 1; i <= length($0); i++) {
        c = substr($0, i, 1)
        if (c == "{") depth++
        if (c == "}") depth--
      }
    }
    /^[[:space:]]*direct[[:space:]]*\{/ { in_block = 1; depth = 0; scan(); if (depth <= 0) in_block = 0; next }
    in_block { scan(); if (depth <= 0) in_block = 0; next }
    { print }
  '
}

# List the quoted entries used by existing direct blocks, one per line.
# Bare blocks print BARE, blocks using include print KEEP (their lists cannot be
# rewritten as exclusions without inverting their meaning).
collect_direct_entries() {
  awk '
    function scan(   i, c) {
      for (i = 1; i <= length($0); i++) {
        c = substr($0, i, 1)
        if (c == "{") depth++
        if (c == "}") depth--
      }
    }
    function flush(   line, rest, tok) {
      if (!in_block) return
      if (buf ~ /include[[:space:]]*=/) print "KEEP"
      else if (buf !~ /exclude[[:space:]]*=[[:space:]]*\[[^\]]+\]/) print "BARE"
      else {
        line = buf
        while (match(line, /"[^"]*"/)) {
          tok = substr(line, RSTART, RLENGTH)
          print tok
          line = substr(line, RSTART + RLENGTH)
        }
      }
      in_block = 0
      buf = ""
    }
    /^[[:space:]]*direct[[:space:]]*\{/ {
      flush()
      in_block = 1
      buf = $0
      depth = 0
      scan()
      if (depth <= 0) flush()
      next
    }
    in_block {
      buf = buf "\n" $0
      scan()
      if (depth <= 0) flush()
      next
    }
    END { flush() }
  '
}

# Union of the exclusions already present in user direct blocks, formatted for
# direct.exclude. Empty output means the user blocks must be left untouched.
old_direct_excludes() {
  local report entries
  report=$(printf '%s\n' "$1" | collect_direct_entries)
  if [[ "$report" == *"KEEP"* ]]; then
    return 0
  fi
  entries=$(printf '%s\n' "$report" | grep '^"' | grep -v 'aliyun/alibabacloudstack' || true)
  if [[ -n "$entries" ]]; then
    printf '%s' "$entries" | paste -sd',' - | sed 's/,/, /g'
  fi
  return 0
}

# Trim apsara entries from provider_installation inner content.
# Trim apsara entries from provider_installation inner content.
# Operates on inner content (lines between provider_installation { and }).
trim_apsara_from_pi_content() {
  local content="$1"

  local in_block=0
  local block_lines=""
  local depth=0

  while IFS= read -r line; do
    if [[ "$line" =~ ^[[:space:]]*(network_mirror|filesystem_mirror|direct)[[:space:]]*\{ ]]; then
      # Flush any previous non-block content
      if [[ -n "$block_lines" && "$in_block" == 0 ]]; then
        echo "$block_lines"
        block_lines=""
      fi

      in_block=1
      block_lines="$line"
      depth=0
      for ((i=0; i<${#line}; i++)); do
        local c="${line:$i:1}"
        if [[ "$c" == "{" ]]; then ((depth++)); fi
        if [[ "$c" == "}" ]]; then ((depth--)); fi
      done
      if [[ "$depth" -le 0 ]]; then
        in_block=0
        if [[ "$block_lines" != *"alibabacloudstack"* ]]; then
          echo "$block_lines"
        else
          local trimmed
          trimmed=$(trim_apsara_from_block "$block_lines")
          if [[ -n "$trimmed" ]]; then
            echo "$trimmed"
          fi
        fi
        block_lines=""
      fi
      continue
    fi

    if [[ "$in_block" == 1 ]]; then
      block_lines+=$'\n'"$line"
      for ((i=0; i<${#line}; i++)); do
        local c="${line:$i:1}"
        if [[ "$c" == "{" ]]; then ((depth++)); fi
        if [[ "$c" == "}" ]]; then ((depth--)); fi
      done
      if [[ "$depth" -le 0 ]]; then
        in_block=0
        if [[ "$block_lines" != *"alibabacloudstack"* ]]; then
          echo "$block_lines"
        else
          local trimmed
          trimmed=$(trim_apsara_from_block "$block_lines")
          if [[ -n "$trimmed" ]]; then
            echo "$trimmed"
          fi
        fi
        block_lines=""
      fi
      continue
    fi

    # Not in any block
    echo "$line"
  done <<< "$content"
}

# Remove old direct blocks only when they are safe to fold into the generated one.
strip_mergeable_direct_blocks() {
  local content
  content=$(cat)
  if [[ -n "$(printf '%s\n' "$content" | collect_direct_entries | grep '^KEEP$' || true)" ]]; then
    printf '%s\n' "$content"
  else
    printf '%s\n' "$content" | strip_direct_blocks
  fi
}

# Extract dev_overrides block from provider_installation inner content.
extract_dev_overrides() {
  awk '
    /^[[:space:]]*dev_overrides[[:space:]]*\{/ {
      in_block=1; depth=0
      for (i=1; i<=length($0); i++) {
        c=substr($0,i,1)
        if (c=="{") depth++
        if (c=="}") depth--
      }
      print
      if (depth<=0) { in_block=0; next }
      next
    }
    in_block {
      for (i=1; i<=length($0); i++) {
        c=substr($0,i,1)
        if (c=="{") depth++
        if (c=="}") depth--
      }
      print
      if (depth<=0) in_block=0
      next
    }
  '
}

# Remove dev_overrides block from provider_installation inner content.
strip_dev_overrides() {
  awk '
    /^[[:space:]]*dev_overrides[[:space:]]*\{/ { skip=1; depth=1; next }
    skip {
      for (i=1; i<=length($0); i++) {
        c=substr($0,i,1)
        if (c=="{") depth++
        if (c=="}") depth--
      }
      if (depth<=0) skip=0
      next
    }
    { print }
  '
}

# Merge new config with existing file content.
# Preserves non-alibabacloudstack provider_installation blocks and other settings.
# Output order within provider_installation: dev_overrides > new methods > old blocks
merge_config() {
  local existing_file="$1"
  local new_plugin_cache="$2"
  local new_provider_installation="$3"

  local old_plugin_cache=""
  local old_pi_content=""
  local other_content=""

  if [[ -f "$existing_file" ]]; then
    # Extract old plugin_cache_dir
    old_plugin_cache=$(grep '^[[:space:]]*plugin_cache_dir[[:space:]]*=' "$existing_file" 2>/dev/null | sed 's/.*= *"\(.*\)".*/\1/' || true)

    # Extract existing provider_installation inner content
    old_pi_content=$(extract_provider_installation "$existing_file")

    # Remove provider_installation block and plugin_cache_dir line to get other content
    other_content=$(remove_provider_installation < "$existing_file" | grep -v '^[[:space:]]*plugin_cache_dir[[:space:]]*=' || true)
  fi

  # Determine final plugin_cache_dir (new value takes precedence)
  local final_plugin_cache="$new_plugin_cache"
  if [[ -z "$final_plugin_cache" && -n "$old_plugin_cache" ]]; then
    final_plugin_cache="$old_plugin_cache"
  fi

  # Extract new inner content (without wrapping provider_installation { ... })
  local new_pi_inner
  new_pi_inner=$(echo "$new_provider_installation" | tail -n +2 | sed '$d')

  # Extract dev_overrides from new config
  local new_dev_overrides=""
  if [[ -n "$new_pi_inner" ]]; then
    new_dev_overrides=$(echo "$new_pi_inner" | extract_dev_overrides)
  fi

  # Extract dev_overrides from old config (preserve if new doesn't have it)
  local old_dev_overrides=""
  if [[ -n "$old_pi_content" && -z "$new_dev_overrides" ]]; then
    old_dev_overrides=$(echo "$old_pi_content" | extract_dev_overrides)
  fi

  # Extract new install methods (excluding dev_overrides)
  local new_install_methods=""
  if [[ -n "$new_pi_inner" ]]; then
    new_install_methods=$(echo "$new_pi_inner" | strip_dev_overrides)
  fi

  # N-1: Trim apsara entries from old install methods (list-level trimming)
  local filtered_old=""
  if [[ -n "$old_pi_content" ]]; then
    filtered_old=$(trim_apsara_from_pi_content "$old_pi_content" | strip_dev_overrides | strip_mergeable_direct_blocks)
  fi

  # Build merged provider_installation block
  local merged_pi="provider_installation {"

  # 1. dev_overrides (must be first per Terraform spec)
  local final_dev_overrides="$new_dev_overrides"
  if [[ -z "$final_dev_overrides" ]]; then
    final_dev_overrides="$old_dev_overrides"
  fi
  if [[ -n "$final_dev_overrides" ]]; then
    merged_pi+=$'\n'"$final_dev_overrides"
  fi

  # 2. New apsara install methods (placed before old blocks to avoid catch-all shadowing)
  if [[ -n "$new_install_methods" ]]; then
    merged_pi+=$'\n'"$new_install_methods"
  fi

  # 3. Old non-apsara blocks
  if [[ -n "$filtered_old" ]]; then
    merged_pi+=$'\n'"$filtered_old"
  fi

  merged_pi+=$'\n'"}"

  # Output merged content
  if [[ -n "$final_plugin_cache" ]]; then
    echo "plugin_cache_dir = \"${final_plugin_cache}\""
    echo ""
  fi

  if [[ -n "$other_content" ]]; then
    echo "$other_content"
    echo ""
  fi

  echo "$merged_pi"
}

# ---------------------------------------------------------------------------
# Command: detect
# ---------------------------------------------------------------------------

cmd_detect() {
  local os terraform_version tofu_version config_file config_exists
  local plugin_dir plugin_dir_exists tf_cli_config tf_plugin_cache

  os=$(detect_os)

  terraform_version="null"
  if command -v terraform &>/dev/null; then
    local v
    v=$(terraform version -json 2>/dev/null | sed -n 's/.*"terraform_version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' || true)
    if [[ -n "$v" ]]; then
      terraform_version="{\"installed\":true,\"version\":\"$v\"}"
    else
      terraform_version="{\"installed\":true,\"version\":\"unknown\"}"
    fi
  else
    terraform_version="{\"installed\":false}"
  fi

  tofu_version="null"
  if command -v tofu &>/dev/null; then
    local v
    v=$(tofu version -json 2>/dev/null | sed -n 's/.*"terraform_version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' || true)
    if [[ -n "$v" ]]; then
      tofu_version="{\"installed\":true,\"version\":\"$v\"}"
    else
      tofu_version="{\"installed\":true,\"version\":\"unknown\"}"
    fi
  else
    tofu_version="{\"installed\":false}"
  fi

  # Prefer terraform config; fallback to tofu config if terraform is not installed
  local detect_tool="terraform"
  if ! command -v terraform &>/dev/null && command -v tofu &>/dev/null; then
    detect_tool="tofu"
  fi
  config_file=$(get_config_file "$detect_tool")
  config_exists="false"
  if [[ -f "$config_file" ]]; then
    config_exists="true"
  fi

  plugin_dir=$(get_default_plugin_dir)
  plugin_dir_exists="false"
  if [[ -d "$plugin_dir" ]]; then
    plugin_dir_exists="true"
  fi

  tf_cli_config="null"
  if [[ -n "${TF_CLI_CONFIG_FILE:-}" ]]; then
    tf_cli_config="\"$(json_escape "$TF_CLI_CONFIG_FILE")\""
  fi

  tf_plugin_cache="null"
  if [[ -n "${TF_PLUGIN_CACHE_DIR:-}" ]]; then
    tf_plugin_cache="\"$(json_escape "$TF_PLUGIN_CACHE_DIR")\""
  fi

  cat <<EOF
{
  "os": "$(json_escape "$os")",
  "terraform": $terraform_version,
  "tofu": $tofu_version,
  "config_file": "$(json_escape "$config_file")",
  "config_exists": $config_exists,
  "plugin_dir": "$(json_escape "$plugin_dir")",
  "plugin_dir_exists": $plugin_dir_exists,
  "env_vars": {
    "TF_CLI_CONFIG_FILE": $tf_cli_config,
    "TF_PLUGIN_CACHE_DIR": $tf_plugin_cache
  }
}
EOF
}

# ---------------------------------------------------------------------------
# Command: generate
# ---------------------------------------------------------------------------

cmd_generate() {
  local tool="terraform"
  local source="direct"
  local plugin_cache_dir=""
  local filesystem_mirror_path=""
  local dev_override_dir=""
  local mirror_url=""
  local dry_run="false"
  local config_file=""
  local note_message=""

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --tool) tool="$2"; shift 2 ;;
      --source) source="$2"; shift 2 ;;
      --plugin-cache-dir) plugin_cache_dir="$2"; shift 2 ;;
      --filesystem-mirror-path) filesystem_mirror_path="$2"; shift 2 ;;
      --mirror-url) mirror_url="$2"; shift 2 ;;
      --dev-override-dir) dev_override_dir="$2"; shift 2 ;;
      --dry-run) dry_run="true"; shift ;;
      --config-file) config_file="$2"; shift 2 ;;
      *) shift ;;
    esac
  done

  if [[ -z "$config_file" ]]; then
    config_file=$(get_config_file "$tool")
  fi

  local hostname
  hostname=$(get_registry_hostname "$tool")

  if [[ "$tool" == "tofu" && "$source" == "network_mirror" ]]; then
    cat <<EOF
{"status":"error","error":"OpenTofu resolves aliyun/alibabacloudstack as registry.opentofu.org, but https://mirrors.aliyun.com/terraform/ only mirrors the registry.terraform.io tree. Use --source direct or --source filesystem_mirror with --tool tofu."}
EOF
    exit 1
  fi

  local old_pi=""
  if [[ -f "$config_file" ]]; then
    old_pi=$(extract_provider_installation "$config_file")
  fi
  local covered_mode=""
  local effective_source="$source"
  if [[ -n "$old_pi" ]]; then
    local mode_line mode_kind mode_value
    mode_line=$(apsara_install_mode "$old_pi")
    mode_kind=$(printf '%s' "$mode_line" | cut -f1)
    mode_value=$(printf '%s' "$mode_line" | cut -f2)
    covered_mode=$(printf '%s' "$mode_line" | cut -f3)
    if [[ "$mode_kind" = network_mirror && -z "$mirror_url" ]]; then
      mirror_url="$mode_value"
    fi
    if [[ "$mode_kind" = filesystem_mirror && -z "$filesystem_mirror_path" ]]; then
      filesystem_mirror_path="$mode_value"
    fi
    if [[ "$covered_mode" = glob && "$mode_kind" = "$source" ]]; then
      effective_source="none"
      note_message="existing $mode_kind block already resolves alibabacloudstack through a wildcard; nothing to add"
    fi
  fi
  local extra_excludes=""
  if [[ -n "$old_pi" ]]; then
    extra_excludes=$(old_direct_excludes "$old_pi")
  fi

  if [[ "$source" == "filesystem_mirror" && "$effective_source" != "none" && -n "$filesystem_mirror_path" && ! -d "$filesystem_mirror_path" ]]; then
    cat <<EOF
{"status":"error","error":"filesystem_mirror path does not exist: $(json_escape "$filesystem_mirror_path"). Create it and populate the mirror, or pass an existing directory."}
EOF
    exit 1
  fi

  local new_provider_installation
  new_provider_installation=$(generate_provider_installation "$effective_source" "$hostname" "$filesystem_mirror_path" "$dev_override_dir" "$mirror_url" "$extra_excludes")

  local merged_content
  merged_content=$(merge_config "$config_file" "$plugin_cache_dir" "$new_provider_installation")

  if [[ -n "$plugin_cache_dir" && ! -d "$plugin_cache_dir" ]]; then
    mkdir -p "$plugin_cache_dir"
  fi

  local missing_paths=""
  local checked_path
  while IFS= read -r checked_path; do
    if [[ -n "$checked_path" && ! -d "$checked_path" ]]; then
      missing_paths+="$checked_path "
    fi
  done < <(printf '%s\n' "$merged_content" | grep -o 'path[[:space:]]*=[[:space:]]*"[^"]*"' | sed 's/.*"\([^"]*\)".*/\1/')

  local final_cache_dir
  final_cache_dir=$(printf '%s\n' "$merged_content" | grep '^[[:space:]]*plugin_cache_dir[[:space:]]*=' | sed 's/.*= *"\(.*\)".*/\1/' || true)
  if [[ -n "$final_cache_dir" && ! -d "$final_cache_dir" ]]; then
    missing_paths+="$final_cache_dir "
  fi

  local warnings_json="[]"
  if [[ -n "$missing_paths" ]]; then
    echo "WARNING: existing provider_installation paths are missing and will break init: ${missing_paths}" >&2
    local escaped_missing
    escaped_missing=$(json_escape "$missing_paths")
    local warn_prefix='["Missing paths in existing configuration: '
    local warn_suffix='"]'
    warnings_json="${warn_prefix}${escaped_missing}${warn_suffix}"
  fi

  if [[ "$dry_run" == "true" ]]; then
    echo "$merged_content"
    exit 0
  fi

  local backup_file=""
  if [[ -f "$config_file" ]]; then
    backup_file=$(backup_config "$config_file")
  fi

  local config_dir
  config_dir=$(dirname "$config_file")
  if [[ ! -d "$config_dir" ]]; then
    mkdir -p "$config_dir"
  fi

  if ! (echo "$merged_content" > "$config_file") 2>/dev/null; then
    if [[ -n "$backup_file" ]]; then
      rm -f "$backup_file"
    fi
    cat <<EOF
{"status":"error","error":"Failed to write config file: $(json_escape "$config_file"). Check permissions with: ls -l $(json_escape "$config_file")"}
EOF
    exit 1
  fi

  local backup_json="null"
  if [[ -n "$backup_file" ]]; then
    backup_json="\"$(json_escape "$backup_file")\""
  fi

  cat <<EOF
{
  "status": "success",
  "config_file": "$(json_escape "$config_file")",
  "backup_file": $backup_json,
  "tool": "$(json_escape "$tool")",
  "provider_source": "$(json_escape "$effective_source")",
  "plugin_cache_dir": "$(json_escape "$plugin_cache_dir")",
  "filesystem_mirror_path": "$(json_escape "$filesystem_mirror_path")",
  "mirror_url": "$(json_escape "$mirror_url")",
  "dev_override_dir": "$(json_escape "$dev_override_dir")",
  "note": "$(json_escape "${note_message:-}")",
  "warnings": $warnings_json
}
EOF
}

# ---------------------------------------------------------------------------
# Command: validate-plugin-dir
# ---------------------------------------------------------------------------

cmd_validate_plugin_dir() {
  local dir=""
  local create_if_missing="false"

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --dir) dir="$2"; shift 2 ;;
      --create-if-missing) create_if_missing="true"; shift ;;
      *) shift ;;
    esac
  done

  if [[ -z "$dir" ]]; then
    dir=$(get_default_plugin_dir)
  fi

  local valid="true"
  local exists="true"
  local writable="true"
  local error_msg=""
  local warning_msg=""
  local fix_cmd=""

  if [[ ! -e "$dir" ]]; then
    if [[ "$create_if_missing" == "true" ]]; then
      mkdir -p "$dir"
      exists="true"
      if [[ ! -w "$dir" ]]; then
        writable="false"
        valid="false"
        error_msg="Directory created but is not writable: $dir"
        if [[ "$OSTYPE" == "darwin"* ]] || [[ "$OSTYPE" == "linux-gnu"* ]]; then
          fix_cmd="chmod 755 $(json_escape "$dir")"
        fi
      fi
    else
      exists="false"
      valid="false"
      error_msg="Directory does not exist: $dir"
      fix_cmd="mkdir -p $(json_escape "$dir")"
    fi
  elif [[ ! -d "$dir" ]]; then
    valid="false"
    error_msg="Path exists but is not a directory: $dir"
  else
    if [[ ! -w "$dir" ]]; then
      writable="false"
      valid="false"
      error_msg="Directory is not writable: $dir"
      if [[ "$OSTYPE" == "darwin"* ]] || [[ "$OSTYPE" == "linux-gnu"* ]]; then
        fix_cmd="chmod 755 $(json_escape "$dir")"
      fi
    fi
  fi

  if [[ "$dir" == *" "* ]]; then
    warning_msg="Directory path contains spaces, which may cause issues with some tools."
  fi

  cat <<EOF
{
  "valid": $valid,
  "exists": $exists,
  "writable": $writable,
  "dir": "$(json_escape "$dir")",
  "error": "$(json_escape "$error_msg")",
  "warning": "$(json_escape "$warning_msg")",
  "fix_cmd": "$(json_escape "$fix_cmd")"
}
EOF
}

# ---------------------------------------------------------------------------
# Command: check-mirror
# ---------------------------------------------------------------------------

cmd_check_mirror() {
  local dir=""
  local hostname="registry.terraform.io"

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --dir) dir="$2"; shift 2 ;;
      --hostname) hostname="$2"; shift 2 ;;
      *) shift ;;
    esac
  done

  if [[ -z "$dir" ]]; then
    dir=$(get_default_plugin_dir)
  fi

  local expected_path="${dir}/${hostname}/aliyun/alibabacloudstack"
  local found="false"
  local count=0

  if [[ -d "$expected_path" ]]; then
    found="true"
    count=$(find "$expected_path" -name "terraform-provider-alibabacloudstack*" -type f 2>/dev/null | wc -l | tr -d ' ')
  fi

  cat <<EOF
{
  "found": $found,
  "expected_path": "$(json_escape "$expected_path")",
  "provider_binaries": $count
}
EOF
}

# ---------------------------------------------------------------------------
# Command: verify-binary
# ---------------------------------------------------------------------------

cmd_verify_binary() {
  local binary_path=""
  local hostname="registry.terraform.io"

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --path) binary_path="$2"; shift 2 ;;
      --hostname) hostname="$2"; shift 2 ;;
      *) shift ;;
    esac
  done

  if [[ -z "$binary_path" ]]; then
    cat <<EOF
{"valid":false,"error":"--path is required"}
EOF
    exit 1
  fi

  if [[ ! -f "$binary_path" ]]; then
    cat <<EOF
{"valid":false,"error":"File not found: $(json_escape "$binary_path")"}
EOF
    exit 1
  fi

  if [[ ! -x "$binary_path" ]]; then
    cat <<EOF
{"valid":false,"error":"File is not executable: $(json_escape "$binary_path")"}
EOF
    exit 1
  fi

  local basename
  basename=$(basename "$binary_path")
  if [[ ! "$basename" =~ ^terraform-provider-alibabacloudstack(_v[0-9]+\.[0-9]+\.[0-9]+)?$ ]]; then
    cat <<EOF
{"valid":false,"error":"Filename does not match expected pattern terraform-provider-alibabacloudstack[_vVERSION]: $(json_escape "$basename")"}
EOF
    exit 1
  fi

  local version=""
  if [[ "$basename" =~ _v([0-9]+\.[0-9]+\.[0-9]+)$ ]]; then
    version="${BASH_REMATCH[1]}"
  fi

  local host_arch
  host_arch=$(uname -m)
  case "$host_arch" in
    x86_64)  host_arch="amd64" ;;
    aarch64) host_arch="arm64" ;;
    arm64)   host_arch="arm64" ;;
  esac

  local host_os
  host_os=$(detect_os)

  local binary_arch="unknown"
  local binary_os="unknown"
  if command -v file &>/dev/null; then
    local file_output
    file_output=$(file "$binary_path" 2>/dev/null || true)
    if [[ "$file_output" == *"universal binary"* ]] && [[ "$file_output" == *"x86_64"* ]] && [[ "$file_output" == *"arm64"* ]]; then
      binary_arch="$host_arch"
    elif [[ "$file_output" == *"x86_64"* ]] || [[ "$file_output" == *"x86-64"* ]] || [[ "$file_output" == *"amd64"* ]]; then
      binary_arch="amd64"
    elif [[ "$file_output" == *"arm64"* ]] || [[ "$file_output" == *"aarch64"* ]]; then
      binary_arch="arm64"
    fi
    if [[ "$file_output" == *"Mach-O"* ]] || [[ "$file_output" == *"macOS"* ]] || [[ "$file_output" == *"Darwin"* ]]; then
      binary_os="darwin"
    elif [[ "$file_output" == *"ELF"* ]]; then
      binary_os="linux"
    elif [[ "$file_output" == *"PE32"* ]] || [[ "$file_output" == *"Windows"* ]]; then
      binary_os="windows"
    fi
  fi

  # Fallback: try to extract from Go build info
  if [[ "$binary_arch" == "unknown" ]] && command -v go &>/dev/null; then
    local go_output
    go_output=$(go version -m "$binary_path" 2>/dev/null | grep -E 'path|mod' | head -5 || true)
    if [[ -n "$go_output" ]]; then
      # If go version -m works, at least we know it's a valid Go binary
      binary_arch="unknown_but_valid_go_binary"
    fi
  fi

  local arch_match="true"
  local os_match="true"
  local valid="true"
  local warning=""

  if [[ "$binary_arch" != "unknown" && "$binary_arch" != "unknown_but_valid_go_binary" && "$binary_arch" != "$host_arch" ]]; then
    arch_match="false"
    valid="false"
    warning="Binary architecture ($binary_arch) does not match host architecture ($host_arch)."
  fi

  if [[ "$binary_os" != "unknown" && "$binary_os" != "$host_os" ]]; then
    os_match="false"
    valid="false"
    if [[ -n "$warning" ]]; then
      warning="$warning Binary OS ($binary_os) does not match host OS ($host_os)."
    else
      warning="Binary OS ($binary_os) does not match host OS ($host_os)."
    fi
  fi

  cat <<EOF
{
  "valid": $valid,
  "path": "$(json_escape "$binary_path")",
  "version": "$(json_escape "$version")",
  "binary_arch": "$(json_escape "$binary_arch")",
  "binary_os": "$(json_escape "$binary_os")",
  "host_arch": "$(json_escape "$host_arch")",
  "host_os": "$(json_escape "$host_os")",
  "arch_match": $arch_match,
  "os_match": $os_match,
  "warning": "$(json_escape "$warning")"
}
EOF
}

# ---------------------------------------------------------------------------
# Command: install-dev
# ---------------------------------------------------------------------------

cmd_install_dev() {
  local binary_path=""
  local plugin_dir=""
  local filesystem_mirror_path=""
  local mirror_url=""
  local hostname="registry.terraform.io"
  local version=""
  local tool="terraform"
  local config_file=""
  local force="false"

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --binary) binary_path="$2"; shift 2 ;;
      --plugin-dir) plugin_dir="$2"; shift 2 ;;
      --filesystem-mirror-path) filesystem_mirror_path="$2"; shift 2 ;;
      --mirror-url) mirror_url="$2"; shift 2 ;;
      --hostname) hostname="$2"; shift 2 ;;
      --version) version="$2"; shift 2 ;;
      --tool) tool="$2"; shift 2 ;;
      --config-file) config_file="$2"; shift 2 ;;
      --force) force="true"; shift ;;
      *) shift ;;
    esac
  done

  if [[ -z "$binary_path" || -z "$version" ]]; then
    cat <<EOF
{"installed":false,"error":"--binary and --version are required"}
EOF
    exit 1
  fi

  # N-5: Validate filesystem_mirror path exists when specified
  if [[ -n "$filesystem_mirror_path" && ! -d "$filesystem_mirror_path" ]]; then
    cat <<EOF
{"installed":false,"error":"filesystem_mirror path does not exist: $(json_escape "$filesystem_mirror_path")"}
EOF
    exit 1
  fi

  # N-4: Verify binary architecture and OS
  if [[ "$force" == "false" ]]; then
    local verify_out
    verify_out=$(cmd_verify_binary --path "$binary_path" 2>&1)
    if [[ "$verify_out" == *'"valid"'*'false'* ]]; then
      local verify_error
      verify_error=$(echo "$verify_out" | sed -n 's/.*"error"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' || true)
      local verify_warning
      verify_warning=$(echo "$verify_out" | sed -n 's/.*"warning"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' || true)
      local verify_msg=""
      if [[ -n "$verify_error" && "$verify_error" != "null" ]]; then
        verify_msg="${verify_error%.}"
      fi
      if [[ -n "$verify_warning" && "$verify_warning" != "null" ]]; then
        if [[ -n "$verify_msg" ]]; then
          verify_msg="$verify_msg $verify_warning"
        else
          verify_msg="${verify_warning%.}"
        fi
      fi
      cat <<EOF
{"installed":false,"error":"Binary verification failed: $(json_escape "$verify_msg"). Use --force to override."}
EOF
      exit 1
    fi
  fi

  if [[ -z "$plugin_dir" ]]; then
    plugin_dir=$(get_default_plugin_dir)
  fi

  if [[ -z "$config_file" ]]; then
    config_file=$(get_config_file "$tool")
  fi

  local os_arch
  os_arch=$(get_os_arch)

  # Use filesystem_mirror_path as base if provided and source is filesystem_mirror
  local install_base_dir="$plugin_dir"
  if [[ -n "$filesystem_mirror_path" ]]; then
    install_base_dir="$filesystem_mirror_path"
  fi

  local install_dir="${install_base_dir}/${hostname}/aliyun/alibabacloudstack/${version}/${os_arch}"
  local install_path="${install_dir}/terraform-provider-alibabacloudstack_v${version}"

  local old_pi=""
  if [[ -f "$config_file" ]]; then
    old_pi=$(extract_provider_installation "$config_file")
  fi
  local current_mode=""
  local current_source="direct"
  if [[ -n "$old_pi" ]]; then
    local mode_line
    mode_line=$(apsara_install_mode "$old_pi")
    current_source=$(printf '%s' "$mode_line" | cut -f1)
    current_mode=$(printf '%s' "$mode_line" | cut -f3)
  fi

  local generator_source="$current_source"
  if [[ "$current_mode" = glob && "$current_source" = filesystem_mirror && -z "$filesystem_mirror_path" ]]; then
    generator_source="none"
  fi

  if [[ -z "$mirror_url" && "$current_source" == network_mirror && "$current_mode" == exact ]]; then
    mirror_url=$(printf '%s\n' "$old_pi" | scan_install_blocks | awk -F'\t' '$1=="network_mirror"{print $4; exit}')
  fi

  if [[ -z "$filesystem_mirror_path" && "$current_source" == filesystem_mirror && "$current_mode" == exact ]]; then
    filesystem_mirror_path=$(printf '%s\n' "$old_pi" | scan_install_blocks | awk -F'\t' '$1=="filesystem_mirror"{print $5; exit}')
  fi
  if [[ -n "$filesystem_mirror_path" ]]; then
    install_base_dir="$filesystem_mirror_path"
    install_dir="${install_base_dir}/${hostname}/aliyun/alibabacloudstack/${version}/${os_arch}"
    install_path="${install_dir}/terraform-provider-alibabacloudstack_v${version}"
  fi

  local extra_excludes=""
  if [[ -n "$old_pi" ]]; then
    extra_excludes=$(old_direct_excludes "$old_pi")
  fi

  local new_provider_installation
  new_provider_installation=$(generate_provider_installation "$generator_source" "$hostname" "$filesystem_mirror_path" "$install_dir" "$mirror_url" "$extra_excludes")

  local plugin_cache_dir=""
  if [[ -f "$config_file" ]]; then
    plugin_cache_dir=$(grep '^[[:space:]]*plugin_cache_dir[[:space:]]*=' "$config_file" 2>/dev/null | sed 's/.*= *"\(.*\)".*/\1/' || true)
  fi

  local merged_content
  merged_content=$(merge_config "$config_file" "$plugin_cache_dir" "$new_provider_installation")

  local missing_paths=""
  local checked_path
  while IFS= read -r checked_path; do
    if [[ -n "$checked_path" && ! -d "$checked_path" ]]; then
      missing_paths+="$checked_path "
    fi
  done < <(printf '%s\n' "$merged_content" | grep -o 'path[[:space:]]*=[[:space:]]*"[^"]*"' | sed 's/.*"\([^"]*\)".*/\1/')

  local warnings_json="[]"
  if [[ -n "$missing_paths" ]]; then
    echo "WARNING: existing provider_installation paths are missing and will break init: ${missing_paths}" >&2
    local escaped_missing
    escaped_missing=$(json_escape "$missing_paths")
    local warn_prefix='["Missing paths in existing configuration: '
    local warn_suffix='"]'
    warnings_json="${warn_prefix}${escaped_missing}${warn_suffix}"
  fi

  mkdir -p "$install_dir"
  cp "$binary_path" "$install_path"
  chmod +x "$install_path"

  local backup_file=""
  if [[ -f "$config_file" ]]; then
    backup_file=$(backup_config "$config_file")
  fi

  local config_dir
  config_dir=$(dirname "$config_file")
  if [[ ! -d "$config_dir" ]]; then
    mkdir -p "$config_dir"
  fi

  if ! (echo "$merged_content" > "$config_file") 2>/dev/null; then
    if [[ -n "$backup_file" ]]; then
      rm -f "$backup_file"
    fi
    cat <<EOF
{"installed":false,"error":"Failed to write config file: $(json_escape "$config_file"). Remove the copied binary manually: rm -rf $(json_escape "${install_base_dir}/${hostname}/aliyun/alibabacloudstack/${version}")"}
EOF
    exit 1
  fi

  local backup_json="null"
  if [[ -n "$backup_file" ]]; then
    backup_json="\"$(json_escape "$backup_file")\""
  fi

  local self_path
  self_path=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/$(basename "${BASH_SOURCE[0]}")

  local restore_commands=""
  if [[ -n "$backup_file" ]]; then
    restore_commands="    \"bash $(json_escape "$self_path") restore --backup $(json_escape "$backup_file")\","
  else
    restore_commands="    \"rm -f $(json_escape "$config_file")\","
  fi

  cat <<EOF
{
  "installed": true,
  "version": "$(json_escape "$version")",
  "install_path": "$(json_escape "$install_path")",
  "dev_override_dir": "$(json_escape "$install_dir")",
  "config_file": "$(json_escape "$config_file")",
  "backup_file": $backup_json,
  "warnings": $warnings_json,
  "restore_commands": [
$restore_commands
    "rm -rf $(json_escape "${install_base_dir}/${hostname}/aliyun/alibabacloudstack/${version}")"
  ]
}
EOF
}

# ---------------------------------------------------------------------------
# Command: restore
# ---------------------------------------------------------------------------

cmd_restore() {
  local backup_file=""
  local config_file=""

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --backup) backup_file="$2"; shift 2 ;;
      --config-file) config_file="$2"; shift 2 ;;
      *) shift ;;
    esac
  done

  if [[ -z "$backup_file" ]]; then
    cat <<EOF
{"status":"error","error":"--backup is required"}
EOF
    exit 1
  fi

  if [[ ! -f "$backup_file" ]]; then
    cat <<EOF
{"status":"error","error":"Backup file not found: $(json_escape "$backup_file")"}
EOF
    exit 1
  fi

  if [[ -z "$config_file" ]]; then
    # Try to infer from backup filename
    config_file="${backup_file%.backup.*}"
    if [[ ! "$config_file" =~ \.(terraformrc|tofurc|rc)$ ]]; then
      cat <<EOF
{"status":"error","error":"Cannot infer config file from backup name. Use --config-file."}
EOF
      exit 1
    fi
  fi

  cp "$backup_file" "$config_file"

  cat <<EOF
{
  "status": "success",
  "config_file": "$(json_escape "$config_file")",
  "restored_from": "$(json_escape "$backup_file")"
}
EOF
}

# ---------------------------------------------------------------------------
# Main entrypoint
# ---------------------------------------------------------------------------

main() {
  if [[ $# -lt 1 ]]; then
    echo "Usage: $0 <command> [options]" >&2
    echo "Commands: detect, generate, validate-plugin-dir, check-mirror, verify-binary, install-dev, restore" >&2
    exit 1
  fi

  local cmd="$1"
  shift

  case "$cmd" in
    detect) cmd_detect "$@" ;;
    generate) cmd_generate "$@" ;;
    validate-plugin-dir) cmd_validate_plugin_dir "$@" ;;
    check-mirror) cmd_check_mirror "$@" ;;
    verify-binary) cmd_verify_binary "$@" ;;
    install-dev) cmd_install_dev "$@" ;;
    restore) cmd_restore "$@" ;;
    *)
      echo "Unknown command: $cmd" >&2
      echo "Commands: detect, generate, validate-plugin-dir, check-mirror, verify-binary, install-dev, restore" >&2
      exit 1
      ;;
  esac
}

main "$@"
