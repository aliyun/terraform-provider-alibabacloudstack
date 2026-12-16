---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_code_repos"
sidebar_current: "docs-alibabacloudstack-datasource-aistudio-code-repos"
description: |-
  Provides a list of AlibabacloudStack Aistudio CodeRepos.
---

# alibabacloudstack_aistudio_code_repos

Provides a list of Aistudio CodeRepos.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `ids` - (Optional) A list of code repo IDs for exact filtering.
* `name_regex` - (Optional) A regex string to filter code repos by name.
* `code_repo_id` - (Optional) The ID of the code repo.
* `code_repo_name` - (Optional) The name of the code repo.
* `code_repo_type` - (Optional) The type of the code repo.

## Attributes Reference

The following attributes are exported:

* `ids` - A list of code repo IDs.
* `code_repos` - A list of code repos. Each element contains the following attributes:
  * `id` - The code repo ID (same as `code_repo_id`).
  * `code_repo_id` - The ID of the code repo.
  * `code_repo_name` - The name of the code repo.
  * `description` - The description of the code repo.
  * `code_repo_path` - The storage path of the code repo.
  * `code_repo_size` - The size of the code repo. **Note:** The current API version does not return this field.
  * `code_repo_type` - The type of the code repo. **Note:** The current API version does not return this field.
  * `code_repo_source` - The source type of the code repo. **Note:** The current API version does not return this field.
  * `shared` - The share status. **Note:** The current API version does not return this field.
