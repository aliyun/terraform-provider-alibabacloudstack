package alibabacloudstack

import (
	"fmt"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/kms"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func init() {
	resource.AddTestSweepers("alibabacloudstack_kms_key", &resource.Sweeper{
		Name: "alibabacloudstack_kms_key",
		F: func(region string) error {
			return SweeperFunc(
				sweeperEntry{fn: testSweepKmsKey, precise: []string{"tf-testAccKmsKey"}, broad: broadPrefixes, fatal: true},
			)
		},
	})
}

func testSweepKmsKey(prefixes []string) error {
	rawClient, err := sharedClientForRegion("")
	if err != nil {
		return fmt.Errorf("error getting Alibabacloudstack client: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)

	req := kms.CreateListKeysRequest()
	req.Headers = map[string]string{"RegionId": client.RegionId}
	req.QueryParams = map[string]string{"AccessKeySecret": client.SecretKey, "Product": "kms", "Department": client.Department, "ResourceGroup": client.ResourceGroup}
	req.QueryParams["Department"] = client.Department
	req.QueryParams["ResourceGroup"] = client.ResourceGroup

	raw, err := client.WithKmsClient(func(kmsclient *kms.Client) (interface{}, error) {
		return kmsclient.ListKeys(req)
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.DataDefaultErrorMsg, "kms_keys", req.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR)
	}
	keys := raw.(*kms.ListKeysResponse)
	swept := false

	for _, v := range keys.Keys.Key {
		kmsService := &KmsService{client: client}
		key, err := kmsService.DescribeKmsKey(v.KeyId)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				if strings.Contains(err.Error(), "Provider ERROR") {
					continue
				}
				return nil
			}

			return errmsgs.WrapError(err)
		}
		for _, description := range prefixes {
			if strings.HasPrefix(strings.ToLower(key.Description), strings.ToLower(description)) {
				req := kms.CreateScheduleKeyDeletionRequest()
				req.Headers = map[string]string{"RegionId": client.RegionId}
				req.QueryParams = map[string]string{"AccessKeySecret": client.SecretKey, "Product": "kms", "Department": client.Department, "ResourceGroup": client.ResourceGroup}
				req.QueryParams["Department"] = client.Department
				req.QueryParams["ResourceGroup"] = client.ResourceGroup

				req.KeyId = v.KeyId
				req.PendingWindowInDays = requests.NewInteger(7)
				raw, err = client.WithKmsClient(func(kmsclient *kms.Client) (interface{}, error) {
					return kmsclient.ScheduleKeyDeletion(req)
				})
				swept = true
				if err != nil {
					return errmsgs.WrapErrorf(err, errmsgs.DataDefaultErrorMsg, v.KeyId, req.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR)
				}
				break
			}
		}
	}
	if swept {
		time.Sleep(5 * time.Second)
	}
	return nil
}

func TestAccAlibabacloudStackKmsKey_basic(t *testing.T) {
	testKmsKeyCase(t, false)
}

// TestAccAlibabacloudStackKmsKey_basic_DataGateway drives the same lifecycle with the KMS
// POP endpoint cleared, so every call goes through the data gateway.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccAlibabacloudStackKmsKey_basic_DataGateway(t *testing.T) {
	testKmsKeyCase(t, true)
}

func testKmsKeyCase(t *testing.T, dataGateway bool) {
	var v kms.KeyMetadata
	resourceId := "alibabacloudstack_kms_key.default"
	provider := testAccProvider
	if dataGateway {
		provider = kmsDataGatewayProvider()
	}
	ra := resourceAttrInit(resourceId, KmsKeyMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return &KmsService{provider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeKmsKey")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := getAccTestRandInt(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKmsKey%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, KmsKeyBasicdependence)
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
		CheckDestroy:      rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
					//	"key_spec":               "Aliyun_SM4",
					"protection_level":       "SOFTWARE",
					"pending_window_in_days": "7",
					"automatic_rotation":     "Enabled",
					"rotation_interval":      "7d",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
						//		"key_spec":               "Aliyun_SM4",
						"protection_level":       "SOFTWARE",
						"pending_window_in_days": "7",
						"automatic_rotation":     "Enabled",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pending_window_in_days", "deletion_window_in_days", "is_enabled"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"automatic_rotation": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"automatic_rotation": "Disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_state": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_state": "Disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_state": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_state": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "from_terraform",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "from_terraform",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"automatic_rotation": "Enabled",
					"rotation_interval":  "2678400s",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"automatic_rotation": "Enabled",
						"rotation_interval":  "2678400s",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":        name,
					"automatic_rotation": "Disabled",
					"rotation_interval":  REMOVEKEY,
				}),

				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":        name,
						"automatic_rotation": "Disabled",
						"rotation_interval":  REMOVEKEY,
					}),
				),
			},
		},
	})
}

var KmsKeyMap = map[string]string{
	"arn":                 CHECKSET,
	"automatic_rotation":  "Disabled",
	"creation_date":       CHECKSET,
	"creator":             CHECKSET,
	"key_state":           "Enabled",
	"key_usage":           "ENCRYPT/DECRYPT",
	"last_rotation_date":  CHECKSET,
	"origin":              "Aliyun_KMS",
	"primary_key_version": CHECKSET,
	"protection_level":    "SOFTWARE",
}

func KmsKeyBasicdependence(name string) string {
	return ""
}
