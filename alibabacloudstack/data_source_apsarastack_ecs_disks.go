package alibabacloudstack

import (
	"encoding/json"
	"regexp"
	"strconv"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlibabacloudStackDisks() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackDisksRead,

		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				ForceNew: true,
				MinItems: 1,
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
				ForceNew:     true,
			},
			"type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"system", "data"}, false),
			},
			"category": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"cloud", "cloud_efficiency", "cloud_ssd", "cloud_pperf", "cloud_sperf", "cloud_essd"}, false),
				Default:      DiskAll,
			},

			"instance_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"output_file": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "The 'output_file' field has been deprecated and is scheduled for removal in version 3.19.0. To write content to a file, use the 'local_file' provider instead.",
			},
			"tags": tagsSchema(),

			// Computed values
			"disks": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},

						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"availability_zone": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"category": {
							Type:     schema.TypeString,
							Computed: true,
						},

						"size": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"image_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"snapshot_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"creation_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"attached_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"detached_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"kms_key_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"expiration_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"storage_set_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tags": tagsSchema(),
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackDisksRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)

	request := client.NewCommonRequest("POST", "Ecs", "2014-05-26", "DescribeDisks", "")
	request.Headers["Content-Type"] = requests.Json
	mergeMaps(request.QueryParams, map[string]string{
		"PageSize":   "50",
		"PageNumber": "1",
	})

	if v, ok := d.GetOk("ids"); ok && len(v.([]interface{})) > 0 {
		request.QueryParams["DiskIds"] = convertListToJsonString(v.([]interface{}))
	}
	if v, ok := d.GetOk("type"); ok && v.(string) != "" {
		request.QueryParams["DiskType"] = v.(string)
	}
	if v, ok := d.GetOk("category"); ok && v.(string) != "" {
		request.QueryParams["DiskCategory"] = v.(string)
	}
	if v, ok := d.GetOk("instance_id"); ok && v.(string) != "" {
		request.QueryParams["InstanceId"] = v.(string)
	}
	if v, ok := d.GetOk("tags"); ok {
		var tags []ecs.DescribeDisksTag

		for key, value := range v.(map[string]interface{}) {
			tags = append(tags, ecs.DescribeDisksTag{
				Key:   key,
				Value: value.(string),
			})
		}
		tags_json, _ := json.Marshal(tags)
		request.QueryParams["Tag"] = string(tags_json)
	}

	var allDisks []interface{}
	resp := make(map[string]interface{})
	for {
		bresponse, err := client.ProcessCommonRequest(request)
		if err != nil {
			if bresponse == nil {
				return errmsgs.WrapErrorf(err, "Process Common Request Failed")
			}
			errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_disks", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		}
		err = json.Unmarshal(bresponse.GetHttpContentBytes(), &resp)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.DataDefaultErrorMsg, "alibabacloudstack_disks", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR)
		}
		disksMap, ok := resp["Disks"].(map[string]interface{})
		if !ok || disksMap == nil {
			break
		}
		disksList, ok := disksMap["Disk"].([]interface{})
		if !ok || len(disksList) < 1 {
			break
		}
		for _, disk := range disksList {
			allDisks = append(allDisks, disk)
		}

		if len(disksList) < 50 {
			break
		}

		pageNumber, _ := strconv.Atoi(request.QueryParams["PageNumber"])
		pageNumber++
		request.QueryParams["PageNumber"] = strconv.Itoa(pageNumber)
	}

	var filteredDisksTemp []interface{}

	nameRegex, nameRegexOk := d.GetOk("name_regex")

	if v, ok := d.GetOk("type"); ok && (v.(string) == "system" || v.(string) == "data") {
		for _, disk := range allDisks {
			if diskMap, ok := disk.(map[string]interface{}); ok {
				if diskType, ok := diskMap["Type"].(string); ok && diskType == v.(string) {
					filteredDisksTemp = append(filteredDisksTemp, disk)
				}
			}
		}
		allDisks = filteredDisksTemp
		filteredDisksTemp = make([]interface{}, 0)
	}
	if nameRegexOk && nameRegex.(string) != "" {
		var r *regexp.Regexp
		if nameRegexStr, ok := nameRegex.(string); ok && nameRegexStr != "" {
			r = regexp.MustCompile(nameRegexStr)
		}
		for _, disk := range allDisks {
			if diskMap, ok := disk.(map[string]interface{}); ok {
				diskName, _ := diskMap["DiskName"].(string)
				if r != nil && !r.MatchString(diskName) {
					continue
				}
				filteredDisksTemp = append(filteredDisksTemp, disk)
			}
		}
	} else {
		filteredDisksTemp = allDisks
	}
	return disksDescriptionAttributes(d, filteredDisksTemp, meta)
}

func disksDescriptionAttributes(d *schema.ResourceData, disks []interface{}, meta interface{}) error {

	var ids []string
	var s []map[string]interface{}
	for _, diskdata := range disks {
		disk := diskdata.(map[string]interface{})
		var tag []ecs.Tag
		if tagsRaw, ok := disk["Tags"].(map[string]interface{}); ok && tagsRaw != nil {
			if tagList, ok := tagsRaw["Tag"].([]interface{}); ok && len(tagList) > 0 {
				for _, v := range tagList {
					if v != nil {
						tagMap, ok := v.(map[string]interface{})
						if !ok {
							continue
						}
						tagKey, _ := tagMap["TagKey"].(string)
						tagValue, _ := tagMap["TagValue"].(string)
						tag = append(tag, ecs.Tag{
							TagKey:   tagKey,
							TagValue: tagValue,
						})
					}
				}
			}
		}
		mapping := map[string]interface{}{
			"id":                getStringValue(disk, "DiskId"),
			"name":              getStringValue(disk, "DiskName"),
			"description":       getStringValue(disk, "Description"),
			"region_id":         getStringValue(disk, "RegionId"),
			"availability_zone": getStringValue(disk, "ZoneId"),
			"status":            getStringValue(disk, "Status"),
			"type":              getStringValue(disk, "Type"),
			"category":          getStringValue(disk, "Category"),
			"size":              getIntValue(disk, "Size"),
			"image_id":          getStringValue(disk, "ImageId"),
			"snapshot_id":       getStringValue(disk, "SourceSnapshotId"),
			"instance_id":       getStringValue(disk, "InstanceId"),
			"creation_time":     getStringValue(disk, "CreationTime"),
			"attached_time":     getStringValue(disk, "AttachedTime"),
			"detached_time":     getStringValue(disk, "DetachedTime"),
			"expiration_time":   getStringValue(disk, "ExpiredTime"),
			"storage_set_id":    getStringValue(disk, "StorageSetId"),
			"kms_key_id":        getStringValue(disk, "KMSKeyId"),
			"tags":              ecsTagsToMap(tag),
		}
		ids = append(ids, getStringValue(disk, "DiskId"))
		s = append(s, mapping)
	}

	d.SetId(dataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errmsgs.WrapError(err)
	}
	if err := d.Set("disks", s); err != nil {
		return errmsgs.WrapError(err)
	}

	// create a json file in current directory and write data source to it.
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), s); err != nil {
			return err
		}
	}
	return nil
}

func getStringValue(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getIntValue(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		case int64:
			return int(val)
		}
	}
	return 0
}
