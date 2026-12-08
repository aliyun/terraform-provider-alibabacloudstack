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

## 快速开始

```bash
# 1. 检测环境
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh detect

# 2. 生成配置（阿里云镜像）
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh generate \
  --tool terraform --source network_mirror --plugin-cache-dir ~/.terraform.d/plugin-cache

# 3. 安装本地开发 Provider
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh install-dev \
  --binary /path/to/terraform-provider-alibabacloudstack --version 3.18.0

# 4. 从备份恢复
bash skills/terraform-apsarastack-setup/scripts/setup-terraformrc.sh restore \
  --backup ~/.terraformrc.backup.20261203_143052
```

## 支持的命令

| 命令 | 说明 |
|---------|-------------|
| `detect` | 检测环境并输出 JSON 摘要 |
| `generate` | 生成或更新 `.terraformrc` / `.tofurc` |
| `validate-plugin-dir` | 验证插件目录权限 |
| `check-mirror` | 检查文件系统镜像中的 Provider 文件 |
| `verify-binary` | 验证 Provider 二进制文件的架构和格式 |
| `install-dev` | 安装开发 Provider 二进制文件并更新配置 |
| `restore` | 从备份恢复配置 |

## 兼容性

- **Terraform** >= 0.13
- **OpenTofu** >= 1.6
- **macOS** / **Linux** / **Windows**

## 许可证

与父项目 `terraform-provider-apsarastack` 保持一致。
