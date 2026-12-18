# 3.18.39

## 修复

1. 修复资源创建成功后无法进入最终状态的问题：创建后的读取重试此前只在接口返回错误时才继续重试，若资源的读取实现按本 provider 的通用写法把"查不到"处理为清空资源 ID 并返回成功，重试循环会立刻跳出，Terraform 随即报 `Root resource was present, but now absent`——资源已在云上创建，却没有写入状态。现在这种情况同样沿用既有的重试节奏（最多 5 次、每次间隔 5 秒）继续读取；重试耗尽后 ID 仍为空时，先尽力触发一次删除（删除本身的结果不影响该报错）再报错 `read resource after create returned empty id`，不再留下未纳管资源。该调整作用于所有使用 provider 通用创建包装的资源
2. 修复新建 `alibabacloudstack_ecs_disk` 后首次 `terraform plan` 报 `Root resource was present, but now absent` 或出现一次性差异的问题：云盘进入 `Available` 后列表查询接口的缓存可能仍未同步完毕，紧随其后的读取因此被判定为 NotFound。现在创建流程在等到云盘可用之后固定再等 15 秒才返回，`alibabacloudstack_ecs_disk` 的创建耗时会相应增加 15 秒
3. 修复新建 `alibabacloudstack_ecs_image` 后镜像查询接口缓存滞后的问题：`CreateImage` 返回后 `DescribeImages` 可能暂时查不到该镜像。现在进入 `Creating` → `Available` 状态等待之前，会先在 create 超时范围内轮询镜像是否可查询，NotFound 时每 10 秒重试一次

## 变更

1. `alibabacloudstack_ecs_image` 的创建请求阶段改为遵循 `timeouts { create = ... }` 声明：此前该阶段写死 30 分钟，自定义 create 超时在此阶段不生效；默认值仍为 30 分钟，但现在调整该超时会同时影响创建请求重试、新增的镜像可查询轮询以及后续的状态等待三个阶段

---

# 3.18.38

## 新增

1. AI Studio 镜像集合的编排能力（`alibabacloudstack_aistudio_image`）
2. AI Studio 镜像版本的编排能力（`alibabacloudstack_aistudio_image_version`）
3. AI Studio 代码仓库的编排能力（`alibabacloudstack_aistudio_code_repo`）
4. AI Studio 数据集的编排能力（`alibabacloudstack_aistudio_dataset`）
5. AI Studio 镜像集合的查询能力（`alibabacloudstack_aistudio_images`）
6. AI Studio 代码仓库的查询能力（`alibabacloudstack_aistudio_code_repos`）
7. AI Studio 数据集的查询能力（`alibabacloudstack_aistudio_datasets`）
8. `alibabacloudstack_ecs_instance` 支持系统盘 KMS 加密：新增 `system_disk_encrypted`、`system_disk_kms_key_id`、`system_disk_encrypt_algorithm`（可选 `aes-256` / `sm4-128`，默认 `aes-256`）三个创建参数，均为 ForceNew。开启加密时必须指定 `system_disk_kms_key_id`，否则在调用接口前即报错。变更 `system_disk_size` 会更换系统盘，此时加密参数一并下发，加密状态不会丢失；读取时算法取自云盘的 `acs:ecs:encryptAlgorithm` 标签，因此导入的实例可保留其真实算法
9. `alibabacloudstack_polardb_dbinstance` 支持白名单分组管理：新增 `security_groups`，每项由 `group_name` 与 `security_ips` 组成，白名单分组按配置全量对齐（配置中缺失的分组会被删除，新增的分组会被创建）。`group_name` 仅允许字母、数字与下划线且不能为空；列表必须包含 `default` 分组，且每个分组至少含一个地址，否则在 apply 之前即被拒绝

## 修复

1. 修复 `alibabacloudstack_kvstore_instance` 创建多可用区云原生实例时副本数下发错误的问题：此前 `replica_count` 被直接作为 `ReplicaCount` 下发，现改为 `ReplicaCount=0` 并通过 `SlaveReplicaCount` 传递副本数，与该场景下接口的实际要求一致
2. 修复 `alibabacloudstack_polardb_dbinstance` 删除失败时错误信息中记录的接口名称有误（原记录为 `DeleteAccount`）的问题，便于按报错定位实际调用

## 变更

1. `alibabacloudstack_polardb_dbinstance` 的 `security_ips` 读取回填方式调整：该字段写入时始终作用于 `default` 白名单分组（与此前一致），但读取时由原先汇总所有非隐藏分组的 IP 改为仅回填 `default` 分组的 IP。因此仅当实例上还存在其他非 `default` 白名单分组时，升级到本版本后首次 `terraform plan` 可能出现一次性差异；只使用 `default` 分组的实例不受影响。该字段与 `security_groups` 互斥，两者只能配置其一

## 废弃

1. 废弃 `alibabacloudstack_polardb_dbinstance` 的 `security_ips` 字段，请改用 `security_groups`；该字段计划于 3.21.0 版本移除

---

# 3.18.37

## 新增

1. `alibabacloudstack_kvstore_instance` 云原生部署模式的编排能力：新增 `deploy_mode`（`CloudNative`/`Standard`）、`shard_count`（分片数）、`replica_count`（每分片副本数）、`link_mode`（`proxy`/`direct`）、`rw_split`（`open`/`close`）五个创建参数，均为 ForceNew，创建时下发对应接口参数，可据此创建 Redis 7.0 云原生实例
2. `alibabacloudstack_ascm_ram_role` 新增导出属性 `code`、`active`、`default`、`enable`、`is_locked`、`locked`、`owner_organization_id`、`owner_organization_name`、`role_type`、`ar_id`、`ram_role`、`privileges`（含 `privileges[].privilege_structures[].privilege_groups[]` 三级结构），读取角色时优先调用 GetRole 接口回填这些属性
3. `alibabacloudstack_ascm_custom_role` 新增导出属性 `code`、`active`、`default`、`enable`、`is_locked`、`locked`、`owner_organization_id`、`owner_organization_name`、`role_type`、`ar_id`、`ram_role`、`privilege_details`，同样优先通过 GetRole 接口回填
4. `alibabacloudstack_ascm_custom_role` 支持修改 `role_name` 与 `description`：此前 Update 为空实现，改名与改描述提交后不生效
5. `alibabacloudstack_ascm_ram_roles`（含别名 `alibabacloudstack_ascm_roles`）数据源的每条角色记录新增 `owner_organization_name`、`is_locked`、`locked`、`ar_id`、`privileges` 属性
6. 上述 ascm 角色新增属性依赖 GetRole 接口：在 GetRole 尚未注册的旧环境（v3.16.x、v3.18.0~3.18.3）读取会自动回退到 ListRoles，此时 `is_locked`、`locked`、`owner_organization_name`、`ar_id`、`privileges`/`privilege_details` 保持空值，其余属性照常回填；GetRole 阶段只有在返回 `ascm.auth.EntityNotExist.Role` 时才判定角色已被删除，其他错误（含接口未注册）一律继续回退 ListRoles 读取，不会误清空 state

## 修复

1. 修复 `alibabacloudstack_ascm_custom_role` 创建时被误报 `role alreadyExist` 而中止的问题：此前创建前的角色存在性查询只要返回错误（包括角色不存在时的 `ErrorRoleNotFound` 响应与接口异常）就一律按"角色已存在"处理，现仅在确认角色确实已存在时才报冲突，其余错误按原始原因返回
2. 修复 `alibabacloudstack_ascm_ram_role` 改名后资源 ID 非法的问题：Update 阶段用 `%s` 格式化整型的 `role_id`，ID 被写成 `名称:%!s(int=123)` 并导致后续读取与导入失败，现改用 `%d`
3. 修复 `alibabacloudstack_vpc_vswitch` 删除交换机遇到 `InternalError` 时直接失败的问题：`InternalError` 现与 `DependencyViolation`、`TaskConflict` 一样纳入删除重试
4. 修复删除 `alibabacloudstack_kvstore_instance` 后立即销毁所属 VPC/交换机时报"资源仍被占用"的问题：实例删除流程在状态消失后额外等待 30 秒以等待后端异步清理完成（删除耗时相应增加）
5. 修复云原生 `alibabacloudstack_kvstore_instance` 的 `instance_class` 持续出现 diff 的问题：`deploy_mode` 为 `CloudNative` 时读取阶段保留配置中的规格写法，不再被服务端返回的另一种写法覆盖

## 变更

1. `alibabacloudstack_ascm_custom_role` 更新时显式拒绝变更 `organization_visibility`、`role_range`、`privileges`（此前这些变更被静默忽略但 apply 仍报成功），需要调整这些字段时须重建资源
2. `alibabacloudstack_ascm_ram_roles`（含别名 `alibabacloudstack_ascm_roles`）数据源的角色详情富化不再限定 `ROLETYPE_RAMROLEAUTHORIZATION` 类型，改为对列表中的每个角色调用 GetRole，角色数量较多时 ListRoles 之后的接口调用量会明显增加；GetRole 不可用时静默跳过富化
3. Provider 请求失败类错误的错误码由 `Reuqest Failed` 修正为 `Request Failed`，若脚本按原拼写匹配错误码需同步调整

---

# 3.18.36

## 新增

