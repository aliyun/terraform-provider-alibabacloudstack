package alibabacloudstack

import (
	"regexp"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlibabacloudStackAistudioDatasets() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackAistudioDatasetsRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Computed: true,
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"dataset_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"data_source": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"data_type": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"dataset_type": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"datasets": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"dataset_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dataset_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"dataset_description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"region_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"data_source": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"data_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"dataset_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"share_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"latest_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"version_count": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"dataset_gmt_create": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gmt_modified": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"aliyun_uid": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"data_process_task_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"data_sub_process_task_type": {
							Type:     schema.TypeInt,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackAistudioDatasetsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request := map[string]interface{}{
		"pageIndex": 1,
		"pageSize":  100,
	}

	if v, ok := d.GetOk("dataset_name"); ok {
		request["datasetName"] = v.(string)
	}
	if v, ok := d.GetOk("data_source"); ok {
		request["dataSource"] = v.(int)
	}
	if v, ok := d.GetOk("data_type"); ok {
		request["dataType"] = v.(int)
	}
	if v, ok := d.GetOk("dataset_type"); ok {
		request["datasetType"] = v.(int)
	}

	var nameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errmsgs.WrapError(err)
		}
		nameRegex = r
	}

	idsMap := make(map[string]bool)
	if v, ok := d.GetOk("ids"); ok {
		for _, id := range v.([]interface{}) {
			idsMap[id.(string)] = true
		}
	}

	var objects []map[string]interface{}
	pageIndex := 1
	for {
		request["pageIndex"] = pageIndex
		response, err := aistudioService.ListAistudioDatasets(request)
		if err != nil {
			return errmsgs.WrapError(err)
		}

		items, ok := response["data"].([]interface{})
		if !ok {
			break
		}

		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}

			id := ""
			if v, ok := object["datasetId"].(string); ok {
				id = v
			}

			if len(idsMap) > 0 && !idsMap[id] {
				continue
			}

			if nameRegex != nil {
				name := ""
				if v, ok := object["datasetName"].(string); ok {
					name = v
				}
				if !nameRegex.MatchString(name) {
					continue
				}
			}

			objects = append(objects, object)
		}

		total := mustToInt(response["totalCount"])
		if len(items) == 0 || pageIndex*100 >= total {
			break
		}
		pageIndex++
	}

	ids := make([]string, 0, len(objects))
	s := make([]map[string]interface{}, 0, len(objects))
	for _, object := range objects {
		id := ""
		if v, ok := object["datasetId"].(string); ok {
			id = v
		}
		ids = append(ids, id)

		mapping := map[string]interface{}{
			"dataset_id":                 id,
			"dataset_name":               object["datasetName"],
			"dataset_description":        object["datasetDescription"],
			"region_id":                  object["regionId"],
			"data_source":                object["dataSource"],
			"data_type":                  object["dataType"],
			"dataset_type":               object["datasetType"],
			"share_type":                 object["shared"],
			"latest_version":             object["latestVersion"],
			"version_count":              object["versionCount"],
			"dataset_gmt_create":         object["datasetGmtCreate"],
			"gmt_modified":               object["gmtModified"],
			"aliyun_uid":                 object["aliyunUid"],
			"data_process_task_type":     object["dataProcessTaskType"],
			"data_sub_process_task_type": object["dataSubProcessTaskType"],
		}

		s = append(s, mapping)
	}

	d.SetId(dataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errmsgs.WrapError(err)
	}
	if err := d.Set("datasets", s); err != nil {
		return errmsgs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), s); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	return nil
}
