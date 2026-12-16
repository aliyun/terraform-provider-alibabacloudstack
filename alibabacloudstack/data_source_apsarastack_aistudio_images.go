package alibabacloudstack

import (
	"fmt"
	"regexp"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioImageDSStringFilters maps the datasource filter attributes onto the
// query parameter names of ListImages.
var aistudioImageDSStringFilters = map[string]string{
	"image_id":      "imageId",
	"image_name":    "imageName",
	"gpu_driver":    "gpuDriver",
	"image_address": "imageAddress",
}

func dataSourceAlibabacloudStackAistudioImages() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackAistudioImagesRead,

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
			// A collection left behind by a version delete keeps reporting
			// imageVersionCount=0 in ListImages, so callers usually want them hidden.
			"version_state": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "with_versions",
				ValidateFunc: validation.StringInSlice([]string{"with_versions", "without_versions", "all"}, false),
			},
			"image_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"gpu_driver": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_address": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"frame_work": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"cluster_type": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"available_service": {
				Type:     schema.TypeInt,
				Optional: true,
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
			"images": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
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
						"image_desc": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"image_version_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"frame_work": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"available_service": {
							Type:     schema.TypeInt,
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
						"gmt_created": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gmt_modified": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"image_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackAistudioImagesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request := map[string]interface{}{}
	for attr, wire := range aistudioImageDSStringFilters {
		if v, ok := d.GetOk(attr); ok {
			request[wire] = v.(string)
		}
	}
	if v, ok := d.GetOkExists("frame_work"); ok {
		request["frameWork"] = v.(int)
	}
	if v, ok := d.GetOkExists("cluster_type"); ok {
		request["clusterType"] = v.(int)
	}
	if v, ok := d.GetOkExists("available_service"); ok {
		request["availableService"] = v.(int)
	}
	if v, ok := d.GetOk("order_by_field"); ok {
		request["orderByField"] = v.(string)
	}
	if v, ok := d.GetOk("sort_order"); ok {
		request["sortOrder"] = v.(string)
	}

	idsMap := getIdsStringFilter(d)
	var nameRegex *regexp.Regexp
	if regex, ok := d.GetOk("name_regex"); ok {
		nameRegex = regexp.MustCompile(regex.(string))
	}

	var images []map[string]interface{}
	var ids []string
	pageIndex := 1
	for {
		request["pageIndex"] = pageIndex
		request["pageSize"] = 100

		response, err := aistudioService.ListAistudioImages(request)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		items, _ := response["data"].([]interface{})
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			id, _ := object["imageId"].(string)
			if len(idsMap) > 0 {
				if _, exist := idsMap[id]; !exist {
					continue
				}
			}
			if nameRegex != nil && !nameRegex.MatchString(fmt.Sprint(object["imageName"])) {
				continue
			}
			switch d.Get("version_state").(string) {
			case "with_versions":
				if mustToInt(object["imageVersionCount"]) == 0 {
					continue
				}
			case "without_versions":
				if mustToInt(object["imageVersionCount"]) != 0 {
					continue
				}
			}
			record := newAistudioImageRecord(object)
			images = append(images, record)
			ids = append(ids, id)
		}

		total := mustToInt(response["totalCount"])
		if len(items) == 0 || pageIndex*100 >= total {
			break
		}
		pageIndex++
	}

	d.SetId(dataResourceIdHash(ids))
	if err := d.Set("images", images); err != nil {
		return errmsgs.WrapError(err)
	}
	if err := d.Set("ids", ids); err != nil {
		return errmsgs.WrapError(err)
	}
	return nil
}

// newAistudioImageRecord projects one ListImages item onto the datasource output.
func newAistudioImageRecord(object map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"id":                  object["imageId"],
		"image_id":            object["imageId"],
		"image_name":          fmt.Sprint(object["imageName"]),
		"image_desc":          fmt.Sprint(object["imageDesc"]),
		"image_version_count": mustToInt(object["imageVersionCount"]),
		"frame_work":          mustToInt(object["frameWork"]),
		"available_service":   mustToInt(object["availableService"]),
		"region_id":           fmt.Sprint(object["regionId"]),
		"aliyun_uid":          fmt.Sprint(object["aliyunUid"]),
		"gmt_created":         fmt.Sprint(object["gmtCreated"]),
		"gmt_modified":        fmt.Sprint(object["gmtModified"]),
		"image_status":        fmt.Sprint(object["imageStatus"]),
	}
}