1. KMS 密钥与别名类编排能力支持走 POP 网关：`alibabacloudstack_kms_key`、`alibabacloudstack_kms_alias` 及 `alibabacloudstack_kms_keys`、`alibabacloudstack_kms_aliases` 数据源会先探测节点的 KMS POP 网关（`kms-pop.{domain}`，强制 HTTPS），可用时改由 POP 网关调用；未部署 POP 网关的节点自动回落原 KMS 数据网关，行为与上一版本一致。加密/解密与凭据类接口（`alibabacloudstack_kms_ciphertext`、`alibabacloudstack_kms_secret` 及 `alibabacloudstack_kms_ciphertexts`、`alibabacloudstack_kms_secrets`）在网关注册表中未开放，始终走 KMS 数据网关
2. SLS 端点自动解析能力：配置 `popgw_domain` 后，`alibabacloudstack_log_project`、`alibabacloudstack_log_store`、`alibabacloudstack_log_store_index`、`alibabacloudstack_log_clusters` 的控制面端点通过 ListClusters POP API 自动解析，数据面端点按 project 逐个解析，不再必须手工配置 `sls_openapi_endpoint`
3. `alibabacloudstack_maxcompute_project` 支持 `encryption`、`encrypt_algorithm`（`SM4`/`RC4`/`AES256`/`AESCTR`）、`encryption_key` 字段：创建后通过 UpdateOdpsProjectPropertiesForAscm 下发项目加密配置，支持修改与回读；回读时自动剥离服务端返回的 `KeyId:AliUid` 后缀，仅保留密钥 ID。注意 Provider 固定下发启用标记，加密一旦开启，无法通过 `encryption` 关闭
4. `alibabacloudstack_log_project` 创建时未指定 `cluster_name` 的自动选择能力：当前地域仅有一个 SLS 集群时自动选用该集群；存在多个集群时报错并列出可选集群名与可用区，提示显式指定
5. provider `endpoints` 块新增 `kmsdata` 字段用于指定 KMS 数据网关（旧路径）地址；schema 中已声明但此前未生效的 `kms_endpoint` 现已生效，同样指向 KMS 数据网关，两者同时配置时以 `endpoints.kmsdata` 为准（该兼容逻辑将在 3.21.0 移除）

## 修复

1. 修复 `alibabacloudstack_db_backup_policy` 更新时报 `InvalidParameters.Malformed` 的问题：专有云 RDS 不支持 `BackupPolicyMode` 参数，现改为单次 ModifyBackupPolicy 请求下发全部变更属性（此前按数据备份/日志备份策略拆分为两次请求）
2. 修复 `alibabacloudstack_db_backup_policy` 持续出现 diff 的问题：日志备份未开启（`enable_backup_log` 未配置或为 `false`）时，`log_backup_retention_period`、`local_log_retention_hours`、`local_log_retention_space`、`high_space_usage_protection`、`archive_backup_retention_period`、`archive_backup_keep_count`、`archive_backup_keep_policy` 的差异一律被抑制；除 `archive_backup_retention_period` 外，这些字段在配置中缺省时同样不再产生差异
3. 修复 `alibabacloudstack_edas_k8s_application` 从配置中移除 `intranet_slb_id`/`internet_slb_id` 或对应端口列表后 SLB 解绑失败的问题：现使用绑定关系中实际的 SLB ID 与名称发起解绑，并在 plan 阶段同步清空对应状态字段
4. 修复 EDAS K8s 集群接口在后端把 `Code` 以字符串返回时被误判为调用失败的问题（影响 `alibabacloudstack_edas_k8s_clusters` 数据源读取与 K8s 应用集群校验）
5. 修复 `alibabacloudstack_api_gateway_v2_cascade_links` 指定 `ids` 过滤时未按请求的 ID 精确筛选、返回多余级联关联的问题
6. 修复 `alibabacloudstack_ecs_commands` 的 `name`、`type` 过滤条件不生效的问题（现追加客户端精确匹配），并修复响应缺失 `ParameterNames` 时 Read 触发 panic
7. 修复 `alibabacloudstack_disks`（`alibabacloudstack_ecs_disks`）在磁盘响应缺失 `Disks`、`Tags` 等节点或字段类型不符时 Read 触发 panic，缺失字段现按空值处理
8. 修复 `alibabacloudstack_rds_instance_types` 因个别规格记录的 `cpu`、`memory`、`connections`、`storageMin`、`storageMax` 无法转换为整数而导致整个数据源读取失败，现按 0 处理
9. 修复 `alibabacloudstack_drds_rds_instance` 的 `db_instance_storage` 未正确写入状态（服务端返回 JSON 数字类型），以及创建失败时因 `Message` 类型断言触发 panic
10. 修复 `alibabacloudstack_polardbx_database` 创建失败时因响应 `Message` 非字符串触发 panic，现透出原始错误内容
11. 修复 `alibabacloudstack_vpc_vpc` 删除等待未把 `Available` 列为删除期间的合法中间态，导致删除请求发出后 VPC 短暂仍返回 `Available` 时被判定为意外状态、删除直接报错的问题
12. 修复 KMS 调用链的两处稳定性问题：`NewTeaSDkClient` 在客户端 Headers 未初始化时 panic；`DoTeaRequest` 未解析 `SDKError.Data`，ROA/RPC 请求失败时丢失服务端错误详情
13. 修复 `alibabacloudstack_log_project` 走旧版 ASAPI 兜底路径时 `ClusterName` 被写入错误的参数位置、导致指定集群不生效的问题

## 变更

1. `alibabacloudstack_db_backup_policy` 的 `high_space_usage_protection` 不再默认下发 `Enable`，改为可选并由服务端返回值回填
2. **（不兼容）** provider 中 `endpoints { kms }` 的含义由 KMS 数据网关变更为 KMS POP 网关，KMS 数据网关地址改由新增的 `endpoints { kmsdata }`（或已恢复生效的废弃字段 `kms_endpoint`）指定。只填 `endpoints.kms` 而不给数据网关地址时，加密与凭据类调用会静默改用按 `popgw_domain` 推导的地址、与密钥类调用落在两个不同网关上，因此这种配置现在会在 provider 初始化阶段直接报错，提示补写 `endpoints.kmsdata` 或移除该项。存量仅配置 `endpoints { kms }` 的环境升级后需补配 `endpoints { kmsdata }`；只配置数据网关一侧仍然允许，仅输出告警；两者都不配置时地址仍由 `popgw_domain` 自动推导，无需改动
3. 经由 KMS POP 网关发出的请求统一强制 HTTPS，且不再下发 `Department`、`OrganizationId`、`ResourceGroup`、`ClientToken` 参数；走数据网关的 KMS 请求保持原有形态
4. `alibabacloudstack_express_connect_virtual_border_router` 的 `physical_connection_id` 增加非空校验，传入空值时在 plan 阶段即报错
5. `alibabacloudstack_edas_k8s_application` 更新时显式拒绝变更 `namespace`（此前该变更被静默忽略）

---

# 3.18.35

## 新增

1. Lindorm 实例引擎连接信息的编排与查询能力（`alibabacloudstack_lindorm_connection`）：按 `instance_id` 与 `engine_type` 读取 `engine_username`、`engine_password`、`net_info_list`（连接地址、端口、网络类型），并支持通过 `classic_network` 字段开通或关闭该引擎的公网访问
2. `alibabacloudstack_ack_cluster` 支持 `master_data_disks` 字段，为 master 节点配置数据盘的 `size`、`category`、`encrypted`、`kms_key_id`、`auto_snapshot_policy_id`、`performance_level`、`auto_format`、`file_system`、`mount_target`（集群创建后不可修改）
3. `alibabacloudstack_ack_cluster` 支持 `work_image_id`、`work_image_type` 字段，用于指定并回读 worker 节点实际使用的自定义镜像 ID 与镜像类型（集群创建后不可修改）
4. `alibabacloudstack_polardb_cluster_instance` 支持 `db_minor_version`（内核小版本）、`imci_num`（IMCI 列存只读节点数）、`orca`（`ON`/`OFF`）、`ip_version_selected_type`（`IPv4`/`IPv6`/`IPv4AndIPv6`）字段（均为创建后不可修改）

## 修复

1. 修复 `alibabacloudstack_ack_cluster` 在 DescribeClusterMasterNodes 返回空数组时读取 master 节点镜像 ID 触发 panic 的问题
2. 修复 `alibabacloudstack_ack_cluster` worker 节点镜像参数的下发与回退逻辑：`work_image_id`/`work_image_type` 优先生效，未指定时回退 `image_id`/`image_type`，两者均未填写时不再向后端下发镜像参数（此前无条件下发默认 `image_type`，会覆盖后端默认的镜像选择）
3. 修复 `alibabacloudstack_ack_cluster` 通过 `num_of_nodes` 缩容时待删除节点数可能超出实际节点列表、导致切片越界报错的问题：现按实际可删除节点数截断，且无可删除节点时不再发起 RemoveClusterNodes 请求
4. 修复 `alibabacloudstack_ack_cluster` / `alibabacloudstack_cs_kubernetes_node_pool` 删除流程未等待集群状态迁移的问题：集群 Delete 的中间态补充 `removing`；节点池删除全部节点后等待集群从 `removing`/`scaling` 回到 `running`/`active` 再删除节点池，避免集群处于 `removing` 时 DeleteClusterNodepool 被拒绝
5. 修复 `alibabacloudstack_flink_namespace` 在后端响应缺失 `Name`/`GuaranteeQuota`/`CpuBrand`/`Uid` 字段时因直接类型断言导致 Read panic 的问题（现逐字段判空后回填）
6. 修复 `alibabacloudstack_edas_instance_cluster_attachment` 创建仅固定等待 30 秒、实例尚未完成挂载即返回的问题：现对 InstallAgent 的瞬态错误（如 503）自动重试（最长 3 分钟），并轮询集群成员列表直到全部实例挂载完成（最长 10 分钟）
7. 修复 `alibabacloudstack_polardb_dbinstance` 创建时 VSwitch 查询失败被静默忽略（直接返回 nil）、导致带错误参数继续创建的问题，现透出真实错误
8. 修正 `alibabacloudstack_polardb_dbinstance` 加密参数组合校验的误导性报错：`tde_status` 为 `true` 但 `encryption_key` 为空、或 `encryption_key` 已填写但 `tde_status` 为 `false` 时，现明确提示应如何调整参数

