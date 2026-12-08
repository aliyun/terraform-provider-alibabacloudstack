#!/usr/bin/env bash
# Acceptance harness for setup-terraformrc.sh.
#
#   bash scripts/verify-skill.sh
#   PROVIDER_ZIP=/path/darwin_arm64.zip bash scripts/verify-skill.sh
#   SKIP_NETWORK=1 bash scripts/verify-skill.sh
#
# Environment:
#   PROVIDER_BINARY  ready-to-run provider binary for this host (skips download)
#   PROVIDER_ZIP     provider zip for this host, unpacked by this script
#   LINUX_AMD64      provider binary or zip used for the arch-mismatch case
#   LINUX_ARM64      provider binary or zip used for the OS-mismatch case
#   SKIP_NETWORK=1   drop the cases that need the public mirror
#   KEEP=1           keep the sandbox directory and print its path
#
# Exit status is non-zero when any case fails.

set -uo pipefail

SKILL_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
SH="$SKILL_DIR/scripts/setup-terraformrc.sh"
MIRROR_URL="https://mirrors.aliyun.com/terraform/"
MIRROR_TREE="${MIRROR_URL}registry.terraform.io/aliyun/alibabacloudstack"
PROV_VER=3.18.0
PASS=0
FAIL=0
SKIP=0

say() { printf '%s\n' "$*" >&2; }

need() {
  if ! command -v "$1" >/dev/null 2>&1; then
    say "required tool not found: $1"
    exit 2
  fi
}
need bash

if command -v jq >/dev/null 2>&1; then
  g() { jq -r "$1" 2>/dev/null; }
else
  need python3
  g() { python3 -c "import sys,json;d=json.load(sys.stdin);print(eval('d'+'$1'))" 2>/dev/null; }
fi

chk() {
  case "$1" in
    ok) PASS=$((PASS + 1)); printf 'PASS  %-46s %s\n' "$2" "${3:-}" ;;
    fail) FAIL=$((FAIL + 1)); printf 'FAIL  %-46s %s\n' "$2" "${3:-}" ;;
    *) SKIP=$((SKIP + 1)); printf 'SKIP  %-46s %s\n' "$2" "${3:-}" ;;
  esac
}

pick_field() { printf '%s' "$1" | g "$2"; }

host_os=$(uname -s | tr 'A-Z' 'a-z')
case "$(uname -m)" in
  x86_64) host_arch=amd64 ;;
  aarch64 | arm64) host_arch=arm64 ;;
  *) host_arch=$(uname -m) ;;
esac

WORK=${WORK:-$(mktemp -d "${TMPDIR:-/tmp}/tf-skill-verify.XXXXXX")}
rm -rf "$WORK"; mkdir -p "$WORK/home"
say "sandbox: $WORK"

probe_mirror() {
  [ "${SKIP_NETWORK:-0}" = 1 ] && return 1
  curl -sf -m 20 -o /dev/null "$MIRROR_TREE/$PROV_VER.json" || { say "WARN: mirror unreachable, offline cases skipped"; return 1; }
  return 0
}
NETWORK=0
probe_mirror && NETWORK=1

fetch_url() {
  curl -sfL -m 300 -o "$2" "$1"
}

unpack_binary() {
  local src="$1" dest="$2"
  mkdir -p "$(dirname "$dest")" "$WORK/unpack"
  case "$src" in
    *.zip) unzip -o -q "$src" 'terraform-provider-alibabacloudstack*' -d "$WORK/unpack" || return 1 ;;
    *) cp "$src" "$WORK/unpack/terraform-provider-alibabacloudstack_v$PROV_VER" || return 1 ;;
  esac
  local found
  found=$(find "$WORK/unpack" -name 'terraform-provider-alibabacloudstack*' -type f | head -1)
  [ -n "$found" ] || return 1
  mv "$found" "$dest"
  chmod +x "$dest"
}

MAC_BIN="$WORK/host/terraform-provider-alibabacloudstack_v9.9.9"
if [ -n "${PROVIDER_BINARY:-}" ]; then
  unpack_binary "$PROVIDER_BINARY" "$MAC_BIN" || { say "cannot read PROVIDER_BINARY"; exit 2; }
