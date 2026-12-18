# 3.18.39

## Fixed

1. Fixed resources that failed to reach their final state right after creation. The post-create read retry only continued when the read call returned an error, so a read implementation that signals "not found" by clearing the resource ID and returning success - the common pattern in this provider - broke out of the retry at once and Terraform reported `Root resource was present, but now absent`: the resource existed in the cloud but was never saved to state. That case now follows the existing retry schedule, up to 5 attempts 5 seconds apart, and when the ID is still empty after the retries are exhausted the provider makes a best-effort delete (the outcome of that delete is not reported) and then fails with `read resource after create returned empty id` instead of leaving it unmanaged. This applies to every resource created through the provider's shared create wrapper
2. Fixed `Root resource was present, but now absent`, or a one-off plan difference, on the first `terraform plan` after creating an `alibabacloudstack_ecs_disk`. The list query cache can still be catching up after the disk reaches `Available`, so the read that followed was treated as NotFound. Creation now waits a further 15 seconds after the disk becomes available before returning, which adds 15 seconds to every `alibabacloudstack_ecs_disk` create
3. Fixed `alibabacloudstack_ecs_image` where `DescribeImages` could not yet see a newly created image because the query cache lagged behind the `CreateImage` response. Before waiting for the image to move from `Creating` to `Available`, the provider now polls until the image is queryable, retrying every 10 seconds within the create timeout

## Changes

1. The create request stage of `alibabacloudstack_ecs_image` now honours the `timeouts { create = ... }` setting. It used to be pinned at 30 minutes, so a custom create timeout had no effect there. The default is still 30 minutes, but changing that timeout now affects all three stages: the create request retry, the new queryability poll, and the subsequent state wait

---

# 3.18.38

## Added

1. Orchestration capability for AI Studio image collections (`alibabacloudstack_aistudio_image`)
2. Orchestration capability for AI Studio image versions (`alibabacloudstack_aistudio_image_version`)
3. Orchestration capability for AI Studio code repositories (`alibabacloudstack_aistudio_code_repo`)
4. Orchestration capability for AI Studio datasets (`alibabacloudstack_aistudio_dataset`)
5. Query capability for AI Studio image collections (`alibabacloudstack_aistudio_images`)
6. Query capability for AI Studio code repositories (`alibabacloudstack_aistudio_code_repos`)
7. Query capability for AI Studio datasets (`alibabacloudstack_aistudio_datasets`)
8. `alibabacloudstack_ecs_instance` supports KMS encryption of the system disk: three new create-time arguments `system_disk_encrypted`, `system_disk_kms_key_id` and `system_disk_encrypt_algorithm` (either `aes-256` or `sm4-128`, defaulting to `aes-256`), all ForceNew. When encryption is enabled `system_disk_kms_key_id` is required and the provider fails before calling the API if it is missing. Changing `system_disk_size` replaces the system disk and now passes the encryption arguments along, so the disk stays encrypted. On read the algorithm comes from the `acs:ecs:encryptAlgorithm` disk tag, so an imported instance keeps the algorithm it was actually created with
9. `alibabacloudstack_polardb_dbinstance` supports whitelist group management: new `security_groups`, each entry taking `group_name` and `security_ips`, reconciled against the configuration as a complete set (groups missing from the configuration are deleted, new ones are created). `group_name` may only contain letters, digits and underscores and must not be empty; the list must include the `default` group and every group must hold at least one address, otherwise the plan is rejected before apply

## Fixed

1. Fixed `alibabacloudstack_kvstore_instance` sending the wrong replica count for multi-AZ cloud native instances: `replica_count` used to be sent as `ReplicaCount`, and is now sent as `ReplicaCount=0` plus `SlaveReplicaCount`, matching what the API expects for that deployment mode
2. Fixed `alibabacloudstack_polardb_dbinstance` reporting the wrong API action name (`DeleteAccount`) in the error raised when deletion fails, so the message now points at the call that actually failed

## Changes

1. The value reported by `security_ips` on `alibabacloudstack_polardb_dbinstance` changed: writing still targets only the `default` whitelist group, as before, but the attribute now reads back only that group instead of the union of every non-hidden group. A one-off plan difference can therefore appear on the first `terraform plan` after upgrading, but only on instances that carry additional non-default whitelist groups; instances using only the `default` group are unaffected. `security_ips` conflicts with `security_groups` and only one of the two may be configured

## Deprecations

1. Deprecated `security_ips` on `alibabacloudstack_polardb_dbinstance` in favour of `security_groups`; the field is planned for removal in version 3.21.0

---

# 3.18.37

## Added

1. Cloud native deployment mode for `alibabacloudstack_kvstore_instance`: five new create-time arguments (`deploy_mode` with `CloudNative`/`Standard`, `shard_count`, `replica_count`, `link_mode` with `proxy`/`direct` and `rw_split` with `open`/`close`), all ForceNew, are sent to the create API so Redis 7.0 cloud native instances can be orchestrated
2. `alibabacloudstack_ascm_ram_role` exports the new attributes `code`, `active`, `default`, `enable`, `is_locked`, `locked`, `owner_organization_id`, `owner_organization_name`, `role_type`, `ar_id`, `ram_role` and `privileges` (which nests `privileges[].privilege_structures[].privilege_groups[]`); reading a role now calls the GetRole API first to populate them
3. `alibabacloudstack_ascm_custom_role` exports the new attributes `code`, `active`, `default`, `enable`, `is_locked`, `locked`, `owner_organization_id`, `owner_organization_name`, `role_type`, `ar_id`, `ram_role` and `privilege_details`, also populated through the GetRole API
4. `alibabacloudstack_ascm_custom_role` now supports changing `role_name` and `description`: the update was previously a no-op, so neither change took effect
5. The `alibabacloudstack_ascm_ram_roles` data source (and its `alibabacloudstack_ascm_roles` alias) returns the new attributes `owner_organization_name`, `is_locked`, `locked`, `ar_id` and `privileges` for every role entry
6. The new ASCM role attributes depend on the GetRole API: on environments where GetRole is not registered (v3.16.x, v3.18.0~3.18.3) reads fall back to ListRoles, in which case `is_locked`, `locked`, `owner_organization_name`, `ar_id` and `privileges`/`privilege_details` stay empty while the remaining attributes are still populated; the GetRole stage treats only `ascm.auth.EntityNotExist.Role` as a deleted role and falls back to ListRoles for every other error, including an unregistered action, so the state is never cleared by mistake

## Fixed

1. Fixed `alibabacloudstack_ascm_custom_role` creation aborting with a misleading `role alreadyExist` error: the pre-create role lookup treated every error (including the `ErrorRoleNotFound` response of a role that does not exist, and API failures) as a conflict, so the conflict is now reported only when the role really exists and other failures surface their original cause
2. Fixed the malformed resource ID produced after renaming `alibabacloudstack_ascm_ram_role`: the update formatted the integer `role_id` with `%s`, writing `name:%!s(int=123)` into the state and breaking subsequent reads and imports; `%d` is used now
3. Fixed `alibabacloudstack_vpc_vswitch` deletion failing immediately on `InternalError`; that error code is now retried the same way as `DependencyViolation` and `TaskConflict`
4. Fixed dependent VPC and vSwitch destruction failing with a "resource still in use" error right after `alibabacloudstack_kvstore_instance` was deleted: the delete flow now waits an extra 30 seconds for the asynchronous backend cleanup to finish (deletion takes correspondingly longer)
5. Fixed the perpetual `instance_class` diff of cloud native `alibabacloudstack_kvstore_instance` resources: when `deploy_mode` is `CloudNative` the configured value is preserved during Read instead of the differently formatted value returned by the service

## Changes

1. `alibabacloudstack_ascm_custom_role` now explicitly rejects changing `organization_visibility`, `role_range` and `privileges` on update (these changes were previously ignored while the apply still reported success); the resource has to be recreated to adjust them
2. Role detail enrichment in the `alibabacloudstack_ascm_ram_roles` data source (and its `alibabacloudstack_ascm_roles` alias) is no longer limited to roles of type `ROLETYPE_RAMROLEAUTHORIZATION`: GetRole is now called for every role in the list, which noticeably increases the number of API calls after ListRoles; enrichment is skipped silently when GetRole is unavailable
3. The error code of provider request failures was corrected from `Reuqest Failed` to `Request Failed`; scripts matching the old spelling need to be updated

---

# 3.18.36

## Added