## 变更

1. 清理 `alibabacloudstack_ack_cluster` 中从未实际生效的 diff 抑制配置：`master_disk_size`、`master_disk_category`、`master_vswitch_ids`、`pod_cidr`、`service_cidr`、`node_cidr_mask`、`password`、`enable_ssh`、`slb_internet_enabled` 不再挂载抑制函数（该抑制函数读取的 `force_update` 字段本就未在资源 schema 中定义，抑制从未生效）。上述字段的变更行为不变，仍会正常出现在 `terraform plan` 中并触发更新
2. `alibabacloudstack_ack_cluster` 的 Read 不再将节点池返回的镜像 ID 写入 `image_id`，改为写入 `work_image_id`（`image_id` 仅保留用户配置值）
3. `alibabacloudstack_ack_cluster` 将 `password`、`kms_encrypted_password`、`kms_encryption_context`、`master_data_disks`、`work_image_id`、`work_image_type` 明确为不可更新字段，变更这些字段将直接报错提示不支持更新；同时 `platform` 移出该名单（该字段已废弃，其变更统一被忽略）
4. `alibabacloudstack_flink_namespace` 的 `cpu_type` 取值由仅 `Intel` 扩展为 `Intel`、`AMD`、`ARM`、`Hygon`
5. `alibabacloudstack_polardb_cluster_instance` 的 `storage_type` 回读不再强制转换为大写，按后端返回值原样回填
6. `alibabacloudstack_polardb_cluster_instance` 移除只读属性 `proxy_cpu_cores`，模板中对该属性的引用需一并删除

## 废弃

1. 废弃 `alibabacloudstack_ack_cluster` 的 `platform` 字段：对该字段的修改将被忽略，计划于 3.21.0 变为只读（Computed），后续版本移除

---

# 3.18.34

## 新增

1. Redis（KVStore）实例多可用区（双可用区）部署的编排能力：`alibabacloudstack_kvstore_instance` 支持 `secondary_zone_id` 字段，指定后创建多可用区实例（变更该字段将强制重建资源）

## 修复

1. 修复 `alibabacloudstack_db_backup_policy` 在 LogBackupPolicy 模式下的 ModifyBackupPolicy 请求未携带 `backup_retention_period` 参数、导致日志备份策略更新不自洽的问题（现与 DataBackupPolicy 请求形态对齐）
2. 修复 `alibabacloudstack_db_backup_policy` 创建时重复下发 ModifyBackupPolicy 请求的问题：此前 Create 直接调用更新，与 setResourceFunc 自动链式触发的更新叠加，每次创建重复发送 4 个请求；现 Create 仅认领实例 ID，策略由链式更新统一下发，请求数减半为 2 个（Data + Log）
3. 修复 `alibabacloudstack_kvstore_instance` 偶发创建失败：实例创建初期的瞬态 `Forbidden.RAM` 错误现自动重试（最多 5 次、间隔 10 秒）；`INTERRUPTED` 状态现视为创建中的瞬态状态继续等待，不再判定为失败
4. 修复 `alibabacloudstack_kvstore_zones` 数据源在后端以逗号分隔返回多可用区 ID 时无法识别多可用区条目、导致 `multi` 过滤条件与 `multi_zone_ids` 输出不准确的问题
5. 修复 ECS 按 ID 查询镜像被固定限定为仅查自有镜像（ImageOwnerAlias=self）、引用非自有镜像（如系统镜像、共享镜像）时报镜像不存在的问题，影响 `alibabacloudstack_ecs_image`、`alibabacloudstack_image_import` 等资源

## 变更

1. 文档全面补齐：为全部资源的中英文文档补充 Import 与 Timeouts 章节，统一中文 Import/Timeouts 标题写法，修正部分文档 frontmatter YAML 缩进，清理误放在数据源目录下的资源文档，并补充缺失的 `alibabacloudstack_cen_transit_router_multicast_domain_members` 数据源文档

---

# 3.18.33

## 新增

1. PolarDB 集群版备份的编排能力（`alibabacloudstack_polardb_cluster_backup`）
2. PolarDB 集群版备份列表的查询能力（`alibabacloudstack_polardb_cluster_backups`）
3. ASCM 自定义角色对应 RAM 角色 ARN 的查询能力（`alibabacloudstack_account_ascm_custom_role_arn`）
4. Lindorm 实例多可用区（双可用区）部署的编排能力：`alibabacloudstack_lindorm_instance` 支持 `standby_zone_id`/`standby_vswitch_id` 字段（需成对指定），并新增 `core_spec` 字段与 `topology_type`、`arch_version` 只读属性
5. `alibabacloudstack_lindorm_instances` 数据源新增 `topology_type`、`arch_version`、`standby_zone_id`、`arbiter_zone_id`、`standby_vswitch_id`、`arbiter_vswitch_id` 输出属性
6. `alibabacloudstack_elasticsearch_instances` 数据源 `instances` 新增 `vpc_id` 输出属性

## 修复

1. 修复 `alibabacloudstack_cen_transit_router_route_entry` 创建时 `transit_router_route_entry_next_hop_id` 被错误赋给 `Description` 请求参数、导致 Attachment 类型路由条目创建报 MissingParam 失败的问题
2. 修复 `alibabacloudstack_cen_transit_router_vbr_attachment` / `alibabacloudstack_cen_transit_router_vpc_attachment` 的多个问题：创建请求缺少 `TransitRouterId` 参数；创建失败时重试循环吞掉真实错误；Read 在 attachment 未就绪时直接报错（现按 ID 精确查询、未命中即移出 state）；变配后不等待回到 Attached；删除等待超时消息不透出真实状态。两资源同时新增 `timeouts` 块（Create 10m / Update 5m / Delete 15m），Delete 默认超时放宽到 15 分钟并补充文档 Timeouts 段
3. 修复 `alibabacloudstack_vpc_vswitch` 的 `is_cgw` 属性从不回读的问题（现通过原始响应回读；补充查询失败时保留 state 既有值，不中断 Read）
4. 修复 `alibabacloudstack_vpc_vpc` / `alibabacloudstack_vpc_vswitch` 删除时无差别重试拖慢销毁并掩盖真实错误的问题：现仅对依赖冲突（DependencyViolation）、操作过频（TaskConflict）及服务端瞬态错误重试，其余错误立即失败
5. 修复 `alibabacloudstack_oss_bucket` 以 ASCM 自定义角色凭证创建时 bucket 不归属指定资源集的问题：创建请求即携带 provider 托管的 `ascm:tag/rg` 资源集标签，后续标签写入自动保留该标签；`tags` 字段中显式设置 `ascm:tag/rg` 将在 plan 阶段报错
6. 修复 `alibabacloudstack_kms_key` 创建后移入资源集（ReBindResourceGroup）失败时错误被吞、密钥泄漏残留的问题：现透出失败错误并自动对已创建的密钥计划删除
7. 修复实例新建初期手动备份被平台初始自动备份任务拒绝（BackupJobExists）导致创建直接失败的问题，涉及 `alibabacloudstack_rds_backup`、`alibabacloudstack_polardb_backup`、`alibabacloudstack_polardbx_backup`：现均在 Create 超时窗口内自动重试；`alibabacloudstack_polardbx_backup` 的“已有备份任务进行中”前置检查同步改为可重试。另修复 `alibabacloudstack_rds_backup` Read 在备份列表为空时 `Backup[0]` 越界 panic
8. 修复 `alibabacloudstack_polardb_readwrite_splitting_connection` Update/Delete 直接使用用户填写的 `connection_id` 作为 DBProxyEndpointId、与后端真实 endpoint ID 不一致时操作失败的问题：未填写时自动从后端解析真实 ID；Delete 等待语义由“等 Running”修正为“等代理 endpoint 消失”
9. 修复 `alibabacloudstack_polardb_cluster_proxy_types` 数据源在新版 ASCM 下查不到规格、以及 `polar.o.maxscale.x2` 代系规格 `core_count` 解析失败导致整体报错的问题：resourceType 先按 `polardb-proxy` 查询、失败回退 `POLARDB`，`core_count` 从 proxyClassLabel 数字前缀解析，无法解析的条目跳过并告警
10. 修复 `alibabacloudstack_lindorm_instances` 数据源字段映射错误：`engine_type` 原声明为整型但实际接收字符串（恒为零值），现改为字符串并将多可用区实例的 `lindorm_dual_zone` 归一化为 `lindorm`；同时修复环境无实例时响应缺 `InstanceList` 导致 Read panic
11. 修复 `alibabacloudstack_lindorm_instance_types` 数据源 `engine_type` 过滤条件声明后实际不生效的问题，并支持 `store` 取值（返回可供 `alibabacloudstack_lindorm_instance` 的 `core_spec` 使用的规格）
12. 修复 `alibabacloudstack_lindorm_instance` / `alibabacloudstack_lindorm_lts_instance` 的多个问题：Read 对缺失的 `EngineList`/`DeletionProtection` 直接类型断言导致 panic；创建时配置的 `deletion_protection` 被丢弃（创建接口不支持该参数，现创建后补设且仅显式开启时下发）；磁盘参数与 CreateLindormInstance 契约不符（LV 走 CoreDiskSize、HDD/SSD 走 LocalDiskSize/LocalDiskNum，InstanceStorage 统一带 G 单位下发）；删除不等待实例真正释放、导致紧随其后的 VSwitch/VPC 删除报 DependencyViolation；变配遇 Instance.IsUpdating 不重试
13. 修复 `alibabacloudstack_slb_listener` 创建后立即读取因列表接口缓存未同步偶发 NotFound、触发 inconsistent-result-after-apply 报错的问题（创建后等待缓存同步）
14. 修复 `alibabacloudstack_slb_servercertificate` 创建的多个问题：UploadServerCertificate 返回空证书 ID 时不再继续（原会 panic/产生错误 ID）；创建后等待证书 Available 并等待缓存同步；WaitForSlbServerCertificate 忙等循环与超时错误信息修正
15. 修复 `alibabacloudstack_hologram_instance` Read 不回填 `instance_id` 属性的问题
16. 修复 `alibabacloudstack_mongodb_sharding_instance_cs_node_address` / `..._mongos_node_address` / `..._shard_node_address` 在 `node_id` 引用上游资源输出（plan 阶段值未知）时前缀校验取到零值、导致 plan 必然失败的问题：现仅在 `node_id` 值已知时执行校验
17. 修复 `alibabacloudstack_gpdb_instance_types` 数据源字段映射错误：`memory` 误用 CPU 解析函数、`engine_version` 误取 engineVersionLabel（现取 engineVersion），并回填 schema 已声明但从未赋值的 `engine` 属性
18. 修复 `alibabacloudstack_elasticsearch_instances` 数据源在 ListInstance 响应缺失 `dataNode`/`haveKibana`/`masterConfiguration`/`networkConfig` 等字段时直接类型断言导致 Read panic 的问题
19. 修复 `alibabacloudstack_log_project` 创建重试超时后未检查错误、Terraform 误认为创建成功而后续 Read 找不到资源的问题
20. 修复 provider 幂等 Token 机制导致的偶发创建失败：ClientToken 原在重试循环外只生成一次且同秒内可能碰撞，现每次重试重新生成（UUID v7、超长 action 名截断）；`Forbidden`、`IdempotentParameterMismatch`、`InvalidTimeStamp.Expired` 纳入可重试错误（注：权限确实缺失的场景会在重试预算耗尽后才报错，失败耗时较此前变长）

