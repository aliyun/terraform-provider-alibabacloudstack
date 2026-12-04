---
subcategory: "云原生大数据计算服务 MaxCompute"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_maxcompute_project"
sidebar_current: "docs-Alibabacloudstack-resource-maxcompute-project"
description: |-
  编排Max Compute项目
---

# alibabacloudstack_maxcompute_project

使用Provider配置的凭证在指定的资源集编排Max Compute项目


## 示例用法

### 基础用法

```terraform
variable "name" {
}

data "alibabacloudstack_maxcompute_clusters" "default"{
	name_regex = "HYBRIDODPSCLUSTER-.*"
}

resource "alibabacloudstack_vpc_vpc" "default" {
  vpc_name = "${var.name}_vpc"
  cidr_block = "172.16.0.0/16"
}

resource "alibabacloudstack_maxcompute_cu" "default" {
	cu_name =      "${var.name}"
	cu_num =       2
	cluster_name = "${data.alibabacloudstack_maxcompute_clusters.default.clusters.0.cluster}"
}


resource "alibabacloudstack_maxcompute_project" "default" {
  account = ""
  account_pk = ""
  quota_id = "${alibabacloudstack_maxcompute_cu.default.id}"
  external_table = "true"
  vpc_ids = [
              "${alibabacloudstack_vpc_vpc.default.id}"
            ]
  name = "${var.name}"
  disk = "50"
}
```

### 开启项目加密

```terraform
resource "alibabacloudstack_kms_key" "default" {
  description            = "key for maxcompute project encryption"
  pending_window_in_days = 7
  key_state              = "Enabled"
}

# alibabacloudstack_maxcompute_cu.default 为上方基础用法示例中创建的 CU。
resource "alibabacloudstack_maxcompute_project" "encrypted" {
  name              = "tf_maxcompute_project_enc"
  account           = ""
  account_pk        = ""
  quota_id          = "${alibabacloudstack_maxcompute_cu.default.id}"
  disk              = "50"
  encryption        = true
  encrypt_algorithm = "AES256"
  encryption_key    = "${alibabacloudstack_kms_key.default.id}"
}
```

## 参数说明

以下参数被支持：
* `project_name` - (必填，变更时重建) MaxCompute 项目的名称。
* `quota_id` - (必填) MaxCompute 项目的配额 ID。
* `disk` - (必填) MaxCompute 项目的磁盘大小。
* `account` - （必填，变更时强制重建）MaxCompute 项目的账户。
* `account_pk` - （必填，变更时强制重建）MaxCompute 项目的账户主键。
* `external_table` - （可选）是否启用联合计算。
* `vpc_ids` - （可选）MaxCompute 项目的 VPC ID 列表。
* `core_arch` - （可选）MaxCompute 项目的核心架构。
* `cpu_type` - （可选）MaxCompute 项目的 CPU 类型。
* `encryption` - （可选）是否开启 MaxCompute 项目加密。置为 `true` 时，Provider 会在项目创建完成后通过 `UpdateOdpsProjectPropertiesForAscm` 接口下发加密配置；当 `encryption`、`encrypt_algorithm`、`encryption_key` 任一字段发生变更时会重新下发。Provider 固定下发启用标记，因此加密一旦开启，无法通过该字段关闭。
* `encrypt_algorithm` - （可选）MaxCompute 项目的加密算法。可选值：`SM4`、`RC4`、`AES256`、`AESCTR`。
* `encryption_key` - （可选）MaxCompute 项目加密使用的密钥 ID，例如 `alibabacloudstack_kms_key` 资源的 `id`。服务端以 `KeyId:AliUid` 形式返回该密钥，状态中仅保留 `KeyId` 部分。

## 属性说明

以下属性会被导出：

* `id` - MaxCompute 项目的唯一标识符。它与 `project_name` 相同。
* `project_name` - MaxCompute 项目的名称。
* `quota_id` - MaxCompute 项目的配额 ID。
* `disk` - MaxCompute 项目的磁盘大小。

## 存量资源纳管

MaxCompute 项目可以使用 *名称* 或 ID 导入，例如

```bash
$ terraform import alibabacloudstack_maxcompute_project.example tf_maxcompute_project
```
