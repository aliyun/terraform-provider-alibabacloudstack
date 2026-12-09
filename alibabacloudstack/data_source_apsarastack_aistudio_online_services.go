package alibabacloudstack

import (
	"fmt"
	"regexp"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioOnlineServiceDSStringFilters maps the datasource filter attributes
// onto the query parameter names of ListOnlineService.
var aistudioOnlineServiceDSStringFilters = map[string]string{
	"service_name":     "serviceName",
	"quota_id":         "quotaId",
	"quota_name":       "quotaName",
	"image_id":         "imageId",
	"image_name":       "imageName",
	"model_id":         "modelId",
	"model_name":       "modelName",
	"storage_path":     "storagePath",
	"resource_pool_id": "resourcePoolId",
	"cluster_id":       "clusterId",
	"service_category": "serviceCategory",
}

func dataSourceAlibabacloudStackAistudioOnlineServices() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackAistudioOnlineServicesRead,

		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"service_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"quota_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"quota_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"model_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"model_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"storage_path": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_pool_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"cluster_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"service_category": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"access_type_filter": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntInSlice([]int{0, 1, 2}),
			},
			"order_by_field": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"sort_order": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"asc", "desc"}, false),
			},
			"online_services": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_desc": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"served_model_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_deploy_mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_category": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"quota_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"quota_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"resource_pool_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cluster_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cluster_ip": {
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
						"aliyun_sub_uid": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"image_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"image_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"image_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"start_command": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_port": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"api_port": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_address": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_dns": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ha_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"cpu_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"mem_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"shared_mem_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"gpu_mem_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"gpu_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"gpu_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"instance_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"replicas_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"access_type": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"rdma_switch": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"model_mount_list": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"storage_mount_list": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackAistudioOnlineServicesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request := map[string]interface{}{}
	for attr, wire := range aistudioOnlineServiceDSStringFilters {
		if v, ok := d.GetOk(attr); ok {
			request[wire] = v.(string)
		}
	}
	if v, ok := d.GetOkExists("access_type_filter"); ok {
		request["accessTypeFilter"] = v.(int)
	}
	if v, ok := d.GetOk("order_by_field"); ok {
		request["orderByField"] = v.(string)
	}
	if v, ok := d.GetOk("sort_order"); ok {
		request["sortOrder"] = v.(string)
	}

	// ListOnlineService is paged, so walk the pages until the reported total is
	// reached. pageSize is capped at 100 to stay within the gateway limit.
	idsMap := getIdsStringFilter(d)
	var nameRegex *regexp.Regexp
	if regex, ok := d.GetOk("name_regex"); ok {
		nameRegex = regexp.MustCompile(regex.(string))
	}

	var onlineServices []map[string]interface{}
	var ids []string
	pageIndex := 1
	for {
		request["pageIndex"] = pageIndex
		request["pageSize"] = 100

		response, err := aistudioService.ListAistudioOnlineServices(request)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		items, _ := response["data"].([]interface{})
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			id, _ := object["serviceId"].(string)
			if len(idsMap) > 0 {
				if _, exist := idsMap[id]; !exist {
					continue
				}
			}
			if nameRegex != nil && !nameRegex.MatchString(fmt.Sprint(object["serviceName"])) {
				continue
			}
			record, err := newAistudioOnlineServiceRecord(object)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			onlineServices = append(onlineServices, record)
			ids = append(ids, id)
		}

		total := mustToInt(response["totalCount"])
		if len(items) == 0 || pageIndex*100 >= total {
			break
		}
		pageIndex++
	}

	d.SetId(dataResourceIdHash(ids))
	if err := d.Set("online_services", onlineServices); err != nil {
		return errmsgs.WrapError(err)
	}
	if err := d.Set("ids", ids); err != nil {
		return errmsgs.WrapError(err)
	}
	return nil
}

// newAistudioOnlineServiceRecord projects one ListOnlineService item onto the
// datasource output. Lifecycle state fields are intentionally left out.
func newAistudioOnlineServiceRecord(object map[string]interface{}) (map[string]interface{}, error) {
	modelMountList, err := convertArrayObjectToJsonString(object["modelMountList"])
	if err != nil {
		return nil, errmsgs.WrapErrorf(err, "marshal modelMountList")
	}
	storageMountList, err := convertArrayObjectToJsonString(object["storageMountList"])
	if err != nil {
		return nil, errmsgs.WrapErrorf(err, "marshal storageMountList")
	}

	return map[string]interface{}{
		"id":                  object["serviceId"],
		"service_id":          object["serviceId"],
		"service_name":        fmt.Sprint(object["serviceName"]),
		"service_desc":        fmt.Sprint(object["serviceDesc"]),
		"served_model_name":   fmt.Sprint(object["servedModelName"]),
		"service_deploy_mode": fmt.Sprint(object["serviceDeployMode"]),
		"service_category":    fmt.Sprint(object["serviceCategory"]),
		"quota_id":            fmt.Sprint(object["quotaId"]),
		"quota_name":          fmt.Sprint(object["quotaName"]),
		"resource_pool_id":    fmt.Sprint(object["resourcePoolId"]),
		"cluster_id":          fmt.Sprint(object["clusterId"]),
		"cluster_ip":          fmt.Sprint(object["clusterIp"]),
		"region_id":           fmt.Sprint(object["regionId"]),
		"aliyun_uid":          fmt.Sprint(object["aliyunUid"]),
		"aliyun_sub_uid":      fmt.Sprint(object["aliyunSubUid"]),
		"image_id":            fmt.Sprint(object["imageId"]),
		"image_name":          fmt.Sprint(object["imageName"]),
		"image_version":       fmt.Sprint(object["imageVersion"]),
		"start_command":       fmt.Sprint(object["startCommand"]),
		"service_port":        fmt.Sprint(object["servicePort"]),
		"api_port":            fmt.Sprint(object["apiPort"]),
		"service_address":     fmt.Sprint(object["serviceAddress"]),
		"service_dns":         fmt.Sprint(object["svcName"]),
		"ha_type":             mustToInt(object["haType"]),
		"cpu_count":           mustToInt(object["cpuCount"]),
		"mem_count":           mustToInt(object["memCount"]),
		"shared_mem_count":    mustToInt(object["sharedMemCount"]),
		"gpu_mem_count":       mustToInt(object["gpuMemCount"]),
		"gpu_count":           mustToInt(object["gpuCount"]),
		"gpu_type":            mustToInt(object["gpuType"]),
		"instance_count":      mustToInt(object["instanceCount"]),
		"replicas_count":      mustToInt(object["replicasCount"]),
		"access_type":         object["accessType"],
		"rdma_switch":         object["rdmaSwitch"],
		"model_mount_list":    modelMountList,
		"storage_mount_list":  storageMountList,
	}, nil
}
