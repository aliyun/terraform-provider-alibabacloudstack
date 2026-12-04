---
subcategory: "云数据库 RDS 版"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_rds_backuppolicy"
sidebar_current: "docs-Alibabacloudstack-resource-rds-backuppolicy"
description: |- 
  编排RDS备份策略资源
---

# alibabacloudstack_rds_backuppolicy
-> **NOTE:** 该资源等效别名有: `alibabacloudstack_db_backup_policy`

使用Provider配置的凭证在指定的资源集编排RDS备份策略资源。

-> **NOTE:** 更新时只发起一次 `ModifyBackupPolicy` 请求，所有发生变更的属性合并在该请求中提交。专有云 RDS 产品不支持公有云 API 用来区分数据备份与日志备份、从而分别发起请求的 `BackupPolicyMode` 参数，因此 Provider 不会发送该参数。

-> **NOTE:** 仅在 `enable_backup_log` 为 `true` 时才会上报日志备份相关属性的变更。当 `enable_backup_log` 为 `false` 时，Terraform 会忽略 `log_backup_retention_period`、`local_log_retention_hours`、`local_log_retention_space`、`high_space_usage_protection`、`archive_backup_retention_period`、`archive_backup_keep_count` 和 `archive_backup_keep_policy` 的变更，不会为这些属性规划更新。当配置中完全未设置 `log_backup_retention_period`、`local_log_retention_hours`、`local_log_retention_space`、`high_space_usage_protection`、`archive_backup_keep_count` 或 `archive_backup_keep_policy` 时，Terraform 保留服务返回的取值，而不会持续报告差异。

## 示例用法

```hcl
variable "creation" {
  default = "Rds"
}

variable "name" {
  default = "dbbackuppolicybasic"
}

data "alibabacloudstack_zones" "default" {
  available_resource_creation = "${var.creation}"
}

resource "alibabacloudstack_vpc" "default" {
  name       = "${var.name}"
  cidr_block = "172.16.0.0/16"
}

resource "alibabacloudstack_vswitch" "default" {
  vpc_id            = "${alibabacloudstack_vpc.default.id}"
  cidr_block        = "172.16.0.0/24"
  availability_zone = "${data.alibabacloudstack_zones.default.zones.0.id}"
  name              = "${var.name}"
}

resource "alibabacloudstack_db_instance" "instance" {
  engine           = "MySQL"
  engine_version   = "5.6"
  instance_type    = "rds.mysql.s1.small"
  instance_storage = "10"
  vswitch_id       = "${alibabacloudstack_vswitch.default.id}"
  instance_name    = "${var.name}"
}

resource "alibabacloudstack_rds_backuppolicy" "policy" {
  instance_id                  = "${alibabacloudstack_db_instance.instance.id}"
  preferred_backup_time        = "02:00Z-03:00Z"
  backup_retention_period      = 14
  enable_backup_log            = true
  log_backup_retention_period  = 14
  local_log_retention_hours    = 72
  local_log_retention_space    = 20
  high_space_usage_protection  = "Enable"
  log_backup_frequency         = "LogInterval"
  compress_type                = "1"
  archive_backup_retention_period = 90
  archive_backup_keep_count    = 5
  archive_backup_keep_policy    = "ByMonth"
}
```

## 参数说明

支持以下参数：

* `instance_id` - (必填, 变更时重建) - 要配置备份策略的 RDS 实例的 ID。
* `preferred_backup_time` - (选填) - 数据备份时间，格式：`HH:mmZ-HH:mmZ`(UTC 时间)。取值范围为 `00:00Z-01:00Z` 至 `23:00Z-24:00Z` 的整小时窗口。默认为 `"02:00Z-03:00Z"`。
* `backup_retention_period` - (选填) - 数据备份保留天数。取值范围：7~730。默认为 `7`。
* `enable_backup_log` - (选填, 可回读) - 是否开启日志备份：
  * **true**：表示已启用。
  * **false**：表示未启用。
  Provider 不设置默认值：如果未在配置中设置该属性，Provider 会发送 `EnableBackupLog=0`，即关闭日志备份。注意：“基础版”类别的 RDS 实例不支持设置日志备份。
* `log_backup_retention_period` - (选填, 可回读) - 日志备份保留天数。取值范围：7~730。Provider 不设置默认值：如果未在配置中设置该属性，将保留服务返回的取值。如果配置值大于 `backup_retention_period`，Provider 实际发送 `backup_retention_period`。仅适用于运行 MySQL 和 PostgreSQL 的实例。此参数仅在 `enable_backup_log` 设置为 `true` 时生效。
* `local_log_retention_hours` - (选填, 可回读) - 日志备份本地保留小时数。取值范围：0~168(0~7*24)。Provider 不设置默认值：如果未在配置中设置该属性，将保留服务返回的取值。
* `local_log_retention_space` - (选填, 可回读) - 本地日志的最大循环空间使用率。如果最大循环空间使用率超过，则清除最早的 Binlog 直到空间使用率低于此比例。取值范围：5~50。Provider 不设置默认值：如果未在配置中设置该属性，将保留服务返回的取值。
* `high_space_usage_protection` - (选填, 可回读) - 如果实例使用空间大于 80% 或剩余空间小于 5GB，是否强制清理 Binlog：
  * **Enable**：清理。
  * **Disable**：不清除。
  Provider 不设置默认值：如果未在配置中设置该属性，取值来自服务返回结果。运行 SQL Server 的实例始终回读为 `Enable`。
