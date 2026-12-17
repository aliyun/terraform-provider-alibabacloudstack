---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_datasets"
sidebar_current: "docs-alibabacloudstack-datasource-aistudio-datasets"
description: |-
  Provides a list of AlibabacloudStack Aistudio Datasets.
---

# alibabacloudstack_aistudio_datasets

Provides a list of Aistudio Datasets.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `ids` - (Optional) A list of dataset IDs for exact filtering. The provider compares it against the `datasetId` of every dataset returned by the backend and drops the ones not listed.
* `name_regex` - (Optional) A regex string to filter datasets by name. Must be a valid regular expression. The filter runs on the provider side after the backend response is received.
* `dataset_name` - (Optional) The name of the dataset, passed to the backend as a query condition.
* `data_source` - (Optional) The storage type, passed to the backend as a query condition. Valid values: `0` for OSS, `1` for CPFS, `2` for APFS.
* `data_type` - (Optional) The data format, passed to the backend as a query condition. Valid values: `0` for Image, `1` for Text, `2` for Video, `3` for Audio, `4` for Custom.
* `dataset_type` - (Optional) The purpose of the dataset, passed to the backend as a query condition. Valid values: `0` for Training, `1` for Evaluation.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported:

* `ids` - A list of dataset IDs.
* `datasets` - A list of datasets. Each element contains the following attributes:
  * `dataset_id` - The ID of the dataset.
  * `dataset_name` - The name of the dataset.
  * `dataset_description` - The description of the dataset.
  * `region_id` - The region the dataset belongs to.
  * `data_source` - The storage type. Valid values: `0` for OSS, `1` for CPFS, `2` for APFS.
  * `latest_version` - The latest version of the dataset.
  * `version_count` - The number of versions the dataset holds.
  * `dataset_gmt_create` - The creation time of the dataset.
  * `gmt_modified` - The last update time of the dataset.
  * `aliyun_uid` - The ID of the owner account.
