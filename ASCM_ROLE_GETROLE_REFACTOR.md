# ASCM Role GetRole 接口整合改造文档

## 1. 背景与需求

ASCM 侧 `GetRole` POP 接口已就绪，接口路径为 `POST /ascm/auth/role/getRole`，入参为 `roleId`，返回角色的完整信息（含三层嵌套的 `privileges` 结构）。

**核心诉求**：
- Terraform Provider 侧利用 `GetRole` 接口实现角色编排的**终态判断**
- 资源和数据源的 Read 函数应以 `GetRole` 为主要查询来源，替代此前低效的 `ListRoles` 列表查询

---

## 2. 改造思路与关键决策

### 2.1 终态判断的改造原则

Terraform 的 Read 函数负责在 Create/Update/Refresh 后判断资源是否到达期望状态。此前实现的问题：

| 资源 | 原 Read 实现 | 问题 |
|------|-------------|------|
| `ascm_ram_role` | 先 `ListRoles` 分页查询，再辅助调用 `GetRole` 仅取 `assume_role_policy_document` | 主信息来自列表查询，不精确；GetRole 能力未充分利用 |
| `ascm_custom_role` | 仅 `ListRoles` 查询，未调用 `GetRole` | 无法获取完整终态；`privileges` 等字段未回填 |

**改造方案**：Read 函数直接以 `GetRole` 为主要来源，若返回 NotFound 则清空 State（`d.SetId("")`），否则回填所有字段。

### 2.2 Schema 扩展策略

`GetRole` 返回的字段比 `ListRoles` 更完整，因此需要在两个资源的 Schema 中新增 Computed 字段，让用户可以获取到角色的完整信息：

- 基础状态：`code`, `active`, `default`, `enable`, `is_locked`, `locked`
- 组织归属：`owner_organization_id`, `owner_organization_name`
- 角色元数据：`role_type`, `ar_id`, `ram_role`, `role_level`
- 权限详情：`privileges`（三层嵌套：`privilege` → `privilege_structure` → `privilege_group`）

### 2.3 `ascm_custom_role` 的 `privileges` 特殊处理

`ascm_custom_role` 的 `privileges` 字段是 **Required** 的 `TypeSet`（用户配置时的 privilege code 列表）。但 `CreateRole` 后服务端会自动扩展附加大量系统 privilege，导致 Read 回填的完整 privilege 列表与配置不一致，触发 plan diff。

**决策**：Read 中**不回填** `privileges`（保持原有行为），新增独立的 Computed 字段 `privilege_details` 来展示 `GetRole` 返回的完整嵌套 privileges。这样：
- 配置侧：`privileges`（Required，用户传入的 code 列表）
- 查询侧：`privilege_details`（Computed，服务端返回的完整嵌套结构）

### 2.4 数据源整合决策

最初新增了 `ascm_ram_role` 和 `ascm_custom_role` 两个单条数据源。经评估后认为：
- 单条查询能力可以整合进现有的列表数据源 `ascm_ram_roles`
- 减少维护面，避免冗余数据源

**整合方式**：
- 删除两个单条数据源文件
- 扩展 `ascm_ram_roles` 的 `roles` 元素 Schema，增加完整字段
- 在 Read 中对每条匹配的 role 调用 `GetRole` 补充完整信息（包括 `privileges` 嵌套结构）

### 2.5 `GetRole` 请求路径修复

原有 `DescribeAscmRamRoleForRoleid` 中 `GetRole` 的 `PathPattern` 为空字符串：

```go
// 改造前
request := s.client.NewCommonRequest("POST", "ascm", "2019-05-10", "GetRole", "")
```

这导致真机测试时出现 `MissingDate` 签名错误。改造后补齐为 POP 接口定义的 path：

```go
// 改造后
request := s.client.NewCommonRequest("POST", "ascm", "2019-05-10", "GetRole", "/ascm/auth/role/getRole")
```

---

## 3. 具体改动文件

### 3.1 `extension_ascm.go`

扩展 `AscmRoleDataForGet` 结构体：
- 新增 `Description string`
- 扩展 `Privileges` 嵌套：添加 `Name`、以及 `PrivilegeStructures` 下的 `PrivilegeGroups`（含 `Code`/`Name`/`Type`）

### 3.2 `service_apsarastack_ascm.go`

- `DescribeAscmRamRoleForRoleid`：修复 `GetRole` 请求 path 为 `/ascm/auth/role/getRole`

### 3.3 `resource_apsarastack_ascm_ram_role.go`

- **Schema 扩展**：新增 12 个 Computed 字段（含 `privileges` 三层嵌套结构）
- **Read 改造**：完全使用 `DescribeAscmRamRoleForRoleid`（GetRole）替代 `DescribeAscmRamRole`（ListRoles）
- 回填所有新字段到 State

### 3.4 `resource_apsarastack_ascm_custom_role.go`

- **Schema 扩展**：新增多个 Computed 字段，以及 `privilege_details`（嵌套结构）
- **Read 改造**：使用 `GetRole` 替代 `ListRoles`
- `privileges`（Required TypeSet）在 Read 中**不回填**，避免 plan diff

