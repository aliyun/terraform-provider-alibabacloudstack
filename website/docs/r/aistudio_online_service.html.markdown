---
subcategory: "AI Studio"
layout: "alibabacloudstack"
page_title: "AlibabacloudStack: alibabacloudstack_aistudio_online_service"
description: |-
  Provides an AI Studio online service (model inference service) resource.
---

# alibabacloudstack\_aistudio\_online\_service

Provides an AI Studio online service resource to deploy a model as an inference service on a pre-provisioned resource quota.

~> **NOTE:** The quota referenced by `quota_id` must already exist in AI Studio. Terraform cannot create quotas, so an online service can only be attached to a quota that was provisioned outside of Terraform.

## Example Usage

Basic Usage

```hcl
resource "alibabacloudstack_aistudio_online_service" "example" {
  service_name   = "example-online-service"
  quota_id       = "quota-xxxxxxxxxxxxxxxx"
  image_id       = "image-xxxxxxxxxxxxxxxx"
  image_version  = "v1"
  start_command  = "python -m vllm.entrypoints.openai.api_server --model /models/qwen"
  api_port       = "8000"
  service_port   = "8080"
  cpu_count      = 8
  mem_count      = 32
  instance_count = 1
  replicas_count = 1

  model_mount_list = jsonencode([
    {
      "modelId"      = "model-xxxxxxxxxxxxxxxx",
      "modelVersion" = "v1",
      "mountPath"    = "/models/qwen"
    }
  ])
}
```

## Argument Reference

The following arguments are supported:

* `service_name` - (Required) The name of the online service.
* `quota_id` - (Required, ForceNew) The ID of the resource quota the service is deployed on. Changing this setting forces a new service.

* `service_desc` - (Optional) The description of the online service.
* `image_id` - (Optional) The ID of the inference image.
* `image_version` - (Optional) The version of the inference image.
* `start_command` - (Optional) The command used to start the inference process.
* `api_port` - (Optional) The port the inference API listens on.
* `service_port` - (Optional) The port exposed by the service. Updated through the port specification endpoint.
* `access_type` - (Optional) Whether the service is exposed outside of the cluster. Updated through the port specification endpoint.
* `cpu_count` - (Optional) The number of CPU cores per instance.
* `mem_count` - (Optional) The memory size (GiB) per instance.
* `shared_mem_count` - (Optional) The shared memory size (GiB) per instance.
* `gpu_mem_count` - (Optional) The GPU memory size (GiB) per instance.
* `gpu_count` - (Optional) The number of GPUs per instance.
* `instance_count` - (Optional) The number of instances.
* `replicas_count` - (Optional) The number of replicas per instance.
* `model_mount_list` - (Optional) A JSON string describing the models mounted into the service.
* `storage_mount_list` - (Optional) A JSON string describing the storage volumes mounted into the service.
* `aspeed_crd_config_list` - (Optional) A JSON string describing the Aspeed CRD configurations.

The arguments below have no update endpoint, so changing any of them forces a new service:

* `service_deploy_mode` - (Optional, ForceNew) The deployment mode of the service.
* `ha_type` - (Optional, ForceNew) The high availability type. Valid values: `0`, `1`.
* `rdma_switch` - (Optional, ForceNew) Whether RDMA is enabled.
* `speculative_sampling_enabled` - (Optional, ForceNew) Whether speculative sampling is enabled.
* `router_policy` - (Optional, ForceNew) The routing policy of the service.
* `component_id` - (Optional, ForceNew) The ID of the component the service is built from.
* `draft_model_id` - (Optional, ForceNew) The ID of the draft model used for speculative decoding.
* `draft_model_version` - (Optional, ForceNew) The version of the draft model.
* `speculative_method` - (Optional, ForceNew) The speculative decoding method.
* `num_speculative_tokens` - (Optional, ForceNew) The number of speculative tokens.
* `open_statistic` - (Optional, ForceNew) Whether statistics collection is enabled.
* `ha_placement` - (Optional, ForceNew) A JSON string describing the HA placement configuration.
* `scale_config` - (Optional, ForceNew) A JSON string describing the auto scaling configuration.
* `ai_gateway` - (Optional, ForceNew) A JSON string describing the AI gateway configuration.
* `rate_limit_rule` - (Optional, ForceNew) A JSON string describing the rate limiting rules.
* `async_service` - (Optional, ForceNew) A JSON string describing the asynchronous service configuration.
* `deploy_type` - (Optional, ForceNew) A JSON string describing the deployment type configuration.
* `load_balance` - (Optional, ForceNew) A JSON string describing the load balancing configuration.
* `content_security` - (Optional, ForceNew) A JSON string describing the content security configuration.
* `aspeed_service` - (Optional, ForceNew) A JSON string describing the Aspeed service configuration.
* `server_runtime_template` - (Optional, ForceNew) A JSON string describing the server runtime template.
* `dataset_mount_list` - (Optional, ForceNew) A JSON string describing the datasets mounted into the service.
* `code_mount_list` - (Optional, ForceNew) A JSON string describing the code repositories mounted into the service.
* `node_config_list` - (Optional, ForceNew) A JSON string describing the per-node configuration.
* `hyperparameter_config` - (Optional, ForceNew) A JSON string describing the hyperparameters.
* `component_inputs` - (Optional, ForceNew) A JSON string describing the component inputs.
* `component_outputs` - (Optional, ForceNew) A JSON string describing the component outputs.
* `inference_runtime_config` - (Optional, ForceNew) A JSON string describing the inference runtime configuration.
* `speculative_config` - (Optional, ForceNew) A JSON string describing the speculative decoding configuration.
* `kv_cache_config` - (Optional, ForceNew) A JSON string describing the KV cache configuration.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID. The value is the service ID.
* `quota_name` - The name of the resource quota.
* `resource_pool_id` - The ID of the resource pool the service runs on.
* `cluster_id` - The ID of the cluster the service runs on.
* `service_dns` - The DNS name of the service.
* `image_name` - The name of the inference image.
* `service_address` - The access address of the service.
* `gpu_type` - The GPU type of the service, returned as a number.
* `region_id` - The region ID of the service.
* `aliyun_uid` - The Alibaba Cloud account UID that owns the service.

~> **NOTE:** `service_desc` and every JSON-shaped argument are not reconciled from the API. `serviceDesc` is absent from the list response, and the JSON payloads are enriched with server-side keys that were never configured, which would produce a permanent difference. Changing them in AI Studio directly is therefore not detected by Terraform.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 90 mins) Used when creating the online service, until it reaches `Running` or `Stopped`.
* `update` - (Defaults to 45 mins) Used when updating the online service, until it reaches `Running` or `Stopped`.
* `delete` - (Defaults to 20 mins) Used when destroying the online service, until it disappears from the list.

## Import

AI Studio online service can be imported using the id, e.g.

```shell
$ terraform import alibabacloudstack_aistudio_online_service.example os-xxxxxxxxxxxxxxxx
```

~> **NOTE:** `service_desc` and all JSON-shaped arguments are not populated by the read operation and will remain empty after import. Add them to `import_state_verify_ignore`, or declare them in the configuration before the first plan, to avoid an unexpected diff.