* `log_backup_frequency` - (选填, 可回读) - 日志备份频率：
  * **LogInterval**：每 30 分钟备份一次。
  * 默认与数据备份周期 `preferred_backup_time` 一致。仅当实例运行 SQL Server 且取值为 `LogInterval` 时，Provider 才会发送该参数。
* `compress_type` - (选填, 可回读) - 备份压缩方式：
  * **1**：zlib 压缩。
  * **4**：quicklz 压缩，启用数据库和表恢复。
  * **8**：MySQL8.0 quicklz 压缩但库表恢复不支持。
  填写其他取值会在校验阶段被拒绝。Provider 不设置默认值：如果未在配置中设置该属性，将保留服务返回的取值。
* `archive_backup_retention_period` - (选填, 可回读) - 归档备份保留天数。取值范围：30~1095。Provider 不设置默认值：如果未在配置中设置该属性，Provider 会发送 `0`，表示未启用归档备份。仅在 `enable_backup_log` 设置为 `true` 且实例为使用本地磁盘的 MySQL 实例时生效。
* `archive_backup_keep_count` - (选填, 可回读) - 保留的归档备份数量：
  * 当 `archive_backup_keep_policy` 设置为 `ByMonth` 时，值为 `1` 到 `31`。
  * 当 `archive_backup_keep_policy` 设置为 `ByWeek` 时，值为 `1` 到 `7`。
  * 当 `archive_backup_keep_policy` 设置为 `KeepAll` 时，此参数不需要。
  Provider 不设置默认值：如果未在配置中设置该属性，Provider 会发送 `1`。仅当实例为使用本地磁盘的 MySQL 实例时生效。
* `archive_backup_keep_policy` - (选填, 可回读) - 归档备份的保留周期：
  * **ByMonth**：按月。
  * **ByWeek**：按周。
  * **KeepAll**：保留所有。
  Provider 不设置默认值：如果未在配置中设置该属性，Provider 会发送 `0`。仅当实例为使用本地磁盘的 MySQL 实例时生效。
* `preferred_backup_period` - (选填, 可回读) - 优选备份周期。Provider 不设置默认值：如果未在配置中设置该属性，将保留服务返回的周期。

## 属性说明

除了上述参数外，还导出以下属性：

* `enable_backup_log` - 是否开启日志备份：
  * **true**：表示已启用。
  * **false**：表示未启用。
* `log_backup_retention_period` - 日志备份保留天数。取值范围：7~730，且不大于数据备份保留天数。仅在 `enable_backup_log` 设置为 `true` 时生效。
* `local_log_retention_hours` - 日志备份本地保留小时数。
* `local_log_retention_space` - 当前生效的本地日志最大循环空间使用率，以服务返回的取值为准。如果最大循环空间使用率超过，则清除最早的 Binlog 直到空间使用率低于此比例。取值范围：0~50。
* `log_backup_frequency` - 日志备份频率：
  * **LogInterval**：每 30 分钟备份一次。
  * 默认与数据备份周期 `preferred_backup_time` 一致。此参数仅适用于 SQL Server。
* `compress_type` - 当前生效的备份压缩方式，以服务返回的取值为准：
  * **0**：无压缩。
  * **1**：zlib 压缩。
  * **2**：并行 zlib 压缩。
  * **4**：quicklz 压缩，启用数据库和表恢复。
  * **8**：MySQL8.0 quicklz 压缩但库表恢复不支持。
* `archive_backup_retention_period` - 归档备份保留天数。默认值为 `0`，表示未启用归档备份。取值范围：30~1095。仅在 `enable_backup_log` 设置为 `true` 时生效。
* `archive_backup_keep_count` - 保留的归档备份数量。默认为 `1`。取值：
  * 当 `archive_backup_keep_policy` 设置为 `ByMonth` 时，值为 `1` 到 `31`。
  * 当 `archive_backup_keep_policy` 设置为 `ByWeek` 时，值为 `1` 到 `7`。
  * 当 `archive_backup_keep_policy` 设置为 `KeepAll` 时，此参数不需要。
* `archive_backup_keep_policy` - 归档备份的保留周期。保留在此周期内的备份数量由 `archive_backup_keep_count` 决定。取值：
  * **ByMonth**：按月。
  * **ByWeek**：按周。
  * **KeepAll**：保留所有。
* `preferred_backup_period` - 优选备份周期。

## 存量资源纳管

alibabacloudstack_rds_backuppolicy 可通过ID导入，例如：

```shell
$ terraform import alibabacloudstack_rds_backuppolicy.example <id>
```
