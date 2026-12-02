package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackKmsCiphertext_basic(t *testing.T) {
	testKmsCiphertextCase(t, false)
}

// TestAccAlibabacloudStackKmsCiphertext_basic_DataGateway encrypts the same plaintext
// through the KMS data gateway.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccAlibabacloudStackKmsCiphertext_basic_DataGateway(t *testing.T) {
	testKmsCiphertextCase(t, true)
}

func testKmsCiphertextCase(t *testing.T, dataGateway bool) {
	resourceId := "alibabacloudstack_kms_ciphertext.default"
	provider := testAccProvider
	if dataGateway {
		provider = kmsDataGatewayProvider()
	}
	ra := resourceAttrInit(resourceId, KmsCiphertextMap)
	// rc := resourceCheckInit(resourceId, nil, func() interface{} {
	// 	return &KmsService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	// })
	// rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := ra.resourceAttrMapUpdateSet()
	rand := getAccTestRandInt(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-kms-ciphertext%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, KmsCiphertextBasicDependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
			if dataGateway {
				testAccPreCheckKmsDataGateway(t)
			} else {
				testAccPreCheckKmsServer(t)
				testAccPreCheckKmsPopApis(t, "Encrypt", "Decrypt")
			}
		},
		IDRefreshName:     resourceId,
		ProviderFactories: kmsProviderFactories(provider),
		CheckDestroy:      nil,
		// This resource only has local attributes and does not support deletion.
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"key_id":             "${alibabacloudstack_kms_key.default.id}",
					"plaintext":          "plaintext-basic",
					"encryption_context": map[string]string{"name": "value"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ciphertext_blob":         CHECKSET,
						"encryption_context.%":    "1",
						"encryption_context.name": "value",
					}),
				),
			},
		},
	})
}

var KmsCiphertextMap = map[string]string{
	"ciphertext_blob": CHECKSET,
}

func KmsCiphertextBasicDependence(name string) string {
	return fmt.Sprintf(`
resource "alibabacloudstack_kms_key" "default" {
  	description = "%s"
	is_enabled  = true
}
`, name)
}
