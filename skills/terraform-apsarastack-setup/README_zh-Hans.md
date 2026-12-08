# terraform-apsarastack-setup

用于初始化阿里云专有云（ApsaraStack）Terraform / OpenTofu 运行环境的 Qoder Skill。

## 概述

本 Skill 提供对话式向导，引导用户完成以下步骤：

1. **环境检测** — 检测已安装的 Terraform/OpenTofu 版本、现有配置文件和插件目录。
2. **Provider 源配置** — 配置 `provider_installation` 块，支持：
   - 阿里云镜像（`network_mirror`）
   - 官方 Registry（`direct`）
   - 本地文件系统镜像（`filesystem_mirror`）
3. **插件缓存设置** — 配置 `plugin_cache_dir`，加速后续安装。
4. **开发 Provider 安装** — 通过 `dev_overrides` 临时安装本地 Provider 二进制文件，用于开发和调试。
5. **配置回滚** — 使用自动备份回滚更改。

## 项目结构

```
terraform-apsarastack-setup/
├── SKILL.md                          # Qoder Skill 定义
├── README.md                         # 英文 README
├── README_zh-Hans.md                 # 本文档
├── scripts/
│   └── setup-terraformrc.sh          # 核心 Bash 自动化脚本
├── references/
│   ├── terraformrc-config-guide.md   # HCL 配置参考
│   └── faq.md                        # 常见问题解答
└── TEST_REPORT.md                    # 验收测试报告
```

## 安装

把本目录放入技能根目录即可，Agent 通过 `SKILL.md` 加载。

```bash
# Qoder
cp -r skills/terraform-apsarastack-setup ~/.qoder/skills/
# 或 Claude Code
cp -r skills/terraform-apsarastack-setup ~/.claude/skills/
```

## 快速开始

先设置 `SKILL_DIR` 指向技能实际所在目录，`SKILL.md` 中的示例同样使用该变量。

```bash
SKILL_DIR="$HOME/.qoder/skills/terraform-apsarastack-setup"
# 直接在仓库内运行时使用：
# SKILL_DIR="$PWD/skills/terraform-apsarastack-setup"

# 1. 检测环境
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" detect

# 2. 生成配置（阿里云镜像）
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" generate \
  --tool terraform --source network_mirror --plugin-cache-dir ~/.terraform.d/plugin-cache

# 3. 安装本地开发 Provider
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" install-dev \
  --binary /path/to/terraform-provider-alibabacloudstack --version 3.18.0

# 4. 从备份恢复
bash "$SKILL_DIR/scripts/setup-terraformrc.sh" restore \
  --backup ~/.terraformrc.backup.20261203_143052
```

## 支持的命令

| 命令 | 说明 |
|---------|-------------|
| `detect` | 检测环境并输出 JSON 摘要 |
| `generate` | 生成或更新 `.terraformrc` / `.tofurc`；支持 `--mirror-url`、`--filesystem-mirror-path`、`--plugin-cache-dir` |
| `validate-plugin-dir` | 验证插件目录权限；支持 `--create-if-missing` |
| `check-mirror` | 检查文件系统镜像中的 Provider 文件 |
| `verify-binary` | 验证 Provider 二进制的文件名、CPU 架构与操作系统 |
| `install-dev` | 安装开发 Provider 二进制文件并更新配置；`--force` 跳过校验 |
| `restore` | 从备份恢复配置 |

## 测试

`scripts/verify-skill.sh` 会针对当前脚本跑一遍验收用例矩阵：新建临时沙箱 `HOME`，在未提供本地包时自动拉取真实 provider 包，任一用例失败即以非零状态退出。

```bash
bash scripts/verify-skill.sh                                   # 自动获取 provider 包
PROVIDER_ZIP=/path/to/provider_darwin_arm64.zip \
  bash scripts/verify-skill.sh                                 # 离线友好
SKIP_NETWORK=1 PROVIDER_BINARY=/path/to/binary bash scripts/verify-skill.sh
```

缺少公网镜像、OpenTofu 或 Linux 产物时，相关用例记为 `SKIP` 而不是 `FAIL`。

## 使用限制

- `network_mirror` 仅适用于 Terraform。阿里云镜像只保存 `registry.terraform.io` 这棵树，OpenTofu 会把该 Provider 解析为 `registry.opentofu.org`，因此脚本会拒绝 `--tool tofu --source network_mirror`；OpenTofu 请改用 `direct` 或 `filesystem_mirror`。

## 兼容性

- **Terraform** >= 0.13
- **OpenTofu** >= 1.6
- **macOS** / **Linux** / **Windows**

## 许可证

与父项目 `terraform-provider-apsarastack` 保持一致。
