package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/kms"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// testAccCheckKmsAliasDestroy confirms the alias is unbound by listing the aliases of its
// key. The generic destroy check calls DescribeKmsAlias, which borrows DescribeKey, and the
// POP gateway answers that with 503 instead of NotFound once the alias is gone.
func testAccCheckKmsAliasDestroy(provider *schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		kmsService := &KmsService{provider.Meta().(*connectivity.AlibabacloudStackClient)}
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "alibabacloudstack_kms_alias" {
				continue
			}
			keyId := rs.Primary.Attributes["key_id"]
			if keyId == "" {
				continue
			}
			aliases, err := kmsService.ListKmsAliasesByKeyId(keyId)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			for _, alias := range aliases {
				if alias == rs.Primary.ID {
					return fmt.Errorf("kms alias %s is still bound to key %s", rs.Primary.ID, keyId)
				}
			}
		}
		return nil
	}
}

func TestAccAlibabacloudStackKmsAlias_basic(t *testing.T) {
	testKmsAliasCase(t, false)
}

// TestAccAlibabacloudStackKmsAlias_basic_DataGateway drives the same lifecycle through
// the KMS data gateway.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccAlibabacloudStackKmsAlias_basic_DataGateway(t *testing.T) {
	testKmsAliasCase(t, true)
}

func testKmsAliasCase(t *testing.T, dataGateway bool) {
	var v kms.KeyMetadata

	resourceId := "alibabacloudstack_kms_alias.default"
	provider := testAccProvider
	if dataGateway {
		provider = kmsDataGatewayProvider()
	}
	ra := resourceAttrInit(resourceId, kmsAliasBasicMap)

	serviceFunc := func() interface{} {
		return &KmsService{provider.Meta().(*connectivity.AlibabacloudStackClient)}
	}

	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := getAccTestRandInt(1000000, 9999999)
	name := fmt.Sprintf("alias/tf-testKmsAlias_%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceKmsAliadConfigDependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
			if dataGateway {
				testAccPreCheckKmsDataGateway(t)
			} else {
				testAccPreCheckKmsServer(t)
			}
		},
		IDRefreshName:     resourceId,
		ProviderFactories: kmsProviderFactories(provider),
		CheckDestroy:      testAccCheckKmsAliasDestroy(provider),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"alias_name": name,
					"key_id":     "${alibabacloudstack_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alias_name": name,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_id": "${alibabacloudstack_kms_key.default1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_id": CHECKSET,
					}),
				),
			},
		},
	})
}

func resourceKmsAliadConfigDependence(name string) string {
	return fmt.Sprintf(`
resource "alibabacloudstack_kms_key" "default" {}

resource "alibabacloudstack_kms_key" "default1" {}
`)
}

var kmsAliasBasicMap = map[string]string{
	"key_id": CHECKSET,
}