1. KMS key and alias orchestration can now be served through the KMS POP gateway: `alibabacloudstack_kms_key`, `alibabacloudstack_kms_alias` and the `alibabacloudstack_kms_keys`, `alibabacloudstack_kms_aliases` data sources probe the node's KMS POP gateway (`kms-pop.{domain}`, HTTPS enforced) first and route their calls through it when available; nodes without the POP gateway fall back to the existing KMS data gateway with unchanged behaviour. Encryption, decryption and secret actions (`alibabacloudstack_kms_ciphertext`, `alibabacloudstack_kms_secret` and the `alibabacloudstack_kms_ciphertexts`, `alibabacloudstack_kms_secrets` data sources) are not opened on the gateway registry and therefore always keep using the KMS data gateway
2. Automatic SLS endpoint resolution: once `popgw_domain` is configured, the control-plane endpoints of `alibabacloudstack_log_project`, `alibabacloudstack_log_store`, `alibabacloudstack_log_store_index` and `alibabacloudstack_log_clusters` are resolved through the ListClusters POP API and the data-plane endpoint is resolved per project, so `sls_openapi_endpoint` no longer has to be configured manually
3. `alibabacloudstack_maxcompute_project` now supports the `encryption`, `encrypt_algorithm` (`SM4`/`RC4`/`AES256`/`AESCTR`) and `encryption_key` fields: the project encryption configuration is applied through UpdateOdpsProjectPropertiesForAscm after creation and can be updated and read back; the `KeyId:AliUid` suffix returned by the service is stripped so that `encryption_key` keeps only the key ID. Note that the provider always submits the enable flag as `true`, so encryption cannot be turned off through `encryption` once it has been enabled
4. `alibabacloudstack_log_project` now selects the SLS cluster automatically on creation when `cluster_name` is omitted: the single cluster in the region is used when there is only one, and when several exist the create fails with an error listing the available cluster names and zones
5. The provider `endpoints` block gains the `kmsdata` attribute for the KMS data gateway (legacy path) address, and the `kms_endpoint` attribute, which was declared but never read, now takes effect for the same gateway; when both are set, `endpoints.kmsdata` wins (this compatibility mapping will be removed in 3.21.0)

## Fixed

1. Fixed `alibabacloudstack_db_backup_policy` updates failing with `InvalidParameters.Malformed`: ApsaraStack RDS does not support the `BackupPolicyMode` parameter, so all changed attributes are now sent in a single ModifyBackupPolicy request (previously split into separate data-backup and log-backup requests)
2. Fixed the perpetual diff of `alibabacloudstack_db_backup_policy`: while log backup is not enabled (`enable_backup_log` unset or `false`), differences in `log_backup_retention_period`, `local_log_retention_hours`, `local_log_retention_space`, `high_space_usage_protection`, `archive_backup_retention_period`, `archive_backup_keep_count` and `archive_backup_keep_policy` are all suppressed, and, except for `archive_backup_retention_period`, these attributes no longer produce a diff when they are absent from the configuration
3. Fixed `alibabacloudstack_edas_k8s_application` failing to unbind SLBs after `intranet_slb_id`/`internet_slb_id` (or the corresponding port list) is removed from the configuration: the unbind now uses the SLB ID and name from the actual binding, and the state attributes are cleared during planning
4. Fixed EDAS K8s cluster calls being reported as failures when the backend returns `Code` as a string (affects `alibabacloudstack_edas_k8s_clusters` reads and the cluster check of K8s applications)
5. Fixed `alibabacloudstack_api_gateway_v2_cascade_links` returning extra cascade links when the `ids` filter is set, because the requested IDs were not applied as the filter
6. Fixed the `name` and `type` filters of `alibabacloudstack_ecs_commands` being ignored (an exact client-side match is now applied), and the Read panic when the response has no `ParameterNames`
7. Fixed `alibabacloudstack_disks` (`alibabacloudstack_ecs_disks`) panicking on Read when the disk response is missing the `Disks`/`Tags` nodes or an attribute has an unexpected type; missing attributes are now treated as empty values
8. Fixed the whole `alibabacloudstack_rds_instance_types` data source failing when a single returned class has a non-numeric `cpu`, `memory`, `connections`, `storageMin` or `storageMax` value; such values now fall back to 0
9. Fixed `alibabacloudstack_drds_rds_instance` not storing `db_instance_storage` correctly (the service returns it as a JSON number) and panicking on a failed create because of an unchecked `Message` type assertion
10. Fixed `alibabacloudstack_polardbx_database` panicking on a failed create when the response `Message` is not a string; the original error content is now surfaced
11. Fixed `alibabacloudstack_vpc_vpc` deletion aborting with an unexpected-state error: the delete waiter now accepts `Available` as a valid transitional state, so a VPC that the service still reports as `Available` right after the delete request no longer fails the wait
12. Fixed two stability issues on the KMS call path: `NewTeaSDkClient` panicking when the client headers are not initialised, and `DoTeaRequest` not parsing `SDKError.Data`, which dropped the server-side error details of failed ROA/RPC requests
13. Fixed `alibabacloudstack_log_project` ignoring `cluster_name` on the deprecated ASAPI fallback path, where the value was written to the wrong parameter container

## Changes

1. The `high_space_usage_protection` attribute of `alibabacloudstack_db_backup_policy` no longer sends `Enable` by default; it is now optional and populated from the service response
2. **(Incompatible)** The `endpoints { kms }` attribute of the provider now means the KMS POP gateway, while the KMS data gateway is addressed by the new `endpoints { kmsdata }` attribute (or by the deprecated `kms_endpoint`, which now takes effect). Setting `endpoints.kms` without a data gateway address lets encryption and secret calls silently use the address derived from `popgw_domain` and land on a different gateway from key calls, so that configuration now fails at provider initialization with a message telling you to add `endpoints.kmsdata` or to remove the override. Existing configurations that set only `endpoints { kms }` must add `endpoints { kmsdata }`; configurations that set only the data gateway side remain supported and log a warning; configurations that set neither keep using the derived addresses and need no change
3. Calls sent to the KMS POP gateway now always use HTTPS and no longer send the `Department`, `OrganizationId`, `ResourceGroup` and `ClientToken` parameters; requests sent to the KMS data gateway keep their previous shape
4. `alibabacloudstack_express_connect_virtual_border_router` validates that `physical_connection_id` is not empty, which now fails at plan time
5. `alibabacloudstack_edas_k8s_application` now explicitly rejects changing `namespace` on update (the change was previously ignored silently)

---

# 3.18.35

## Added

1. Orchestration and query support for Lindorm instance engine connection details (`alibabacloudstack_lindorm_connection`): returns `engine_username`, `engine_password` and `net_info_list` (connection string, port, network type) for a given `instance_id` and `engine_type`, and enables or disables public network access of the engine through the `classic_network` field
2. `alibabacloudstack_ack_cluster` now supports the `master_data_disks` field to configure the data disks attached to master nodes, including `size`, `category`, `encrypted`, `kms_key_id`, `auto_snapshot_policy_id`, `performance_level`, `auto_format`, `file_system` and `mount_target` (cannot be modified after the cluster is created)
3. `alibabacloudstack_ack_cluster` now supports the `work_image_id` and `work_image_type` fields to specify and read back the custom image and image type actually used by worker nodes (cannot be modified after the cluster is created)
4. `alibabacloudstack_polardb_cluster_instance` now supports the `db_minor_version`, `imci_num`, `orca` (`ON`/`OFF`) and `ip_version_selected_type` (`IPv4`/`IPv6`/`IPv4AndIPv6`) fields (none of them can be modified after creation)

## Fixed

1. Fixed `alibabacloudstack_ack_cluster` panicking while reading the master node image ID when DescribeClusterMasterNodes returns an empty array
2. Fixed the worker node image handling of `alibabacloudstack_ack_cluster`: `work_image_id`/`work_image_type` now take precedence and fall back to `image_id`/`image_type` when unset, and no image parameter is sent when neither is configured (previously the default `image_type` was always sent and overrode the backend default image selection)
3. Fixed `alibabacloudstack_ack_cluster` scale-in via `num_of_nodes` hitting an out-of-range slice error when the number of nodes to remove exceeded the actual node list: the count is now capped at the removable nodes and RemoveClusterNodes is skipped when there is nothing to remove
4. Fixed `alibabacloudstack_ack_cluster` / `alibabacloudstack_cs_kubernetes_node_pool` not waiting for cluster state transitions during deletion: `removing` is now an accepted intermediate state for cluster Delete, and after all nodes are removed from a node pool the provider waits for the cluster to return from `removing`/`scaling` to `running`/`active` before deleting the node pool, which is otherwise rejected
5. Fixed `alibabacloudstack_flink_namespace` Read panicking on direct type assertions when the backend response is missing `Name`/`GuaranteeQuota`/`CpuBrand`/`Uid`; each attribute is now set only when present
6. Fixed `alibabacloudstack_edas_instance_cluster_attachment` returning after a plain 30-second sleep while instances were still not attached: transient InstallAgent errors (e.g. 503) are now retried for up to 3 minutes and the cluster member list is polled until all instances are attached (up to 10 minutes)
7. Fixed `alibabacloudstack_polardb_dbinstance` silently ignoring a DescribeVSwitch failure during create and continuing with incorrect parameters; the real error is now surfaced
8. Fixed the misleading validation errors of `alibabacloudstack_polardb_dbinstance` for encryption parameter combinations: `tde_status` set to `true` with an empty `encryption_key`, or `encryption_key` set while `tde_status` is `false`, now states exactly how to correct the parameters

## Changes