elif [ -n "${PROVIDER_ZIP:-}" ]; then
  unpack_binary "$PROVIDER_ZIP" "$MAC_BIN" || { say "cannot unpack PROVIDER_ZIP"; exit 2; }
elif [ $NETWORK = 1 ] && fetch_url "$MIRROR_TREE/terraform-provider-alibabacloudstack_${PROV_VER}_${host_os}_${host_arch}.zip" "$WORK/host.zip"; then
  unpack_binary "$WORK/host.zip" "$MAC_BIN" || { say "cannot unpack downloaded provider"; exit 2; }
else
  say "no provider artifact available: set PROVIDER_BINARY or PROVIDER_ZIP, or allow network"
  exit 2
fi

LXA=${LINUX_AMD64:-}
if [ -z "$LXA" ] && [ $NETWORK = 1 ]; then
  fetch_url "$MIRROR_TREE/terraform-provider-alibabacloudstack_${PROV_VER}_linux_amd64.zip" "$WORK/lxa.zip" && LXA="$WORK/lxa.zip"
fi
LXL=${LINUX_ARM64:-}
if [ -z "$LXL" ] && [ $NETWORK = 1 ]; then
  fetch_url "$MIRROR_TREE/terraform-provider-alibabacloudstack_${PROV_VER}_linux_arm64.zip" "$WORK/lxl.zip" && LXL="$WORK/lxl.zip"
fi

write_project() {
  mkdir -p "$1"
  cat > "$1/main.tf" <<EOF
terraform {
  required_providers {
    alibabacloudstack = {
      source  = "aliyun/alibabacloudstack"
      version = "$PROV_VER"
    }
  }
}
EOF
}

write_dev_project() {
  mkdir -p "$1"
  cat > "$1/main.tf" <<'EOF'
terraform {
  required_providers {
    alibabacloudstack = {
      source  = "aliyun/alibabacloudstack"
      version = ">= 3.18.0"
    }
  }
}
provider "alibabacloudstack" {
  access_key   = "FAKE"
  secret_key   = "FAKE"
  region_id    = "cn-hangzhou"
  popgw_domain = "verify-skill.invalid"
  protocol     = "HTTPS"
}
resource "alibabacloudstack_vpc" "demo" {
  cidr_block = "10.0.0.0/16"
  name       = "verify"
}
EOF
}

run_engine() {
  local engine="$1" dir="$2" home="$3" cfg="$4"
  rm -rf "$dir/.terraform" "$dir/.terraform.lock.hcl"
  (cd "$dir" && env HOME="$home" TF_CLI_CONFIG_FILE="$cfg" "$engine" init -no-color -backend=false 2>&1)
}

bash -n "$SH" && chk ok "0 script parses" || chk fail "0 script parses"

H="$WORK/generate"
mkdir -p "$H"
out=$(env HOME="$H" bash "$SH" generate --tool terraform --source network_mirror --plugin-cache-dir "$H/.terraform.d/plugin-cache" 2>/dev/null)
st=$(pick_field "$out" .status)
if [ "$st" = success ] && [ -d "$H/.terraform.d/plugin-cache" ]; then
  chk ok "1 fresh host writes config and creates cache"
else
  chk fail "1 fresh host" "status=$st"
fi

for i in 1 2 3 4 5; do
  env HOME="$H" bash "$SH" generate --tool terraform --source network_mirror --plugin-cache-dir "$H/.terraform.d/plugin-cache" >/dev/null 2>&1
done
blocks=$(grep -cE 'network_mirror \{|filesystem_mirror \{|direct \{|dev_overrides \{' "$H/.terraformrc")
[ "$blocks" = 2 ] && chk ok "2 repeated generate stays idempotent" "blocks=$blocks" || chk fail "2 idempotency" "blocks=$blocks"

if [ $NETWORK = 1 ] && command -v terraform >/dev/null 2>&1; then
  write_project "$WORK/p3"
  o=$(run_engine terraform "$WORK/p3" "$H" "$H/.terraformrc")
  if echo "$o" | grep -q "Installed aliyun/alibabacloudstack v$PROV_VER"; then
    chk ok "3 terraform installs from the aliyun mirror"
  else
    chk fail "3 terraform mirror install" "$(echo "$o" | grep -m1 -E 'Error|error')"
  fi
