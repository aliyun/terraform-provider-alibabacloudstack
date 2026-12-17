---
subcategory: "PolarDB"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_polardb_dbinstance"
description: |-
  Provides a polardb Dbinstance resource.
---

# alibabacloudstack_polardb_dbinstance

Provides a polardb Dbinstance resource.

## Example Usage
```
data "alibabacloudstack_zones" default {
  available_resource_creation = "VSwitch"
  enable_details = true
}



resource "alibabacloudstack_vpc_vpc" "default" {
  vpc_name = "${var.name}_vpc"
  cidr_block = "172.16.0.0/16"
}


resource "alibabacloudstack_vpc_vswitch" "default" {
  name = "${var.name}_vsw"
  vpc_id = "${alibabacloudstack_vpc_vpc.default.id}"
  cidr_block = "172.16.0.0/24"
  zone_id = "${data.alibabacloudstack_zones.default.zones.0.id}"
}



variable "name" {
	default = "tf-testaccdbinstanceconfig"
}

resource "alibabacloudstack_security_group" "default" {
	name   = "${var.name}"
	vpc_id = "${alibabacloudstack_vpc_vpc.default.id}"
}


resource "alibabacloudstack_polardb_dbinstance" "default" {
  instance_storage = "5"
  instance_name = "${var.name}"
  vswitch_id = "${alibabacloudstack_vpc_vswitch.default.id}"
  storage_type = "local_ssd"
  engine = "MySQL"
  engine_version = "5.7"
  instance_type = "rds.mysql.t1.small"
}
```

## Argument Reference

