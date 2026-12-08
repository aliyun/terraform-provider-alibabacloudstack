# ASCM Role 真机测试参数报告

## 环境信息

| 项 | 值 |
|----|-----|
| 环境名称 | ECE-H-82E |
| Region | `cn-wulan-env82-d01` |
| POPGW Domain | `inter.env82.shuguang.com` |
| Proxy | `http://100.64.64.132:50432` |
| Protocol | HTTP |
| Insecure | true |
| 测试用户 | admin |
| 资源集 | `ResourceSet(iaas_test)` |
| 组织 ID | 11 (iaas_test) |

## 环境变量清单

```bash
export TF_ACC=1
export ALIBABACLOUDSTACK_ACCESS_KEY=DBFv4ZtBwE48AZ9y
export ALIBABACLOUDSTACK_SECRET_KEY=tauvjSeZwaOAndoawCjyZoFdQRuq2C
export ALIBABACLOUDSTACK_REGION=cn-wulan-env82-d01
export ALIBABACLOUDSTACK_INSECURE=true
export ALIBABACLOUDSTACK_POPGW_DOMAIN=inter.env82.shuguang.com
export ALIBABACLOUDSTACK_PROXY=http://100.64.64.132:50432
export ALIBABACLOUDSTACK_PROTOCOL=HTTP
export ALIBABACLOUDSTACK_RESOURCE_GROUP_SET='ResourceSet(iaas_test)'
```

> 安全提示：上述 AK/SK 为 admin 凭证，**禁止提交到 Git**。

## 复测命令

### 编译检查
```bash
cd /Users/douwentao/CODE/csk_modules/provider-apsarastack
go build ./...
```

### 单资源测试
```bash
source test_vars_ECE-H-82E.env
go test -v -run TestAccAlibabacloudStackAscm_RamRoleBasic -timeout 30m ./alibabacloudstack/
```

```bash
source test_vars_ECE-H-82E.env
go test -v -run TestAccAlibabacloudStackAscm_CustomRoleBasic -timeout 30m ./alibabacloudstack/
```

### 数据源测试
```bash
source test_vars_ECE-H-82E.env
go test -v -run TestAccAlibabacloudStackAscmRamRolesDataSource -timeout 30m ./alibabacloudstack/
```

### 批量测试
```bash
source test_vars_ECE-H-82E.env
go test -v -run 'TestAccAlibabacloudStackAscm_RamRoleBasic|TestAccAlibabacloudStackAscm_CustomRoleBasic|TestAccAlibabacloudStackAscmRamRolesDataSource' -timeout 30m ./alibabacloudstack/
```

## 测试用例结果归档

| 测试用例 | 结果 | 耗时 | 验证点 |
|---------|------|------|--------|
| `TestAccAlibabacloudStackAscm_RamRoleBasic` | PASS | ~49s | Create → Read(GetRole) → Update → Import |
| `TestAccAlibabacloudStackAscm_CustomRoleBasic` | PASS | ~25s | Create → Read(GetRole) → Import；privileges 无 diff |
| `TestAccAlibabacloudStackAscmRamRolesDataSource` | PASS | ~100s | 列表查询 + GetRole 补充完整字段 |

## 凭证获取方式（如需要重新获取）

```bash
cd /Users/douwentao/.qoder-cn/skills/shuguang-ops-toolkit
python3 scripts/query_admin_aksk.py --host 100.64.64.142 --env ECE-H-82E --yes
```

## 文件清单

| 文件 | 说明 |
|------|------|
| `test_vars_ECE-H-82E.env` | 可直接 `source` 的环境变量脚本 |
| `test_report_ECE-H-82E.md` | 本报告 |