else
  chk skip "3 terraform installs from the aliyun mirror" "no network or no terraform"
fi

MIX="$WORK/mixed"
mkdir -p "$MIX"
cat > "$MIX/.terraformrc" <<'EOF'
provider_installation {
  network_mirror {
    url     = "https://mirror.internal.example.com/terraform/"
    include = ["registry.terraform.io/hashicorp/*", "registry.terraform.io/aliyun/alibabacloudstack"]
  }
  filesystem_mirror {
    path    = "/srv/apsara-only"
    include = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
  direct {
    exclude = ["registry.terraform.io/hashicorp/*"]
  }
}
EOF
env HOME="$MIX" bash "$SH" generate --source network_mirror --dry-run > "$WORK/mixed.out"
kept=$(grep -c 'hashicorp/\*' "$WORK/mixed.out")
shells=$(grep -c '/srv/apsara-only' "$WORK/mixed.out")
directs=$(grep -c '^  direct {' "$WORK/mixed.out")
if [ "$kept" -ge 2 ] && [ "$shells" = 0 ] && [ "$directs" = 1 ]; then
  chk ok "4 shared block pruned per list item, direct merged" "kept=$kept shells=$shells direct=$directs"
else
  chk fail "4 prune and merge" "kept=$kept shells=$shells direct=$directs"
fi

NOMATCH="$WORK/nomatch"
mkdir -p "$NOMATCH"
printf 'provider_installation {\n  network_mirror {\n    url     = "https://hashicorp-only.example.com/"\n    include = ["registry.terraform.io/hashicorp/*"]\n  }\n}\n' > "$NOMATCH/.terraformrc"
env HOME="$NOMATCH" bash "$SH" generate --source network_mirror --dry-run > "$WORK/nomatch.out"
first=$(grep -A1 '^  network_mirror {' "$WORK/nomatch.out" | grep url | head -1)
case "$first" in
  *mirrors.aliyun.com*) chk ok "5 url inherited only from the apsara block" ;;
  *) chk fail "5 url scoping" "$first" ;;
esac

ONELINE="$WORK/oneline"
mkdir -p "$ONELINE"
printf 'provider_installation {\n  direct { exclude = ["registry.terraform.io/aliyun/alibabacloudstack"] }\n}\n' > "$ONELINE/.terraformrc"
env HOME="$ONELINE" bash "$SH" generate --source network_mirror --dry-run > "$WORK/oneline.out"
if grep -q 'exclude = \[\]' "$WORK/oneline.out"; then
  chk fail "6 single-line block leaves an empty list"
else
  chk ok "6 single-line block leaves no empty list"
fi

INCLUDE_DIRECT="$WORK/incdirect"
mkdir -p "$INCLUDE_DIRECT"
printf 'provider_installation {\n  direct {\n    include = ["registry.terraform.io/hashicorp/*"]\n  }\n}\n' > "$INCLUDE_DIRECT/.terraformrc"
env HOME="$INCLUDE_DIRECT" bash "$SH" generate --source network_mirror --dry-run > "$WORK/incdirect.out"
grep -q 'include = \["registry.terraform.io/hashicorp/\*"\]' "$WORK/incdirect.out" &&
  chk ok "7 include-style direct block untouched" || chk fail "7 include-style direct block"

STALE="$WORK/stale"
mkdir -p "$STALE"
printf 'provider_installation {\n  filesystem_mirror {\n    path = "/srv/stale-mirror"\n  }\n}\n' > "$STALE/.terraformrc"
out=$(env HOME="$STALE" bash "$SH" generate --source network_mirror 2>/dev/null)
st=$(pick_field "$out" .status)
w=$(pick_field "$out" '.warnings[0]')
if [ "$st" = success ] && [ -n "$w" ] && [ "$w" != null ]; then
  chk ok "8 stale path warns instead of blocking" "${w:0:40}…"
else
  chk fail "8 stale path warning" "status=$st warning=$w"
fi

