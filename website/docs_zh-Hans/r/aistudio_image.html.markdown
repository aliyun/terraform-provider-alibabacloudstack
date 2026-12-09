---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_image"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-image"
description: |-
  提供 AlibabacloudStack Aistudio 镜像资源。
---

# alibabacloudstack_aistudio_image

提供 Aistudio 镜像资源。

关于 Aistudio 镜像的更多信息，参见 [镜像概述](https://www.alibabacloud.com/help/zh/pai/user-guide/overview-1)。

## 示例用法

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

## 参数参考

支持以下参数：

* `image_name` - (必填) 镜像名称。
* `image_version` - (必填) 镜像版本。
* `image_desc` - (可选) 镜像描述。长度在 0~256 个字符之间。
* `image_namespace` - (可选，变更时重建) 镜像命名空间。
* `image_repo` - (可选，变更时重建) 镜像仓库名称。
* `image_repo_tag` - (可选，变更时重建) 镜像仓库标签。
* `image_address` - (可选，变更时重建) 镜像地址（用于第三方镜像）。
* `gpu_driver` - (可选) GPU 驱动。
* `image_size` - (可选) 镜像大小。
* `target_version` - (可选) 更新时的目标版本。
* `frame_work` - (可选) 镜像框架类型。
* `cluster_type` - (可选，变更时重建) 集群类型。
* `available_service` - (可选) 可用服务类型。
* `gpu_manufacturer_list` - (可选) GPU 厂商列表，JSON 格式。
* `use_case_list` - (可选) 使用场景列表，JSON 格式。
* `component_list` - (可选) 组件列表，JSON 格式。

## 属性参考

导出以下属性：

* `id` - Terraform 中的资源 ID，与 `image_id` 相同。
* `image_id` - 镜像 ID。
* `image_version_id` - 镜像版本 ID。
* `image_version_count` - 镜像版本数量。
* `gmt_created` - 镜像创建时间。
* `gmt_modified` - 镜像修改时间。
* `region_id` - 镜像所在地域 ID。
* `aliyun_uid` - 镜像所有者的阿里云 UID。
* `image_status` - 镜像状态。

## 导入

Aistudio 镜像可以使用 ID 导入，例如：

```bash
$ terraform import alibabacloudstack_aistudio_image.example <image_id>
```
