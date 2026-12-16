package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccAlibabacloudStackKmsKeysDataSource(t *testing.T) {
	testKmsKeysDataSourceCase(t, false)
}

// TestAccAlibabacloudStackKmsKeysDataSource_DataGateway reads the same data source
// through the KMS data gateway.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccAlibabacloudStackKmsKeysDataSource_DataGateway(t *testing.T) {
	testKmsKeysDataSourceCase(t, true)
}

func testKmsKeysDataSourceCase(t *testing.T, dataGateway bool) {
	rand := getAccTestRandInt(1000000, 9999999)
	resourceId := "data.alibabacloudstack_kms_keys.default"

	testAccConfig := dataSourceTestAccConfigFunc(resourceId,
		fmt.Sprintf("tf_testAccKmsKeysDataSource_%d", rand),
		dataSourceKmsKeysConfigDependence)

	descriptionRegexConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"description_regex": "^${alibabacloudstack_kms_key.default.description}",
			"status":            string(EnabledStatus),
			"ids":               []string{"${alibabacloudstack_kms_key.default.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"description_regex": "^${alibabacloudstack_kms_key.default.description}-fake",
			"status":            string(EnabledStatus),
			"ids":               []string{"${alibabacloudstack_kms_key.default.id}"},
		}),
	}

	idsConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"ids":    []string{"${alibabacloudstack_kms_key.default.id}"},
			"status": string(EnabledStatus),
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"ids":    []string{"${alibabacloudstack_kms_key.default.id}-fake"},
			"status": string(EnabledStatus),
		}),
	}

	allConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"description_regex": "^${alibabacloudstack_kms_key.default.description}",
			"ids":               []string{"${alibabacloudstack_kms_key.default.id}"},
			"status":            string(EnabledStatus),
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"description_regex": "^${alibabacloudstack_kms_key.default.description}-fake",
			"ids":               []string{"${alibabacloudstack_kms_key.default.id}"},
			"status":            string(EnabledStatus),
		}),
	}

	var existKmsKeysMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"keys.0.description": fmt.Sprintf("tf_testAccKmsKeysDataSource_%d", rand),
		}
	}

	var fakeKmsKeysMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"keys.#": "0",
		}
	}

	var kmsKeysCheckInfo = dataSourceAttr{
		resourceId:   resourceId,
		existMapFunc: existKmsKeysMapFunc,
		fakeMapFunc:  fakeKmsKeysMapFunc,
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
			if dataGateway {
				testAccPreCheckKmsDataGateway(t)
			} else {
				testAccPreCheckKmsServer(t)
			}
		},
	}
	if dataGateway {
		kmsKeysCheckInfo.Providers = map[string]*schema.Provider{
			"alibabacloudstack": kmsDataGatewayProvider(),
		}
	} else {
		kmsKeysCheckInfo.Providers = map[string]*schema.Provider{
			"alibabacloudstack": kmsCachedProvider(),
		}
	}

	kmsKeysCheckInfo.dataSourceTestCheck(t, rand, descriptionRegexConf, idsConf, allConf)
}

func dataSourceKmsKeysConfigDependence(name string) string {
	return fmt.Sprintf(`
resource "alibabacloudstack_kms_key" "default" {
    description = "%s"
    pending_window_in_days = 7
}
`, name)
}
