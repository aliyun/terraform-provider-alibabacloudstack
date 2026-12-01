package alibabacloudstack

import (
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAlibabacloudStackKmsCiphertext() *schema.Resource {
	resource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"plaintext": {
				Type:      schema.TypeString,
				Required:  true,
				ForceNew:  true,
				Sensitive: true,
			},
			"key_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"encryption_context": {
				Type:     schema.TypeMap,
				Optional: true,
				ForceNew: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"ciphertext_blob": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackKmsCiphertextCreate, nil, nil, resourceAlibabacloudStackKmsCiphertextDelete)
	return resource
}

func resourceAlibabacloudStackKmsCiphertextCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	kmsService := KmsService{client}

	// Since a ciphertext has no ID, we create an ID based on
	// current unix time.
	d.SetId(strconv.FormatInt(time.Now().Unix(), 16))

	plaintext := d.Get("plaintext").(string)
	keyId := d.Get("key_id").(string)

	var encryptionContext map[string]interface{}
	if context := d.Get("encryption_context"); context != nil {
		encryptionContext = context.(map[string]interface{})
	}

	ciphertextBlob, err := kmsService.EncryptKms(plaintext, keyId, encryptionContext)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.Set("ciphertext_blob", ciphertextBlob)

	return nil
}

func resourceAlibabacloudStackKmsCiphertextDelete(d *schema.ResourceData, meta interface{}) error {
	return nil
}
