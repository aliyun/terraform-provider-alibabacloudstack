---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_dataset"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-dataset"
description: |-
  提供 AlibabacloudStack Aistudio 数据集资源。
---

# alibabacloudstack_aistudio_dataset

提供 Aistudio 数据集（Dataset）资源。数据集指向底层存储服务中的数据，并保留版本历史，版本历史由 `latest_version` 与 `version_count` 属性反馈。

## 示例用法

```terraform
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name         = "my-dataset"
  dataset_description  = "test dataset created by terraform"
  dataset_type         = 0
  data_type            = 1
  data_source          = 0
  data_path            = "oss://my-bucket/datasets/my-dataset/"
  source_type          = 1
  is_directory         = 1
  data_process_options = "{}"
  source_info          = "{\"fileFormat\":\"jsonl\"}"
  version_description  = "initial version"
}
```

## 参数参考

支持以下参数：

* `dataset_name` - (必填) 数据集名称。长度在 1~128 个字符之间。
* `data_path` - (必填，变更时重建) 数据集的数据路径，例如 `oss://my-bucket/datasets/my-dataset/`。**注意：** 该参数仅在创建数据集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `dataset_description` - (可选) 数据集描述。长度在 2~256 个字符之间。
* `dataset_type` - (可选) 数据集用途。取值：`0` 表示训练集，`1` 表示评估集。默认为 `0`。**注意：** provider 不回读该参数，state 中保留配置值。
* `data_type` - (可选，变更时重建) 数据集的数据格式。取值：`0` 表示图片，`1` 表示文本，`2` 表示视频，`3` 表示音频，`4` 表示自定义。**注意：** 该参数仅在创建数据集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `data_source` - (可选，变更时重建) 存储类型。取值：`0` 表示 OSS，`1` 表示 CPFS，`2` 表示 APFS。
* `is_directory` - (可选，变更时重建) 标识 `data_path` 是否指向目录。**注意：** 该参数仅在创建数据集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `source_type` - (可选，变更时重建) 数据集来源类型。**注意：** 该参数仅在创建数据集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `data_process_options` - (可选，变更时重建) 数据处理选项，JSON 格式字符串，例如 `{}`。**注意：** 该参数仅在创建数据集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `source_info` - (可选，变更时重建) 数据源信息，JSON 对象格式字符串，例如 `{"fileFormat":"jsonl"}`。取值不是 JSON 对象时创建请求会失败。**注意：** 该参数仅在创建数据集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `version_description` - (可选) 数据集版本描述。**注意：** provider 不回读该参数，state 中保留配置值。
* `dataset_version` - (可选) 数据集版本，用于更新操作。**注意：** provider 不回读该参数，state 中保留配置值。

## 属性参考

导出以下属性：

* `id` - Terraform 中的资源 ID，与 `dataset_id` 相同。
* `dataset_id` - 数据集 ID。
* `region_id` - 数据集所在地域 ID。
* `latest_version` - 数据集的最新版本。
* `version_count` - 数据集包含的版本数量。
* `dataset_gmt_create` - 数据集创建时间。
* `gmt_modified` - 数据集最近修改时间。
* `aliyun_uid` - 数据集所有者的阿里云 UID。

## 导入

Aistudio 数据集可以使用数据集 ID 导入，例如：

```bash
$ terraform import alibabacloudstack_aistudio_dataset.example <dataset_id>
```
