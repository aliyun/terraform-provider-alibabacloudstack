# aistudio_image 资源研发计划

> **资源名称**: `alibabacloudstack_aistudio_image`  
> **基线分支**: `v3.18xR`  
> **研发分支**: `feat/aistudio-image`  
> **Worktree**: `/Users/douwentao/CODE/terraform-provider-apsarastack-aistudio-image`  
> **参考资源**: `alibabacloudstack_aistudio_online_service`  
> **POP Code**: `aipaas`  
> **API Version**: `2024-06-24`

---

## 一、API 接口分析（阶段1）

### 1.1 接口清单

| TF 操作 | POP API | Method | Path | 参数位置 | 状态 |
|---------|---------|--------|------|---------|------|
| Create | `CreateCustomImage` | POST | `/image/createCustomImage` | Body | ✅ online |
| Read | `ListImages` (按 imageId 过滤) | GET | `/image/listImages` | Query | ✅ online |
| Update | `UpdateCustomImage` | PUT | `/image/updateCustomImage` | Body | ✅ online |
| Delete | `DeleteCustomImage` | DELETE | `/image/deleteCustomImage` | Query | ✅ online |
| DescribeVersion | `GetImageVersionDetail` | GET | `/image/getImageVersionDetail` | Query | ✅ online |
| ListVersions | `ListImageVersions` | GET | `/image/listImageVersions` | Query | ✅ online |

> ⚠️ `GetImage` API **未注册**（registered: false），Read 必须通过 `ListImages` 过滤实现。

### 1.2 关键设计约束

- **资源 ID**: `imageId`（`img-` 前缀）
- **版本 ID**: `imageVersionId`（`imgv-` 前缀）
- **Delete 依赖**: `DeleteCustomImage` 强制要求 `imageVersionId`，Delete 逻辑需先 `ListImageVersions` 获取所有版本，再逐个删除
- **Create 返回**: `data` 字段为 String 类型（返回 `imageId`）
- **参数风格**: ROA，Body 参数使用 `@RequestBody` 绑定

### 1.3 API 定义文件位置

```
.scratch/aistudio-image-apis/
├── aipaas_2024-06-24_CreateCustomImage.xml
├── aipaas_2024-06-24_UpdateCustomImage.xml
├── aipaas_2024-06-24_DeleteCustomImage.xml
├── aipaas_2024-06-24_ListImages.xml
├── aipaas_2024-06-24_GetImageVersionDetail.xml
└── aipaas_2024-06-24_ListImageVersions.xml
```

---

## 二、Schema 设计

### 2.1 资源 Schema

