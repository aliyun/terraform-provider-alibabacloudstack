---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_images"
sidebar_current: "docs-alibabacloudstack-datasource-aistudio-images"
description: |-
  Provides a list of Aistudio Images to the user.
---

# alibabacloudstack_aistudio_images

This data source provides the Aistudio Images of the current Alibaba Cloud user.

## Example Usage

```terraform
data "alibabacloudstack_aistudio_images" "ids" {
  ids = ["img-xxx"]
}
output "aistudio_image_id_1" {
  value = data.alibabacloudstack_aistudio_images.ids.images.0.id
}

data "alibabacloudstack_aistudio_images" "nameRegex" {
  name_regex = "^pytorch"
}
output "aistudio_image_id_2" {
  value = data.alibabacloudstack_aistudio_images.nameRegex.images.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, ForceNew) A list of Image IDs.
* `name_regex` - (Optional, ForceNew) A regex string to filter results by Image name.
* `version_state` - (Optional, ForceNew) Whether to include collections that hold no version. Deleting the last version of a collection leaves the collection itself in `ListImages` with `image_version_count` equal to `0`, and the backend offers no way to remove it other than deleting the collection. Valid values: `with_versions` (default, hides those empty collections), `without_versions` (returns only empty collections, useful for finding what a sweeper should clean up), and `all`.
* `image_id` - (Optional, ForceNew) The ID of the image.
* `image_name` - (Optional, ForceNew) The name of the image.
* `gpu_driver` - (Optional, ForceNew) The GPU driver of the image.
* `image_address` - (Optional, ForceNew) The address of the image.
* `frame_work` - (Optional, ForceNew) The framework type of the image.
* `cluster_type` - (Optional, ForceNew) The cluster type of the image.
* `available_service` - (Optional, ForceNew) The available service type of the image.
* `order_by_field` - (Optional, ForceNew) The field to order by.
* `sort_order` - (Optional, ForceNew) The sort order. Valid values: `asc`, `desc`.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `images` - A list of Images. Each element contains the following attributes:
  * `id` - The ID of the Image.
  * `image_id` - The ID of the image.
  * `image_name` - The name of the image.
  * `image_desc` - The description of the image.
  * `image_version_count` - The number of versions of the image.
  * `frame_work` - The framework type of the image.
  * `available_service` - The available service type of the image.
  * `region_id` - The region ID of the image.
  * `aliyun_uid` - The Aliyun UID of the image owner.
  * `gmt_created` - The creation time of the image.
  * `gmt_modified` - The modification time of the image.
  * `image_status` - The status of the image.