## 变更

1. **（不兼容）** `alibabacloudstack_lindorm_instance` 的 `local_disk_size` 字段类型由字符串改为整数，并新增 100–5000（GiB）取值校验；存量配置中带单位或非数字的写法需改为纯数字
2. `alibabacloudstack_lindorm_instance` 的 `deletion_protection` 字段由 Optional+Computed 改为 Optional+默认 `false`：未显式配置时不再采用后端返回值，创建时显式开启才会下发
3. `alibabacloudstack_polardb_readwrite_splitting_connection` 的 `connection_id` 字段由 Required+ForceNew 放宽为 Optional+Computed：不填时由 provider 自动解析后端真实 endpoint ID（该字段同时被标记废弃，见「废弃」）
4. 全 provider 超时机制标准化：约 50 个资源补充 `timeouts` 块声明（此前代码使用超时值但用户无法自定义，现可通过 `timeouts` 块覆盖，新声明默认 20 分钟）；修正多处 CRUD 等待用错超时常量（如 Update/Delete 等待误用 Create 超时）；部分资源默认超时调整为标准档位，例如 `alibabacloudstack_adb_dbcluster` Create/Delete 50→60 分钟、Update 72→60 分钟，`alibabacloudstack_alikafka_instance` Update 120→60 分钟，`alibabacloudstack_bastionhost_instance` Create 40→45 分钟，`alibabacloudstack_ecs_dedicatedhost` Create/Update 11→15 分钟，`alibabacloudstack_polardb_cluster_instance` Update/Delete 40→45 分钟，`alibabacloudstack_polardb_proxy` 与 `alibabacloudstack_rds_db_proxy` Create/Update 40→45 分钟，`alibabacloudstack_polardbx_backup` Create 60→20 分钟，`alibabacloudstack_expressconnect_virtualborderrouter` Update 2→5 分钟并新增 Delete 20 分钟，`alibabacloudstack_lindorm_instance` / `alibabacloudstack_lindorm_lts_instance` 新增 Create 60 / Update 20 / Delete 40 分钟
5. **（不兼容）** 移除 23 条代码中从未引用的死超时声明（如 `alibabacloudstack_alikafka_topic` 整个 `timeouts` 块、`alibabacloudstack_bastionhost_instance` 的 Update/Delete、`alibabacloudstack_ecs_dedicatedhost` 的 Delete、`alibabacloudstack_cpfs_filesystem`、`alibabacloudstack_csb_project`、`alibabacloudstack_maxcompute_project`、`alibabacloudstack_rds_readonly_instance` 的 Delete 等）：存量配置若对这些资源显式书写了对应 `timeouts` 块，升级后将报错，需删除相应块（原声明本就不生效，删除无行为损失）
6. 文档更新：`alibabacloudstack_oss_bucket` 与 KMS 资源（`kms_key`/`kms_alias`/`kms_secret`/`kms_ciphertext`）文档补充凭证与权限要求说明（支持的凭证类型、不支持裸用户 AK/SK、跨组织账号与 RAM 角色，及所需权限点清单）；`oss_bucket` 文档补充 `tags` 字段与托管标签说明；`lindorm_instance` 文档补充多可用区示例、`local_disk_num` 仅对 HDD/SSD 生效等磁盘契约说明；中英文文档同步

## 废弃

1. `alibabacloudstack_polardb_readwrite_splitting_connection` 的 `connection_id` 字段废弃：将在 3.21.0 版本变为只读（Computed）；显式填写时按原值透传，不填时由 provider 自动解析后端真实 endpoint ID

---

# 3.18.32

## 新增

1. 新增资源 `alibabacloudstack_polardb_cluster_parameter_group`（PolarDB 集群参数模板）及数据源 `alibabacloudstack_polardb_cluster_parameter_groups`
2. 新增数据源 `alibabacloudstack_cs_autoscaling_configs`（查询 ACK 集群节点自动伸缩配置）和 `alibabacloudstack_cs_kubernetes_addon_instance`（查询 ACK 集群组件实例）
3. 恢复启用资源 `alibabacloudstack_cs_autoscaling_config`
4. `alibabacloudstack_autoscaling_scalingconfiguration` 及其数据源 `alibabacloudstack_autoscaling_scalingconfigurations` 支持系统盘名称（`system_disk_name`）与系统盘描述（`system_disk_description`）配置
5. `alibabacloudstack_mongodb_instance` 新增 `cpu_type` 参数支持芯片架构指定；`alibabacloudstack_rds_instance`、`alibabacloudstack_kvstore_instance`、`alibabacloudstack_mongodb_instance` 创建时未指定 `cpu_type` 将自动探测 CPU 架构
6. 数据源 `alibabacloudstack_ecs_images` 支持按 CPU 架构（`architecture`）过滤镜像
7. 数据源 `alibabacloudstack_instance_types` 支持按规格 ID 列表（`ids`）过滤
8. `alibabacloudstack_log_store` 恢复支持加密参数 `encrypt_type`、`cmk_key_id`、`arn`

## 修复

1. 修复 `alibabacloudstack_ascm_quota` 增删改查失败的问题，配额操作改经统一配额通道执行
2. 修复 `alibabacloudstack_ascm_custom_role` 权限策略字段格式导致的创建/更新失败
3. 修复 `alibabacloudstack_ascm_ram_policy_for_role` 权限策略名称不匹配、重复绑定与删除异常等问题
4. 修复 `alibabacloudstack_polardb_cluster_instance` 创建超时过短（40 分钟）导致的假性失败，创建超时调整为 60 分钟
5. 修复 `alibabacloudstack_polardb_cluster_account` 创建/删除状态收敛不完整导致的操作提前结束问题，增加 Deleting/Available 状态等待
6. 修复 `alibabacloudstack_polardb_readwrite_splitting_connection` 读取时 endpoint 类型与描述字段为空导致的类型断言 panic
7. 修复 `alibabacloudstack_polardb_parameter_group` 及其数据源查询失败：增强 DescribeParameterGroups 响应解析兼容性（兼容嵌套与扁平结构、`ParameterGroupId`/`ParamGroupId` 字段名），创建时优先使用 API 直接返回的参数组 ID
8. 修复 `alibabacloudstack_polardb_cluster_instance_types` 数据源在 CPU/内存字段为空时的 panic
9. 修复 `alibabacloudstack_cr_ee_namespace` UpdateNamespace 请求结构转换错误、auto_create 与 visibility 互斥校验缺失及企业版类型断言 panic 等问题
10. 修复 `alibabacloudstack_polardbx_instance` 可用区、账号、数据库、只读实例等一系列问题
11. 修复 `alibabacloudstack_api_gateway_v2` 系列 API 管理、插件绑定与网关实例相关缺陷
12. 修复 `alibabacloudstack_log_store` 加密参数（`encrypt_type`/`cmk_key_id` 等）可用性问题：指定密钥无 ARN 时自动查询 AliyunLogAccessingKMSRole 角色 ARN
13. 修复 `alibabacloudstack_cen` 系列资源等待函数在状态查询返回空响应时的异常：各 `WaitFor*` 轮询函数增加查询结果 nil 检查与显式超时错误上报；修复数据源 `alibabacloudstack_cen_vbr_health_checks` 因请求方法错误（POST 改为 GET）导致的查询失败
14. 修复 `alibabacloudstack_ecs_image`、`alibabacloudstack_ecs_snapshot` 状态等待间隔过长（20 分钟/3 分钟）导致的创建阻塞，统一为 10 秒轮询
15. 修复 `alibabacloudstack_kvstore_instance_classes` 数据源 CPU 字段为空时的类型转换 panic
16. 修复 CMS 系列资源仅在存在标签时才下发标签数据的问题，改为始终填充标签
17. 修复 `alibabacloudstack_dns_private_zone` 资源不存在时的读取/删除处理逻辑
18. 修复 `alibabacloudstack_ecs_auto_snapshot_policy` 指定磁盘列表（`disk_ids`）在创建时不生效的问题
19. 修复 `alibabacloudstack_edas_namespace` 创建使用错误的 API 路径
20. 修复 `alibabacloudstack_universal_dns_domains` 数据源 `ids` 过滤未下推到服务端的问题
21. 修复 `alibabacloudstack_ack_cluster` 集群状态查询逻辑，优化 ACK 集群节点管理