1. Cleaned up the diff suppression that never took effect on `alibabacloudstack_ack_cluster`: `master_disk_size`, `master_disk_category`, `master_vswitch_ids`, `pod_cidr`, `service_cidr`, `node_cidr_mask`, `password`, `enable_ssh` and `slb_internet_enabled` no longer reference a suppression function (the `force_update` field it read was never defined in the resource schema, so the suppression never applied). The behavior of these fields is unchanged; their changes already appear in `terraform plan` and trigger updates
2. Read of `alibabacloudstack_ack_cluster` no longer writes the image ID returned by the node pool into `image_id` and writes it into `work_image_id` instead (`image_id` keeps only the configured value)
3. `alibabacloudstack_ack_cluster` now treats `password`, `kms_encrypted_password`, `kms_encryption_context`, `master_data_disks`, `work_image_id` and `work_image_type` as non-updatable fields and returns an error when they change; `platform` is dropped from that list since it is deprecated and its changes are now ignored uniformly
4. The `cpu_type` of `alibabacloudstack_flink_namespace` now accepts `Intel`, `AMD`, `ARM` and `Hygon` instead of `Intel` only
5. The `storage_type` of `alibabacloudstack_polardb_cluster_instance` is no longer upper-cased on read-back and keeps the raw backend value
6. The read-only attribute `proxy_cpu_cores` has been removed from `alibabacloudstack_polardb_cluster_instance`; templates referencing it must drop the reference

## Deprecations

1. Deprecated the `platform` field of `alibabacloudstack_ack_cluster`: changes to this field are ignored, it becomes read-only (Computed) in version 3.21.0 and will be removed in a future version

---

# 3.18.34

## Added

1. Orchestration support for multi-zone (dual-zone) deployment of Redis (KVStore) instances: `alibabacloudstack_kvstore_instance` now supports the `secondary_zone_id` field; specifying it creates a multi-zone instance (changing this field forces resource re-creation)

## Fixed

1. Fixed the LogBackupPolicy-mode ModifyBackupPolicy request of `alibabacloudstack_db_backup_policy` not carrying the `backup_retention_period` parameter, leaving the log backup policy update incomplete (now aligned with the DataBackupPolicy request shape)
2. Fixed `alibabacloudstack_db_backup_policy` sending duplicate ModifyBackupPolicy requests on create: previously Create invoked the update directly, which overlapped with the update auto-chained by setResourceFunc, sending 4 requests per create; Create now only claims the instance ID and lets the auto-chained update apply the policy, halving the requests to 2 (Data + Log)
3. Fixed sporadic creation failures of `alibabacloudstack_kvstore_instance`: transient `Forbidden.RAM` errors during instance provisioning are now retried automatically (up to 5 times at 10-second intervals); the `INTERRUPTED` state is now treated as a transient provisioning state and waited out instead of being treated as a failure
4. Fixed the `alibabacloudstack_kvstore_zones` data source not recognizing multi-zone entries when the backend returns multiple zone IDs separated by commas, causing inaccurate `multi` filtering and `multi_zone_ids` output
5. Fixed ECS image lookup by ID being hardcoded to self-owned images only (ImageOwnerAlias=self), causing image-not-found errors when referencing non-self images (e.g. system or shared images); affects resources such as `alibabacloudstack_ecs_image` and `alibabacloudstack_image_import`

## Changes

1. Comprehensive documentation completion: added Import and Timeouts sections to all resource docs in both Chinese and English, unified the Chinese Import/Timeouts headings, fixed frontmatter YAML indentation in several docs, removed resource docs misplaced under data source directories, and added the missing `alibabacloudstack_cen_transit_router_multicast_domain_members` data source doc

---

# 3.18.33

## Added

1. Orchestration support for PolarDB cluster backups (`alibabacloudstack_polardb_cluster_backup`)
2. Query support for the PolarDB cluster backup list (`alibabacloudstack_polardb_cluster_backups`)
3. Query support for the RAM role ARN mapped to an ASCM custom role (`alibabacloudstack_account_ascm_custom_role_arn`)
4. Orchestration support for multi-zone (dual-zone) deployment of Lindorm instances: `alibabacloudstack_lindorm_instance` now supports the `standby_zone_id`/`standby_vswitch_id` fields (must be specified in pairs), and adds the `core_spec` field plus the `topology_type` and `arch_version` read-only attributes
5. The `alibabacloudstack_lindorm_instances` data source adds the `topology_type`, `arch_version`, `standby_zone_id`, `arbiter_zone_id`, `standby_vswitch_id` and `arbiter_vswitch_id` output attributes
6. The `instances` of the `alibabacloudstack_elasticsearch_instances` data source adds the `vpc_id` output attribute

## Fixed

1. Fixed `alibabacloudstack_cen_transit_router_route_entry` creation assigning `transit_router_route_entry_next_hop_id` to the `Description` request parameter by mistake, causing Attachment-type route entry creation to fail with MissingParam
2. Fixed multiple issues in `alibabacloudstack_cen_transit_router_vbr_attachment` / `alibabacloudstack_cen_transit_router_vpc_attachment`: the create request was missing the `TransitRouterId` parameter; the retry loop swallowed the real error on create failure; Read errored out directly when the attachment was not ready (now queries precisely by ID and removes from state when not found); did not wait to return to Attached after modification; the delete wait timeout message did not surface the real status. Both resources also add a `timeouts` block (Create 10m / Update 5m / Delete 15m), the default Delete timeout is relaxed to 15 minutes, and a Timeouts section is added to the docs
3. Fixed the `is_cgw` attribute of `alibabacloudstack_vpc_vswitch` never being read back (now read back from the raw response; also retains the existing state value when the query fails, without interrupting Read)
4. Fixed `alibabacloudstack_vpc_vpc` / `alibabacloudstack_vpc_vswitch` retrying indiscriminately on delete, slowing down destroy and masking the real error: now retries only on dependency conflicts (DependencyViolation), too-frequent operations (TaskConflict) and transient server-side errors; all other errors fail immediately
5. Fixed `alibabacloudstack_oss_bucket` not belonging to the specified resource set when created with ASCM custom role credentials: the create request now carries the provider-managed `ascm:tag/rg` resource-set tag, subsequent tag writes automatically preserve it, and explicitly setting `ascm:tag/rg` in the `tags` field now errors at plan time
6. Fixed `alibabacloudstack_kms_key` swallowing the error and leaking a residual key when moving it into the resource set (ReBindResourceGroup) fails after creation: now surfaces the failure error and automatically schedules deletion of the created key
7. Fixed manual backups being rejected by the platform's initial automatic backup job (BackupJobExists) shortly after instance creation, causing creation to fail outright, affecting `alibabacloudstack_rds_backup`, `alibabacloudstack_polardb_backup` and `alibabacloudstack_polardbx_backup`: all now retry automatically within the Create timeout window, and the "a backup job is already in progress" precheck of `alibabacloudstack_polardbx_backup` is likewise made retryable. Also fixed `alibabacloudstack_rds_backup` Read panicking with `Backup[0]` out of range when the backup list is empty
8. Fixed `alibabacloudstack_polardb_readwrite_splitting_connection` Update/Delete using the user-supplied `connection_id` directly as the DBProxyEndpointId, causing operations to fail when it does not match the real backend endpoint ID: now resolves the real ID from the backend when not supplied, and the Delete wait semantics are corrected from "wait for Running" to "wait for the proxy endpoint to disappear"
9. Fixed the `alibabacloudstack_polardb_cluster_proxy_types` data source not finding specs under the new ASCM, and `core_count` parsing failing for the `polar.o.maxscale.x2` generation causing an overall error: resourceType now queries `polardb-proxy` first and falls back to `POLARDB`, `core_count` is parsed from the numeric prefix of proxyClassLabel, and unparseable entries are skipped with a warning
10. Fixed field mapping errors in the `alibabacloudstack_lindorm_instances` data source: `engine_type` was declared as an integer but actually received a string (always the zero value), now changed to a string and normalizing `lindorm_dual_zone` to `lindorm` for multi-zone instances; also fixed Read panicking when the response lacks `InstanceList` in environments with no instances
11. Fixed the `engine_type` filter of the `alibabacloudstack_lindorm_instance_types` data source being declared but not actually taking effect, and added support for the `store` value (returning specs usable by `core_spec` of `alibabacloudstack_lindorm_instance`)
12. Fixed multiple issues in `alibabacloudstack_lindorm_instance` / `alibabacloudstack_lindorm_lts_instance`: Read panicking from direct type assertions on missing `EngineList`/`DeletionProtection`; the `deletion_protection` configured at creation being dropped (the create API does not support this parameter, now set after creation and only sent when explicitly enabled); disk parameters not matching the CreateLindormInstance contract (LV uses CoreDiskSize, HDD/SSD use LocalDiskSize/LocalDiskNum, and InstanceStorage is uniformly sent with the G unit); delete not waiting for the instance to be truly released, causing the immediately following VSwitch/VPC delete to report DependencyViolation; and modification not retrying on Instance.IsUpdating
13. Fixed `alibabacloudstack_slb_listener` occasionally returning NotFound on immediate read after creation due to the list-API cache not being synced, triggering an inconsistent-result-after-apply error (now waits for cache sync after creation)
14. Fixed multiple issues in `alibabacloudstack_slb_servercertificate` creation: no longer proceeding when UploadServerCertificate returns an empty certificate ID (previously would panic / produce a wrong ID); waiting for the certificate to become Available and for cache sync after creation; and correcting the busy-wait loop and timeout error message of WaitForSlbServerCertificate
15. Fixed `alibabacloudstack_hologram_instance` Read not populating the `instance_id` attribute
16. Fixed `alibabacloudstack_mongodb_sharding_instance_cs_node_address` / `..._mongos_node_address` / `..._shard_node_address` prefix validation reading the zero value when `node_id` references an upstream resource output (value unknown at plan time), causing plan to always fail: validation now runs only when the `node_id` value is known
17. Fixed field mapping errors in the `alibabacloudstack_gpdb_instance_types` data source: `memory` mistakenly used the CPU parsing function, `engine_version` mistakenly took engineVersionLabel (now takes engineVersion), and populated the `engine` attribute that was declared in the schema but never assigned
18. Fixed the `alibabacloudstack_elasticsearch_instances` data source panicking on Read from direct type assertions when the ListInstance response lacks fields such as `dataNode`/`haveKibana`/`masterConfiguration`/`networkConfig`
19. Fixed `alibabacloudstack_log_project` not checking the error after the create retry timed out, causing Terraform to wrongly consider creation successful while the subsequent Read could not find the resource
20. Fixed sporadic creation failures caused by the provider idempotency token mechanism: ClientToken was previously generated only once outside the retry loop and could collide within the same second, now regenerated on each retry (UUID v7, with over-long action names truncated); `Forbidden`, `IdempotentParameterMismatch` and `InvalidTimeStamp.Expired` are added to the retryable errors (note: when permissions are genuinely missing, the error now surfaces only after the retry budget is exhausted, so failure takes longer than before)

