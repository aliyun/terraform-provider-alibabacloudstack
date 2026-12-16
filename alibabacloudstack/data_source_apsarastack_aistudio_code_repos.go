package alibabacloudstack

import (
	"regexp"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioCodeRepoDSStringFilters maps the datasource filter attributes onto the
// query parameter names of ListCodeRepo.
var aistudioCodeRepoDSStringFilters = map[string]string{
	"code_repo_id":   "codeRepoId",
	"code_repo_name": "codeRepoName",
}

func dataSourceAlibabacloudStackAistudioCodeRepos() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackAistudioCodeReposRead,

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
			"code_repo_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"code_repo_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"code_repo_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"code_repos": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"code_repo_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"code_repo_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"code_repo_path": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"code_repo_size": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"code_repo_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"code_repo_source": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"shared": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackAistudioCodeReposRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request := map[string]interface{}{}
	for attr, wire := range aistudioCodeRepoDSStringFilters {
		if v, ok := d.GetOk(attr); ok {
			request[wire] = v.(string)
		}
	}
	if v, ok := d.GetOk("code_repo_type"); ok {
		request["codeRepoType"] = v.(string)
	}

	idsMap := getIdsStringFilter(d)
	var nameRegex *regexp.Regexp
	if regex, ok := d.GetOk("name_regex"); ok {
		nameRegex = regexp.MustCompile(regex.(string))
	}

	var codeRepos []map[string]interface{}
	var ids []string
	pageIndex := 1
	for {
		request["pageIndex"] = pageIndex
		request["pageSize"] = 100

		response, err := aistudioService.ListAistudioCodeRepos(request)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		items, _ := response["data"].([]interface{})
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			id, _ := object["codeRepoId"].(string)
			if len(idsMap) > 0 {
				if _, exist := idsMap[id]; !exist {
					continue
				}
			}
			if nameRegex != nil && !nameRegex.MatchString(aistudioStringField(object, "codeRepoName")) {
				continue
			}
			record := newAistudioCodeRepoRecord(object)
			codeRepos = append(codeRepos, record)
			ids = append(ids, id)
		}

		total := mustToInt(response["totalCount"])
		if len(items) == 0 || pageIndex*100 >= total {
			break
		}
		pageIndex++
	}

	d.SetId(dataResourceIdHash(ids))
	if err := d.Set("code_repos", codeRepos); err != nil {
		return errmsgs.WrapError(err)
	}
	if err := d.Set("ids", ids); err != nil {
		return errmsgs.WrapError(err)
	}
	return nil
}

// newAistudioCodeRepoRecord projects one ListCodeRepo item onto the datasource output.
func newAistudioCodeRepoRecord(object map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"id":               aistudioStringField(object, "codeRepoId"),
		"code_repo_id":     aistudioStringField(object, "codeRepoId"),
		"code_repo_name":   aistudioStringField(object, "codeRepoName"),
		"description":      aistudioStringField(object, "description"),
		"code_repo_path":   aistudioStringField(object, "codeRepoPath"),
		"code_repo_size":   aistudioStringField(object, "codeRepoSize"),
		"code_repo_type":   aistudioStringField(object, "codeRepoType"),
		"code_repo_source": aistudioStringField(object, "codeRepoSource"),
		"shared":           aistudioStringField(object, "shared"),
	}
}
