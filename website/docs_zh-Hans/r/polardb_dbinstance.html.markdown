---
subcategory: "云原生数据库 PolarDB"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_polardb_dbinstance"
sidebar_current: "docs-Alibabacloudstack-resource-polardb-dbinstance"
description: |- 
  编排polardb数据库实例
---

# alibabacloudstack_polardb_dbinstance

使用Provider配置的凭证在指定的资源集编排polardb数据库实例。

## 示例用法

```hcl
	variable "name" {
		default = "%v"
	}

	resource "alibabacloudstack_polardb_dbinstance" "default" {
	instance_storage = "5"
	instance_name = "${var.name}"
	storage_type = "local_ssd"
	engine = "MySQL"
	engine_version = "5.7"
	instance_type = "rds.mysql.t1.small"
	}

	resource "alibabacloudstack_polardb_proxy" "default" {
		db_instance_id = "${alibabacloudstack_polardb_dbinstance.default.id}"
		polardb_proxy_instance_num = "1"
	}
```

## 参数说明

支持以下参数：
  * `engine` - (必填, 变更时重建) - 数据库类型。返回值：* MySQL* PostgreSQL* SQLServer* MariaDB
  * `engine_version` - (必填, 变更时重建) - 数据库版本。
  * `zone_id_slave1` - (选填) - 第一从实例所在的可用区ID。
  * `zone_id_slave2` - (选填) - 第二从实例所在的可用区ID。
  * `tde_status` - (选填) - 实例的透明数据加密(TDE)状态。
  * `enable_ssl` - (选填, 变更时重建) - 是否为实例启用SSL。
  * `storage_type` - (选填, 变更时重建) - 字段`storage_type`已被废弃，将在未来的版本中移除，请改用新字段`db_instance_storage_type`。
  * `db_instance_storage_type` - (选填, 变更时重建) - 实例储存类型，取值：* **local_ssd**、**ephemeral_ssd**：本地SSD盘。* **cloud_ssd**：SSD云盘。* **cloud_essd**：ESSD云盘。
  * `encryption_key` - (选填) - 同地域内的云盘加密的密钥ID。传入此参数表示开启云盘加密(开启后无法关闭)，并且需要传入**RoleARN**。您可以在密钥管理服务控制台查看密钥ID，也可以创建新的密钥。详情请参见[创建密钥](~~181610~~)。
  * `encryption` - (选填, 变更时重建) - 是否为实例启用加密。
  * `instance_type` - (选填) - 字段`instance_type`已被废弃，将在未来的版本中移除，请改用新字段`db_instance_class`。
  * `db_instance_class` - (选填) - 实例规格，详情请参见[实例规格表](~~26312~~)。
  * `instance_storage` - (选填) - 字段`instance_storage`已被废弃，将在未来的版本中移除，请改用新字段`db_instance_storage`。
  * `db_instance_storage` - (选填) - 数据库实例的存储容量。
  * `instance_charge_type` - (选填) - 字段`instance_charge_type`已被废弃，将在未来的版本中移除，请改用新字段`payment_type`。
  * `payment_type` - (选填) - 实例付费方式，取值：**PayAsYouGo**：按量付费。**Subscription**：包年包月。**Serverless**：Serverless付费类型，仅支持MySQL实例。
  * `period` - (选填) - 指定预付费实例为包年或者包月类型，取值：Year：包年。Month：包月。
  * `monitoring_period` - (选填) - 实例的监控周期。
  * `auto_renew` - (选填) - 实例是否自动续费，仅在创建包年包月实例时传入，取值：- **true**- **false**> * 按月购买，则自动续费周期为1个月。* 按年购买，则自动续费周期为1年。
  * `auto_renew_period` - (选填) - 实例的自动续费周期。
  * `zone_id` - (选填, 变更时重建) - 实例所在的可用区ID。
  * `vswitch_id` - (选填, 变更时重建) - 实例的VSwitch ID。
  * `instance_name` - (选填) - 字段`instance_name`已被废弃，将在未来的版本中移除，请改用新字段`db_instance_description`。
  * `db_instance_description` - (选填) - 数据库实例的描述。
  * `security_ip_mode` - (选填) - 实例的安全IP模式。
  * `security_ips` - (选填, 已废弃) - `default` 白名单组内的IP地址列表，与 `security_groups` 互斥，两者只能配置其一。除 `default` 以外的白名单组不会由该字段创建或删除，但仍会通过 `security_groups` 属性如实展示。字段`security_ips`已被废弃，将在版本 3.21.0 中移除，请改用新字段`security_groups`。注意：在本版本之前 `security_ips` 上报的是所有非隐藏白名单组的并集，因此对存在额外白名单组的实例，升级 provider 后可能出现一次性的计划差异，执行前请先检查 plan 结果。
  * `security_groups` - (选填) - 实例的全量白名单组集合，与 `security_ips` 互斥。每项包含 `group_name` 和 `security_ips`。`group_name` 只能使用字母、数字和下划线且不可为空。列表中必须包含 `default` 组（该组在实例上始终存在且不可删除），且每个组至少要有一个地址；省略 `default` 或声明空组的配置会在执行前被拒绝。两项检查读取的是原始配置，因此当地址列表来自 plan 阶段尚未解析的值时不会在此处被拒绝；若该列表最终解析为空，将退回发送 `127.0.0.1`，而这并非配置所要求的内容，会导致此后每次 plan 都产生变更，请把这类属性指向已知非空的列表。写入规则：`default` 组不传 `ModifyMode`（覆盖），实例上尚不存在的组以 `ModifyMode=Append` 创建，实例上存在但未出现在配置中的组以 `ModifyMode=Delete` 删除。`DBInstanceIPArrayAttribute` 为 `hidden` 的系统托管组不会读入该字段，也不会由其变更。
  * `maintain_time` - (选填) - 实例可维护时间段，是UTC时间，+8小时才是控制台上显示的可维护时间段。
  * `role_arn` - (选填) - 主账号授权POLARDB云服务账号访问KMS权限的全局资源描述符(ARN)。您可以通过[CheckCloudResourceAuthorized](~~446261~~)接口查看ARN信息。
  * `parameters` - (选填) 实例内核参数配置。
  * `force_restart` - (选填) 指定是否强制重启实例。
  * `tags` - (选填) 要分配给资源的标签映射。
  * `acl` - (Optional) SSL连接的ACL模式. 取值:`prefer`, `require`, `verify-ca`, `verify-full`, `cert`.
  * `cpu_type` - (Optional) CPU类型。