The following arguments are supported:
  * `engine` - (Required, ForceNew) - Database type. Return value:* MySQL* PostgreSQL* SQLServer* MariaDB
  * `engine_version` - (Required, ForceNew) - Database version.
  * `zone_id_slave1` - (Optional) - The ID of the availability zone for the first slave instance.
  * `zone_id_slave2` - (Optional) - The ID of the availability zone for the second slave instance.
  * `tde_status` - (Optional) - The Transparent Data Encryption (TDE) status of the instance.
  * `enable_ssl` - (Optional, ForceNew) - Whether SSL is enabled for the instance.
  * `storage_type` - (Optional, ForceNew) - Field `storage_type` is deprecated and will be removed in a future release. Please use new field `db_instance_storage_type` instead.
  * `db_instance_storage_type` - (Optional, ForceNew) - The storage type of the instance. Valid values:* **local_ssd**, **ephemeral_ssd**: local SSD disk.* **cloud_ssd**:SSD disk.* **cloud_essd**:ESSD cloud disk.
  * `encryption_key` - (Optional) - The key ID of the disk encryption in the same region. This parameter indicates that cloud disk encryption is enabled and cannot be turned off after it is enabled, and **RoleARN** is required * *.You can view the key ID in the key management service console or create a new key. For more information, see [Create Key](~~ 181610 ~~).
  * `encryption` - (Optional, ForceNew) -  Whether encryption is enabled for the instance.
  * `instance_type` - (Optional) - Field `instance_type` is deprecated and will be removed in a future release. Please use new field `db_instance_class` instead.
  * `db_instance_class` - (Optional) - Instance type. For more information, see [instance type table](~~ 26312 ~~).
  * `instance_storage` - (Optional) - Field `instance_storage` is deprecated and will be removed in a future release. Please use new field `db_instance_storage` instead.
  * `db_instance_storage` - (Optional) - The storage capacity of the database instance.
  * `instance_charge_type` - (Optional) - Field `instance_charge_type` is deprecated and will be removed in a future release. Please use new field `payment_type` instead.
  * `payment_type` - (Optional) - The instance payment method. Valid values:**PayAsYouGo**: PayAsYouGo.**Subscription**: Subscription.**Serverless**:Serverless paid type, which only supports MySQL instances.
  * `period` - (Optional) - Specify the subscription instance as the year or month type. Valid values:Year: Year of Package.Month: monthly.
  * `monitoring_period` - (Optional) - The monitoring period for the instance.
  * `auto_renew` - (Optional) - Whether the instance is automatically renewed. It is only passed in when creating a subscription instance. Valid values:-**true**-**false**> * If you purchase on a monthly basis, the automatic renewal period is 1 month. * If you purchase on an annual basis, the automatic renewal period is 1 year.
  * `auto_renew_period` - (Optional) - The auto-renewal period for the instance.
  * `zone_id` - (Optional, ForceNew) - The ID of the availability zone for the instance.
  * `vswitch_id` - (Optional, ForceNew) - The ID of the VSwitch for the instance.
  * `instance_name` - (Optional) - Field `instance_name` is deprecated and will be removed in a future release. Please use new field `db_instance_description` instead.
  * `db_instance_description` - (Optional) - The description of the database instance.
  * `security_ip_mode` - (Optional) - The security IP mode for the instance.
  * `security_ips` - (Optional, Deprecated) - The IP addresses of the `default` whitelist group. Conflicts with `security_groups`; only one of the two may be configured. Whitelist groups other than `default` are neither created nor deleted by this field, but they are still reported by the `security_groups` attribute. Deprecated: use `security_groups` instead, `security_ips` will be removed in version 3.21.0. Before this release `security_ips` reported the union of every non-hidden whitelist group, so upgrading the provider can produce a one-off plan difference on instances that carry additional groups - review the plan before applying.
  * `security_groups` - (Optional) - The complete set of whitelist groups. Conflicts with `security_ips`. Each entry takes `group_name` and `security_ips`. `group_name` may only contain letters, digits and underscores, and must not be empty. The list must include the `default` group, which always exists on the instance and can never be deleted, and every listed group must hold at least one address - a plan that omits `default` or declares an empty group is rejected before apply. Both checks read the raw configuration, so a group whose address list comes from a value that is still unknown at plan time is not rejected there. If the resolved list turns out to be empty, `127.0.0.1` is sent instead, which the configuration did not ask for and which then plans a change on every subsequent run: point such an attribute at a known non-empty list. The `default` group is written without `ModifyMode` (overwrite), a group that does not exist yet is created with `ModifyMode=Append`, and a group that exists on the instance but is missing from the configuration is removed with `ModifyMode=Delete`. System-managed groups whose `DBInstanceIPArrayAttribute` is `hidden` are never read into or written from this field.
  * `maintain_time` - (Optional) - Instance maintenance time period, which is the UTC time, +8 hours is the maintenance time period displayed on the console.
  * `role_arn` - (Optional) - The Global Resource Descriptor (ARN) that authorizes the POLARDB cloud service account to access KMS. You can view the ARN information by using the [CheckCloudResourceAuthorized](~~ 446261 ~~) interface.
  * `parameters` - (Optional) A mapping of parameters to the resource.
  * `force_restart` - (Optional) Specifies whether to force restart the instance.
  * `tags` - (Optional) A mapping of tags to assign to the resource.
  * `acl` - (Optional) The ACL of the instance. Valid values:*`prefer`, `require`, `verify-ca`, `verify-full`, `cert`.
  * `cpu_type` - (Optional) The CPU type of the instance.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
  * `storage_type` - The storage type of the instance. Valid values: Valid values:* **local_ssd**, **ephemeral_ssd**: local SSD disk.* **cloud_ssd**:SSD disk.* **cloud_essd**:ESSD cloud disk.
  * `db_instance_storage_type` - The storage type of the instance. Valid values:* **local_ssd**, **ephemeral_ssd**: local SSD disk.* **cloud_ssd**:SSD disk.* **cloud_essd**:ESSD cloud disk.
  * `instance_type` - The type of the instance.
  * `db_instance_class` - Instance type. For more information, see [instance type table](~~ 26312 ~~).
  * `instance_storage` - The storage capacity of the instance.
  * `db_instance_storage` -  The storage capacity of the database instance.
  * `instance_charge_type` - The charge type of the instance.
  * `payment_type` - The instance payment method. Valid values:**PayAsYouGo**: PayAsYouGo.**Subscription**: Subscription.**Serverless**:Serverless paid type, which only supports MySQL instances.
  * `monitoring_period` -  The monitoring period for the instance.
  * `zone_id` - The ID of the availability zone for the instance.
  * `instance_name` - The name of the instance.
  * `db_instance_description` - The description of the database instance.
  * `connection_string` - The connection string for the instance.
  * `port` - Connection port.
  * `maintain_time` - Instance maintenance time period, which is the UTC time, +8 hours is the maintenance time period displayed on the console.
  * `role_arn` - The Global Resource Descriptor (ARN) that authorizes the POLARDB cloud service account to access KMS. You can view the ARN information by using the [CheckCloudResourceAuthorized](~~ 446261 ~~) interface.

## Timeouts

* `create` - (Defaults to 60 mins) Used when create the resource.
* `update` - (Defaults to 45 mins) Used when update the resource.
* `delete` - (Defaults to 45 mins) Used when delete the resource.

## Import

alibabacloudstack_polardb_dbinstance can be imported using the id, e.g.

```shell
$ terraform import alibabacloudstack_polardb_dbinstance.example <id>
```
