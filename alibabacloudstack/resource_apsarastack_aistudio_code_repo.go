package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioCodeRepoStringAttrs maps the String-typed schema attributes onto their
// wire names for CreateCodeRepo and UpdateCodeRepo.
var aistudioCodeRepoStringAttrs = map[string]string{
	"code_repo_name": "codeRepoName",
	"code_repo_path": "codeRepoPath",
	"description":    "description",
	"storage_path":   "storagePath",
}

// aistudioCodeRepoComputedAttrs maps read-only attributes returned by ListCodeRepo.
var aistudioCodeRepoComputedAttrs = map[string]string{
	"code_repo_size": "codeRepoSize",
	"shared":         "shared",
}

func resourceAlibabacloudStackAistudioCodeRepo() *schema.Resource {
	resourceSchema := map[string]*schema.Schema{
		// Configurable string attributes.
		"code_repo_name": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"description": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 256),
		},
		"code_repo_source": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"data_source": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"storage_path": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"use_case_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsJSON,
		},

		// Computed attributes.
		"code_repo_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"code_repo_path": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"code_repo_size": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"code_repo_type": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"shared": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}

	codeRepoResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: resourceSchema,
	}
	setResourceFunc(codeRepoResource, resourceAlibabacloudStackAistudioCodeRepoCreate,
		resourceAlibabacloudStackAistudioCodeRepoRead,
		resourceAlibabacloudStackAistudioCodeRepoUpdate,
		resourceAlibabacloudStackAistudioCodeRepoDelete)
	return codeRepoResource
}

func buildAistudioCodeRepoRequest(d *schema.ResourceData) (map[string]interface{}, error) {
	request := map[string]interface{}{}

	for attr, wire := range aistudioCodeRepoStringAttrs {
		v := d.Get(attr).(string)
		if v == "" {
			continue
		}
		request[wire] = v
	}

	if v, ok := d.GetOk("code_repo_source"); ok {
		s := v.(string)
		if s != "" {
			if i, err := strconv.Atoi(s); err == nil {
				request["codeRepoSource"] = i
			}
		}
	}

	if v, ok := d.GetOk("data_source"); ok {
		s := v.(string)
		if s != "" {
			if i, err := strconv.Atoi(s); err == nil {
				request["storageSource"] = i
			}
		}
	}

	if v, ok := d.GetOk("use_case_list"); ok {
		value, convErr := aistudioJSONParam("use_case_list", v.(string))
		if convErr != nil {
			return nil, errmsgs.WrapError(convErr)
		}
		request["useCaseList"] = value
	}

	return request, nil
}

func resourceAlibabacloudStackAistudioCodeRepoCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request, err := buildAistudioCodeRepoRequest(d)
	if err != nil {
		return err
	}

	id, err := aistudioService.CreateAistudioCodeRepo(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(id)

	// Wait until the code repo is visible.
	err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		_, err := aistudioService.DescribeAistudioCodeRepo(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return resource.RetryableError(fmt.Errorf("waiting for code repo to be created"))
			}
			return resource.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return resourceAlibabacloudStackAistudioCodeRepoRead(d, meta)
}

func resourceAlibabacloudStackAistudioCodeRepoRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	object, err := aistudioService.DescribeAistudioCodeRepo(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[INFO] AistudioCodeRepo %s is not found, removing it from state", d.Id())
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("code_repo_id", d.Id())

	for attr, wire := range aistudioCodeRepoStringAttrs {
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}

	for attr, wire := range aistudioCodeRepoComputedAttrs {
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}

	if v, ok := object["codeRepoType"]; ok && v != nil {
		d.Set("code_repo_type", fmt.Sprint(v))
	}

	if v, ok := object["codeRepoSource"]; ok && v != nil {
		d.Set("code_repo_source", fmt.Sprint(v))
	}

	if v, ok := object["storageSource"]; ok && v != nil {
		d.Set("data_source", fmt.Sprint(v))
	}

	if v, ok := object["useCaseList"]; ok && v != nil {
		if list, ok := v.([]interface{}); ok && len(list) > 0 {
			// The API returns object array [{"tagCode":"training","tagName":"TRAINING"}]
			// but Terraform config uses simple string array ["training"].
			if first, ok := list[0].(map[string]interface{}); ok && first["tagCode"] != nil {
				var tagCodes []string
				for _, item := range list {
					if m, ok := item.(map[string]interface{}); ok {
						if tc, ok := m["tagCode"]; ok && tc != nil {
							tagCodes = append(tagCodes, fmt.Sprint(tc))
						}
					}
				}
				jsonBytes, _ := json.Marshal(tagCodes)
				if jsonBytes != nil {
					d.Set("use_case_list", string(jsonBytes))
				}
			} else {
				jsonBytes, _ := json.Marshal(list)
				if jsonBytes != nil {
					d.Set("use_case_list", string(jsonBytes))
				}
			}
		}
	}

	return nil
}

func resourceAlibabacloudStackAistudioCodeRepoUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	changed := false
	body := map[string]interface{}{
		"codeRepoId":   d.Id(),
		"codeRepoName": d.Get("code_repo_name").(string),
	}

	if d.HasChange("description") {
		changed = true
		v := d.Get("description").(string)
		body["description"] = v
	}

	if d.HasChange("use_case_list") {
		changed = true
		v, ok := d.GetOk("use_case_list")
		if ok {
			value, convErr := aistudioJSONParam("use_case_list", v.(string))
			if convErr != nil {
				return errmsgs.WrapError(convErr)
			}
			body["useCaseList"] = value
		}
	}

	if changed {
		if err := aistudioService.ModifyAistudioCodeRepo(body); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	return resourceAlibabacloudStackAistudioCodeRepoRead(d, meta)
}

func resourceAlibabacloudStackAistudioCodeRepoDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	if err := aistudioService.DeleteAistudioCodeRepo(d.Id()); err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}

	// Wait until the code repo is gone.
	err := resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		_, err := aistudioService.DescribeAistudioCodeRepo(d.Id())
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return nil
			}
			return resource.NonRetryableError(err)
		}
		return resource.RetryableError(fmt.Errorf("waiting for code repo %s to be deleted", d.Id()))
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return nil
}
