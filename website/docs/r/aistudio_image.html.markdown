---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_image"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-image"
description: |-
  Provides a AlibabacloudStack Aistudio Image resource.
---

# alibabacloudstack_aistudio_image

Provides a Aistudio Image resource.

For information about Aistudio Image and how to use it, see [What is Image](https://www.alibabacloud.com/help/en/pai/user-guide/overview-1).

## Example Usage

```terraform
resource "alibabacloudstack_aistudio_image" "default" {
  image_name        = "pytorch-training"
  image_version     = "v2.1.0"
  image_desc        = "PyTorch 2.1 training image"
  image_namespace   = "aistudio"
  image_repo        = "pytorch"
  image_repo_tag    = "2.1.0-cuda12.1"
  frame_work        = 1
  available_service = 1
}
```

## Argument Reference

The following arguments are supported:

* `image_name` - (Required) The name of the image.
* `image_version` - (Required) The version of the image.
* `image_desc` - (Optional) The description of the image. Length is between 0 and 256 characters.
* `image_namespace` - (Optional, ForceNew) The namespace of the image.
* `image_repo` - (Optional, ForceNew) The repository name of the image.
* `image_repo_tag` - (Optional, ForceNew) The repository tag of the image.
* `image_address` - (Optional, ForceNew) The address of the image (for third-party images).
* `gpu_driver` - (Optional) The GPU driver of the image.
* `image_size` - (Optional) The size of the image.
* `target_version` - (Optional) The target version for update.
* `frame_work` - (Optional) The framework type of the image.
* `cluster_type` - (Optional, ForceNew) The cluster type of the image.
* `available_service` - (Optional) The available service type of the image.
* `gpu_manufacturer_list` - (Optional) The GPU manufacturer list in JSON format.
* `use_case_list` - (Optional) The use case list in JSON format.
* `component_list` - (Optional) The component list in JSON format.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Image. It is the same as `image_id`.
* `image_id` - The ID of the image.
* `image_version_id` - The version ID of the image.
* `image_version_count` - The number of versions of the image.
* `gmt_created` - The creation time of the image.
* `gmt_modified` - The modification time of the image.
* `region_id` - The region ID of the image.
* `aliyun_uid` - The Aliyun UID of the image owner.
* `image_status` - The status of the image.

## Import

Aistudio Image can be imported using the id, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_image.example <image_id>
```