## Changes

1. **(Incompatible)** The `local_disk_size` field type of `alibabacloudstack_lindorm_instance` is changed from string to integer, with a new 100–5000 (GiB) value validation; existing configurations using units or non-numeric values must be changed to plain numbers
2. The `deletion_protection` field of `alibabacloudstack_lindorm_instance` is changed from Optional+Computed to Optional with a default of `false`: the backend return value is no longer adopted when not explicitly configured, and it is only sent at creation when explicitly enabled
3. The `connection_id` field of `alibabacloudstack_polardb_readwrite_splitting_connection` is relaxed from Required+ForceNew to Optional+Computed: when not supplied, the provider automatically resolves the real backend endpoint ID (this field is also marked deprecated, see "Deprecated")
4. Provider-wide timeout mechanism standardization: about 50 resources add a `timeouts` block declaration (previously the code used timeout values but users could not customize them; now they can be overridden via the `timeouts` block, with a new default of 20 minutes); corrected multiple CRUD waits using the wrong timeout constant (e.g. Update/Delete waits mistakenly using the Create timeout); and adjusted some resources' default timeouts to standard tiers, for example `alibabacloudstack_adb_dbcluster` Create/Delete 50→60 minutes and Update 72→60 minutes, `alibabacloudstack_alikafka_instance` Update 120→60 minutes, `alibabacloudstack_bastionhost_instance` Create 40→45 minutes, `alibabacloudstack_ecs_dedicatedhost` Create/Update 11→15 minutes, `alibabacloudstack_polardb_cluster_instance` Update/Delete 40→45 minutes, `alibabacloudstack_polardb_proxy` and `alibabacloudstack_rds_db_proxy` Create/Update 40→45 minutes, `alibabacloudstack_polardbx_backup` Create 60→20 minutes, `alibabacloudstack_expressconnect_virtualborderrouter` Update 2→5 minutes plus a new Delete 20 minutes, and `alibabacloudstack_lindorm_instance` / `alibabacloudstack_lindorm_lts_instance` adding Create 60 / Update 20 / Delete 40 minutes
5. **(Incompatible)** Removed 23 dead timeout declarations never referenced in the code (e.g. the entire `timeouts` block of `alibabacloudstack_alikafka_topic`, the Update/Delete of `alibabacloudstack_bastionhost_instance`, the Delete of `alibabacloudstack_ecs_dedicatedhost`, and the Delete of `alibabacloudstack_cpfs_filesystem`, `alibabacloudstack_csb_project`, `alibabacloudstack_maxcompute_project`, `alibabacloudstack_rds_readonly_instance`, etc.): existing configurations that explicitly write the corresponding `timeouts` block for these resources will error after upgrade and must remove the block (the original declarations never took effect, so removal causes no behavioral loss)
6. Documentation updates: the docs of `alibabacloudstack_oss_bucket` and the KMS resources (`kms_key`/`kms_alias`/`kms_secret`/`kms_ciphertext`) add credential and permission requirement notes (supported credential types, no support for bare user AK/SK, cross-organization accounts and RAM roles, and the list of required permissions); the `oss_bucket` doc adds notes on the `tags` field and managed tags; the `lindorm_instance` doc adds a multi-zone example and disk-contract notes such as `local_disk_num` only taking effect for HDD/SSD; the Chinese and English docs are kept in sync

## Deprecated

1. The `connection_id` field of `alibabacloudstack_polardb_readwrite_splitting_connection` is deprecated: it will become read-only (Computed) in version 3.21.0; when explicitly supplied it is passed through as-is, and when not supplied the provider automatically resolves the real backend endpoint ID

---

# 3.18.32

## Added

1. New resource `alibabacloudstack_polardb_cluster_parameter_group` (PolarDB cluster parameter template) and data source `alibabacloudstack_polardb_cluster_parameter_groups`
2. New data sources `alibabacloudstack_cs_autoscaling_configs` (query ACK cluster node autoscaling configurations) and `alibabacloudstack_cs_kubernetes_addon_instance` (query ACK cluster addon instances)
3. Re-enabled resource `alibabacloudstack_cs_autoscaling_config`
4. `alibabacloudstack_autoscaling_scalingconfiguration` and its data source `alibabacloudstack_autoscaling_scalingconfigurations` support `system_disk_name` and `system_disk_description`
5. `alibabacloudstack_mongodb_instance` gains the `cpu_type` parameter for chip architecture selection; when `cpu_type` is unspecified, `alibabacloudstack_rds_instance`, `alibabacloudstack_kvstore_instance` and `alibabacloudstack_mongodb_instance` now auto-detect the CPU architecture on creation
6. Data source `alibabacloudstack_ecs_images` supports filtering images by CPU architecture (`architecture`)
7. Data source `alibabacloudstack_instance_types` supports filtering instance types by ID list (`ids`)
8. `alibabacloudstack_log_store` re-enables the encryption parameters `encrypt_type`, `cmk_key_id` and `arn`

## Fixed

1. Fixed `alibabacloudstack_ascm_quota` CRUD failures; quota operations now go through the unified quota channel
2. Fixed `alibabacloudstack_ascm_custom_role` create/update failures caused by privilege policy format handling
3. Fixed `alibabacloudstack_ascm_ram_policy_for_role` policy name mismatch, duplicate attachment and deletion errors
4. Fixed `alibabacloudstack_polardb_cluster_instance` false failures caused by the 40-minute update timeout; create timeout is now 60 minutes
5. Fixed `alibabacloudstack_polardb_cluster_account` operations ending before state convergence; Deleting/Available states are now awaited
6. Fixed `alibabacloudstack_polardb_readwrite_splitting_connection` type-assertion panic when endpoint type or description is nil
7. Fixed query failures of `alibabacloudstack_polardb_parameter_group` and its data source by improving DescribeParameterGroups response parsing (nested and flat shapes; `ParameterGroupId`/`ParamGroupId` field-name compatibility) and preferring the parameter group ID returned directly by the create API
8. Fixed `alibabacloudstack_polardb_cluster_instance_types` panic when CPU/memory fields are nil
9. Fixed `alibabacloudstack_cr_ee_namespace` UpdateNamespace request structure conversion, missing auto_create/visibility mutual-exclusion validation and Enterprise Edition type-assertion panics
10. Fixed a series of `alibabacloudstack_polardbx_instance` issues covering zone handling, accounts, databases and read-only instances
11. Fixed `alibabacloudstack_api_gateway_v2` resources: API management, plugin attachment and gateway instance defects
12. Fixed `alibabacloudstack_log_store` encryption parameter usability: when `cmk_key_id` is given without ARN, the AliyunLogAccessingKMSRole ARN is resolved automatically
13. Fixed `alibabacloudstack_cen` waiter functions misbehaving when state polling returned an empty response (added nil checks on query results and explicit timeout error reporting in the `WaitFor*` polling functions); fixed the `alibabacloudstack_cen_vbr_health_checks` data source query failure caused by the wrong request method (POST changed to GET)
14. Fixed `alibabacloudstack_ecs_image` and `alibabacloudstack_ecs_snapshot` creation blocking caused by 20-minute/3-minute state-wait delays; unified to 10-second polling
15. Fixed `alibabacloudstack_kvstore_instance_classes` float-to-int conversion panic when the CPU field is empty
16. Fixed CMS resources sending tag data only when tags exist; labels are now always populated
17. Fixed `alibabacloudstack_dns_private_zone` read/delete handling when the resource does not exist
18. Fixed `alibabacloudstack_ecs_auto_snapshot_policy` `disk_ids` not taking effect on creation
19. Fixed `alibabacloudstack_edas_namespace` creation using an incorrect API path
20. Fixed `alibabacloudstack_universal_dns_domains` data source not pushing the `ids` filter down to the API
21. Fixed `alibabacloudstack_ack_cluster` cluster state query logic and improved ACK node management