BADPATH="$WORK/badpath"
mkdir -p "$BADPATH"
env HOME="$BADPATH" bash "$SH" generate --source filesystem_mirror --filesystem-mirror-path "$BADPATH/ghost" >/dev/null 2>&1
rc=$?
if [ $rc -ne 0 ] && [ ! -f "$BADPATH/.terraformrc" ]; then
  chk ok "9 requested mirror path is required to exist"
else
  chk fail "9 mirror path guard" "exit=$rc"
fi

DEV="$WORK/dev"
mkdir -p "$DEV"
cat > "$DEV/.terraformrc" <<EOF
provider_installation {
  filesystem_mirror {
    path = "$WORK/mirror"
  }
  direct {
    exclude = ["registry.terraform.io/hashicorp/*"]
  }
}
EOF
mkdir -p "$WORK/mirror"
out=$(env HOME="$DEV" bash "$SH" install-dev --binary "$MAC_BIN" --plugin-dir "$DEV/p" --version 9.9.9 2>/dev/null)
inst=$(pick_field "$out" .installed)
line2=$(sed -n '2p' "$DEV/.terraformrc")
if [ "$inst" = true ] && [ "$line2" = '  dev_overrides {' ]; then
  chk ok "10 install-dev keeps dev_overrides as the first method"
else
  chk fail "10 dev_overrides order" "installed=$inst line2=$line2"
fi

if command -v terraform >/dev/null 2>&1; then
  write_dev_project "$WORK/p11"
  o=$(cd "$WORK/p11" && env HOME="$DEV" TF_CLI_CONFIG_FILE="$DEV/.terraformrc" terraform plan -no-color -input=false 2>&1)
  if ! echo "$o" | grep -q 'Invalid provider_installation' && echo "$o" | grep -q 'development overrides are in effect'; then
    chk ok "11 engine accepts the generated config and uses the dev binary"
  else
    chk fail "11 dev override effective" "$(echo "$o" | grep -m1 -E 'Invalid|Error')"
  fi
else
  chk skip "11 engine accepts the generated config and uses the dev binary" "no terraform"
fi

backup=$(ls -t "$DEV"/.terraformrc.backup.* 2>/dev/null | head -1)
env HOME="$DEV" bash "$SH" restore --config-file "$DEV/.terraformrc" --backup "$backup" >/dev/null 2>&1
[ "$(grep -c dev_overrides "$DEV/.terraformrc")" = 0 ] && chk ok "12 restore clears dev_overrides" || chk fail "12 restore"

if [ -n "$LXA" ]; then
  unpack_binary "$LXA" "$WORK/lxa/terraform-provider-alibabacloudstack_v9.9.9"
  v=$(env HOME="$WORK" bash "$SH" verify-binary --path "$WORK/lxa/terraform-provider-alibabacloudstack_v9.9.9" 2>/dev/null | g .valid)
  [ "$v" = false ] && chk ok "13 wrong architecture refused by verify-binary" || chk fail "13 arch refusal" "valid=$v"
else
  chk skip "13 wrong architecture refused by verify-binary" "no linux_amd64 artifact"
fi

if [ -n "$LXL" ]; then
  unpack_binary "$LXL" "$WORK/lxl/terraform-provider-alibabacloudstack_v9.9.9"
  v=$(env HOME="$WORK" bash "$SH" verify-binary --path "$WORK/lxl/terraform-provider-alibabacloudstack_v9.9.9" 2>/dev/null | g .valid)
  i=$(env HOME="$DEV" bash "$SH" install-dev --binary "$WORK/lxl/terraform-provider-alibabacloudstack_v9.9.9" --plugin-dir "$DEV/p" --version 9.9.9 2>/dev/null | g .installed)
  if [ "$v" = false ] && [ "$i" = false ]; then
    chk ok "14 same arch, wrong OS refused in verify and install"
  else
    chk fail "14 os refusal" "valid=$v installed=$i"
  fi
else
  chk skip "14 same arch, wrong OS refused in verify and install" "no linux_arm64 artifact"
fi

