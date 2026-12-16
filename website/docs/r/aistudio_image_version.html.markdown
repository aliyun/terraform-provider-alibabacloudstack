---
subcategory: "Aistudio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_image_version"
sidebar_current: "docs-alibabacloudstack-resource-aistudio-image-version"
description: |-
  Provides a AlibabacloudStack Aistudio Image Version resource.
---

# alibabacloudstack_aistudio_image_version

Provides a single **version** inside an AI Studio image collection. The collection itself, and its collection-scoped attributes, are managed by [`alibabacloudstack_aistudio_image`](https://www.terraform.io/docs/providers/alibabacloudstack/r/aistudio_image.html).

~> **NOTE:** The backend cannot modify an existing version. When `UpdateCustomImage` is sent with `imageVersion`/`imageVersionId` it takes its version branch, which accepts every attribute of a version, returns success, changes none of them, and additionally clears `component_list` - even though the same action does persist changes when those two keys are omitted, as `alibabacloudstack_aistudio_image` relies on. This resource therefore has **no update support**: every argument is `ForceNew`, and editing any one of them destroys the version and creates a new one.

~> **NOTE:** `component_list` is version-scoped: `ListImages` returns no `componentList` key at all, while `ListImageVersions` reports it per version. Entries must be plain strings - the ASCM console collects a component name together with a component version, but sending objects makes the backend fail with `Cannot deserialize value of type java.util.ArrayList<Object> from Object value`. Any name is accepted when the version is created, and the backend may return the accepted names in a different order than submitted, so Terraform sorts them before writing to state.

## Example Usage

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

## Argument Reference

* `image_id` - (Required, ForceNew) The ID of the image collection this version belongs to.
* `image_version` - (Required, ForceNew) The version number. Part of the resource ID, so changing it creates a new version.
* `image_namespace` - (Required, ForceNew) The namespace of the image. For an ACR image this must be an existing namespace in Alibaba Cloud Container Registry (ACR) or Container Registry Enterprise Edition (ACR-EE); the backend validates it against the CR service.
* `image_repo` - (Required, ForceNew) The repository name of the image.
* `image_repo_tag` - (Required, ForceNew) The repository tag of the image.
* `image_address` - (Required, ForceNew) The full registry address of the image.
* `image_size` - (Optional, ForceNew) The size of the image.
* `component_list` - (Optional, ForceNew) A JSON array of component strings, for example `["component-a"]` or `["component-a:1.2.3"]`. The ASCM console collects a component name and version in one row and submits them joined by a colon, so `"name:version"` is the form the backend expects for versioned components. Objects such as `{"name": "...", "version": "..."}` are rejected by the backend.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID, formatted as `<image_id>:<image_version>`.
* `image_version_id` - The backend-generated ID of this version.
* `image_status` - The status reported by the backend for this version.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the image version.
* `delete` - (Defaults to 20 mins) Used when deleting the image version.

## Import

Aistudio Image Version can be imported using the id, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_image_version.example <image_id>:<image_version>
```
