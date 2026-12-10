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

~> **NOTE:** When the image source is an ACR image (configured via `image_namespace`, `image_repo`, and `image_repo_tag`), `image_namespace` must be an existing namespace in Alibaba Cloud Container Registry (ACR) or ACR-EE. The backend validates the namespace against the CR service at creation time. This constraint does not apply when using a third-party image via `image_address`.

~> **NOTE:** This resource manages an **image collection** (identified by `image_id`). A collection can contain multiple versions. The `image_version` argument acts as a *selector* during Read: Terraform tries to match it against the version list returned by the backend. If the configured version no longer exists, Read automatically falls back to the **latest version** (determined by `gmtCreated`). Use `target_version` to create a new version during Update; the old version is kept and the new one becomes `latest_version`.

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
* `image_version` - (Required) The version number Terraform should manage. During `Read` it acts as a selector: Terraform looks for a backend version whose number equals this value. If that version no longer exists (e.g. deleted or superseded by a `target_version` upgrade), `Read` falls back to the latest version so the state stays in sync. During `Create` it becomes the first version of the new image collection.
* `image_desc` - (Optional) The description of the image. Length is between 0 and 256 characters.
* `image_namespace` - (Optional, ForceNew) The namespace of the image. Required when the image source is an ACR image; in this case it must be an existing namespace in Alibaba Cloud Container Registry (ACR) or Container Registry Enterprise Edition (ACR-EE). The backend validates the namespace against the CR service. Not required for third-party images specified via `image_address`.
* `image_repo` - (Optional, ForceNew) The repository name of the image.
* `image_repo_tag` - (Optional, ForceNew) The repository tag of the image.
* `image_address` - (Optional, ForceNew) The address of the image (for third-party images).
* `gpu_driver` - (Optional) The GPU driver of the image.
* `image_size` - (Optional) The size of the image.
* `target_version` - (Optional) When changed, triggers a **version upgrade** during `Update`. The backend creates a new version with this version number while keeping the old version intact. After the update succeeds the new version becomes `latest_version`.
* `frame_work` - (Optional) The framework type of the image.
* `cluster_type` - (Optional, ForceNew) The cluster type of the image.
* `available_service` - (Optional) The available service type of the image.
* `gpu_manufacturer_list` - (Optional) The GPU manufacturer list in JSON format.
* `use_case_list` - (Optional) The use case list in JSON format.
* `component_list` - (Optional) The component list in JSON format.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Image. It is the same as `image_id`.
* `image_id` - The ID of the image collection.
* `image_version_id` - The backend ID of the version currently matched by `Read`. If `image_version` exists in the backend list, this is its ID; otherwise it is the ID of the latest version that `Read` fell back to.
* `image_version_count` - The total number of versions in this image collection.
* `latest_version` - The version number of the most recently created version, determined by comparing `gmtCreated` across all versions. This is purely informational and helps verify that a `target_version` upgrade succeeded.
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
