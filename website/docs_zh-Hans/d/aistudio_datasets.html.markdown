---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_datasets"
sidebar_current: "docs-alibabacloudstack-datasource-aistudio-datasets"
description: |-
  提供 AlibabacloudStack Aistudio 数据集列表数据源。
---

# alibabacloudstack_aistudio_datasets

提供 Aistudio 数据集（Dataset）列表数据源，用于查询数据集信息。

## 示例用法

```terraform
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name        = "my-dataset"
  dataset_description = "test dataset for datasource"
  data_source         = 0
  data_type           = 1
  dataset_type        = 0
  data_path           = "oss://my-bucket/datasets/my-dataset/"
  source_type         = 1
}

data "alibabacloudstack_aistudio_datasets" "default" {
  dataset_name = alibabacloudstack_aistudio_dataset.default.dataset_name
  data_source  = 0
  data_type    = 1
  dataset_type = 0
  name_regex   = "^my-dataset$"
}

output "aistudio_dataset_id_1" {
  value = data.alibabacloudstack_aistudio_datasets.default.datasets.0.dataset_id
}
```

## 参数参考

支持以下参数：

* `ids` - (可选) 数据集 ID 列表，用于精确过滤。provider 会将其与后端返回的每个 `datasetId` 比对，未列入的数据集会被丢弃。
* `name_regex` - (可选) 数据集名称的正则表达式，用于模糊过滤。必须是合法的正则表达式。该过滤在收到后端响应后由 provider 侧执行。
* `dataset_name` - (可选) 数据集名称，作为查询条件下发给后端。
* `data_source` - (可选) 存储类型，作为查询条件下发给后端。取值：`0` 表示 OSS，`1` 表示 CPFS，`2` 表示 APFS。
* `data_type` - (可选) 数据格式，作为查询条件下发给后端。取值：`0` 表示图片，`1` 表示文本，`2` 表示视频，`3` 表示音频，`4` 表示自定义。
* `dataset_type` - (可选) 数据集用途，作为查询条件下发给后端。取值：`0` 表示训练集，`1` 表示评估集。
* `output_file` - (可选) 将数据源查询结果保存到指定文件（在运行 `terraform plan` 之后生成）。

## 属性参考

导出以下属性：

* `ids` - 数据集 ID 列表。
* `datasets` - 数据集列表。每个元素包含以下属性：
  * `dataset_id` - 数据集 ID。
  * `dataset_name` - 数据集名称。
  * `dataset_description` - 数据集描述。
  * `region_id` - 数据集所在地域 ID。
  * `data_source` - 存储类型。取值：`0` 表示 OSS，`1` 表示 CPFS，`2` 表示 APFS。
  * `latest_version` - 数据集的最新版本。
  * `version_count` - 数据集包含的版本数量。
  * `dataset_gmt_create` - 数据集创建时间。
  * `gmt_modified` - 数据集最近修改时间。
  * `aliyun_uid` - 数据集所有者的阿里云 UID。