## Changes

1. `zone_id` of `alibabacloudstack_polardbx_instance` is now Optional + Computed
2. `alibabacloudstack_edas_k8s_cluster` ID format upgraded with improved import compatibility
3. ACK cluster addon instance query switched from DescribeClusterAutoScale to DescribeClusterAddonInstance

## Deprecated

None

---

# 3.18.31

## Added

1. `alibabacloudstack_edas_k8s_application` supports the `cr_instance_id` field to specify a Container Registry Enterprise Edition instance for image deployments
2. Added `instance_alias` and `instance_name` output fields to the BMCP bare metal nodes query capability (`alibabacloudstack_bmcp_nodes`)
3. The `platform` field of `alibabacloudstack_image_import` supports more operating system types (RedHat, Fedora, Anolis, AlmaLinux, Rocky Linux, Kylin, UOS, FreeBSD, Windows Server 2016/2019/2022, etc.)

## Fixed

1. Fixed `alibabacloudstack_edas_k8s_application` not correctly setting `image_url` / `package_url` based on `package_type`
2. Fixed `alibabacloudstack_edas_k8s_application` create, deploy and delete operations failing on throttling errors; automatic retry added
3. Fixed `alibabacloudstack_edas_k8s_application` deletion failing when the application does not exist or is already deleted; deletion is now idempotent
4. Fixed `alibabacloudstack_cr_ee_repo` update failing due to mistakenly reading `repo_type` instead of `repo_id`
5. Fixed `alibabacloudstack_bmcp_nodes` data source not returning `region_id` correctly
6. Fixed VPC resource tag operations (bind/unbind/list tags) failing due to incorrect request parameter placement
7. Fixed incorrect CMS service endpoint template configuration
8. Removed hardcoded OSS service endpoint template; endpoints are now resolved dynamically per environment

---

# 3.18.30

## Fixed

1. Fixed `alibabacloudstack_log_store` state refresh failure due to shards not ready after creation
2. Fixed resource leakage issue in `alibabacloudstack_oss_bucket` when `ReBindResourceGroup` fails
3. Fixed `alibabacloudstack_log_project` error handling logic for additional error codes (BadRequest, SCMG invocation failure)

## Changes

1. `alibabacloudstack_ascm_ram_roles` data source ID matching logic corrected to `RoleName:ID` format
2. Internal token generation logic optimized, ClientToken length limited to 64 characters max

---

# 3.18.29

## Added

1. Query capability for Log Service clusters (`alibabacloudstack_log_clusters`)
2. Added BMCP prefix alias for bare metal key pair query capability (`alibabacloudstack_bmcp_keypairs`)
3. Added BMCP prefix alias for bare metal security group query capability (`alibabacloudstack_bmcp_security_groups`)
4. Added BMCP prefix alias for bare metal security group rule query capability (`alibabacloudstack_bmcp_security_group_rules`)

## Fixed

1. Fixed issues with `alibabacloudstack_mongodb_instance` resource creation and reading
2. Fixed Client `ConnectTimeout` connection timeout configuration error

## Changes

1. Data source `ecs_dedicated_host_cluster` renamed to `ecs_dedicated_host_clusters`
2. `alibabacloudstack_ack_cluster` enhanced node pool related fields, supports cluster creation without default node pool
3. `alibabacloudstack_cs_kubernetes_node_pool` fixed node update logic
4. Comprehensive Log Service resource enhancements: `alibabacloudstack_log_project`, `alibabacloudstack_log_store`, `alibabacloudstack_log_store_index`, `alibabacloudstack_log_alert`, `alibabacloudstack_log_machine_group`, `alibabacloudstack_logtail_attachment`, `alibabacloudstack_logtail_config`
5. Provider deprecated parameter descriptions updated: `sls_openapi_endpoint`, `asapi_endpoint`, `sls_endpoint`
6. Cleaned up deprecated alias resources: `alibabacloudstack_datahub_*`, `alibabacloudstack_db_*`, `alibabacloudstack_dms_enterprise_*`, `alibabacloudstack_dns_*`, `alibabacloudstack_drds_*`, `alibabacloudstack_dts_*`, `alibabacloudstack_ecs_*`

## Removals

1. Removed ASCM Access Key orchestration capability (`alibabacloudstack_ascm_access_key`)

---

# 3.18.28

## Fixed

1. Fixed incorrect reference logic when updating node pool vswitch configuration in `alibabacloudstack_ack_cluster`
2. Fixed refresh operation failure in `alibabacloudstack_cs_kubernetes_node_pool` under multi-node-pool scenarios

## Changes

1. Comprehensive refactoring of OSS resources (`alibabacloudstack_oss_bucket`, `alibabacloudstack_oss_bucket_object`, `alibabacloudstack_oss_bucket_kms`, `alibabacloudstack_oss_bucket_quota`) to eliminate ASAPI dependency, now using cloud product's self-built gateway to obtain endpoints
2. `alibabacloudstack_cs_kubernetes_node_pool` supports creating node pools with existing K8s clusters, added `platform = "Custom"` support
3. Simplified cluster update logic in `alibabacloudstack_ack_cluster`, fixed state transition handling
4. Fixed Client `ReadTimeout` and `ConnectTimeout` unit error (corrected from Hour to Millisecond)

---

# 3.18.27

## Added

1. Orchestration support for BMCP bare metal compute cluster (`alibabacloudstack_bmcp_cluster`)
2. Data source for querying BMCP bare metal compute clusters (`alibabacloudstack_bmcp_clusters`)
3. Data source for querying BMS bare metal compute machine types (`alibabacloudstack_bms_machinetypes`)
4. Data source for querying ASCM RAM service roles (`alibabacloudstack_ascm_ram_service_roles`)
5. Data source for querying Enhanced VPC (EVPC) instances (`alibabacloudstack_evpc_vpcs`)

## Removals

1. Removed MaxCompute user orchestration capability (`alibabacloudstack_maxcompute_user`)

## Fixed

1. Fixed lifecycle and versioning attribute read/write logic defects in `alibabacloudstack_oss_bucket`
2. Fixed missing validation in CORS rule updates for `alibabacloudstack_oss_bucket`
3. Fixed bug where `alibabacloudstack_image_export` did not wait for export task completion
4. Fixed SDK compatibility issue in `alibabacloudstack_vpc_vswitch`

## Changes

1. Major refactoring of `alibabacloudstack_oss_bucket` internal resource management implementation
2. Simplified object operation logic in `alibabacloudstack_oss_bucket_object`
3. Refactored KMS configuration logic in `alibabacloudstack_oss_bucket_kms`

---

# 3.18.26

## Added

1. Data source for querying BMCP bare metal compute node images (`alibabacloudstack_bmcp_images`)
2. Data source for querying BMCP bare metal compute node machine types (`alibabacloudstack_bmcp_machinetypes`)
3. Data source for querying BMCP bare metal compute nodes (`alibabacloudstack_bmcp_nodes`)
4. Orchestration support for BCMP bare metal compute keypairs (`alibabacloudstack_bcmp_keypair`)
5. Data source for querying BCMP bare metal compute keypairs (`alibabacloudstack_bcmp_keypairs`)
6. Orchestration support for BCMP bare metal compute security groups (`alibabacloudstack_bcmp_security_group`)
7. Data source for querying BCMP bare metal compute security groups (`alibabacloudstack_bcmp_security_groups`)
8. Orchestration support for BCMP bare metal compute security group rules (`alibabacloudstack_bcmp_security_group_rule`)
9. Data source for querying BCMP bare metal compute security group rules (`alibabacloudstack_bcmp_security_group_rules`)
10. Orchestration support for Enhanced VPC (EVPC) instances (`alibabacloudstack_evpc_evpc`)
11. Data source for querying Enhanced VPC (EVPC) instances (`alibabacloudstack_evpc_evpcs`)

## Fixed

