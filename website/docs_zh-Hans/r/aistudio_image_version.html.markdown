---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_image_version"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-image-version"
description: |-
  提供 AlibabacloudStack Aistudio 镜像版本资源。
---

# alibabacloudstack_aistudio_image_version

管理 AI Studio 镜像集合内的单个**版本**。集合本身以及集合级别的属性由 [`alibabacloudstack_aistudio_image`](https://www.terraform.io/docs/providers/alibabacloudstack/r/aistudio_image.html) 管理。

~> **注意：** 已存在的版本只能修改版本号。`image_version` 通过 `UpdateCustomImage` 原地重命名：接口用 `imageVersion` 定位记录，用 `targetVersion` 携带新版本号；`image_version_id` 会保留，`component_list` 与 `gpu_driver` 在重命名后仍然保留。其余参数均为 `ForceNew`，因为把它们和版本定位参数一起提交时，后端会走版本分支——该分支接受请求但实际不做任何修改，并且会顺带清空 `component_list` 和 `gpu_driver`；而集合分支才会真正保存变更，也是 [`alibabacloudstack_aistudio_image`](https://www.terraform.io) 所依赖的分支。

~> **注意：** `component_list` 是版本级别的数据：`ListImages` 根本不返回 `componentList` 字段，而 `ListImageVersions` 会按版本返回它。数组元素必须是普通字符串——ASCM 控制台会把组件名与组件版本收集在同一行并以冒号拼接后提交（`"PyTorch:2.1.0"`），但提交对象时后端会报 `Cannot deserialize value of type java.util.ArrayList<Object> from Object value`。只有环境已认识的组件名能够落库：已注册的名字用两种形式都能保留，而未注册的名字（例如 `"compX:2.3"`）会被静默丢弃且不报错，因为标签字典未在 POP 网关上暴露。后端返回已接受名字的顺序也可能与提交顺序不同，因此 Terraform 会在写入 state 前对其排序。

## 示例用法

```shell
resource "alibabacloudstack_aistudio_image" "example" {
  image_name = "pytorch-training"
  frame_work = 1
}

resource "alibabacloudstack_aistudio_image_version" "example" {
  image_id        = alibabacloudstack_aistudio_image.example.id
  image_version   = "v2.1.0"
  image_namespace = "aistudio"
  image_repo      = "pytorch"
  image_repo_tag  = "2.1.0-cuda12.1"
  image_address   = "registry.example.com/aistudio/pytorch:2.1.0-cuda12.1"
  image_size      = "10"
  component_list  = jsonencode(["component-a"])
}
```

## 参数参考

* `image_id` - (必选，变更时重建) 该版本所属镜像集合的 ID。
* `image_version` - (必选) 版本号，是资源 ID 的一部分。修改它会对已有版本原地重命名，并保留其 `image_version_id`。
* `image_namespace` - (必选，变更时重建) 镜像的命名空间。若为 ACR 镜像，必须是阿里云容器镜像服务（ACR）或容器镜像服务企业版（ACR-EE）中已存在的命名空间；后端会向 CR 服务校验该值。
* `image_repo` - (必选，变更时重建) 镜像的仓库名。
* `image_repo_tag` - (必选，变更时重建) 镜像的仓库标签。
* `image_address` - (必选，变更时重建) 镜像的完整仓库地址。
* `image_size` - (可选，变更时重建) 镜像的大小。
* `component_list` - (可选，变更时重建) 组件字符串组成的 JSON 数组，例如 `["component-a"]` 或 `["component-a:1.2.3"]`。ASCM 控制台把组件名与版本收集在同一行并用冒号连接后提交。`{"name": "...", "version": "..."}` 这类对象会被后端拒绝。
* `gpu_driver` - (可选，变更时重建) AI 计算工具包，在控制台显示为 **AI Computing Toolkit**，写作 `<type>_<version>` 形式，其中 type 取 `CUDA`、`CANN` 或 `DTK` 之一，例如 `"CUDA_12.1"`。后端以标签形式存储并返回其 `tagCode`，因此该值可原样往返。
* `gpu_hardware_driver` - (可选，变更时重建) 硬件驱动，控制台按“名称 + 版本”两项收集。提交时控制台把两者无分隔符直接拼接，因此值 `"gpu2.0"` 对应名称 `gpu`、版本 `2.0`。它以标签 `tagCode` 的形式原样往返。

## 属性参考

导出以下属性：

* `id` - 资源 ID，格式为 `<image_id>:<image_version>`。
* `image_version_id` - 后端生成的该版本 ID。
* `image_status` - 后端返回的该版本状态。

## 超时配置

`timeouts` 配置块可为以下操作指定[超时时间](https://www.terraform.io/docs/configuration/resources.html#timeouts)：

* `create` - （默认 30 分钟）创建镜像版本时使用。
* `update` - （默认 10 分钟）重命名镜像版本时使用。
* `delete` - （默认 20 分钟）删除镜像版本时使用。

## 导入

Aistudio Image Version 可以通过 ID 导入，例如：

```bash
$ terraform import alibabacloudstack_aistudio_image_version.example <image_id>:<image_version>
```
