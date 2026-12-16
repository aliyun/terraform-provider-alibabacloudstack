package alibabacloudstack

import (
	"regexp"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAlibabacloudStackKmsKeys() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackKmsKeysRead,

		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				MinItems: 1,
			},

			"description_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},

			"status": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				// must contain a valid status, expected Enabled, Disabled, PendingDeletion
				ValidateFunc: validation.StringInSlice([]string{
					string(EnabledStatus),
					string(DisabledStatus),
					string(Pending),
				}, false),
			},

			"output_file": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "The 'output_file' field has been deprecated and is scheduled for removal in version 3.19.0. To write content to a file, use the 'local_file' provider instead.",
			},

			//Computed value
			"keys": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"arn": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"creation_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"delete_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"creator": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackKmsKeysRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	idsMap := getIdsStringFilter(d)

	var s []map[string]interface{}
	var ids []string
	var keyIds []string

	if len(idsMap) > 0 {
		keyIds = make([]string, 0, len(idsMap))
		found := make(map[string]struct{}, len(idsMap))
		pageNumber := 1
		for {
			response, err := kmsService.ListKmsKeys(PageSizeLarge, pageNumber)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			for _, key := range response.Keys.Key {
				if _, ok := idsMap[key.KeyId]; !ok {
					continue
				}
				if _, dup := found[key.KeyId]; dup {
					continue
				}
				found[key.KeyId] = struct{}{}
				keyIds = append(keyIds, key.KeyId)
			}
			if len(found) == len(idsMap) {
				break
			}
			if len(response.Keys.Key) < PageSizeLarge {
				break
			}
			pageNumber++
		}
	} else {
		pageNumber := 1
		for {
			response, err := kmsService.ListKmsKeys(PageSizeLarge, pageNumber)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			for _, key := range response.Keys.Key {
				keyIds = append(keyIds, key.KeyId)
			}
			if len(response.Keys.Key) < PageSizeLarge {
				break
			}
			pageNumber++
		}
	}

	descriptionRegex, ok := d.GetOk("description_regex")
	var r *regexp.Regexp
	if ok && descriptionRegex.(string) != "" {
		r = regexp.MustCompile(descriptionRegex.(string))
	}
	status, statusOk := d.GetOk("status")
	keyMetadatas, err := kmsService.DescribeKmsKeysForList(keyIds)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	for _, keyMetadata := range keyMetadatas {
		if r != nil && !r.MatchString(keyMetadata.Description) {
			continue
		}
		if statusOk && status != "" && status != keyMetadata.KeyState {
			continue
		}
		mapping := map[string]interface{}{
			"id":            keyMetadata.KeyId,
			"arn":           keyMetadata.Arn,
			"description":   keyMetadata.Description,
			"status":        keyMetadata.KeyState,
			"creation_date": keyMetadata.CreationDate,
			"delete_date":   keyMetadata.DeleteDate,
			"creator":       keyMetadata.Creator,
		}

		s = append(s, mapping)
		ids = append(ids, keyMetadata.KeyId)
	}

	d.SetId(dataResourceIdHash(ids))
	if err := d.Set("keys", s); err != nil {
		return errmsgs.WrapError(err)
	}
	if err := d.Set("ids", ids); err != nil {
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