```go
func resourceAlibabacloudStackAistudioImage() *schema.Resource {
    resource := &schema.Resource{
        Timeouts: &schema.ResourceTimeout{
            Create: schema.DefaultTimeout(30 * time.Minute),
            Update: schema.DefaultTimeout(30 * time.Minute),
            Delete: schema.DefaultTimeout(20 * time.Minute),
        },
        Schema: map[string]*schema.Schema{
            // === 基本配置 ===
            "image_name": {
                Type:         schema.TypeString,
                Required:     true,
            },
            "image_version": {
                Type:         schema.TypeString,
                Required:     true,
            },
            "image_desc": {
                Type:         schema.TypeString,
                Optional:     true,
                ValidateFunc: validation.StringLenBetween(2, 256),
            },
            "share_type": {
                Type:         schema.TypeString,
                Optional:     true,
                Default:      "organization",
                ValidateFunc: validation.StringInSlice([]string{"organization", "resourceSet", "orgAndSub"}, false),
            },

            // === 镜像源（ACR）===
            "image_source_type": {
                Type:         schema.TypeString,
                Optional:     true,
                Default:      "ACR",
                ForceNew:     true,
                ValidateFunc: validation.StringInSlice([]string{"ACR", "local", "dockerfile"}, false),
            },
            "acr_instance_type": {
                Type:     schema.TypeString,
                Optional: true,
                ForceNew: true,
            },
            "acr_instance_id": {
                Type:     schema.TypeString,
                Optional: true,
                ForceNew: true,
            },
            "image_repo_type": {
                Type:     schema.TypeString,
                Optional: true,
                Default:  "public",
                ForceNew: true,
            },
            "image_repo": {
                Type:     schema.TypeString,
                Optional: true,
                ForceNew: true,
            },
            "image_repo_tag": {
                Type:     schema.TypeString,
                Optional: true,
                ForceNew: true,
            },
            "acceleration_type": {
                Type:     schema.TypeBool,
                Optional: true,
                Default:  false,
                ForceNew: true,
            },

            // === 配置 ===
            "use_case_list": {
                Type:     schema.TypeList,
                Optional: true,
                Elem:     &schema.Schema{Type: schema.TypeString},
            },
            "frame_work": {
                Type:     schema.TypeInt,
                Optional: true,
            },
            "custom_frame_work": {
                Type:     schema.TypeString,
                Optional: true,
            },
            "gpu_manufacturer_list": {
                Type:     schema.TypeList,
                Optional: true,
                Elem:     &schema.Schema{Type: schema.TypeString},
            },
            "archs": {
                Type:     schema.TypeList,
                Optional: true,
                Elem:     &schema.Schema{Type: schema.TypeString},
            },

            // === 计算字段 ===
            "image_id": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "image_version_id": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "image_version_count": {
                Type:     schema.TypeInt,
                Computed: true,
            },
            "gmt_created": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "gmt_modified": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "region_id": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "aliyun_uid": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "image_size": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "image_address": {
                Type:     schema.TypeString,
                Computed: true,
            },
            "image_status": {
                Type:     schema.TypeString,
                Computed: true,
            },
        },
    }
    setResourceFunc(resource, resourceAlibabacloudStackAistudioImageCreate,
        resourceAlibabacloudStackAistudioImageRead,
        resourceAlibabacloudStackAistudioImageUpdate,
        resourceAlibabacloudStackAistudioImageDelete)
    return resource
}
```

### 2.2 数据源 Schema

数据源基于 `ListImages` API，支持 `ids` 和 `name_regex` 过滤，返回 `images` 列表。

---

## 三、研发任务清单

### 阶段1: API 分析 ✅
- [x] 调研控制台页面（236E）
- [x] 确认 API 映射关系
- [x] 收集 XML API 定义文件
- [x] 分析资源 ID 语义（imageId vs imageVersionId）

### 阶段2: Resource 代码
- [ ] 生成 `resource_apsarastack_aistudio_image.go`
  - [ ] Schema 定义
  - [ ] setResourceFunc 改造
  - [ ] Create 方法（调用 CreateCustomImage）
  - [ ] Read 方法（调用 ListImages 过滤）
  - [ ] Update 方法（调用 UpdateCustomImage）
  - [ ] Delete 方法（先 ListImageVersions 再逐个 DeleteCustomImage）
- [ ] 追加 `service_apsarastack_aistudio.go`
  - [ ] `DescribeAistudioImage` 方法
  - [ ] `CreateAistudioImage` 方法
  - [ ] `ModifyAistudioImage` 方法
  - [ ] `DeleteAistudioImage` 方法
  - [ ] `ListAistudioImageVersions` 方法

### 阶段3: Resource 测试
- [ ] 生成 `resource_apsarastack_aistudio_image_test.go`
  - [ ] 推断依赖资源（ACR 实例/仓库等）
  - [ ] 生成测试前置资源模板
  - [ ] 生成 `TestAccAlibabacloudStackAistudioImage_basic` 测试函数
  - [ ] 生成 `TestAccAlibabacloudStackAistudioImage_Update` 测试函数

### 阶段4: DataSource 代码
- [ ] 生成 `data_source_apsarastack_aistudio_images.go`
  - [ ] 包含 `ids` 过滤字段
  - [ ] 包含 `name_regex` 过滤字段
  - [ ] Read 方法实现

### 阶段5: DataSource 测试
- [ ] 生成 `data_source_apsarastack_aistudio_images_test.go`
  - [ ] 基于 Resource 测试适配

### 阶段6: 文档生成
- [ ] 生成中文 Resource 文档
- [ ] 生成英文 Resource 文档
- [ ] 生成中文 DataSource 文档
- [ ] 生成英文 DataSource 文档

