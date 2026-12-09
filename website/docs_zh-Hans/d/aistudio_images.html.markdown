---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_images"
sidebar_current: "docs-alibabacloudstack-datasource-aistudio-images"
description: |-
  提供当前阿里云用户的 Aistudio 镜像列表。
---

# alibabacloudstack_aistudio_images

该数据源提供当前阿里云用户的 Aistudio 镜像列表。

## 示例用法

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

## 参数参考

支持以下参数：

* `ids` - (可选，变更时重建) 镜像 ID 列表。
* `name_regex` - (可选，变更时重建) 按镜像名称过滤的正则表达式。
* `image_id` - (可选，变更时重建) 镜像 ID。
* `image_name` - (可选，变更时重建) 镜像名称。
* `gpu_driver` - (可选，变更时重建) GPU 驱动。
* `image_address` - (可选，变更时重建) 镜像地址。
* `frame_work` - (可选，变更时重建) 框架类型。
* `cluster_type` - (可选，变更时重建) 集群类型。
* `available_service` - (可选，变更时重建) 可用服务类型。
* `order_by_field` - (可选，变更时重建) 排序字段。
* `sort_order` - (可选，变更时重建) 排序顺序。有效值：`asc`、`desc`。
* `output_file` - (可选) 保存数据源结果的文件名（运行 `terraform plan` 后）。

## 属性参考

除上述参数外，还导出以下属性：

* `images` - 镜像列表。每个元素包含以下属性：
  * `id` - 镜像 ID。
  * `image_id` - 镜像 ID。
  * `image_name` - 镜像名称。
  * `image_desc` - 镜像描述。
  * `image_version_count` - 镜像版本数量。
  * `frame_work` - 框架类型。
  * `available_service` - 可用服务类型。
  * `region_id` - 地域 ID。
  * `aliyun_uid` - 镜像所有者的阿里云 UID。
  * `gmt_created` - 创建时间。
  * `gmt_modified` - 修改时间。
  * `image_status` - 镜像状态。
