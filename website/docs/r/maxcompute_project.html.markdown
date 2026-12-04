---
subcategory: "MaxCompute"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_maxcompute_project"
description: |-
  Provides a Alibabacloudstack maxcompute project resource.
---

# alibabacloudstack_maxcompute_project

The project is the basic unit of operation in maxcompute. 

## Example Usage

Basic Usage

```terraform
variable "name" {
}

data "alibabacloudstack_maxcompute_clusters" "default"{
	name_regex = "HYBRIDODPSCLUSTER-.*"
}

resource "alibabacloudstack_vpc_vpc" "default" {
  vpc_name = "${var.name}_vpc"
  cidr_block = "172.16.0.0/16"
}


resource "alibabacloudstack_maxcompute_cu" "default" {
	cu_name =      "${var.name}"
	cu_num =       2
	cluster_name = "${data.alibabacloudstack_maxcompute_clusters.default.clusters.0.cluster}"
}


resource "alibabacloudstack_maxcompute_project" "default" {
  account_pk = ""
  account = ""
  quota_id = "${alibabacloudstack_maxcompute_cu.default.id}"
  external_table = "true"
  vpc_ids = [
              "${alibabacloudstack_vpc_vpc.default.id}"
            ]
  name = "${var.name}"
  disk = "50"
}
```

Project Encryption Usage

```terraform
resource "alibabacloudstack_kms_key" "default" {
  description            = "key for maxcompute project encryption"
  pending_window_in_days = 7
  key_state              = "Enabled"
}

# alibabacloudstack_maxcompute_cu.default is the cu created in the Basic Usage example above.
resource "alibabacloudstack_maxcompute_project" "encrypted" {
  name              = "tf_maxcompute_project_enc"
  account           = ""
  account_pk        = ""
  quota_id          = "${alibabacloudstack_maxcompute_cu.default.id}"
  disk              = "50"
  encryption        = true
  encrypt_algorithm = "AES256"
  encryption_key    = "${alibabacloudstack_kms_key.default.id}"
}
```

## Argument Reference

The following arguments are supported:
* `name` - (Required, ForceNew) It has been deprecated from provider version 1.110.0 and `project_name` instead.
* `quota_id` - (Required) The quota ID of the maxcompute project. 
* `disk` - (Required) The disk size of the maxcompute project. 
* `account` - (Required, ForceNew) The account of the maxcompute project.
* `account_pk` - (Required, ForceNew) The account pk of the maxcompute project.
* `external_table` - (Optional) Whether to enable joint computing.
* `vpc_ids` - (Optional) The vpc ids of the maxcompute project.
* `core_arch` - (Optional) The core arch of the maxcompute project.
* `cpu_type` - (Optional) The cpu type of the maxcompute project.
* `encryption` - (Optional) Specifies whether to enable project encryption of the maxcompute project. When it is set to `true`, the provider submits the encryption configuration through the `UpdateOdpsProjectPropertiesForAscm` API after the project is created, and submits it again when `encryption`, `encrypt_algorithm` or `encryption_key` changes. The provider always submits the enable flag as `true`, so encryption cannot be turned off through this attribute once it has been enabled.
* `encrypt_algorithm` - (Optional) The encryption algorithm of the maxcompute project. Valid values: `SM4`, `RC4`, `AES256`, `AESCTR`.
* `encryption_key` - (Optional) The ID of the key used to encrypt the maxcompute project, such as the `id` of an `alibabacloudstack_kms_key` resource. The service reports the key in the `KeyId:AliUid` form and only the `KeyId` part is kept in the state.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the maxcompute project. It is the same as its name.
* `name` - The name of the maxcompute project. 

## Import

MaxCompute project can be imported using the *name* or ID, e.g.

```
$ terraform import alibabacloudstack_maxcompute_project.example tf_maxcompute_project
```