## 变更

1. `alibabacloudstack_polardbx_instance` 的 `zone_id` 调整为 Optional + Computed
2. `alibabacloudstack_edas_k8s_cluster` ID 格式升级并增强导入兼容性
3. ACK 集群组件实例查询由 DescribeClusterAutoScale 切换为 DescribeClusterAddonInstance

## 废弃/下线

无

---

# 3.18.31

## 新增

1. `alibabacloudstack_edas_k8s_application` 支持 `cr_instance_id` 字段，镜像部署时支持指定容器镜像服务企业版实例
2. BMCP 裸机节点查询能力新增 `instance_alias` 和 `instance_name` 返回字段（`alibabacloudstack_bmcp_nodes`）
3. `alibabacloudstack_image_import` 的 `platform` 字段支持更多操作系统类型（RedHat、Fedora、Anolis、AlmaLinux、Rocky Linux、Kylin、UOS、FreeBSD、Windows Server 2016/2019/2022 等）

## 修复

1. 修复 `alibabacloudstack_edas_k8s_application` 未按 `package_type` 正确回写 `image_url` / `package_url` 的缺陷
2. 修复 `alibabacloudstack_edas_k8s_application` 创建、部署、删除时遇到限流错误直接失败的问题，增加自动重试
3. 修复 `alibabacloudstack_edas_k8s_application` 删除时应用不存在或已删除导致报错的问题，现可幂等完成
4. 修复 `alibabacloudstack_cr_ee_repo` 更新时误读 `repo_type` 导致更新失败的缺陷
5. 修复 `alibabacloudstack_bmcp_nodes` 数据源 `region_id` 无法正确获取的缺陷
6. 修复 VPC 资源标签操作（绑定/解绑/查询标签）请求参数传递错误导致操作失败的缺陷
7. 修复 CMS 服务端点模板配置错误
8. 移除硬编码的 OSS 服务端点模板，改为按实际环境动态解析

---

# 3.18.30

## 修复

1. 修复 `alibabacloudstack_log_store` 创建后分片未就绪导致状态刷新异常的缺陷
2. 修复 `alibabacloudstack_oss_bucket` 在 `ReBindResourceGroup` 失败时的资源泄漏问题
3. 修复 `alibabacloudstack_log_project` 对额外错误码（BadRequest、SCMG 调用失败）的处理逻辑

## 变更

1. `alibabacloudstack_ascm_ram_roles` 数据源 ID 匹配逻辑修正为 `RoleName:ID` 格式
2. 内部 Token 生成逻辑优化，限制 ClientToken 长度不超过 64 字符

---

# 3.18.29

## 新增

1. 日志服务集群的查询能力（`alibabacloudstack_log_clusters`）
2. BMCP 裸机密钥对的查询能力新增 BMCP 前缀别名（`alibabacloudstack_bmcp_keypairs`）
3. BMCP 裸机安全组的查询能力新增 BMCP 前缀别名（`alibabacloudstack_bmcp_security_groups`）
4. BMCP 裸机安全组规则的查询能力新增 BMCP 前缀别名（`alibabacloudstack_bmcp_security_group_rules`）

## 修复

1. 修复 `alibabacloudstack_mongodb_instance` 资源创建和读取的缺陷
2. 修复 Client `ConnectTimeout` 连接超时配置错误

## 变更

1. `ecs_dedicated_host_cluster` 数据源重命名为 `ecs_dedicated_host_clusters`
2. `alibabacloudstack_ack_cluster` 增强节点池相关字段处理能力，支持无默认节点池场景
3. `alibabacloudstack_cs_kubernetes_node_pool` 修复节点更新逻辑
4. 日志服务资源全量增强：`alibabacloudstack_log_project`、`alibabacloudstack_log_store`、`alibabacloudstack_log_store_index`、`alibabacloudstack_log_alert`、`alibabacloudstack_log_machine_group`、`alibabacloudstack_logtail_attachment`、`alibabacloudstack_logtail_config`
5. Provider 废弃参数描述更新：`sls_openapi_endpoint`、`asapi_endpoint`、`sls_endpoint`
6. 清理 `alibabacloudstack_datahub_*`、`alibabacloudstack_db_*`、`alibabacloudstack_dms_enterprise_*`、`alibabacloudstack_dns_*`、`alibabacloudstack_drds_*`、`alibabacloudstack_dts_*`、`alibabacloudstack_ecs_*` 等废弃别名资源

## 下线

1. 下线 ASCM 访问密钥资源的编排能力（`alibabacloudstack_ascm_access_key`）

---

# 3.18.28

## 修复

1. 修复 `alibabacloudstack_ack_cluster` 更新节点池 vswitch 配置时的引用错误逻辑
2. 修复 `alibabacloudstack_cs_kubernetes_node_pool` 多节点池场景下 refresh 操作失败的缺陷

## 变更

1. OSS 资源全量改造，`alibabacloudstack_oss_bucket`、`alibabacloudstack_oss_bucket_object`、`alibabacloudstack_oss_bucket_kms`、`alibabacloudstack_oss_bucket_quota` 摆脱对 ASAPI 的依赖，改用云产品自建网关获取 Endpoint
2. `alibabacloudstack_cs_kubernetes_node_pool` 支持通过已有 K8s 集群创建节点池，新增 `platform = "Custom"` 支持
3. `alibabacloudstack_ack_cluster` 简化集群更新逻辑，修复状态迁移处理
4. 修复 Client `ReadTimeout` 和 `ConnectTimeout` 超时单位错误（从 Hour 修正为 Millisecond）

---

# 3.18.27

## 新增

1. BMCP裸机计算节点的编排能力（`alibabacloudstack_bmcp_cluster`）
2. BMCP裸机计算节点的查询能力（`alibabacloudstack_bmcp_clusters`）
3. BMS裸机计算节点规格的查询能力（`alibabacloudstack_bms_machinetypes`）
4. ASCM RAM服务角色的查询能力（`alibabacloudstack_ascm_ram_service_roles`）
5. 增强虚拟专有网络（EVPC）实例的查询能力（`alibabacloudstack_evpc_vpcs`）

## 下线

1. 下线 MaxCompute 用户的编排能力（`alibabacloudstack_maxcompute_user`）

## 修复

1. 修复 `alibabacloudstack_oss_bucket` 生命周期、版本控制等属性的读写逻辑缺陷
2. 修复 `alibabacloudstack_oss_bucket` CORS 规则更新时缺少校验导致的错误
3. 修复 `alibabacloudstack_image_export` 导出镜像时未等待任务完成的 bug
4. 修复 `alibabacloudstack_vpc_vswitch` SDK 兼容性问题

## 变更

1. `alibabacloudstack_oss_bucket` 大规模重构，重构资源管理内部实现
2. `alibabacloudstack_oss_bucket_object` 简化对象操作逻辑
3. `alibabacloudstack_oss_bucket_kms` 重构 KMS 配置逻辑

---

# 3.18.26

## 新增

1. BMCP裸机计算节点镜像的查询能力（`alibabacloudstack_bmcp_images`）
2. BMCP裸机计算节点规格的查询能力（`alibabacloudstack_bmcp_machinetypes`）
3. BMCP裸机计算节点的查询能力（`alibabacloudstack_bmcp_nodes`）
4. BCMP裸机计算节点密钥对的编排能力（`alibabacloudstack_bcmp_keypair`）
5. BCMP裸机计算节点密钥对的查询能力（`alibabacloudstack_bcmp_keypairs`）
6. BCMP裸机计算网络安全组的编排能力（`alibabacloudstack_bcmp_security_group`）
7. BCMP裸机计算网络安全组的查询能力（`alibabacloudstack_bcmp_security_groups`）
8. BCMP裸机计算网络安全组规则的编排能力（`alibabacloudstack_bcmp_security_group_rule`）
9. BCMP裸机计算网络安全组规则的查询能力（`alibabacloudstack_bcmp_security_group_rules`）
10. 增强虚拟专有网络（EVPC）实例的编排能力（`alibabacloudstack_evpc_evpc`）
11. 增强虚拟专有网络（EVPC）实例的查询能力（`alibabacloudstack_evpc_evpcs`）