INHERIT="$WORK/inherit"
mkdir -p "$INHERIT/mirror"
cat > "$INHERIT/.terraformrc" <<EOF
provider_installation {
  filesystem_mirror {
    path    = "$INHERIT/mirror"
    include = ["registry.terraform.io/aliyun/alibabacloudstack"]
  }
}
EOF
env HOME="$INHERIT" bash "$SH" install-dev --binary "$MAC_BIN" --version 9.9.9 >/dev/null 2>&1
path=$(grep -A1 'filesystem_mirror {' "$INHERIT/.terraformrc" | grep path | sed 's/.*"\(.*\)".*/\1/')
bin="$INHERIT/mirror/registry.terraform.io/aliyun/alibabacloudstack/9.9.9/${host_os}_${host_arch}/terraform-provider-alibabacloudstack_v9.9.9"
if [ "$path" = "$INHERIT/mirror" ] && [ -f "$bin" ]; then
  chk ok "15 install-dev reuses the configured mirror directory"
else
  chk fail "15 mirror inheritance" "path=$path"
fi

for i in 1 2 3; do
  env HOME="$INHERIT" bash "$SH" install-dev --binary "$MAC_BIN" --version 9.9.9 >/dev/null 2>&1
done
blocks=$(grep -cE 'network_mirror \{|filesystem_mirror \{|direct \{|dev_overrides \{' "$INHERIT/.terraformrc")
[ "$blocks" = 3 ] && chk ok "16 repeated install-dev stays idempotent" "blocks=$blocks" || chk fail "16 install-dev idempotency" "blocks=$blocks"

TOFU="$WORK/tofu"
mkdir -p "$TOFU"
out=$(env HOME="$TOFU" bash "$SH" generate --tool tofu --source network_mirror 2>/dev/null)
rc=$?
if [ $rc -ne 0 ] && printf '%s' "$out" | grep -q 'registry.opentofu.org'; then
  chk ok "17 tofu with the aliyun mirror is refused with a reason"
else
  chk fail "17 tofu refusal" "exit=$rc"
fi

if command -v tofu >/dev/null 2>&1; then
  TD="$WORK/tofu-direct"
  mkdir -p "$TD"
  env HOME="$TD" bash "$SH" generate --tool tofu --source direct >/dev/null 2>&1
  if [ $NETWORK = 1 ]; then
    write_project "$WORK/p18"
    o=$(run_engine tofu "$WORK/p18" "$TD" "$TD/.tofurc")
    if echo "$o" | grep -q "Installed aliyun/alibabacloudstack v$PROV_VER"; then
      chk ok "18 tofu installs through the official registry"
    elif echo "$o" | grep -qE 'authentication checksums|context deadline|connection reset'; then
      chk skip "18 tofu installs through the official registry" "github.com unreachable, needed for this provider's checksums"
    else
      chk fail "18 tofu direct" "$(echo "$o" | grep -m1 -E 'Error|error')"
    fi
  else
    chk skip "18 tofu installs through the official registry" "no network"
  fi
else
  chk skip "18 tofu installs through the official registry" "no tofu"
fi

if command -v tofu >/dev/null 2>&1; then
  ZIPSRC="${PROVIDER_ZIP:-$WORK/host.zip}"
  if [ ! -f "$ZIPSRC" ] && command -v zip >/dev/null 2>&1; then
    (cd "$WORK/unpack" && zip -q -r "$WORK/built.zip" .) 2>/dev/null && ZIPSRC="$WORK/built.zip"
  fi
  if [ ! -f "$ZIPSRC" ]; then
    chk skip "19 tofu installs from a local mirror tree" "no provider zip to populate the mirror"
  else
  TM="$WORK/tofu-mirror"
  tree="$TM/mirror/registry.opentofu.org/aliyun/alibabacloudstack/$PROV_VER/${host_os}_${host_arch}"
  mkdir -p "$tree"
  cp "$ZIPSRC" "$tree/terraform-provider-alibabacloudstack_${PROV_VER}_${host_os}_${host_arch}.zip"
  env HOME="$TM" bash "$SH" generate --tool tofu --source filesystem_mirror --filesystem-mirror-path "$TM/mirror" >/dev/null 2>&1
  write_project "$WORK/p19"
  o=$(run_engine tofu "$WORK/p19" "$TM" "$TM/.tofurc")
  echo "$o" | grep -q "Installed aliyun/alibabacloudstack v$PROV_VER" &&
    chk ok "19 tofu installs from a local mirror tree" || chk fail "19 tofu mirror" "$(echo "$o" | grep -m1 -E 'Error|error')"
  fi
