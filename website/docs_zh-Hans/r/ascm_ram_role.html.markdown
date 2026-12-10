---
subcategory: "企业控制台(ASCM)"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_ascm_ram_role"
sidebar_current: "docs-Alibabacloudstack-resource-ascm-ram-role"
description: |-
  编排ASCM的RAM角色
---

# alibabacloudstack_ascm_ram_role

使用Provider配置的凭证在指定的资源集下编排ASCM的RAM角色。

## 示例用法

```
resource "alibabacloudstack_ascm_ram_role" "default" {
  role_name = "TestingRamRole"
  description = "TestingRam"
  organization_visibility = "organizationVisibility.global"
}
output "ramrole" {
  value = alibabacloudstack_ascm_ram_role.default.*
}
```

## 参数说明

以下参数是支持的：

* `role_name` - (必填) 角色名称。修改该值会对已有角色执行改名。
* `organization_visibility` - (必填) 组织可见性。存量角色不支持修改该值。有效值为：
  * `organizationVisibility.organization` - 当前组织内可见。
  * `organizationVisibility.orgAndSubOrgs` - 当前组织及其子组织内可见。
  * `organizationVisibility.global` - 全局可见。
* `assume_role_policy_document` - (可选) 角色的信任策略文档，需为合法 JSON。当 `role_range` 为 `roleRange.rawRamRole` 时该参数必填；参考格式：`{"Version":"1","Statement":[{"Action":"sts:AssumeRole","Effect":"Allow","Principal":{"RAM":["acs:ram::<accountId>:root"]}}]}`。该参数仅在创建时下发，存量角色不支持修改。
* `description` - (可选) RAM角色的描述。注意：不应包含任何空格。
* `role_range` - (必填) 角色管理的权限范围。存量角色不支持修改该值。有效值为：
  * `roleRange.orgAndSubOrgs` - 组织和级联的下属组织。
  * `roleRange.allOrganizations` - 所有组织。
  * `roleRange.userGroup` - 组织下的资源组集。
  * `roleRange.rawRamRole` - 原生 RAM 角色，需同时配置 `assume_role_policy_document`。

-> **注意：** `role_name` 与 `description` 通过 `UpdateRoleInfo` 接口原地更新，更新后资源 ID 会同步刷新为新的 `<role_name>:<role_id>`。修改 `organization_visibility` 或 `role_range` 会在 apply 阶段直接报错，需要重建资源，例如执行 `terraform apply -replace`。

## 属性说明

以下属性是导出的：

* `id` - 用户的RAM角色名称。
* `role_id` - RAM角色的ID。
* `code` - RAM角色的代码。
* `active` - RAM角色是否处于活动状态。
* `default` - RAM角色是否为默认角色。
* `enable` - RAM角色是否被启用。
* `is_locked` - RAM角色是否被锁定。**注意：** 该字段依赖目标环境注册了 `GetRole` 接口。在 `GetRole` 不可用的旧环境（如 v3.16.x / v3.18.0~v3.18.3）上该字段始终为 `false`。
* `locked` - RAM角色是否被锁定。**注意：** 该字段依赖 `GetRole` 接口，在 `GetRole` 不可用的旧环境上始终为 `false`。
* `owner_organization_id` - 所属组织的 ID。
* `owner_organization_name` - 所属组织的名称。**注意：** 该字段依赖目标环境注册了 `GetRole` 接口，在旧环境上为空。
* `role_type` - RAM角色的类型。
* `ar_id` - RAM角色的 ARN ID。**注意：** 该字段依赖目标环境注册了 `GetRole` 接口，在旧环境上为空。
* `ram_role` - 是否为 RAM 角色。
* `privileges` - RAM角色被授予的权限列表。**注意：** 权限明细依赖 `GetRole` 接口，在旧环境上为空列表；每个元素包含 `code`、`name` 与 `privilege_structures`，`privilege_structures` 的每个元素包含 `code`、`name` 与 `privilege_groups`，`privilege_groups` 的每个元素包含 `code`、`name` 与 `type`。

## 存量资源纳管

alibabacloudstack_ascm_ram_role 可以使用组合 ID 导入，格式为 `<role_name>:<role_id>`，例如：

```shell
$ terraform import alibabacloudstack_ascm_ram_role.example <role_name>:<role_id>
```