## 修复

1. 修复 `alibabacloudstack_ascm_organization` 创建组织时因同名称已存在导致的重复创建和超时问题
2. 修复 `alibabacloudstack_ascm_organization` 更新组织名称时发送冗余请求的问题
3. 修复 `alibabacloudstack_ascm_organization` Read 方法中返回结构体字段访问错误
4. 修复 `alibabacloudstack_cr_namespace` 创建时缺少必要参数导致失败的问题
5. 修复 `alibabacloudstack_cr_namespace` 更新时缺少 NamespaceName 参数的问题
6. 修复 `alibabacloudstack_rds_dbconnection` 数据库连接地址创建和更新逻辑缺陷
7. 修复 `alibabacloudstack_kvstore_instance` 测试用例并优化实例编排逻辑
8. 修复 `alibabacloudstack_kvstore_connection` SSL 连接字段处理问题
9. 修复 `alibabacloudstack_oos_execution` 和 `alibabacloudstack_oos_template` 执行与模板相关逻辑缺陷
10. 修复 `alibabacloudstack_ascm_organization` 删除逻辑中重试条件错误

## 变更

1. `alibabacloudstack_kvstore_instance` 恢复 `cpu_type` 字段可用性（移除 Deprecated 标记）
2. `alibabacloudstack_kvstore_instance` 优化 `node_type` 字段的 diff 处理逻辑
3. 批量修复十余个 DataSource 增加 `shared` 参数支持查询共享资源（ECS、OSS、SLB、CR、NAT、VPC 等）

---

# 3.18.25

## 新增

1. mqtt集群的查询能力（`alibabacloudstack_mqtt_clusters`）
2. ons集群的查询能力（`alibabacloudstack_ons_clusters`）
3. ascm组织`alibabacloudstack_ascm_organization`支持获取PK信息

## 修复
1. Datawork Remain无法正常使用的问题
2. Datawork Connection无法正常使用的问题

---

# 3.18.24

## 新增

1. ots集群的查询能力（`alibabacloudstack_ots_clusters`）
2. polardb读写分析的配置能力（`alibabacloudstack_polardb_readwrite_splitting_connection`）
3. datawrok流程的编排能力（`alibabacloudstack_data_works_business`）
3. ecs宿主机类型的查询能力（`alibabacloudstack_ecs_dedicated_host_types`）
4. polardb的参数组的配置能力（`alibabacloudstack_polardb_parameter_group`）
5. quickbi用户组用户的绑定能力（`alibabacloudstack_quick_bi_user_group_user`）
6. csb服务的创建能力（`alibabacloudstack_csb_service`）
7. datawork文件类型的查询能力（`alibabacloudstack_dataworks_file_types`)
8. datawork文件的编排能力（`alibabacloudstack_data_works_file`）
9. datawork智能基线的编排能力（`alibabacloudstack_data_works_baseline`）
10. alikafka实力增加自定义端口能力
11. 增加ecs快照策略绑定磁盘Id的能力

## 修复
1. Ots相关资源编排能力的重构
2. Datawork资源不可编排的问题


## 废弃

1. 废弃arms的告警规则的编排能力（`alibabacloudstack_arms_prometheus_alert_rule`)
2. 废弃arms的派遣规则的编排能力（`alibabacloudstack_arms_dispatch_rule`）
3. 废弃cms站点监控的编排能力（`alibabacloudstack_cms_site_monitor`）
4. 废弃cms告警联系人的编排能力（`alibabacloudstack_cms_alarm_contact`）
5. 废弃cms告警联系人组的编排能力（`alibabacloudstack_cms_alarm_contact_group`）
6. 废弃mongodb备份计划的编排能力（`alibabacloudstack_dbs_backup_plan`）
7. 废弃quickbi的工作空间的编排能力（`alibabacloudstack_quick_bi_workspace`）
8. 废弃ots服务的查询能力（`alibabacloudstack_ots_service`）

---

# 3.18.23

## 新增

1. ACR企业版的镜像生命周期规则的编排能力（`alibabacloudstack_cr_ee_attestor_lifecycle_rule`)
2. 资源集和用户关系绑定能力的编排能力（`alibabacloudstack_ascm_resource_group_user_attachment`）
3. 云防火墙中的IP或端口地址簿的编排能力（`alibabacloudstack_cloudfw_address_book`)
4. VPC网络流量的访问控制规则的编排能力（`alibabacloudstack_cloudfw_vpc_control_policy`)
5. OSS单隧道的编排能力（`alibabacloudstack_oss_single_tunnel`)
6. redis参数模板的编排能力（`alibabacloudstack_kvstore_parameter_group`)
7. gpdb备份规则的编排能力（`alibabacloudstack_gpdb_backup_policy`)
8. nas目录配额的编排能力（`alibabacloudstack_nas_dir_quota`)
9. nas命名空间的编排能力（`alibabacloudstack_nas_namespace`)
10. nas统一命名空间文件存储映射的编排能力（`alibabacloudstack_nas_namespace_filesystem_attachment`)
11. nas命名空间文件系统挂载的编排能力（`alibabacloudstack_nas_namespace_mount_target`)
12. NAS跨域挂载编排的编排能力（`alibabacloudstack_nas_namespace_group`)
13. gpdb实例规格的查询能力（`alibabacloudstack_gpdb_instance_types`)
14. adb集群规格的查询能力（`alibabacloudstack_adb_cluster_types`)
15. edas k8s集群的查询能力（`alibabacloudstack_edas_k8s_clusters`)

## 修复
1. 批量修复datasource资源不能使用`ids`正确过滤的问题
2. 批量移除datasource资源不能正确过滤的`tags`字段，移除reousrce中不支持的`tags`字段
3. 批量修复多除代码缺陷，并修正测试用例


## 变更
1. `alibabacloudstack_expressconnect_physicalconnection`的`bandwidth`字段类型从字符串改为整型
2. `alibabacloudstack_dns_domain`删除`dns_servers`、`group_id`、`lang`等原先不支持的字段
3. `alibabacloudstack_ecs_deployment_set`删除不支持的`on_unable_to_redeploy_failed_instance`字段

## 废弃

1. dns域名组的编排能力（`alibabacloudstack_alidns_domaingroup`)
2. apigateway服务的查询能力`alibabacloudstack_api_gateway_service`)
3. ESS的生命周期管理能力（`alibabacloudstack_ess_lifecycle_hook`)
4. ESS的虚拟服务组的编排能力（`alibabacloudstack_ess_scalinggroup_vserver_groups`）
5. Kms密文能力（`alibabacloudstack_kms_secret`）

---

# 3.18.22

## 新增

1. schedulerx应用组的编排能力（`alibabacloudstack_schedulerx2_app_group`）
2. schedulerx任务的编排能力（`alibabacloudstack_schedulerx2_job`）
3. schedulerx工作流的编排能力（`alibabacloudstack_schedulerx2_workflow`）
4. APFS可用区的查询能力（`alibabacloudstack_apfs_zones`）
5. APFS文件系统的编排能力（`alibabacloudstack_apfs_file_system`）
6. 密码机厂商及其产品的查询能力（`alibabacloudstack_hsm_vendors`）
7. 密码机HSM实例列表的查询能力（`alibabacloudstack_hsms`）
8. 密码机实例的编排能力（`alibabacloudstack_hsm_instances`）
9. 密码机集群的编排能力（`alibabacloudstack_hsm_clusters`）
10. 裸机管理密钥对的编排能力（`alibabacloudstack_bms_keypairs`）
11. 安骑士OSS扫描配置的编排能力（`alibabacloudstack_aqs_oss_scanconfigs`）
12. 安骑士主机防暴力破解防护规则的编排能力（`alibabacloudstack_aqs_anti_brute_force_rules`）
13. 安骑士Web防篡改配置的编排能力（`alibabacloudstack_aqs_web_locks`）
14. 密码服务密码机厂商及其产品的查询能力（`alibabacloudstack_cspprivate_hsm_vendors`）
15. 密码服务密码机HSM实例列表的查询能力（`alibabacloudstack_cspprivate_hsms`）
16. 密码服务密码机实例的编排能力（`alibabacloudstack_cspprivate_hsm_instance`）
17. 密码服务密码机集群的编排能力（`alibabacloudstack_cspprivate_hsm_group`）

## 下线

1. 环境下服务列表的查询能力(`environment_services_by_product`)

---

# 3.18.21

## 新增

1. 云解析服务转发域名的编排能力（`alibabacloudstack_dns_forward_domain`）
2. 云解析服务线路的编排能力（`alibabacloudstack_dns_line`）
3. 云解析私有域名的编排能力（`alibabacloudstack_dns_private_domain`）
4. 云解析私有域名解析配置记录的编排能力（`alibabacloudstack_dns_private_record`）
5. 云解析私有域名递归ACL策略的编排能力（`alibabacloudstack_dns_recursor_acl`）
6. 云解析私有域名线路的编排能力（`alibabacloudstack_dns_private_line`）
7. 云解析全局流量管理(GTM)实例的编排能力（`alibabacloudstack_dns_gtm_instance`）
8. 云解析全局调度地址池的编排能力（`alibabacloudstack_dns_gtm_addresspool`）
9. 云解析全局调度实例访问策略的编排能力（`alibabacloudstack_dns_gtm_access_strategy`）
10. CPFS文件系统资源的编排能力（`alibabacloudstack_cpfs_file_system`）
11. Prometheus v2监控实例的编排能力（`alibabacloudstack_prometheus_v2_instance`）
12. Prometheus v2配置告警通知接收人信息的编排能力（`alibabacloudstack_prometheus_v2_contact`）
13. Prometheus v2的通知组的编排能力（`alibabacloudstack_prometheus_v2_notify_group`）
14. Prometheus v2警告规则的编排能力（`alibabacloudstack_prometheus_v2_alert`）

