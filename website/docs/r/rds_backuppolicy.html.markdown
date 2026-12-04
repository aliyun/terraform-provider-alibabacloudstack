---
subcategory: "ApsaraDB RDS"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_rds_backuppolicy"
description: |- 
  Provides a rds Backuppolicy resource.
---

# alibabacloudstack_rds_backuppolicy
-> **NOTE:** Alias name has: `alibabacloudstack_db_backup_policy`

Provides a rds Backuppolicy resource.

-> **NOTE:** An update sends a single `ModifyBackupPolicy` request that carries all changed attributes together. The ApsaraStack RDS product does not support the `BackupPolicyMode` parameter that the public cloud API uses to update data backup and log backup in separate requests, so the provider never sends it.

-> **NOTE:** Changes to the log backup attributes are only reported while `enable_backup_log` is `true`. When `enable_backup_log` is `false`, Terraform ignores changes to `log_backup_retention_period`, `local_log_retention_hours`, `local_log_retention_space`, `high_space_usage_protection`, `archive_backup_retention_period`, `archive_backup_keep_count` and `archive_backup_keep_policy`, and no update is planned for them. When `log_backup_retention_period`, `local_log_retention_hours`, `local_log_retention_space`, `high_space_usage_protection`, `archive_backup_keep_count` or `archive_backup_keep_policy` is not set in the configuration at all, Terraform keeps the value returned by the service instead of reporting a perpetual diff.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew) The ID of the RDS instance for which the backup policy is being configured.
* `preferred_backup_time` - (Optional) Data backup time, in the format of `HH:mmZ-HH:mmZ` (UTC time). Valid values are the one-hour windows from `00:00Z-01:00Z` to `23:00Z-24:00Z`. Default to `"02:00Z-03:00Z"`.
* `backup_retention_period` - (Optional) Data backup retention days. Valid values: [7-730]. Default to `7`.
* `enable_backup_log` - (Optional, Computed) Whether to enable log backup. Valid values:
  * **true**: Indicates enabled.
  * **false**: Indicates disabled.
  The provider does not supply a default value. If the attribute is not set in the configuration, the provider sends `EnableBackupLog=0`, which disables log backup. Note: The 'Basic Edition' category RDS instance does not support setting log backup.
* `log_backup_retention_period` - (Optional, Computed) The number of days for which the log backup is retained. Valid values: [7-730]. The provider does not supply a default value: if the attribute is not set in the configuration, the value returned by the service is kept. If the configured value is larger than `backup_retention_period`, the provider sends `backup_retention_period` instead. This parameter is supported for instances that run MySQL and PostgreSQL. This parameter takes effect only when `enable_backup_log` is set to `true`.
* `local_log_retention_hours` - (Optional, Computed) Log backup local retention hours. Valid values: [0-168] (0~7*24). The provider does not supply a default value; if the attribute is not set in the configuration, the value returned by the service is kept.
* `local_log_retention_space` - (Optional, Computed) The maximum circular space usage of local logs. If the maximum circular space usage is exceeded, the earliest Binlog is cleared until the space usage is lower than this ratio. Valid values: [5-50]. The provider does not supply a default value; if the attribute is not set in the configuration, the value returned by the service is kept.
* `high_space_usage_protection` - (Optional, Computed) If the instance usage space is greater than 80% or the remaining space is less than 5GB, whether to force Binlog cleanup:
  * **Enable**: Clean up.
  * **Disable**: Do not clean up.
  The provider does not supply a default value; if the attribute is not set in the configuration, it is populated from the service response. For an instance that runs SQL Server, the provider always reports `Enable`.
* `log_backup_frequency` - (Optional, Computed) Log backup frequency. Valid values:
  * **LogInterval**: Backup every 30 minutes.
  * Default data backup cycle is the same as the data backup cycle `preferred_backup_time`. The provider sends this parameter only for instances that run SQL Server, and only when it is set to `LogInterval`.
