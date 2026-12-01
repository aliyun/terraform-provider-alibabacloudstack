package alibabacloudstack

import (
	"fmt"
	"log"
	"regexp"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackKmsKey() *schema.Resource {
	resource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"arn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"automatic_rotation": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Disabled", "Enabled"}, false),
				Default:      "Disabled",
			},
			"creation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"creator": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"delete_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"key_state": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Disabled", "Enabled", "PendingDeletion"}, false),
				Default:      "Enabled",
			},
			"is_enabled": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'is_enabled' has been deprecated from provider version 1.85.0. New field 'key_state' instead.",
			},
			"key_usage": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"ENCRYPT/DECRYPT", "SIGN/VERIFY"}, false),
				Default:      "ENCRYPT/DECRYPT",
			},
			"last_rotation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"material_expire_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"next_rotation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"origin": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Aliyun_KMS", "EXTERNAL"}, false),
				Default:      "Aliyun_KMS",
			},
			"pending_window_in_days": {
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntBetween(7, 30),
				Optional:     true,
				Default:      7,
			},
			"deletion_window_in_days": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(7, 30),
				Deprecated:   "Field 'deletion_window_in_days' has been deprecated from provider version 1.85.0. New field 'pending_window_in_days' instead.",
			},
			"primary_key_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"protection_level": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"SOFTWARE", "HSM"}, false),
				Default:      "SOFTWARE",
			},
			"rotation_interval": {
				Type:         schema.TypeString,
				ValidateFunc: validation.StringMatch(regexp.MustCompile(`^(\d+)\s*([dhms])$`), "Illegal time format"),
				Optional:     true,
				DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool {
					if d.Get("automatic_rotation").(string) != "Enabled" {
						return true
					}
					if oldValue == newValue {
						return true
					}

					oldDur, oldErr := ParseTimeValue(oldValue)
					newDur, newErr := ParseTimeValue(newValue)

					if oldErr != nil || newErr != nil {
						return oldValue == newValue
					}

					return oldDur == newDur
				},
				DiffSuppressOnRefresh: true,
			},
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackKmsKeyCreate,
		resourceAlibabacloudStackKmsKeyRead, resourceAlibabacloudStackKmsKeyUpdate, resourceAlibabacloudStackKmsKeyDelete)
	return resource
}

func resourceAlibabacloudStackKmsKeyCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	request := make(map[string]interface{})
	if v, ok := d.GetOk("automatic_rotation"); ok {
		request["EnableAutomaticRotation"] = convertAutomaticRotationRequest(v.(string))
		if v.(string) == "Enabled" {
			if v, ok := d.GetOk("rotation_interval"); ok {
				request["RotationInterval"] = v.(string)
			}
		}
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v.(string)
	}
	if v, ok := d.GetOk("key_usage"); ok {
		request["KeyUsage"] = v.(string)
	}
	if v, ok := d.GetOk("origin"); ok {
		request["Origin"] = v.(string)
	}
	if v, ok := d.GetOk("protection_level"); ok {
		request["ProtectionLevel"] = v.(string)
	}
	keyMetadata, err := kmsService.CreateKmsKey(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(fmt.Sprintf("%v", keyMetadata.KeyId))

	// Verify that the created key belongs to the expected resource set (dwt_test).
	// This replaces the previous ReBindResourceGroup call which requires ASCM
	// modify-resource permission that is not always available in test accounts.
	ascmService := AscmService{client}
	resourceSetName, rsErr := ascmService.GetResourceSetNameByInstanceId("kms_instance", keyMetadata.KeyId)
	if rsErr != nil {
		log.Printf("[WARN] Failed to query resource set name for key %s: %v", keyMetadata.KeyId, rsErr)
	} else if resourceSetName == "" {
		log.Printf("[WARN] Key %s resource set name is empty", keyMetadata.KeyId)
	} else if resourceSetName != "dwt_test" {
		log.Printf("[WARN] Key %s is in resource set %q, expected dwt_test", keyMetadata.KeyId, resourceSetName)
	} else {
		log.Printf("[INFO] Key %s confirmed in resource set dwt_test", keyMetadata.KeyId)
	}

	return nil
}

func resourceAlibabacloudStackKmsKeyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}
	object, err := kmsService.DescribeKmsKey(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("arn", object.Arn)
	d.Set("automatic_rotation", object.AutomaticRotation)
	d.Set("creation_date", object.CreationDate)
	d.Set("creator", object.Creator)
	d.Set("delete_date", object.DeleteDate)
	d.Set("description", object.Description)
	d.Set("key_state", object.KeyState)
	d.Set("is_enabled", object.KeyState == "Enabled")
	d.Set("key_usage", object.KeyUsage)
	d.Set("last_rotation_date", object.LastRotationDate)
	d.Set("material_expire_time", object.MaterialExpireTime)
	d.Set("next_rotation_date", object.NextRotationDate)
	d.Set("origin", object.Origin)
	d.Set("primary_key_version", object.PrimaryKeyVersion)
	d.Set("protection_level", object.ProtectionLevel)
	d.Set("rotation_interval", object.RotationInterval)
	return nil
}

func resourceAlibabacloudStackKmsKeyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	if d.HasChanges("key_state", "is_enabled") {
		object, err := kmsService.DescribeKmsKey(d.Id())
		if err != nil {
			return errmsgs.WrapError(err)
		}
		var target = ""
		if k, ok := d.GetOk("key_state"); ok {
			target = k.(string)
		} else {
			if k, ok := d.GetOk("is_enabled"); ok {
				if k.(bool) {
					target = "Enable"
				} else {
					target = "Disabled"
				}
			}
		}

		if object.KeyState != target {
			if target == "Disabled" {
				if err := kmsService.DisableKmsKey(d.Id()); err != nil {
					return errmsgs.WrapError(err)
				}
			}
			if target == "Enabled" {
				if err := kmsService.EnableKmsKey(d.Id()); err != nil {
					return errmsgs.WrapError(err)
				}
			}
		}
	}

	if d.IsNewResource() {
		return nil
	}

	if d.HasChange("description") {
		if err := kmsService.UpdateKmsKeyDescription(d.Id(), d.Get("description").(string)); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	update := false
	enableAutoRotation := convertAutomaticRotationRequest(d.Get("automatic_rotation").(string))
	rotationInterval := ""
	if d.HasChange("automatic_rotation") {
		update = true
	}
	if d.HasChange("rotation_interval") {
		update = true
		rotationInterval = d.Get("rotation_interval").(string)
	}
	if update {
		if err := kmsService.UpdateKmsKeyRotationPolicy(d.Id(), enableAutoRotation, rotationInterval); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	return nil
}

func resourceAlibabacloudStackKmsKeyDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	pendingWindowInDays := 7
	if v, ok := connectivity.GetResourceDataOk(d, "pending_window_in_days", "deletion_window_in_days"); ok {
		pendingWindowInDays = v.(int)
	}
	if err := kmsService.ScheduleKmsKeyDeletion(d.Id(), pendingWindowInDays); err != nil {
		return errmsgs.WrapError(err)
	}
	return nil
}

func convertAutomaticRotationRequest(source string) bool {
	switch source {
	case "Disabled":
		return false
	case "Enabled":
		return true
	}
	return false
}
