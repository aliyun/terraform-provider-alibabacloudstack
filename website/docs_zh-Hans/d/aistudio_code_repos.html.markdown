---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_code_repos"
sidebar_current: "docs-alibabacloudstack-datasource-aistudio-code-repos"
description: |-
  提供 AlibabacloudStack Aistudio 代码集列表数据源。
---

# alibabacloudstack_aistudio_code_repos

提供 Aistudio 代码集（CodeRepo）列表数据源，用于查询代码集信息。

## 示例用法

```terraform
resource "alibabacloudstack_aistudio_code_repo" "default" {
  code_repo_name   = "my-code-repo"
  code_repo_path   = "https://github.com/example/repo.git"
  code_repo_source = "0"
  description      = "test code repo for datasource"
  data_source      = "0"
}

data "alibabacloudstack_aistudio_code_repos" "default" {

}
```

## 参数参考

支持以下参数：

* `ids` - (可选) 代码集 ID 列表，用于精确过滤。
* `name_regex` - (可选) 代码集名称的正则表达式，用于模糊过滤。
* `code_repo_id` - (可选) 代码集 ID。
* `code_repo_name` - (可选) 代码集名称。
* `code_repo_type` - (可选) 代码集类型。

## 属性参考

导出以下属性：

* `ids` - 代码集 ID 列表。
* `code_repos` - 代码集列表。每个元素包含以下属性：
  * `id` - 代码集 ID（与 `code_repo_id` 相同）。
  * `code_repo_id` - 代码集 ID。
  * `code_repo_name` - 代码集名称。
  * `description` - 代码集描述。
  * `code_repo_path` - 代码集存储路径。
  * `code_repo_size` - 代码集大小。**注意：** 当前 API 版本不返回该字段。
  * `code_repo_type` - 代码集类型。
  * `code_repo_source` - 代码集来源类型。**注意：** 当前 API 版本不返回该字段。
  * `shared` - 共享状态。**注意：** 当前 API 版本不返回该字段。