1. Fixed `alibabacloudstack_ascm_organization` duplicate creation and timeout issues when an organization with the same name already exists
2. Fixed redundant update requests sent when updating `alibabacloudstack_ascm_organization` name
3. Fixed struct field access error in the Read method of `alibabacloudstack_ascm_organization`
4. Fixed missing required parameters causing `alibabacloudstack_cr_namespace` creation to fail
5. Fixed missing NamespaceName parameter when updating `alibabacloudstack_cr_namespace`
6. Fixed logic defects in `alibabacloudstack_rds_dbconnection` database connection address creation and update flows
7. Fixed `alibabacloudstack_kvstore_instance` test cases and optimized instance orchestration logic
8. Fixed SSL connection field handling in `alibabacloudstack_kvstore_connection`
9. Fixed execution and template logic defects in `alibabacloudstack_oos_execution` and `alibabacloudstack_oos_template`
10. Fixed retry condition error in the delete logic of `alibabacloudstack_ascm_organization`

## Changes

1. Restored availability of `cpu_type` field in `alibabacloudstack_kvstore_instance` (removed Deprecated mark)
2. Optimized `node_type` field diff handling logic in `alibabacloudstack_kvstore_instance`
3. Batch-added `shared` parameter support to a dozen DataSources for querying shared resources (ECS, OSS, SLB, CR, NAT, VPC, etc.)

---

# 3.18.25

## Added

1. Added query capability for MQTT clusters (alibabacloudstack_mqtt_clusters).
2. Added query capability for ONS clusters (alibabacloudstack_ons_clusters).
3. alibabacloudstack_ascm_organization now supports retrieving PK (Primary Key) information.

## Fixed

1. Fixed an issue where Dataworks Remain was not functioning correctly.
2. Fixed an issue where Dataworks Connection was not functioning correctly.



---

# 3.18.24

## Added

1. Query capability for OTS clusters (`alibabacloudstack_ots_clusters`)
2. Configuration capability for PolarDB read/write splitting connections (`alibabacloudstack_polardb_readwrite_splitting_connection`)
3. Orchestration capability for DataWorks workflows (`alibabacloudstack_data_works_business`)
4. Query capability for ECS dedicated host types (`alibabacloudstack_ecs_dedicated_host_types`)
5. Configuration capability for PolarDB parameter groups (`alibabacloudstack_polardb_parameter_group`)
6. Binding capability for Quick BI user group members (`alibabacloudstack_quick_bi_user_group_user`)
7. Creation capability for CSB services (`alibabacloudstack_csb_service`)
8. Query capability for DataWorks file types (`alibabacloudstack_dataworks_file_types`)
9. Orchestration capability for DataWorks files (`alibabacloudstack_data_works_file`)
10. Orchestration capability for DataWorks intelligent baselines (`alibabacloudstack_data_works_baseline`)
11. Custom port support added for ALIKafka instances
12. Capability to bind ECS snapshot policies to disk IDs

## Fixed

1. Refactored orchestration capabilities for OTS-related resources  
2. Resolved issue where DataWorks resources were not orchestratable

## Deprecated

1. Deprecate orchestration capability for ARMS Prometheus alert rules (`alibabacloudstack_arms_prometheus_alert_rule`)
2. Deprecate orchestration capability for ARMS dispatch rules (`alibabacloudstack_arms_dispatch_rule`)
3. Deprecate orchestration capability for CMS site monitoring (`alibabacloudstack_cms_site_monitor`)
4. Deprecate orchestration capability for CMS alarm contacts (`alibabacloudstack_cms_alarm_contact`)
5. Deprecate orchestration capability for CMS alarm contact groups (`alibabacloudstack_cms_alarm_contact_group`)
6. Deprecate orchestration capability for MongoDB backup plans (`alibabacloudstack_dbs_backup_plan`)
7. Deprecate orchestration capability for Quick BI workspaces (`alibabacloudstack_quick_bi_workspace`)
8. Deprecate query capability for OTS services (`alibabacloudstack_ots_service`)

---

# 3.18.23

## New

1. Orchestration support for ACR Enterprise Edition image lifecycle rules (`alibabacloudstack_cr_ee_attestor_lifecycle_rule`)
2. Orchestration support for binding relationships between resource sets and users (`alibabacloudstack_ascm_resource_group_user_attachment`)
3. Orchestration support for IP or port address books in Cloud Firewall (`alibabacloudstack_cloudfw_address_book`)
4. Orchestration support for VPC network traffic access control policies (`alibabacloudstack_cloudfw_vpc_control_policy`)
5. Orchestration support for OSS single tunnel (`alibabacloudstack_oss_single_tunnel`)
6. Orchestration support for Redis parameter templates (`alibabacloudstack_kvstore_parameter_group`)
7. Orchestration support for GPDB backup policies (`alibabacloudstack_gpdb_backup_policy`)
8. Orchestration support for NAS directory quotas (`alibabacloudstack_nas_dir_quota`)
9. Orchestration support for NAS namespaces (`alibabacloudstack_nas_namespace`)
10. Orchestration support for NAS unified namespace filesystem mappings (`alibabacloudstack_nas_namespace_filesystem_attachment`)
11. Orchestration support for NAS namespace filesystem mount targets (`alibabacloudstack_nas_namespace_mount_target`)
12. Orchestration support for NAS cross-region mount configurations (`alibabacloudstack_nas_namespace_group`)
13. Data source for querying GPDB instance types (`alibabacloudstack_gpdb_instance_types`)
14. Data source for querying ADB cluster types (`alibabacloudstack_adb_cluster_types`)
15. Data source for querying EDAS Kubernetes clusters (`alibabacloudstack_edas_k8s_clusters`)

## Fixes

1. Batch-fixed issues where data sources could not correctly filter resources using the `ids` attribute
2. Batch-removed unsupported tags fields from data sources that couldn't properly filter by `tags`, and removed unsupported `tags` fields from resources
3. Batch-fixed multiple code defects and corrected test cases

## Changes

1. Changed the type of the bandwidth attribute in `alibabacloudstack_expressconnect_physicalconnection` from string to integer
2. Removed previously unsupported fields (`dns_servers`, `group_id`, `lang`, etc.) from `alibabacloudstack_dns_domain`
3. Removed unsupported field `on_unable_to_redeploy_failed_instance` from `alibabacloudstack_ecs_deployment_set`

## Deprecations

1. DNS domain group orchestration capability (alibabacloudstack_alidns_domaingroup)
2. API Gateway service data source (alibabacloudstack_api_gateway_service)
3. ESS lifecycle management capability (alibabacloudstack_ess_lifecycle_hook)
4. ESS scaling group virtual server group orchestration capability (alibabacloudstack_ess_scalinggroup_vserver_groups)
5. KMS secret capability (alibabacloudstack_kms_secret)

---

# 3.18.22

## New

1. Orchestration support for SchedulerX application groups (`alibabacloudstack_schedulerx2_app_group`)
2. Orchestration support for SchedulerX jobs (`alibabacloudstack_schedulerx2_job`)
3. Orchestration support for SchedulerX workflows (`alibabacloudstack_schedulerx2_workflow`)
4. Data source for querying APFS zones (`alibabacloudstack_apfs_zones`)
5. Orchestration support for APFS file systems (`alibabacloudstack_apfs_file_system`)
6. Data source for querying HSM vendors and their products (`alibabacloudstack_hsm_vendors`)
7. Data source for listing HSM instances (`alibabacloudstack_hsms`)
8. Orchestration support for HSM instances (`alibabacloudstack_hsm_instances`)
9. Orchestration support for HSM clusters (`alibabacloudstack_hsm_clusters`)
10. Orchestration support for bare metal server (BMS) key pairs (`alibabacloudstack_bms_keypairs`)
11. Orchestration support for AQS OSS scan configurations (`alibabacloudstack_aqs_oss_scanconfigs`)
12. Orchestration support for AQS anti-brute-force protection rules for hosts (`alibabacloudstack_aqs_anti_brute_force_rules`)
13. Orchestration support for AQS web tamper protection configurations (`alibabacloudstack_aqs_web_locks`)
14. Data source for querying CSP Private HSM vendors and their products (`alibabacloudstack_cspprivate_hsm_vendors`)
15. Data source for listing CSP Private HSM instances (`alibabacloudstack_cspprivate_hsms`)
16. Orchestration support for CSP Private HSM instances (`alibabacloudstack_cspprivate_hsm_instance`)
17. Orchestration support for CSP Private HSM clusters (`alibabacloudstack_cspprivate_hsm_group`)

## Removals

1. Data source for querying service lists under an environment (`environment_services_by_product`)

---

# 3.18.21

## New

