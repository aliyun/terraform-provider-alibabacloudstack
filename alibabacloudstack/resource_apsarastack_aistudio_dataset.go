package alibabacloudstack

import (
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
			"region_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"data_source": {
				Type:         schema.TypeInt,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 2),
				Description:  "Storage type: 0=OSS, 1=CPFS, 2=APFS",
			},
			"data_type": {
				Type:         schema.TypeInt,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 4),
				Description:  "Data format: 0=Image, 1=Text, 2=Video, 3=Audio, 4=Custom",
			},
			"dataset_type": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      0,
				ForceNew:     true,
				ValidateFunc: validation.IntBetween(0, 1),
				Description:  "Dataset type: 0=Training, 1=Evaluation",
			},
			"share_type": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      2,
				ValidateFunc: validation.IntBetween(0, 2),
				Description:  "Share scope: 0=ResourceGroup, 1=Organization, 2=OrganizationAndSub",
			},
			"data_sub_process_task_type": {
				Type:     schema.TypeInt,
				Optional: true,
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
			"filebrowser": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"sfm_data_path": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"init_result_path": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"filebrowser_data": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"file_url": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"select_dataset": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Base on existing dataset ID to create",
			},
			"dataset_version": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Default:  "v1",
			},
			"dataset_id": {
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
			"data_process_task_type": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"data_sub_process_task_type_computed": {
				Type:     schema.TypeInt,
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
	request["regionId"] = d.Get("region_id").(string)
	request["dataSource"] = d.Get("data_source").(int)
	request["dataType"] = d.Get("data_type").(int)
	request["datasetType"] = d.Get("dataset_type").(int)
	request["shareType"] = d.Get("share_type").(int)
	request["datasetVersion"] = d.Get("dataset_version").(string)

	if v, ok := d.GetOk("dataset_description"); ok {
		request["datasetDescription"] = v.(string)
	}
	if v, ok := d.GetOk("data_sub_process_task_type"); ok {
		request["dataSubProcessTaskType"] = v.(int)
	}
	if v, ok := d.GetOk("is_directory"); ok {
		request["isDirectory"] = v.(int)
	}
	if v, ok := d.GetOk("source_type"); ok {
		request["sourceType"] = v.(int)
	}
	if v, ok := d.GetOk("filebrowser"); ok {
		request["filebrowser"] = v.(string)
	}
	if v, ok := d.GetOk("sfm_data_path"); ok {
		request["sfmDataPath"] = v.(string)
	}
	if v, ok := d.GetOk("init_result_path"); ok {
		request["initResultPath"] = v.(string)
	}
	if v, ok := d.GetOk("filebrowser_data"); ok {
		request["filebrowserData"] = v.(string)
	}
	if v, ok := d.GetOk("file_url"); ok {
		request["fileUrl"] = v.(string)
	}
	if v, ok := d.GetOk("select_dataset"); ok {
		request["selectDataset"] = v.(string)
	}

	id, err := aistudioService.CreateAistudioDataset(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}

	d.SetId(id)
	return resourceAlibabacloudStackAistudioDatasetRead(d, meta)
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
	d.Set("data_type", object["dataType"])
	d.Set("dataset_type", object["datasetType"])
	d.Set("share_type", object["shared"])
	d.Set("latest_version", object["latestVersion"])
	d.Set("version_count", object["versionCount"])
	d.Set("dataset_gmt_create", object["datasetGmtCreate"])
	d.Set("gmt_modified", object["gmtModified"])
	d.Set("aliyun_uid", object["aliyunUid"])
	d.Set("data_process_task_type", object["dataProcessTaskType"])
	d.Set("data_sub_process_task_type_computed", object["dataSubProcessTaskType"])

	return nil
}

func resourceAlibabacloudStackAistudioDatasetUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	update := false
	request := map[string]interface{}{}
	request["datasetId"] = d.Id()

	if d.HasChange("dataset_name") {
		update = true
		request["datasetName"] = d.Get("dataset_name").(string)
	}
	if d.HasChange("dataset_description") {
		update = true
		request["datasetDescription"] = d.Get("dataset_description").(string)
	}
	if d.HasChange("share_type") {
		update = true
		request["shareType"] = d.Get("share_type").(int)
	}

	if update {
		if err := aistudioService.ModifyAistudioDataset(d.Id(), request); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	return resourceAlibabacloudStackAistudioDatasetRead(d, meta)
}

func resourceAlibabacloudStackAistudioDatasetDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	if err := aistudioService.DeleteAistudioDataset(d.Id()); err != nil {
		return errmsgs.WrapError(err)
	}

	return nil
}
