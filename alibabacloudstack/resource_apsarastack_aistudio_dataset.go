package alibabacloudstack

import (
	"encoding/json"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackAistudioDataset() *schema.Resource {
	resource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"dataset_name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 128),
			},
			"dataset_description": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringLenBetween(2, 256),
			},
			"dataset_type": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      0,
				ValidateFunc: validation.IntBetween(0, 1),
				Description:  "Dataset type: 0=Training, 1=Evaluation",
			},
			"data_type": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 4),
				Description:  "Data format: 0=Image, 1=Text, 2=Video, 3=Audio, 4=Custom",
			},
			"data_source": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 2),
				Description:  "Storage type: 0=OSS, 1=CPFS, 2=APFS",
			},
			"data_path": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"is_directory": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"source_type": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"data_process_options": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"source_info": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "JSON string for source info configuration",
			},
			"version_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dataset_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Dataset version, used in update operation",
			},
			"dataset_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"region_id": {
				Type:     schema.TypeString,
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
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackAistudioDatasetCreate, resourceAlibabacloudStackAistudioDatasetRead, resourceAlibabacloudStackAistudioDatasetUpdate, resourceAlibabacloudStackAistudioDatasetDelete)
	return resource
}

func resourceAlibabacloudStackAistudioDatasetCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request := map[string]interface{}{}
	request["datasetName"] = d.Get("dataset_name").(string)
	request["datasetType"] = d.Get("dataset_type").(int)
	request["dataType"] = d.Get("data_type").(int)
	request["dataSource"] = d.Get("data_source").(int)
	request["sourceType"] = d.Get("source_type").(int)
	request["isDirectory"] = d.Get("is_directory").(int)
	request["dataPath"] = d.Get("data_path").(string)

	if v, ok := d.GetOk("dataset_description"); ok {
		request["datasetDescription"] = v.(string)
	}
	if v, ok := d.GetOk("data_process_options"); ok {
		request["dataProcessOptions"] = v.(string)
	}
	if v, ok := d.GetOk("source_info"); ok {
		sourceInfo := make(map[string]interface{})
		if err := json.Unmarshal([]byte(v.(string)), &sourceInfo); err != nil {
			return errmsgs.WrapErrorf(err, "source_info must be a JSON object, got: %v", v.(string))
		}
		request["sourceInfo"] = sourceInfo
	}
	if v, ok := d.GetOk("version_description"); ok {
		request["versionDescription"] = v.(string)
	}

	id, err := aistudioService.CreateAistudioDataset(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}

	d.SetId(id)
	return nil
}

func resourceAlibabacloudStackAistudioDatasetRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	object, err := aistudioService.DescribeAistudioDataset(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alibabacloudstack_aistudio_dataset aistudioService.DescribeAistudioDataset Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("dataset_id", object["datasetId"])
	d.Set("dataset_name", object["datasetName"])
	d.Set("dataset_description", object["datasetDescription"])
	d.Set("region_id", object["regionId"])
	d.Set("data_source", object["dataSource"])
	d.Set("latest_version", object["latestVersion"])
	d.Set("version_count", object["versionCount"])
	d.Set("dataset_gmt_create", object["datasetGmtCreate"])
	d.Set("gmt_modified", object["gmtModified"])
	d.Set("aliyun_uid", object["aliyunUid"])

	return nil
}

func resourceAlibabacloudStackAistudioDatasetUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	update := false
	request := map[string]interface{}{}

	if d.HasChange("dataset_name") {
		update = true
		request["datasetName"] = d.Get("dataset_name").(string)
	}
	if d.HasChange("dataset_description") {
		update = true
		// UpdateDataset uses "description" instead of "datasetDescription"
		request["description"] = d.Get("dataset_description").(string)
	}
	if d.HasChange("dataset_version") {
		update = true
		request["datasetVersion"] = d.Get("dataset_version").(string)
	}
	if d.HasChange("version_description") {
		update = true
		request["versionDescription"] = d.Get("version_description").(string)
	}
	if d.HasChange("dataset_type") {
		update = true
		request["datasetType"] = d.Get("dataset_type").(int)
	}

	if update {
		if err := aistudioService.ModifyAistudioDataset(d.Id(), request); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	return nil
}

func resourceAlibabacloudStackAistudioDatasetDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	if err := aistudioService.DeleteAistudioDataset(d.Id()); err != nil {
		return errmsgs.WrapError(err)
	}

	return nil
}