### 3.5 `data_source_apsarastack_ascm_ram_roles.go`

- **Schema 扩展**：`roles` 元素新增 `owner_organization_name`、`is_locked`、`locked`、`ar_id`、`privileges`（嵌套）
- **Read 改造**：对每条匹配的 role 调用 `GetRole` 补充完整字段，替代原来仅对 `ROLETYPE_RAMROLEAUTHORIZATION` 类型补充 `assume_role_policy_document` 的局限逻辑

### 3.6 `provider.go`

- 无新增数据源注册（单条数据源已删除并整合进列表数据源）

---

## 4. 测试环境

| 项 | 值 |
|----|-----|
| 环境 | ECE-H-82E |
| Region | `cn-wulan-env82-d01` |
| POPGW Domain | `inter.env82.shuguang.com` |
| Proxy | `http://100.64.64.132:50432` |
| 用户 | admin（组织 AK/SK） |
| 资源集 | `ResourceSet(iaas_test)` |
| Protocol | HTTP |

### 环境变量配置

```bash
export TF_ACC=1
export ALIBABACLOUDSTACK_ACCESS_KEY=<admin_ak>
export ALIBABACLOUDSTACK_SECRET_KEY=<admin_sk>
export ALIBABACLOUDSTACK_REGION=cn-wulan-env82-d01
export ALIBABACLOUDSTACK_INSECURE=true
export ALIBABACLOUDSTACK_POPGW_DOMAIN=inter.env82.shuguang.com
export ALIBABACLOUDSTACK_PROXY=http://100.64.64.132:50432
export ALIBABACLOUDSTACK_PROTOCOL=HTTP
export ALIBABACLOUDSTACK_RESOURCE_GROUP_SET='ResourceSet(iaas_test)'
```

---

## 5. 测试记录

### 5.1 资源测试

| 测试用例 | 结果 | 耗时 | 说明 |
|---------|------|------|------|
| `TestAccAlibabacloudStackAscm_RamRoleBasic` | **PASS** | 48.98s | Create → Read(GetRole) → Update → Import 全链路验证 |
| `TestAccAlibabacloudStackAscm_CustomRoleBasic` | **PASS** | 25.43s | Create → Read(GetRole) → Import 验证；`privileges` 无 plan diff |

### 5.2 数据源测试

| 测试用例 | 结果 | 耗时 | 说明 |
|---------|------|------|------|
| `TestAccAlibabacloudStackAscmRamRolesDataSource` | **PASS** | 99.83s | 列表查询 + `GetRole` 补充完整字段验证 |

### 5.3 真机测试过程中发现并修复的问题

| 问题 | 根因 | 修复 |
|------|------|------|
| `MissingDate` 签名错误 | `GetRole` 请求 `PathPattern` 为空字符串，SDK 签名计算不完整 | `service_apsarastack_ascm.go` 中补齐 path 为 `/ascm/auth/role/getRole` |
| `resource group ID and organization not found for resource set` | 未设置 `ALIBABACLOUDSTACK_RESOURCE_GROUP_SET`，provider 初始化时自动查询资源集失败 | 显式配置 `ALIBABACLOUDSTACK_RESOURCE_GROUP_SET='ResourceSet(iaas_test)'` |
| `ascm_custom_role` plan diff | Read 回填了服务端自动扩展的完整 `privileges`，与用户配置的 3 个 privilege code 不一致 | 移除 Read 中对 `privileges` 的回填，保留 `privilege_details` 作为 Computed 展示字段 |

---

## 6. Git 提交记录

```
1b6dd103 refactor(ascm): merge standalone role data sources into ascm_ram_roles list
cc58adb0 feat(ascm): enhance Role resources and data sources with GetRole API
```

**分支**：`feature/ascm-role-getrole-enhancement`

---

## 7. 使用示例

### 7.1 RAM Role 资源

```hcl
resource "alibabacloudstack_ascm_ram_role" "this" {
  role_name                   = "tf-test-role"
  description                 = "Test role"
  organization_visibility     = "organizationVisibility.global"
  role_range                  = "roleRange.allOrganizations"
}

# 创建后可以通过以下 Computed 字段获取完整信息
# this.role_id
# this.role_type
# this.active
# this.privileges  # 完整嵌套 privileges
```

### 7.2 列表数据源（整合后）

```hcl
data "alibabacloudstack_ascm_ram_roles" "this" {
  name_regex = "tf-test"
}

# 通过 roles 列表访问完整字段
# data.alibabacloudstack_ascm_ram_roles.this.roles[0].privileges
# data.alibabacloudstack_ascm_ram_roles.this.roles[0].owner_organization_name
```

---

## 8. 总结

本次改造以 **GetRole 接口为终态判断核心**，完成了：
1. 两个 ASCM Role 资源的 Read 函数从 `ListRoles` 迁移到 `GetRole`
2. Schema 全面扩展，对齐 GetRole 返回的完整字段
3. 数据源层面将单条查询能力整合进现有列表数据源，避免冗余
4. 真机测试在 ECE-H-82E 环境全部通过