1. Orchestration capability for Alibaba Cloud DNS forward domains (`alibabacloudstack_dns_forward_domain`)
2. Orchestration capability for Alibaba Cloud DNS line configurations (`alibabacloudstack_dns_line`)
3. Orchestration capability for Alibaba Cloud private DNS domains (`alibabacloudstack_dns_private_domain`)
4. Orchestration capability for DNS record configurations of private domains (`alibabacloudstack_dns_private_record`)
5. Orchestration capability for recursive ACL policies of private DNS domains (`alibabacloudstack_dns_recursor_acl`)
6. Orchestration capability for line configurations of private DNS domains (`alibabacloudstack_dns_private_line`)
7. Orchestration capability for Global Traffic Manager (GTM) instances (`alibabacloudstack_dns_gtm_instance`)
8. Orchestration capability for GTM address pools (`alibabacloudstack_dns_gtm_addresspool`)
9. Orchestration capability for GTM instance access strategies (`alibabacloudstack_dns_gtm_access_strategy`)
10. Orchestration capability for CPFS file system resources (`alibabacloudstack_cpfs_file_system`)
11. Orchestration capability for Prometheus v2 monitoring instances (`alibabacloudstack_prometheus_v2_instance`)
12. Orchestration capability for configuring alert notification recipients in Prometheus v2 (`alibabacloudstack_prometheus_v2_contact`)
13. Orchestration capability for notification groups in Prometheus v2 (`alibabacloudstack_prometheus_v2_notify_group`)
14. Orchestration capability for alert rules in Prometheus v2 (`alibabacloudstack_prometheus_v2_alert`)

## Removals

1. Deprecation of the query capability for ECS instance metering data (`alibabacloudstack_ascm_metering_query_ecs`)

---

# 3.18.20

## New

1.Query capability for API Gateway V2 instance types (`alibabacloudstack_api_gateway_v2_instance_types`)
2. Orchestration capability for API Gateway V2 instances (`alibabacloudstack_api_gateway_v2_instance`)
3. Orchestration capability for API Gateway V2 cascade instances (`alibabacloudstack_api_gateway_v2_cascade_instance`)
4. Orchestration capability for API Gateway V2 cascade links (`alibabacloudstack_api_gateway_v2_cascade_link`)
5. Import capability for API Gateway V2 Kubernetes clusters (`alibabacloudstack_api_gateway_v2_k8s_cluster`)
6. Orchestration capability for API Gateway V2 certificates (`alibabacloudstack_api_gateway_v2_certificate`)
7. Orchestration capability for API Gateway V2 consumers (`alibabacloudstack_api_gateway_v2_consumer`)
8. Orchestration capability for API Gateway V2 domains (`alibabacloudstack_api_gateway_v2_domain`)
9. Orchestration capability for API Gateway V2 MCP services (`alibabacloudstack_api_gateway_v2_mcpservice`)
10. Orchestration capability for API Gateway V2 route groups (`alibabacloudstack_api_gateway_v2_route_group`)
11. Orchestration capability for API Gateway V2 routes (`alibabacloudstack_api_gateway_v2_route`)
12. Orchestration capability for API Gateway V2 services (`alibabacloudstack_api_gateway_v2_service`)
13. Orchestration capability for API Gateway V2 service sources (`alibabacloudstack_api_gateway_v2_service_source`)
14. Orchestration capability for API Gateway V2 signatures (`alibabacloudstack_api_gateway_v2_signature`)
15. Orchestration capability for DataHub Kafka consumer groups (`alibabacloudstack_datahub_kafka_group`)
16. Orchestration capability for ApsaraDB for Lindorm instances (`alibabacloudstack_lindorm_instance`)
17. Query capability for ApsaraDB for Lindorm instance types (`alibabacloudstack_lindorm_instance_types`)
18. Orchestration capability for ApsaraDB for Lindorm LTS instances (`alibabacloudstack_lindorm_lts_instance`)
19. Orchestration capability for Message Queue for MQTT instances (`alibabacloudstack_mqtt_instance`)
20. Orchestration capability for Message Queue for MQTT topics (`alibabacloudstack_mqtt_topic`)
21. Orchestration capability for Message Queue for MQTT groups (`alibabacloudstack_mqtt_group`)
22. Orchestration capability for Universal DNS domains (`alibabacloudstack_universal_dns_domain`)
23. Orchestration capability for Universal DNS record configurations (`alibabacloudstack_universal_dns_record`)
24. Orchestration capability for Universal DNS resolution lines (`alibabacloudstack_universal_dns_line`)

---

# 3.18.19

## New

1. ACK template orchestration capability (`alibabacloudstack_ack_template`)
2. EDAS swimming lane orchestration capability (`alibabacloudstack_edas_swimming_lane`)
3. EDAS swimming lane group orchestration capability (`alibabacloudstack_edas_swimming_lane_group`)
4. Hologram cluster data source (`alibabacloudstack_hologram_clusters`)
5. Hologram instance orchestration capability (`alibabacloudstack_hologram_instance`)
6. Hologram instance backup policy orchestration capability (`alibabacloudstack_hologram_instance_backup_policy`)

---

# 3.18.18

## New

1. Query capability for OSS clusters
2. Configuration management capability for auto-scaling rules of EDAS K8s applications

## Fixes

1. Fixed the issue where creating TDE-enabled PolarDB for PostgreSQL versions caused errors.
2. Added default value handling for NIC type in security group rules (`security_group_rule`) to prevent potential failures.
3. Resolved improper exception handling in EDAS Kubernetes application scaling rules (`edas_k8s_application_scaling_rule`) with invalid parameter configurations.
4. Fixed the issue where the order of service IDs in SLB VServerGroup caused failure to reach the final state
5. Fixed the issue where KMS encryption could not be enabled for OSS buckets in disaster recovery mode
6. Fixed the issue of incorrect variable types when configuring log monitoring for SLB listeners

---

# 3.18.17

## New

1. Orchestration capability for CEN border router network instance connections (`alibabacloudstack_cen_transit_router_vbr_attachment`)
2. Orchestration capability for CEN Connect network instance connections (`alibabacloudstack_cen_transit_router_connect_attachment`)
3. CEN VBR health check capability (`alibabacloudstack_cen_vbr_health_check`)
4. CEN Connect network instance connections now support peer configuration (`alibabacloudstack_cen_connect_peer`)
5. Orchestration capability for CEN multicast domain members (`alibabacloudstack_cen_transit_router_multicast_domain_member`)
6. Added Connect support for CEN multicast domain sources (`alibabacloudstack_cen_transit_router_multicast_domain_source`)

---

# 3.18.16

## New

1. Polardb cluster instance orchestration capability (`alibabacloudstack_polardb_cluster_instance`)
2. Polardb cluster account orchestration capability (`alibabacloudstack_polardb_cluster_account`)
3. Polardb cluster database orchestration capability (`alibabacloudstack_polardb_cluster_database`)
4. Polardb cluster account permission configuration capability (`alibabacloudstack_polardb_cluster_account_database_binding`)
5. Polardb cluster proxy configuration capability (`alibabacloudstack_polardb_cluster_proxy`)
6. Polardb cluster backup policy configuration capability (`alibabacloudstack_polardb_cluster_backup_policy`)
7. Polardb cluster instance type query capability (`alibabacloudstack_polardb_cluster_instance_types`)
8. Polardb cluster proxy specification query capability (`alibabacloudstack_polardb_cluster_proxy_types`)

---

# 3.18.15

## Changes
1. Added support for dynamically retrieving available TLS cipher policy options in the environment for `alibabacloudstack_slb_listener`

## Fixes
1. Fixed multiple unit test cases
2. Fixed creation failure when OSS bucket under resource group is empty
3. Fixed inability to filter `alibabacloudstack_security_group_rules` by `nic_type`
4. Fixed ineffective AddressType configuration for `alibabacloudstack_slb_loadbalancer`
5. Fixed query failures for `alibabacloudstack_ons_instances` caused by API response data type changes
6. Fixed signature verification failures in KVStore instances caused by `clientToken` parameter issues
7. Fixed non-terminal state handling for `alibabacloudstack_dns_record` resources
8. Fixed data retrieval failures in `alibabacloudstack_cr_repos`
9. Fixed unstable `cluster_id` values causing state mismatches when creating `alibabacloudstack_nas_file_system`
10. Fixed `alibabacloudstack_ascm_user_group_role_binding` issues caused by ASAPI unavailability
11. **(Incompatible)** Fixed `alibabacloudstack_ascm_user_role_binding` issues caused by ASAPI unavailability.  Modified `role_ids` type to `Set[INT]`
12. Fixed PolarDB for MySQL TDE encryption configuration failure to retrieve KMS keys

---

# 3.18.14

## New

1. Added support for ACL functionality configuration in PolarDB  
2. Added authorization resources for service roles  

## Fixes

1. Fixed empty chip type display after PolarDB PG database creation  
2. Fixed issue where bound users couldn't be queried or used normally after PolarDB database user binding  
3. Fixed SSL enablement status check for MongoDB instances  
4. MaxCompute CU resource adaptation for version 3.18  
5. MaxCompute User resource adaptation for version 3.18  
6. MaxCompute Project resource adaptation for version 3.18  

---

# 3.18.13

## New