## 下线

1. 下线ECS实例的计量数据的查询能力(`alibabacloudstack_ascm_metering_query_ecs`)

---

# 3.18.20

## 新增

1. API网关V2版本实例类型的查询能力（`alibabacloudstack_api_gateway_v2_instance_types`）
2. API网关V2版本实例的编排能力（`alibabacloudstack_api_gateway_v2_instance`）
3. API网关V2版本级联实例的编排能力（`alibabacloudstack_api_gateway_v2_cascade_instance`）
4. API网关V2版本级联链路的编排能力（`alibabacloudstack_api_gateway_v2_cascade_link`）
5. API网关V2版本K8s集群的导入能力（`alibabacloudstack_api_gateway_v2_k8s_cluster`）
6. API网关V2版本证书的编排能力（`alibabacloudstack_api_gateway_v2_certificate`）
7. API网关V2版本消费者的编排能力（`alibabacloudstack_api_gateway_v2_consumer`）
8. API网关V2版本域名的编排能力（`alibabacloudstack_api_gateway_v2_domain`）
9. API网关V2版本MCP服务的编排能力（`alibabacloudstack_api_gateway_v2_mcpservice`）
10. API网关V2版本路由组的编排能力（`alibabacloudstack_api_gateway_v2_route_group`）
11. API网关V2版本路由的编排能力（`alibabacloudstack_api_gateway_v2_route`）
12. API网关V2版本服务的编排能力（`alibabacloudstack_api_gateway_v2_service`）
13. API网关V2版本服务来源的编排能力（`alibabacloudstack_api_gateway_v2_service_source`）
14. API网关V2版本签名的编排能力（`alibabacloudstack_api_gateway_v2_signature`）
15. 数据总线的消息组的编排能力(`alibabacloudstack_datahub_kafka_group`)
16. 云原生多模数据库 Lindorm数据库实例的编排能力(`alibabacloudstack_lindorm_instance`)
17. 云原生多模数据库 Lindorm数据库实例规格的查询能力(`alibabacloudstack_lindorm_instance_types`)
18. 云原生多模数据库 Lindorm数据库LTS实例的编排能力(`alibabacloudstack_lindorm_lts_instance`)
19. 微消息队列 MQTT 版实例的编排能力(`alibabacloudstack_mqtt_instance`)
20. 微消息队列 MQTT 版Topic的编排能力(`alibabacloudstack_mqtt_topic`)
21. 微消息队列 MQTT 版Group的编排能力(`alibabacloudstack_mqtt_group`)
22. 跨云解析DNS域名的编排能力(`alibabacloudstack_universal_dns_domain`)
23. 跨云解析DNS解析配置的编排能力(`alibabacloudstack_universal_dns_record`)
24. 跨云解析DNS解析线路的编排能力(`alibabacloudstack_universal_dns_line`)

---

# 3.18.19

## 新增

1. ack 模板的编排能力（`alibabacloudstack_ack_template`）
2. Edas游道的编排能力（`alibabacloudstack_edas_swimming_lane`）
3. Edas游道组的编排能力（`alibabacloudstack_edas_swimming_lane_group`）
4. Hologram集群的查询能力（`alibabacloudstack_hologram_clusters`）
5. Hologram实例的编排能力（`alibabacloudstack_hologram_instance`）
6. Hologram实例备份规则的编排能力（`alibabacloudstack_hologram_instance_backup_policy`）

---

# 3.18.18

## 新增

1. oss集群的查询能力
2. edas k8s应用的伸缩规则配置管理能力

## 修复

1. 修复polardb在创建Tde版本得PGSQL时报错得问题。
2. 修复security_group_rule的网卡类型缺少默认值可能会导致失败的问题。
3. 修复edas_k8s_application_scaling_rule在错误参数配置下异常且没有正确报错的问题。
4. 修复slb_vservergroup的services的ids顺序导致无法终态问题
5. 修复oss_bucket容灾模式无法开启kms加密问题
6. 修复slb_listener 配置日志监听时变量的类型不正确问题

---

# 3.18.17

## 新增

1. Cen边界路由的网络实例连接的编排能力（alibabacloudstack_cen_transit_router_vbr_attachment）
2. Cen Connect的网络实例连接的编排能力（alibabacloudstack_cen_transit_router_connect_attachment）
3. Cen健康检查能力（alibabacloudstack_cen_vbr_health_check）
4. Cen Connect的网络实例连接支持配置对端（alibabacloudstack_cen_connect_peer）
5. Cen 组播成员的编排能力（alibabacloudstack_cen_transit_router_multicast_domain_member）
6. Cen 组播源的增加Connect的支持（alibabacloudstack_cen_transit_router_multicast_domain_source）

---

# 3.18.16

## 新增

1. Polardb 共享盘实例的编排能力（`alibabacloudstack_polardb_cluster_instance`）
2. Polardb 共享盘帐号编排能力（`alibabacloudstack_polardb_cluster_account`）
3. Polardb 共享盘数据库编排能力（`alibabacloudstack_polardb_cluster_database`）
4. Polardb 共享盘帐号权限配置能力（`alibabacloudstack_polardb_cluster_account_database_binding`）
5. Polardb 共享盘数据库代理配置能力（`alibabacloudstack_polardb_cluster_proxy`）
6. Polardb 共享盘备份策略配置能力（`alibabacloudstack_polardb_cluster_backup_policy`）
7. Polardb 共享盘实例规格查询能力（`alibabacloudstack_polardb_cluster_instance_types`）
8. Polardb 共享盘代理规格查询能力（`alibabacloudstack_polardb_cluster_proxy_types`）

---

# 3.18.15

## 变更

1. alibabacloudstack_slb_listener的`tls_cipher_policy`支持在环境中动态获取可用范围

## 修复

1. 修复多个单元测试用例
2. 修复资源集下oss bucket为空时创建失败的问题
3. 修复alibabacloudstack_security_group_rules无法根据`nic_type`进行过滤的问题
4. 修复alibabacloudstack_slb_loadbalancer为生效`AddressType`的问题
5. 修复alibabacloudstack_ons_instances因为接口返回数据类型的变化导致的查询失败的问题
6. 修复kvstore instance 应为clientToken导致签名验证失败的问题
7. 修复alibabacloudstack_dns_record不能终态的问题
8. 修复alibabacloudstack_cr_repos查询数据失败的问题
9. 修复alibabacloudstack_nas_file_system创建成功了`cluster_id`会发生变化导致无法终态的问题
10. 修复alibabacloudstack_ascm_user_group_role_binding因为asapi不可能导致的问题
11. **（不兼容）** 修复alibabacloudstack_ascm_user_role_binding因为asapi不可能导致的问题。注意`role_ids`类型修改为Set[INT]
12. 修复polardb MySql版本设置TDE加密后，无法获取到加密的KmsKey的问题

---

# 3.18.14

## 新增

1. polardb 新增支持ACL功能配置
2. 新增服务角色的授权资源 


## 修复

1. polardb PG数据库创建后，芯片类型为空
2. polardb database 绑定用户后无法查询到，也不能正常使用
3. mongodb_instance  ssl 开启状态检查修复
4. maxcompute_cu 资源适配3.18
5. maxcompute_user 资源适配3.18
6. maxcompute_project 资源适配3.18

---

# 3.18.13

## 新增

1. 新增支持企业云网络Cen的实例管理能力(cen_instance)
2. 新增支持企业云网络Cen的转发路由表(cen_transit_router_route_table)
3. 新增支持企业云网络Cen的转发路由表条目(cen_transit_router_route_entry)
4. 新增支持企业云网络Cen的转发路由链接管理VPC类型(cen_transit_router_vpc_attachment)
5. 新增支持企业云网络Cen的转发路由关联转发(cen_transit_router_route_table_association)
6. 新增支持企业云网络Cen的转发路由路由学习(cen_transit_router_route_table_propagation)
7. 新增支持企业云网络Cen的转发路由路由策略(alibabacloudstack_cen_route_map)
8. 新增支持企业云网络Cen的组播(cen_transit_router_multicast_domain)
9. 新增支持企业云网络Cen的组播交换机绑定(cen_transit_router_multicast_domain_association)
10. 新增支持企业云网络Cen的组播源(cen_transit_router_multicast_domain_source)
11. 新增支持Polardbx 2.0的实例规格查询能力(instance_type)
12. 新增支持Polardbx 2.0的实例管理能力(polardbx_instance)
13. 新增支持Polardbx 2.0的只读实例管理能力(polardbx_readonly_instance)
14. 新增支持Polardbx 2.0的用户帐号管理能力(polardbx_account)
15. 新增支持Polardbx 2.0的超级帐号（含三权分立）配置能力(polardbx_super_account)
16. 新增支持Polardbx 2.0的数据库表管理能力(polardbx_database)
17. 新增支持Polardbx 2.0的备份管理能力(polardbx_backup)
18. 新增支持Polardbx 2.0的备份规则配置能力(backup_policy)
19. 新增支持Polardbx 2.0的帐号和数据库绑定能力(polardbx_account_database_binding)
20. 新增支持Polardbx 2.0的实例日志引擎配置能力(polardbx_log_engine)
21. 新增支持Polardbx 2.0的读写分离配置能力(polardbx_read_write_splitting_config)

