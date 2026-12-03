---
subcategory: "日志服务 SLS"
layout: "alibabacloudstack"
page_title: "Alibabacloudstack: alibabacloudstack_log_project"
sidebar_current: "docs-Alibabacloudstack-resource-log-project"
description: |-
  编排日志告警的项目
---

# alibabacloudstack_log_project

使用Provider配置的凭证在指定的资源集编排日志告警的项目。
项目是日志服务中的资源管理单元，用于隔离和控制资源。
您可以使用项目来管理应用程序的所有日志及其相关的日志源。

## 示例用法

### 基础用法

配置了 `popgw_domain` 时，SLS endpoint 将通过 `GetListClusters` POP 接口自动获取：
```hcl
provider "alibabacloudstack" {
  popgw_domain = "example.com"
  ...
}

resource "alibabacloudstack_log_project" "example" {
  name        = "tf-log"
  description = "created by terraform"
}
```

在未部署 `GetListClusters` 接口的环境中，需显式配置 SLS endpoint：
```hcl
provider "alibabacloudstack" {
  endpoints {
    sls     = "https://sls-console-region.example.com"
    slsdata = "https://data-region.sls-pub.example.com"
  }
  ...
}

resource "alibabacloudstack_log_project" "example" {
  name        = "tf-log"
  description = "created by terraform"
}
```

## 参数说明

支持以下参数：

* `name` - （必填，变更时强制重建）日志项目的名称。在您的阿里云账户内必须唯一。 修改此参数会强制重新创建资源。
* `description` - （可选）日志项目的描述信息。用于提供关于该项目的详细说明。
* `cluster_name` - （可选，Computed）日志项目所在的集群名称。此属性由 API 返回，无法手动设置。

## 属性说明

导出以下属性：

* `id` - 日志项目的唯一标识符。其值与 `name` 相同。
* `name` - 日志项目的名称。
* `description` - 日志项目的描述信息。与创建或更新时提供的 `description` 参数一 致。
* `cluster_name` - 日志项目所在的集群名称。

## 存量资源纳管

日志项目可以使用 name 进行导入，例如：

```
$ terraform import alibabacloudstack_log_project.example my-log-project
```
