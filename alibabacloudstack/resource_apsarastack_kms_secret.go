package alibabacloudstack

import (
	"encoding/json"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackKmsSecret() *schema.Resource {
	resource := &schema.Resource{
		DeprecationMessage: "The 'alibabacloudstack_kms_secret' resource is unsupported on ApsaraStack and will be removed in version 3.21.0.",
		Schema: map[string]*schema.Schema{
			"arn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"encryption_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"force_delete_without_recovery": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"planned_delete_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"recovery_window_in_days": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  30,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("force_delete_without_recovery").(bool)
				},
			},
			"secret_data": {
				Type:      schema.TypeString,
				Required:  true,
				Sensitive: true,
			},
			"secret_data_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"text", "binary"}, false),
				Default:      "text",
			},
			"secret_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"tags": tagsSchema(),
			"version_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"version_stages": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackKmsSecretCreate, resourceAlibabacloudStackKmsSecretRead, resourceAlibabacloudStackKmsSecretUpdate, resourceAlibabacloudStackKmsSecretDelete)
	return resource
}

func resourceAlibabacloudStackKmsSecretCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	request := make(map[string]interface{})
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v.(string)
	}
	if v, ok := d.GetOk("encryption_key_id"); ok {
		request["EncryptionKeyId"] = v.(string)
	}
	request["SecretData"] = d.Get("secret_data").(string)
	if v, ok := d.GetOk("secret_data_type"); ok {
		request["SecretDataType"] = v.(string)
	}
	request["SecretName"] = d.Get("secret_name").(string)
	if v, ok := d.GetOk("tags"); ok {
		addTags := make([]JsonTag, 0)
		for key, value := range v.(map[string]interface{}) {
			addTags = append(addTags, JsonTag{
				TagKey:   key,
				TagValue: value.(string),
			})
		}
		tags, err := json.Marshal(addTags)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		request["Tags"] = string(tags)
	}
	request["VersionId"] = d.Get("version_id").(string)
	secretName, err := kmsService.CreateKmsSecret(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(secretName)

	return nil
}

func resourceAlibabacloudStackKmsSecretRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}
	object, err := kmsService.DescribeKmsSecret(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("secret_name", d.Id())
	d.Set("arn", object.Arn)
	d.Set("description", object.Description)
	d.Set("encryption_key_id", object.EncryptionKeyId)
	d.Set("planned_delete_time", object.PlannedDeleteTime)

	tags := make(map[string]string)
	for _, t := range object.Tags.Tag {
		tags[t.TagKey] = t.TagValue
	}
	d.Set("tags", tags)

	getSecretValueObject, err := kmsService.GetSecretValue(d.Id())
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.Set("secret_data", getSecretValueObject.SecretData)
	d.Set("secret_data_type", getSecretValueObject.SecretDataType)
	d.Set("version_id", getSecretValueObject.VersionId)
	d.Set("version_stages", getSecretValueObject.VersionStages.VersionStage)
	return nil
}

func resourceAlibabacloudStackKmsSecretUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}
	d.Partial(true)

	if d.HasChange("tags") {
		if err := kmsService.setResourceTags(d, "secret"); err != nil {
			return errmsgs.WrapError(err)
		}
	}
	if d.HasChange("description") {
		if err := kmsService.UpdateKmsSecret(d.Id(), d.Get("description").(string)); err != nil {
			return errmsgs.WrapError(err)
		}
	}
	update := false
	putRequest := make(map[string]interface{})
	putRequest["SecretName"] = d.Id()
	if d.HasChange("secret_data") {
		update = true
	}
	putRequest["SecretData"] = d.Get("secret_data").(string)
	if d.HasChange("version_id") {
		update = true
	}
	putRequest["VersionId"] = d.Get("version_id").(string)
	if d.HasChange("secret_data_type") {
		update = true
		putRequest["SecretDataType"] = d.Get("secret_data_type").(string)
	}
	if d.HasChange("version_stages") {
		update = true
		putRequest["VersionStages"] = convertListToJsonString(d.Get("version_stages").(*schema.Set).List())
	}
	if update {
		if err := kmsService.PutKmsSecretValue(putRequest); err != nil {
			return errmsgs.WrapError(err)
		}
	}
	d.Partial(false)
	return nil
}

func resourceAlibabacloudStackKmsSecretDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	forceDelete := false
	recoveryWindow := 30
	if v, ok := d.GetOkExists("force_delete_without_recovery"); ok {
		forceDelete = v.(bool)
	}
	if v, ok := d.GetOk("recovery_window_in_days"); ok {
		recoveryWindow = v.(int)
	}
	if err := kmsService.DeleteKmsSecret(d.Id(), forceDelete, recoveryWindow); err != nil {
		return errmsgs.WrapError(err)
	}
	return nil
}