---

# 3.18.12

## 新增

1. 新增支持Mongodb帐号的管理能力（mongodb_account）
2. 新增支持Mongodb备份的管理能力(mongodb_backup)
3. 新增支持Mongodb分片实例cs节点网络连接的管理能力(mongodb_shardinginstance_csnode_address)
4. 新增支持Mongodb分片实例shard节点网络连接的管理能力(mongodb_shardinginstance_shardnode_address)
5. 新增支持Mongodb分片实例mongs节点网络连接的管理能力(mongodb_shardinginstance_mongonode_address)
6. 新增支持DRDS私有RDS实例的管理能力（drds_rds_instance）
7. 新增支持DRDS私有数据库的管理能力（drds_rds_instance）
8. 新增支持DRDS私有帐号的管理能力（drds_account）
9. 新增支持DRDS规格簇的查询能力（drds_instance_series）
10. 新增支持DRDS规格的查询能力（drds_instance_specifications）
11. 新增支持DRDS私有只读实例的管理能力（readonly_instance）
12. 新增支持POLARDB备份的管理能力（polardb_backup）
13. 新增支持POLARDB规格的查询能力（polardb_instance_types）
14. 新增支持POLARDB只读实例的管理能力（polardb_readonly_instance）
15. 新增支持POLARDB数据库代理（含读写分离）的管理能力（polardb_proxy）
16. 新增支持RDS规格的查询能力（rds_instance_types）
17. 新增支持RDS备份的管理能力（rds_backup）
18. 新增支持RDS代理的管理能力（rds_backup）
19. 新增加Mongodb副本实例的数据库连接地址的管理能力
20. 新增加Mongodb分片实例csnode的管理能力

## 变更

1. **（不兼容）** 新增加Mongodb分片实例各node支持设置描述，该字段在TF下为必填，且同一实例下需要唯一

---

# 3.18.11

## 修复

1. 修复 alibabacloudstack_log_alert 没有自动创建图表的问题

## 新增

1. alibabacloudstack_log_alert 支持配置 `webhook`
2. 实现 alibabacloudstack_acm_configuration

---

# 3.18.10

## 新增

1. 新增 VPN 资源 vpn_pbr_route_entry（策略路由表）
2. 新增 VPN 资源 ssl_vpnserver（SSL 服务端）
3. 新增 VPN 资源 ssl_vpn_client_cert（SSL 客户端）
4. 新增 ExpressConnect 资源 bgp_group（BGP 组）
5. 新增 ExpressConnect 资源 bgp_peer（BGP 邻居）
6. 新增 ExpressConnect 资源 vbr_ha（快速倒置组）
7. 新增 ExpressConnect 资源 vbr_pconn_association（多物理专线）
8. 新增 ExpressConnect 资源 bgp_network（BGP 网络）
9. 新增 NAS 资源 nas_lifecycle_policy（生命周期规则）

## 修复

1. **（不兼容）** NAS 资源可用区查询，返回结构发生较大变化

## 下线

1. **（不兼容）** NAS 资源下线 protocols 查询，可用新版本 Zone 查询替代

---

# 3.18.9

## 新增

1. 新增 NatGateway 资源 BandwidthPackage（带宽包）
2. 新增 SLB 资源 AccessLog（访问日志开启）
3. 新增 VPC 资源 vpc_ipv6_isps（可用 IPv6 网段）的查询能力，vpc 资源支持 `ipv6_cidr_blocks` 绑定多个资源
4. 新增 VPC 资源 VSwitchNetworkAclAttachment（vswitch acl 资源绑定）能力
5. 新增 VPC 资源 HaVip（高可用浮动 IP）

## 废弃

1. SLB Listener `logs_download_attributes` 属性标记废弃，请用 AccessLog 资源代替

---

# 3.18.8

## 新增

1. 新增 EBS 资源 DiskReplicaPair（云盘异步复制）
2. 新增 EBS 资源 DiskReplicaGroup（一致性复制组）
3. 新增 ECS 资源 SnapshotGroup（快照一致性组）
4. 新增 ECS 资源 DedicatedHostCluster（宿主机组）
5. 新增 ECS 资源 Invocation（命令执行）
6. 新增 ECS 资源 DhcpOptionsSet（DHCP 选项集）
7. 新增 ESS 资源 ScheduledTask 对属性 `scaling_group_id` 的支持

## 下线

1. 下线 LaunchTemplate 的能力，相关功能 ASCM 页面未开放

---

# 3.18.7

## 新增

1. flink_namespace 创建和查询能力
2. 新增 PolarDB Instance 配置 `tag` 的能力
3. 新增 CS K8s 集群的磁盘加密能力
4. 允许 EDAS K8sApp 绑定存量 SLB 实例

## 修复

1. 修复 PolarDB 修改内核参数的能力

## 废弃

1. 所有 DataSource 的 `output_file` 属性已标记废弃，计划 3.19.0 下线。可用 `local_file` Provider 替代。

---

# 3.18.6

## 新增

1. edas_k8s_application SLB 绑定的 update、delete 功能，批量绑定功能
2. edas_k8s_application 支持设置 `host_aliases`

## 修复

1. edas_k8s_application 变更内存和 CPU 的能力
2. ots_instance 创建失败的问题
3. 修复 Elasticsearch Instance 的创建和删除能力

---

# 3.18.5

## 新增

1. 新增 alikafka_instance 的创建和查询能力
2. Redis 实现开启和关闭 SSL 功能
3. SLB 支持经典网络指定 `address`
4. oss_bucket 支持设置 `tags`

## 变更

1. alibabacloudstack_ascm_user_group_resource_set_binding 的主键从 `resourceSetId` 修改为 `resourceSetId:userGroupId:ascmRoleId`。apply 时资源会删除后重建，业务影响范围可控，但不影响模板兼容性
2. 标记 alibabacloudstack_ascm_user_group_role_binding 为废弃，其功能已由 alibabacloudstack_ascm_user_group 的 `role_ids` 包含
3. 标记 alibabacloudstack_ascm_user_role_binding 为废弃，其功能已由 alibabacloudstack_ascm_user 的 `role_ids` 包含

## 修复

1. PolarDB 使用 PostgreSQL 引擎时，TDE 启动失败问题
2. 通过环境变量设置 OSS Bucket 时失败的问题
3. alibabacloudstack_polardb_dbinstance 在非 MySQL 引擎时，TDE 开启错误问题
4. 修复 PolarDB Account 在创建时因资源未就绪导致的失败
5. 修复 PolarDB Instance 在 TDE 未开启时，因 `encrypt_algorithm` 无法终态的问题
6. 修复 CS Cluster 集群的 NodePool 无法缩扩节点的问题

---

# 3.18.4

## 新增

1. 组织资源集过滤修改为精确匹配
2. 修复 vpngateway 资源创建
3. 部分资源平滑迁移测试
4. 新增资源 PolarDB_instance
5. 新增资源 PolarDB_database
6. 新增资源 PolarDB_account
7. 新增资源 PolarDB_backup_policy
8. 新增资源 PolarDB_dbconnection
9. 新增资源 PolarDB_Zone

## 修复

1. edas_k8s_service：更换 read 接口，补充部分只读属性，完善相关文档
2. cr_repo 将 name 长度调整至 64，与页面能力保持一致
3. 修复部分文档页面错误问题
4. 修复 CR-EE 的 namespace 和 repository 在 popgw 模式下调度失败的问题
5. 修复 CR-EE 的 instance、namespace、repo 查询失败的问题
6. 创建 edas_k8s_app 时，新增 `cree_repo_id` 传参
7. 修复 PolarDB_instance 同时开启 TDE 和 SSL 时报错的问题
8. 修复 edas_k8s_cluster 二次 apply 时出现 ForceNew 的问题
9. 修复 edas_k8s_service、edas_k8s_app read 缺陷导致资源无法终态的问题

---

# 3.18.3

## 新增

1. edas_k8s_app 创建时支持设置 PVC 挂载、本地挂载、配置设置
2. 新增资源 edas_k8s_service
3. 新增资源 edas_namespace

---

# 3.18.2

## 新增

1. Terraform 支持创建/修改/删除以下资源：
   - alibabacloudstack_bastionhost_instance（堡垒机实例）
   - alibabacloudstack_waf_instance（WAF 实例）
   - alibabacloudstack_vpn_gateway（VPN 网关）

## 修复

1. 修复 vpn_gateway 创建失败的问题

---

# 3.18.1

## 新增

1. 云盘加密方式支持

## 修复

1. ECS 更换镜像时系统盘 Tag 丢失的问题
2. 修复 Disk 加密时默认加密方式不传参导致无 `tag` 的问题
3. 修复使用加密快照创建 Disk 时失败的问题
4. 修复 SLS Alarm 未设置 `mute_util` 时编排失败的问题
5. 修复 alibabacloudstack_datahub_project 在 popgw 模式下 `comment` 不可修改的问题
6. 修复 alibabacloudstack_datahub_topic 在 popgw 模式下的问题
7. 修复 alibabacloudstack_datahub_subscription 在 popgw 模式下 `comment` 不可修改的问题

---

# 3.18.0

> 基于 3.16.1 版本分支

## 修复

1. 修改 alikafka 的预置 popgw 域名格式，适配 318x（与专有云 3.16.2 版本不兼容）

## 移除

1. 移除 asapi domain 的配置方式 `domain` 和 `force_use_asapi`