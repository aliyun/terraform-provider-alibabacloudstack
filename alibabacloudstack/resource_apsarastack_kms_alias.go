package alibabacloudstack

import (
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAlibabacloudStackKmsAlias() *schema.Resource {
	resource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"alias_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"key_id": {
				Type:     schema.TypeString,
				Required: true,
			},
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackKmsAliasCreate,
		resourceAlibabacloudStackKmsAliasRead, resourceAlibabacloudStackKmsAliasUpdate, resourceAlibabacloudStackKmsAliasDelete)
	return resource
}

func resourceAlibabacloudStackKmsAliasCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	aliasName := d.Get("alias_name").(string)
	keyId := d.Get("key_id").(string)
	if err := kmsService.CreateKmsAlias(aliasName, keyId); err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(aliasName)

	return nil
}

func resourceAlibabacloudStackKmsAliasRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}
	object, err := kmsService.DescribeKmsAlias(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("alias_name", d.Id())
	d.Set("key_id", object.KeyId)
	return nil
}

func resourceAlibabacloudStackKmsAliasUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}
	if d.HasChange("key_id") {
		if err := kmsService.UpdateKmsAlias(d.Id(), d.Get("key_id").(string)); err != nil {
			return errmsgs.WrapError(err)
		}
	}
	return nil
}

func resourceAlibabacloudStackKmsAliasDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	if err := kmsService.DeleteKmsAlias(d.Id()); err != nil {
		return errmsgs.WrapError(err)
	}
	return nil
}