else
  chk skip "19 tofu installs from a local mirror tree" "no tofu"
fi

json_ok=1
for c in detect "validate-plugin-dir --dir $INHERIT/mirror" "check-mirror --dir $INHERIT/mirror" "verify-binary --path $MAC_BIN"; do
  out=$(env HOME="$INHERIT" bash "$SH" $c 2>/dev/null)
  printf '%s' "$out" | g . >/dev/null 2>&1 && printf '%s' "$out" | g . >/dev/null || json_ok=0
done
[ $json_ok = 1 ] && chk ok "20 every command prints parseable JSON" || chk fail "20 JSON contract"

RO="$WORK/readonly"
mkdir -p "$RO"
printf 'provider_installation {\n  direct {}\n}\n' > "$RO/.terraformrc"
chmod 444 "$RO/.terraformrc"
out=$(env HOME="$RO" bash "$SH" generate --source network_mirror 2>&1)
rc=$?
leftover=$(ls "$RO"/.terraformrc.backup.* 2>/dev/null | wc -l | tr -d ' ')
chmod 644 "$RO/.terraformrc"
if [ $rc -ne 0 ] && [ "$leftover" = 0 ] && ! printf '%s' "$out" | grep -q 'Permission denied'; then
  chk ok "21 read-only config yields one JSON error and no stray backup"
else
  chk fail "21 read-only contract" "exit=$rc backups=$leftover"
fi

GLOB="$WORK/wildcard"
mkdir -p "$GLOB"
cat > "$GLOB/.terraformrc" <<'EOF'
provider_installation {
  network_mirror {
    url     = "https://mirror.internal.example.com/terraform/"
    include = ["registry.terraform.io/aliyun/*"]
  }
  direct {
    exclude = ["registry.terraform.io/aliyun/*"]
  }
}
EOF
env HOME="$GLOB" bash "$SH" generate --source network_mirror >/dev/null 2>&1
env HOME="$GLOB" bash "$SH" generate --source network_mirror >/dev/null 2>&1
keep_mirror=$(grep -c 'mirror.internal.example.com' "$GLOB/.terraformrc")
keep_direct=$(grep -c 'exclude = \["registry.terraform.io/aliyun/\*"\]' "$GLOB/.terraformrc")
note=$(env HOME="$GLOB" bash "$SH" generate --source network_mirror 2>/dev/null | g .note)
if [ "$keep_mirror" -ge 1 ] && [ "$keep_direct" -ge 1 ] && printf '%s' "$note" | grep -q wildcard; then
  chk ok "22 wildcard include left intact and explained"
else
  chk fail "22 wildcard coverage" "mirror=$keep_mirror direct=$keep_direct note=$note"
fi

NAME="$WORK/pathname"
mkdir -p "$NAME/real"
cat > "$NAME/.terraformrc" <<EOF
provider_installation {
  filesystem_mirror {
    path    = "$NAME/alibabacloudstack-mirror"
    include = ["registry.terraform.io/hashicorp/*"]
  }
}
EOF
env HOME="$NAME" bash "$SH" generate --source filesystem_mirror --filesystem-mirror-path "$NAME/real" > /dev/null 2>&1
newpath=$(grep -A1 '^  filesystem_mirror {' "$NAME/.terraformrc" | grep path | head -1 | sed 's/.*"\(.*\)".*/\1/')
if [ "$newpath" = "$NAME/real" ] && grep -q 'hashicorp-mirror\|alibabacloudstack-mirror' "$NAME/.terraformrc"; then
  chk ok "23 mirror directory name is not a provider selector"
else
  chk fail "23 path-name false positive" "newpath=$newpath"
fi

printf '\n%d PASS / %d FAIL / %d SKIP\n' "$PASS" "$FAIL" "$SKIP"
[ $FAIL = 0 ] || exit 1

if [ "${KEEP:-0}" = 1 ]; then
  say "sandbox kept: $WORK"
else
  rm -rf "$WORK"
fi
