---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_image"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-image"
description: |-
  Provides a AlibabacloudStack Aistudio Image resource.
---

# alibabacloudstack_aistudio_image

Provides an AI Studio **image collection**. A collection is the container that holds one or more image versions; each version is managed separately by [`alibabacloudstack_aistudio_image_version`](https://www.terraform.io).

The attributes on this resource are all **collection-scoped**. Registry location (`image_namespace`, `image_repo`, `image_repo_tag`, `image_address`) and per-version metadata belong to a single version and must be set on `alibabacloudstack_aistudio_image_version` instead.

~> **NOTE:** `UpdateCustomImage` is a dual-mode action: it updates the collection only while `imageVersion`/`imageVersionId` stay absent, and switches to a version branch that discards every argument below as soon as either one is sent. On the collection branch `image_name`, `image_desc` and `use_case_list` are applied in place, but `frame_work` and `gpu_manufacturer_list` cannot be changed at all, so those two remain `ForceNew` and editing either one **destroys and recreates the collection together with all of its versions**.

## Example Usage

```shell
resource "alibabacloudstack_aistudio_image" "example" {
  image_name = "pytorch-training"
  image_desc = "PyTorch training images"
  frame_work = 1
}

resource "alibabacloudstack_aistudio_image_version" "example" {
  image_id        = alibabacloudstack_aistudio_image.example.id
  image_version   = "v2.1.0"
  image_namespace = "aistudio"
  image_repo      = "pytorch"
  image_repo_tag  = "2.1.0-cuda12.1"
  image_address   = "registry.example.com/aistudio/pytorch:2.1.0-cuda12.1"
}
```

## Argument Reference

* `image_name` - (Required) The name of the image collection. Length is between 1 and 64 characters. The backend does not enforce uniqueness, so two collections may share a name; each receives a distinct `image_id`. Renaming updates the collection in place.
* `image_desc` - (Optional) The description of the image collection. Length is between 0 and 256 characters. Updated in place.
* `frame_work` - (Optional, ForceNew) The framework the collection is registered under. Immutable after creation, so changing it recreates the collection.
* `use_case_list` - (Optional) A JSON array of use-case tag codes, for example `["inference","training"]`. The backend stores each entry as an object carrying `tagCode` and a normalised `tagName`. Updated in place; omitting the attribute clears the stored tags. Only tag codes already registered in the environment survive - unknown codes are dropped without an error, because the tag dictionary action `ListTags` is not exposed on the POP gateway.
* `gpu_manufacturer_list` - (Optional, ForceNew) A JSON array of GPU manufacturer tag codes, for example `["NVIDIA"]`. The console lists them under **Chip Manufacturer** and its own candidate set is `NVIDIA`, `HYGON`, `HUAWEI_Ascend`, `KUN_LUN_XIN`, `APG` and `CPU`. Immutable after creation, so changing it recreates the collection.
* `archs` - (Optional, ForceNew) A JSON array of CPU architectures, for example `["AMD64"]` or `["ARM64"]`. Shown as **CPU Architecture**. Stored as tags, so an unregistered value is dropped silently. Immutable after creation.
* `image_usage` - (Optional, ForceNew) A JSON array of application scenarios, for example `["training"]`. The console offers `training`, `inference` and `quantization` under **Scenario**. Immutable after creation.
* `image_usage_label` - (Optional, ForceNew) A JSON array of free-form feature labels, for example `["label-x"]`, shown as **Feature Tag**. Immutable after creation.

## Attributes Reference

The following attributes are exported:

* `image_id` - The ID of the image collection. Identical to the resource ID.
* `image_version_count` - The number of versions currently in the collection. A freshly created resource reports `0`.
* `latest_version` - The version number of the most recently created version in the collection. Empty while the collection holds no versions.
* `region_id` - The region the collection belongs to.
* `aliyun_uid` - The ID of the owner account.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the image collection.
* `update` - (Defaults to 10 mins) Used when changing `image_name`, `image_desc` or `use_case_list` in place.
* `delete` - (Defaults to 20 mins) Used when deleting the image collection.

## Import

Aistudio Image can be imported using the id, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_image.example <image_id>
```
