---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_dataset"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-dataset"
description: |-
  Provides an AlibabacloudStack Aistudio Dataset resource.
---

# alibabacloudstack_aistudio_dataset

Provides an Aistudio Dataset resource. A dataset points at data stored on the underlying storage service and keeps a version history, which the `latest_version` and `version_count` attributes report.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `dataset_name` - (Required) The name of the dataset. Length between 1 and 128 characters.
* `data_path` - (Required, ForceNew) The data path of the dataset, e.g. `oss://my-bucket/datasets/my-dataset/`. **Note:** This argument is only sent when the dataset is created and is not read back by the provider, so the state keeps the configured value.
* `dataset_description` - (Optional) The description of the dataset. Length between 2 and 256 characters.
* `dataset_type` - (Optional) The purpose of the dataset. Valid values: `0` for Training, `1` for Evaluation. Default to `0`. **Note:** This argument is not read back by the provider, so the state keeps the configured value.
* `data_type` - (Optional, ForceNew) The data format of the dataset. Valid values: `0` for Image, `1` for Text, `2` for Video, `3` for Audio, `4` for Custom. **Note:** This argument is only sent when the dataset is created and is not read back by the provider, so the state keeps the configured value.
* `data_source` - (Optional, ForceNew) The storage type. Valid values: `0` for OSS, `1` for CPFS, `2` for APFS.
* `is_directory` - (Optional, ForceNew) Indicates whether `data_path` refers to a directory. **Note:** This argument is only sent when the dataset is created and is not read back by the provider, so the state keeps the configured value.
* `source_type` - (Optional, ForceNew) The source type of the dataset. **Note:** This argument is only sent when the dataset is created and is not read back by the provider, so the state keeps the configured value.
* `data_process_options` - (Optional, ForceNew) The data processing options, a JSON format string, e.g. `{}`. **Note:** This argument is only sent when the dataset is created and is not read back by the provider, so the state keeps the configured value.
* `source_info` - (Optional, ForceNew) The source information, a JSON object string, e.g. `{"fileFormat":"jsonl"}`. The create request fails when the value is not a JSON object. **Note:** This argument is only sent when the dataset is created and is not read back by the provider, so the state keeps the configured value.
* `version_description` - (Optional) The description of the dataset version. **Note:** This argument is not read back by the provider, so the state keeps the configured value.
* `dataset_version` - (Optional) The dataset version, used in update operation. **Note:** This argument is not read back by the provider, so the state keeps the configured value.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in Terraform, same as `dataset_id`.
* `dataset_id` - The ID of the dataset.
* `region_id` - The region the dataset belongs to.
* `latest_version` - The latest version of the dataset.
* `version_count` - The number of versions the dataset holds.
* `dataset_gmt_create` - The creation time of the dataset.
* `gmt_modified` - The last update time of the dataset.
* `aliyun_uid` - The ID of the owner account.

## Import

Aistudio Dataset can be imported using the dataset ID, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_dataset.example <dataset_id>
```
