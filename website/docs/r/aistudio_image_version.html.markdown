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

~> **NOTE:** Only the version number can be changed on an existing version. `image_version` is renamed in place through `UpdateCustomImage`, which locates the row with `imageVersion` and carries the new number in `targetVersion`; the `image_version_id` is preserved, and `component_list` and `gpu_driver` survive the rename. Every other argument is `ForceNew`, because sending it together with the version locator makes the backend take its version branch, which accepts the request, changes nothing and clears `component_list` and `gpu_driver` on the way - unlike the collection branch, which does persist changes and is what [`alibabacloudstack_aistudio_image`](https://www.terraform.io) relies on.

~> **NOTE:** `component_list` is version-scoped: `ListImages` returns no `componentList` key at all, while `ListImageVersions` reports it per version. Entries must be plain strings - the ASCM console collects a component name together with a component version and submits them colon-joined (`"PyTorch:2.1.0"`), but sending objects makes the backend fail with `Cannot deserialize value of type java.util.ArrayList<Object> from Object value`. Only component names the environment already knows survive: a registered name persists in either form, while an unknown one such as `"compX:2.3"` is dropped without an error, because the tag dictionary is not exposed on the POP gateway. The backend may also return the accepted names in a different order than submitted, so Terraform sorts them before writing to state.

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
* `image_version` - (Required) The version number, part of the resource ID. Changing it renames the existing version in place and keeps its `image_version_id`.
* `image_namespace` - (Required, ForceNew) The namespace of the image. For an ACR image this must be an existing namespace in Alibaba Cloud Container Registry (ACR) or Container Registry Enterprise Edition (ACR-EE); the backend validates it against the CR service.
* `image_repo` - (Required, ForceNew) The repository name of the image.
* `image_repo_tag` - (Required, ForceNew) The repository tag of the image.
* `image_address` - (Required, ForceNew) The full registry address of the image.
* `image_size` - (Optional, ForceNew) The size of the image.
* `component_list` - (Optional, ForceNew) A JSON array of component strings, for example `["component-a"]` or `["component-a:1.2.3"]`. The ASCM console collects a component name and version in one row and submits them joined by a colon. Objects such as `{"name": "...", "version": "..."}` are rejected by the backend.
* `gpu_driver` - (Optional, ForceNew) The AI computing toolkit, shown as **AI Computing Toolkit** in the console, written as `<type>_<version>` where the type is one of `CUDA`, `CANN` or `DTK`, for example `"CUDA_12.1"`. The backend stores it as a tag and returns its `tagCode`, so the value round-trips unchanged.
* `gpu_hardware_driver` - (Optional, ForceNew) The hardware driver the console collects as a name plus a version. The console concatenates the two without a separator when submitting, so a value of `"gpu2.0"` corresponds to name `gpu` and version `2.0`. It round-trips as a tag `tagCode`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID, formatted as `<image_id>:<image_version>`.
* `image_version_id` - The backend-generated ID of this version.
* `image_status` - The status reported by the backend for this version.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the image version.
* `update` - (Defaults to 10 mins) Used when renaming the image version.
* `delete` - (Defaults to 20 mins) Used when deleting the image version.

## Import

Aistudio Image Version can be imported using the id, e.g.

```bash
$ terraform import alibabacloudstack_aistudio_image_version.example <image_id>:<image_version>
```
