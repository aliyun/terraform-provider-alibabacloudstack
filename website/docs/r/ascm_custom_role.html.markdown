---
subcategory: "Apsara Stack Cloud Management"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_ascm_custom_role"
description: |-
  Provides an ASCM custom role resource.
---

# alibabacloudstack_ascm_custom_role

Provides an ASCM custom role resource.

-> **NOTE:** The Update operation is not implemented for this resource. Once created, the resource cannot be modified. Changing any arguments will not trigger an update.

## Example Usage

```
resource "alibabacloudstack_ascm_custom_role" "ramrole" {
  role_name = "Test_DELTA_Custom"
  description = "TestingComplete"
  organization_visibility = "organizationVisibility.global"
  role_range = "roleRange.allOrganizations"
  privileges = [
          "PRIG_SYS_BILLING_CLOUDPRODUCTBILL_READ",
          "PRIG_SYS_BILLING_ORGRSBILL_READ",
          "PRIG_SYS_BILLING_BILL_EXPORT",
          "PRIG_SYS_BILLING_BILL_MODIFY",
          "PRIG_SYS_CHANGEOWN_READ",
          "PRIG_SYS_CHANGEOWN_ORGANIZATION",
          "PRIG_SYS_CHANGEOWN_RESOURCESET",
          "PRIG_SYS_CHANGEOWN_USER",
          "PRIG_SYS_CHANGEOWN_RESOURCE",
          "PRIG_SYS_CHARGING_PRICE_READ",
          "PRIG_SYS_CHARGING_PRICE_OPERATE",
          "PRIG_SYS_CHARGING_PRICE_CREATE_DELETE",
          "PRIG_SYS_DOWNLOAD_CENTER_TASK_READ",
          "PRIG_SYS_DOWNLOAD_CENTER_TASK_CREATE",
          "PRIG_SYS_DOWNLOAD_CENTER_TASK_DELETE",
          "PRIG_SYS_DOWNLOAD_CENTER_REPORT_DOWNLOAD",
          "PRIG_SYS_LOGINPOLICY_READ",
          "PRIG_SYS_LOGINPOLICY_CREATE_DELETE",
          "PRIG_SYS_LOGINPOLICY_OPERATE",
          "PRIG_SYS_MENU_MANAGE",
          "PRIG_SYS_METERING_READ",
          "PRIG_SYS_METERING_EXPORT",
          "PRIG_SYS_MSGCENTER",
          "PRIG_SYS_OPLOG_READ",
          "PRIG_SYS_OPLOG_OPERATE",
          "PRIG_SYS_ORG_READ",
          "PRIG_SYS_ORG_CREATE_DELETE",
          "PRIG_SYS_ORG_OPERATE",
          "PRIG_SYS_ORG_AK_READ",
          "PRIG_SYS_QUOTA_READ",
          "PRIG_SYS_QUOTA_OPERATE",
          "PRIG_SYS_RESOURCESET_READ",
          "PRIG_SYS_RESOURCESET_CREATE_DELETE",
          "PRIG_SYS_RESOURCESET_OPERATE",
          "PRIG_SYS_ROLE_READ",
          "PRIG_SYS_ROLE_CREATE_DELETE",
          "PRIG_SYS_ROLE_OPERATE",
          "PRIG_SYS_SYSCONF",
          "PRIG_SYS_USER_READ",
          "PRIG_SYS_USER_CREATE_DELETE",
          "PRIG_SYS_USER_OPERATE",
          "PRIG_SYS_USERGROUP_READ",
          "PRIG_SYS_USERGROUP_CREATE_DELETE",
          "PRIG_SYS_USERGROUP_OPERATE"
          ]
}
output "Custom_role" {
  value = alibabacloudstack_ascm_custom_role.ramrole.*
}
```
## Argument Reference

The following arguments are supported:

* `role_name` - (Required) The name of the custom role. The length is between 2 and 128 characters. Changing it renames the existing role.
* `organization_visibility` - (Required) The organization visibility of the custom role. Valid values: `organizationVisibility.organization`, `organizationVisibility.orgAndSubOrgs`, `organizationVisibility.global`. It cannot be changed on an existing role.
* `role_range` - (Required) The range of the custom role. Valid values: `roleRange.allOrganizations`, `roleRange.currentOrganization`. It cannot be changed on an existing role.
* `privileges` - (Required) A list of privileges assigned to the custom role. At least one privilege must be specified. Each privilege is represented as a string. It cannot be changed on an existing role.
* `description` - (Optional) The description of the custom role.

-> **NOTE:** `role_name` and `description` are updated in place through the `UpdateRoleInfo` API, and the resource ID is refreshed to the new `<role_name>:<role_id>` pair. Changing `organization_visibility`, `role_range` or `privileges` is rejected during apply (previously such a change was silently ignored while the apply still reported success); recreate the resource instead, for example with `terraform apply -replace`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the custom role. The format is `<role_name>:<role_id>`.
* `role_id` - The internal ID of the custom role.
* `role_name` - The name of the custom role.
* `code` - The code of the custom role.
* `active` - Whether the custom role is active.
* `default` - Whether the custom role is default.
* `enable` - Whether the custom role is enabled.
* `is_locked` - Whether the custom role is locked. **NOTE:** This field requires the `GetRole` API to be registered on the target environment. On older environments (e.g. v3.16.x / v3.18.0~v3.18.3) where `GetRole` is not available, this field will always be `false`.
* `locked` - Whether the custom role is locked. **NOTE:** This field requires the `GetRole` API. On older environments where `GetRole` is not available, this field will always be `false`.
* `owner_organization_id` - The ID of the owner organization.
* `owner_organization_name` - The name of the owner organization. **NOTE:** This field requires the `GetRole` API to be registered on the target environment. On older environments where `GetRole` is not available, this field will be empty.
* `role_type` - The type of the custom role.
* `ar_id` - The ARN ID of the custom role. **NOTE:** This field requires the `GetRole` API to be registered on the target environment. On older environments where `GetRole` is not available, this field will be empty.
* `ram_role` - Whether this is a RAM role.
* `privilege_details` - A list of privilege details assigned to the custom role. **NOTE:** Detailed privilege information requires the `GetRole` API. On older environments where `GetRole` is not available, this list will be empty.

## Import

ASCM custom role can be imported using the role name and role ID separated by a colon, e.g.

```
$ terraform import alibabacloudstack_ascm_custom_role.example my-custom-role:12345
```