---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_code_repo"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-code-repo"
description: |-
  Provides an AlibabacloudStack Aistudio CodeRepo resource.
---

# alibabacloudstack_aistudio_code_repo

Provides an Aistudio CodeRepo resource.

## Example Usage

```terraform
resource "alibabacloudstack_aistudio_code_repo" "default" {
  code_repo_name   = "my-code-repo"
  code_repo_path   = "https://github.com/example/repo.git"
  code_repo_source = "0"
  description      = "test code repo created by terraform"
  data_source      = "0"
}
```

## Argument Reference

The following arguments are supported:

* `code_repo_name` - (Required, ForceNew) The name of the code repo.
* `code_repo_path` - (Required, ForceNew) The URL path of the code repo, e.g. `https://github.com/user/repo.git`.
* `code_repo_source` - (Required, ForceNew) The source type of the code repo. **Note:** This argument is only sent when the code repo is created and is not read back by the provider, so the state keeps the configured value.
* `description` - (Optional) The description of the code repo. Length between 0 and 256 characters.
* `data_source` - (Optional, ForceNew) The storage type. Valid values: `0` for standard storage, `1` for archive storage.
* `storage_path` - (Optional, ForceNew) The storage path. **Note:** This argument is only sent when the code repo is created and is not read back by the provider, so the state keeps the configured value.
* `use_case_list` - (Optional) The use case list, a JSON format string, e.g. `["training","inference"]`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in Terraform, same as `code_repo_id`.
* `code_repo_id` - The ID of the code repo.
* `code_repo_type` - The type of the code repo (e.g. `1` for git). It is not configurable: the provider does not send a code repo type on create, and the value is determined by the backend.
* `code_repo_size` - The size of the code repo. **Note:** The Aistudio API may not return the value of this field.
* `shared` - The share status. **Note:** The Aistudio API may not return the value of this field.

## Import

Aistudio CodeRepo can be imported using the code repo ID, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_code_repo.example <code_repo_id>
```