1. Added support for managing instances of Enterprise Cloud Network CEN (cen_instance)
2. Added support for CEN transit router route tables (cen_transit_router_route_table)
3. Added support for CEN transit router route entries (cen_transit_router_route_entry)
4. Added support for managing VPC-type transit router attachments in CEN (cen_transit_router_vpc_attachment)
5. Added support for associating CEN transit router route tables (cen_transit_router_route_table_association)
6. Added support for propagating routes in CEN transit router route tables (cen_transit_router_route_table_propagation)
7. Added support for CEN route maps (alibabacloudstack_cen_route_map)
8. Added support for CEN multicast domains (cen_transit_router_multicast_domain)
9. Added support for binding multicast switches in CEN (cen_transit_router_multicast_domain_association)
10. Added support for CEN multicast domain sources (cen_transit_router_multicast_domain_source)
11. Added support for querying Polardbx 2.0 instance specifications (instance_type)
12. Added support for managing Polardbx 2.0 instances (polardbx_instance)
13. Added support for managing Polardbx 2.0 read-only instances (polardbx_readonly_instance)
14. Added support for managing Polardbx 2.0 user accounts (polardbx_account)
15. Added support for configuring Polardbx 2.0 super accounts (including three-tier separation) (polardbx_super_account)
16. Added support for managing Polardbx 2.0 database tables (polardbx_database)
17. Added support for managing Polardbx 2.0 backups (polardbx_backup)
18. Added support for configuring Polardbx 2.0 backup policies (polardbx_backup_policy)
19. Added support for binding accounts and databases in Polardbx 2.0 (polardbx_account_database_binding)
20. Added support for configuring Polardbx 2.0 instance log engines (polardbx_log_engine)
21. Added support for configuring read/write splitting in Polardbx 2.0 (polardbx_read_write_splitting_config)

---

# 3.18.12

## New

1. Added MongoDB account management capability (`mongodb_account`)
2. Added MongoDB backup management capability (`mongodb_backup`)
3. Added network connection management capability for CS nodes in MongoDB sharded instances (`mongodb_shardinginstance_csnode_address`)
4. Added network connection management capability for Shard nodes in MongoDB sharded instances (`mongodb_shardinginstance_shardnode_address`)
5. Added network connection management capability for Mongos nodes in MongoDB sharded instances (`mongodb_shardinginstance_mongonode_address`)
6. Added DRDS private RDS instance management capability (`drds_rds_instance`)
7. Added DRDS private database management capability (`drds_rds_instance`)
8. Added DRDS account management capability (`drds_account`)
9. Added DRDS instance series query capability (`drds_instance_series`)
10. Added DRDS instance specifications query capability (`drds_instance_specifications`)
11. Added DRDS private read-only instance management capability (`readonly_instance`)
12. Added PolarDB backup management capability (`polardb_backup`)
13. Added PolarDB instance type specifications query capability (`polardb_instance_types`)
14. Added PolarDB read-only instance management capability (`polardb_readonly_instance`)
15. Added PolarDB database proxy (including read/write splitting) management capability (`polardb_proxy`)
16. Added RDS instance type specifications query capability (`rds_instance_types`)
17. Added RDS backup management capability (`rds_backup`)
18. Added RDS proxy management capability (`rds_backup`)
19. Added database connection address management capability for MongoDB replica instances
20. Added management capability for CS nodes in MongoDB sharded instances

## Changes

1. **(Incompatible)**: Added support for setting descriptions on nodes in MongoDB sharded instances. This field is now **mandatory in Terraform (TF)** and must be **unique within the same instance**.

---

# 3.18.11

## Fixes

1. Fixed the issue where `alibabacloudstack_log_alert` did not automatically create charts

## New

1. `alibabacloudstack_log_alert` now supports webhook configuration
2. **(Incompatible)** `alibabacloudstack_acm_configuration`

---

# 3.18.10

## New

1. Added VPN resources:
   - `vpn_pbr_route_entry` (Policy-Based Routing Table)
   - `ssl_vpnserver` (SSL Server)
   - `ssl_vpn_client_cert` (SSL Client Certificate)
2. Added ExpressConnect resources:
   - `bgp_group` (BGP Group)
   - `bgp_peer` (BGP Peer)
   - `vbr_ha` (Fast Failover Group)
   - `vbr_pconn_association` (Multi-Physical Connection)
   - `bgp_network` (BGP Network)
3. Added NAS resource `nas_lifecycle_policy` (Lifecycle Policy)

## Fixes

1. **(Incompatible)** Major structural changes in NAS resource availability zone query responses

## Deprecations

1. **(Incompatible)** Deprecated `protocols` query in NAS resources. Use the new `Zone` query instead

---

# 3.18.9

## New

1. Added `BandwidthPackage` resource for NatGateway
2. Added `AccessLog` resource for SLB
3. Added `vpc_ipv6_isps` resource (IPv6 CIDR block support) with multi-resource binding via `ipv6_cidr_blocks`
4. Added `VSwitchNetworkAclAttachment` resource for VPC
5. Added `HaVip` resource (High-Availability Virtual IP) for VPC

## Deprecations

1. Marked SLB Listener's `logs_download_attributes` as deprecated. Use `AccessLog` resource instead

---

# 3.18.8

## New

1. Added EBS resources:
   - `DiskReplicaPair` (Disk Async Replication)
   - `DiskReplicaGroup` (Consistency Replication Group)
2. Added ECS resources:
   - `SnapshotGroup` (Snapshot Consistency Group)
   - `DedicatedHostCluster` (Dedicated Host Cluster)
   - `Invocation` (Command Execution)
   - `DhcpOptionsSet` (DHCP Options Set)
3. Added `scaling_group_id` support for ESS `ScheduledTask`

## Removals

1. Removed `LaunchTemplate` functionality (unavailable in ASCM console)

---

# 3.18.7

## New

1. Added `flink_namespace` creation/query capabilities
2. Added `tag` configuration support for PolarDB instances
3. Added disk encryption support for CS Kubernetes clusters
4. Enabled EDAS K8sApp to bind existing SLB instances

## Fixes

1. Fixed PolarDB kernel parameter modification capability

## Deprecations
1. Marked all DataSource `output_file` attributes as deprecated (scheduled for removal in 3.19.0). Use `local_file` provider instead

---

# 3.18.6

## New

1. Added SLB binding update/delete and batch binding for `edas_k8s_application`
2. Added `host_aliases` support for `edas_k8s_application`

## Fixes
1. Fixed memory/CPU modification capability for `edas_k8s_application`
2. Fixed `ots_instance` creation failure
3. Fixed Elasticsearch instance creation/deletion capabilities

---

# 3.18.5

## New

1. Added `alikafka_instance` creation/query capabilities
2. Implemented SSL enable/disable for Redis
3. Added classic network `address` specification for SLB
4. Added `tags` support for `oss_bucket`

## Changes

1. Changed primary key of `alibabacloudstack_ascm_user_group_resource_set_binding` from `resourceSetId` to `resourceSetId:userGroupId:ascmRoleId` (recreation required on apply)
2. Deprecated `alibabacloudstack_ascm_user_group_role_binding` (functionality merged into `alibabacloudstack_ascm_user_group.role_ids`)
3. Deprecated `alibabacloudstack_ascm_user_role_binding` (functionality merged into `alibabacloudstack_ascm_user.role_ids`)

## Fixes

1. Fixed TDE activation failure for PolarDB PostgreSQL engines
2. Fixed OSS bucket configuration via environment variables
3. Fixed TDE activation errors for non-MySQL PolarDB engines
4. Fixed PolarDB account creation readiness issues
5. Fixed PolarDB instance state issues when TDE is disabled
6. Fixed node scaling in CS cluster node pools

---

# 3.18.4

## New

1. Implemented exact matching for organizational resource set filtering
2. Added PolarDB resources:
   - `polardb_instance`
   - `polardb_database`
   - `polardb_account`
   - `polardb_backup_policy`
   - `polardb_dbconnection`
   - `polardb_zone`

## Fixes

1. Enhanced `edas_k8s_service` with new read API and documentation
2. Adjusted `cr_repo` name length to 64 characters (UI alignment)
3. Fixed CR-EE resource queries in popgw mode
4. Added `cree_repo_id` parameter for `edas_k8s_app`
5. Fixed PolarDB TDE+SSL coexistence issue
6. Resolved `edas_k8s_cluster` ForceNew on reapply
7. Fixed terminal state issues for EDAS resources

---

# 3.18.3

## New

1. Added PVC/local mount and configuration support for `edas_k8s_app`
2. New resources:
   - `edas_k8s_service`
   - `edas_namespace`

---

# 3.18.2

## New

1. Added management support for:
   - `alibabacloudstack_bastionhost_instance` (Bastion Host)
   - `alibabacloudstack_waf_instance` (Web Application Firewall)
   - `alibabacloudstack_vpn_gateway` (VPN Gateway)

## Fixes

1. Fixed `vpn_gateway` creation failure

---

# 3.18.1

## New

1. Added disk encryption methods

## Fixes
1. Fixed system disk tag loss during ECS image replacement
2. Fixed default disk encryption tag issues
3. Fixed encrypted snapshot disk creation
4. Resolved SLS Alarm `mute_util` validation
5. Fixed popgw mode issues for DataHub resources

---

# 3.18.0

> Branch: 3.16.2

## Fixes

1. Modified alikafka popgw domain format for 318x compatibility **(apsarastack 3.16.2 incompatible)**

## Removals

1. Removed `domain` and `force_use_asapi` ASAPI configurations