## 属性参考

除了上述所有参数外，还导出了以下属性：
  * `storage_type` - 实例的存储类型。有效值：* **local_ssd**, **ephemeral_ssd**: 本地SSD磁盘.* **cloud_ssd**: SSD磁盘.* **cloud_essd**: ESSD云盘。
  * `db_instance_storage_type` - 实例储存类型，取值：* **local_ssd**、**ephemeral_ssd**：本地SSD盘。* **cloud_ssd**：SSD云盘。* **cloud_essd**：ESSD云盘。
  * `instance_type` - 实例类型。
  * `db_instance_class` - 实例规格，详情请参见[实例规格表](~~26312~~)。
  * `instance_storage` - 实例的存储容量。
  * `db_instance_storage` - 数据库实例的存储容量。
  * `instance_charge_type` - 实例的计费类型。
  * `payment_type` - 实例付费方式，取值：**PayAsYouGo**：按量付费。**Subscription**：包年包月。**Serverless**：Serverless付费类型，仅支持MySQL实例。
  * `monitoring_period` - 实例的监控周期。
  * `zone_id` - 实例所在的可用区ID。
  * `instance_name` - 实例名称。
  * `db_instance_description` - 数据库实例的描述。
  * `connection_string` - 实例的连接字符串。
  * `port` - 连接端口。
  * `maintain_time` - 实例可维护时间段，是UTC时间，+8小时才是控制台上显示的可维护时间段。
  * `role_arn` - 主账号授权POLARDB云服务账号访问KMS权限的全局资源描述符(ARN)。您可以通过[CheckCloudResourceAuthorized](~~446261~~)接口查看ARN信息。

## 超时配置

* `create` - （默认60分钟）创建资源时使用。
* `update` - （默认45分钟）更新资源时使用。
* `delete` - （默认45分钟）删除资源时使用。

## 存量资源纳管

alibabacloudstack_polardb_dbinstance 可通过ID导入，例如：

```shell
$ terraform import alibabacloudstack_polardb_dbinstance.example <id>
```
