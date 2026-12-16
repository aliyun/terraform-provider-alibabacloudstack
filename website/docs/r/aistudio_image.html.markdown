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

~> **NOTE:** The backend exposes no operation that changes collection-scoped attributes after creation: `UpdateCustomImage` accepts `imageDesc`, `frameWork`, `useCaseList` and `gpuManufacturerList` and returns success, but leaves all of them at their creation-time values. Every argument here is therefore `ForceNew`, and editing any one of them **destroys and recreates the collection together with all of its versions**.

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

* `image_name` - (Required, ForceNew) The name of the image collection. Length is between 1 and 64 characters. The backend does not enforce uniqueness, so two collections may share a name; each receives a distinct `image_id`.
* `image_desc` - (Optional, ForceNew) The description of the image collection. Length is between 0 and 256 characters.
* `frame_work` - (Optional, ForceNew) The framework the collection is registered under.
* `use_case_list` - (Optional, ForceNew) A JSON array of use-case tag codes, for example `["inference","training"]`. The backend stores each entry as an object carrying `tagCode` and a normalised `tagName`.
* `gpu_manufacturer_list` - (Optional, ForceNew) A JSON array of GPU manufacturer tag codes, for example `["NVIDIA"]`.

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
* `delete` - (Defaults to 20 mins) Used when deleting the image collection.

## Import

Aistudio Image can be imported using the id, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_image.example <image_id>
```
