---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_code_repo"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-code-repo"
description: |-
  提供 AlibabacloudStack Aistudio 代码集资源。
---

# alibabacloudstack_aistudio_code_repo

提供 Aistudio 代码集（CodeRepo）资源。

## 示例用法

```terraform
resource "alibabacloudstack_aistudio_code_repo" "default" {
  code_repo_name   = "my-code-repo"
  code_repo_path   = "https://github.com/example/repo.git"
  code_repo_source = "0"
  description      = "test code repo created by terraform"
  data_source      = "0"
}
```

## 参数参考

支持以下参数：

* `code_repo_name` - (必填，变更时重建) 代码集名称。
* `code_repo_path` - (必填，变更时重建) 代码集 URL 路径，例如 `https://github.com/user/repo.git`。
* `code_repo_source` - (必填，变更时重建) 代码集来源类型。**注意：** 该参数仅在创建代码集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `description` - (可选) 代码集描述。长度在 0~256 个字符之间。
* `data_source` - (可选，变更时重建) 存储类型。取值：`0` 表示标准存储，`1` 表示归档存储。
* `storage_path` - (可选，变更时重建) 存储路径。**注意：** 该参数仅在创建代码集时传递给 Aistudio 接口，provider 不做回读，state 中保留配置值。
* `use_case_list` - (可选) 使用场景列表，JSON 格式字符串，例如 `["training","inference"]`。

## 属性参考

导出以下属性：

* `id` - Terraform 中的资源 ID，与 `code_repo_id` 相同。
* `code_repo_id` - 代码集 ID。
* `code_repo_type` - 代码集类型（例如 `1` 表示 git）。不可配置：provider 创建时不传递该入参，取值由后端判定。
* `code_repo_size` - 代码集大小。**注意：** Aistudio 接口可能不返回该字段的值。
* `shared` - 共享状态。**注意：** Aistudio 接口可能不返回该字段的值。

## 导入

Aistudio 代码集可以使用代码集 ID 导入，例如：

```bash
$ terraform import alibabacloudstack_aistudio_code_repo.example <code_repo_id>
```