### 额外工作
- [ ] `provider.go` 注册新资源
- [ ] `go fmt` + `goimports` 格式化
- [ ] 编译验证
- [ ] 真机测试（236E 环境）

---

## 四、输出文件清单

| 文件 | 路径 | 说明 |
|------|------|------|
| Resource 代码 | `alibabacloudstack/resource_apsarastack_aistudio_image.go` | 新增 |
| Resource 测试 | `alibabacloudstack/resource_apsarastack_aistudio_image_test.go` | 新增 |
| DataSource 代码 | `alibabacloudstack/data_source_apsarastack_aistudio_images.go` | 新增 |
| DataSource 测试 | `alibabacloudstack/data_source_apsarastack_aistudio_images_test.go` | 新增 |
| Service 代码 | `alibabacloudstack/service_apsarastack_aistudio.go` | 追加 |
| Provider 注册 | `alibabacloudstack/provider.go` | 修改 |
| 中文 Resource 文档 | `website/docs_zh-Hans/r/aistudio_image.html.markdown` | 新增 |
| 英文 Resource 文档 | `website/docs/r/aistudio_image.html.markdown` | 新增 |
| 中文 DataSource 文档 | `website/docs_zh-Hans/d/aistudio_images.html.markdown` | 新增 |
| 英文 DataSource 文档 | `website/docs/d/aistudio_images.html.markdown` | 新增 |

---

## 五、数据示例

### Create 请求 Body
```json
{
  "imageName": "pytorch-training-v2",
  "imageVersion": "v2.1.0",
  "imageDesc": "PyTorch 2.1 training image with CUDA 12.1",
  "imageNamespace": "aistudio",
  "imageRepo": "pytorch",
  "imageRepoTag": "2.1.0-cuda12.1",
  "frameWork": 1,
  "clusterType": 1,
  "gpuDriver": "NVIDIA",
  "gpuManufacturerList": ["NVIDIA"],
  "useCaseList": ["training", "inference"],
  "availableService": 1,
  "imageSize": "5GB"
}
```

### Update 请求 Body
```json
{
  "imageId": "img-xxx",
  "imageVersion": "v2.1.0",
  "imageName": "pytorch-training-v2-renamed",
  "imageDesc": "Updated description",
  "targetVersion": "v2.2.0",
  "useCaseList": ["training", "inference", "finetune"]
}
```

### Delete 请求
```
# Step 1: List versions
GET /image/listImageVersions?imageId=img-xxx

# Step 2: Delete each version
DELETE /image/deleteCustomImage?imageVersionId=imgv-xxx
DELETE /image/deleteCustomImage?imageVersionId=imgv-yyy
```

### Read 响应（ListImages 过滤）
```json
{
  "data": [
    {
      "imageId": "img-xxx",
      "imageName": "pytorch-training-v2",
      "imageDesc": "PyTorch 2.1 training image",
      "imageVersionCount": 3,
      "frameWork": 1,
      "availableService": 1,
      "gmtCreated": "2024-01-01 00:00:00",
      "gmtModified": "2024-01-01 00:00:00",
      "regionId": "cn-neimeng-236e-d01",
      "aliyunUid": "123456789",
      "archs": [{"tagCode": "x86", "tagName": "x86_64"}],
      "gpuManufacturerList": [{"tagCode": "NVIDIA", "tagName": "NVIDIA"}],
      "useCaseList": ["training", "inference"]
    }
  ]
}
```

---

## 六、参考代码

### 现有参考资源
- `alibabacloudstack/resource_apsarastack_aistudio_online_service.go`
- `alibabacloudstack/service_apsarastack_aistudio.go`
- `alibabacloudstack/data_source_apsarastack_aistudio_online_services.go`

### 关键模式
- SDK 调用: `client.DoTeaRequest(method, popcode, version, apiname, pathpattern, headers, query, body)`
- 错误处理: `errmsgs.GetNotFoundErrorFromString()`, `errmsgs.WrapError()`
- 状态等待: `BuildStateConf()` + `resource.StateRefreshFunc`
- JSON 参数: `aistudioJSONParam()` 处理 Json 类型参数