* `compress_type` - (Optional, Computed) Backup compression method. Valid values:
  * **1**: zlib compression.
  * **4**: quicklz compression, enabling database and table recovery.
  * **8**: MySQL8.0 quicklz compression but library table recovery is not supported.
  Any other value is rejected during validation. The provider does not supply a default value; if the attribute is not set in the configuration, the value returned by the service is kept.
* `archive_backup_retention_period` - (Optional, Computed) Number of days to keep archived backups. Valid values: [30-1095]. The provider does not supply a default value: if the attribute is not set in the configuration, the provider sends `0`, which means the archive backup is not enabled. Takes effect only when `enable_backup_log` is set to `true` and the instance is a MySQL instance with local disks.
* `archive_backup_keep_count` - (Optional, Computed) Number of archived backups retained. Valid values:
  * When `archive_backup_keep_policy` is set to `ByMonth`, the value is from `1` to `31`.
  * When `archive_backup_keep_policy` is set to `ByWeek`, the value is from `1` to `7`.
  * When `archive_backup_keep_policy` is set to `KeepAll`, this parameter is not required.
  The provider does not supply a default value: if the attribute is not set in the configuration, the provider sends `1`. Takes effect only when the instance is a MySQL instance with local disks.
* `archive_backup_keep_policy` - (Optional, Computed) The retention period for archived backups. Valid values:
  * **ByMonth**: Month.
  * **ByWeek**: Week.
  * **KeepAll**: Keep all.
  The provider does not supply a default value: if the attribute is not set in the configuration, the provider sends `0`. Takes effect only when the instance is a MySQL instance with local disks.
* `preferred_backup_period` - (Optional, Computed) Preferred backup period. The provider does not supply a default value; if the attribute is not set in the configuration, the days returned by the service are kept.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `enable_backup_log` - Whether to enable log backup. Valid values:
  * **true**: Indicates enabled.
  * **false**: Indicates disabled.
* `log_backup_retention_period` - The number of days for which the log backup is retained. Valid values: [7-730]. The log backup retention period cannot be longer than the data backup retention period. This parameter takes effect only when `enable_backup_log` is set to `true`.
* `local_log_retention_hours` - Log backup local retention hours.
* `local_log_retention_space` - The maximum circular space usage of local logs in use, as returned by the service. If the maximum circular space usage is exceeded, the earliest Binlog is cleared until the space usage is lower than this ratio. Value: [0-50].
* `log_backup_frequency` - Log backup frequency. Valid values:
  * **LogInterval**: Back up every 30 minutes.
  * The default data backup cycle is the same as the data backup cycle `preferred_backup_time`. This parameter is only applicable to SQL Server.
* `compress_type` - Backup compression method in use, as returned by the service. Valid values:
  * **0**: No compression.
  * **1**: zlib compression.
  * **2**: Parallel zlib compression.
  * **4**: quicklz compression, enabling database and table recovery.
  * **8**: MySQL8.0 quicklz compression but library table recovery is not supported.
* `archive_backup_retention_period` - Number of days to keep archived backups. The default value is `0`, indicating that the archive backup is not enabled. Value: [30-1095]. Takes effect only when `enable_backup_log` is set to `true`.
* `archive_backup_keep_count` - Number of archived backups retained. Default is `1`. Value:
  * When `archive_backup_keep_policy` is set to `ByMonth`, the value is from `1` to `31`.
  * When `archive_backup_keep_policy` is set to `ByWeek`, the value is from `1` to `7`.
  * When `archive_backup_keep_policy` is set to `KeepAll`, this parameter is not required.
* `archive_backup_keep_policy` - The retention period for archived backups. The number of backups that can be saved in this period is determined by `archive_backup_keep_count`. Valid values:
  * **ByMonth**: Month.
  * **ByWeek**: Week.
  * **KeepAll**: Keep all.
* `preferred_backup_period` - Preferred backup period.

## Import

alibabacloudstack_rds_backuppolicy can be imported using the id, e.g.

```shell
$ terraform import alibabacloudstack_rds_backuppolicy.example <id>
```
