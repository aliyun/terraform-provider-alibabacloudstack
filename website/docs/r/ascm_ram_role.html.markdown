---
subcategory: "Apsara Stack Cloud Management"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_ascm_ram_role"
description: |-
  Provides Ascm ram role.
---

# alibabacloudstack_ascm_ram_role

Provides Ascm ram role.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `role_name` - (Required) Role name. Changing it renames the existing role.
* `organization_visibility` - (Required) organization visibility. Valid Values are - "organizationVisibility.organization", "organizationVisibility.orgAndSubOrgs" and "organizationVisibility.global". It cannot be changed on an existing role.
* `assume_role_policy_document` - (Optional) The assume role policy document, in JSON. It is required, and must be valid JSON, when `role_range` is `roleRange.rawRamRole`; expected format: `{"Version":"1","Statement":[{"Action":"sts:AssumeRole","Effect":"Allow","Principal":{"RAM":["acs:ram::<accountId>:root"]}}]}`. It is only sent on creation and cannot be changed on an existing role.
* `description` - (Optional) Description for the ram role. Note - It should not contain any spaces.
* `role_range` - (Required) Range of permissions for role management
  * roleRange.orgAndSubOrgs - Organization and cascading subordinate organizations
  * roleRange.allOrganizations - All Organizations
  * roleRange.userGroup - ResourceGroupSet under the Organization
  * roleRange.rawRamRole - Raw RAM role, which requires `assume_role_policy_document`

-> **NOTE:** `role_name` and `description` are updated in place through the `UpdateRoleInfo` API, and the resource ID is refreshed to the new `<role_name>:<role_id>` pair. Changing `organization_visibility` or `role_range` is rejected during apply; recreate the resource instead, for example with `terraform apply -replace`.

## Attributes Reference

The following attributes are exported:

* `id` - Ram Role Name of the user.
* `role_id` - The ID of the ram role.
* `code` - The code of the ram role.
* `active` - Whether the ram role is active.
* `default` - Whether the ram role is default.
* `enable` - Whether the ram role is enabled.
* `is_locked` - Whether the ram role is locked. **NOTE:** This field requires the `GetRole` API to be registered on the target environment. On older environments (e.g. v3.16.x / v3.18.0~v3.18.3) where `GetRole` is not available, this field will always be `false`.
* `locked` - Whether the ram role is locked. **NOTE:** This field requires the `GetRole` API. On older environments where `GetRole` is not available, this field will always be `false`.
* `owner_organization_id` - The ID of the owner organization.
* `owner_organization_name` - The name of the owner organization. **NOTE:** This field requires the `GetRole` API to be registered on the target environment. On older environments where `GetRole` is not available, this field will be empty.
* `role_type` - The type of the ram role.
* `ar_id` - The ARN ID of the ram role. **NOTE:** This field requires the `GetRole` API to be registered on the target environment. On older environments where `GetRole` is not available, this field will be empty.
* `ram_role` - Whether this is a RAM role.
* `privileges` - A list of privileges assigned to the ram role. **NOTE:** Detailed privilege information requires the `GetRole` API. On older environments where `GetRole` is not available, this list will be empty.

## Import

alibabacloudstack_ascm_ram_role can be imported using the composite ID in the format `<role_name>:<role_id>`, e.g.

```shell
$ terraform import alibabacloudstack_ascm_ram_role.example <role_name>:<role_id>
```
