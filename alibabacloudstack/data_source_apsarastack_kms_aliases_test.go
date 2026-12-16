package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccAlibabacloudStackKmsAliasesDataSource(t *testing.T) {
	testKmsAliasesDataSourceCase(t, false)
}

// TestAccAlibabacloudStackKmsAliasesDataSource_DataGateway reads the same data source
// through the KMS data gateway.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccAlibabacloudStackKmsAliasesDataSource_DataGateway(t *testing.T) {
	testKmsAliasesDataSourceCase(t, true)
}

func testKmsAliasesDataSourceCase(t *testing.T, dataGateway bool) {
	resourceId := "data.alibabacloudstack_kms_aliases.default"
	rand := getAccTestRandInt(1000000, 9999999)

	testAccConfig := dataSourceTestAccConfigFunc(resourceId, fmt.Sprintf("alias/test_kms_ali%d", rand), dataSourceKmsAliasesDependence)

	NameRegexConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"name_regex": "^${alibabacloudstack_kms_alias.this.alias_name}",
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "^${alibabacloudstack_kms_alias.this.alias_name}-fake",
		}),
	}
	idsConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alibabacloudstack_kms_alias.this.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alibabacloudstack_kms_alias.this.id}-fake"},
		}),
	}
	allConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"name_regex": "^${alibabacloudstack_kms_alias.this.alias_name}",
			"ids":        []string{"${alibabacloudstack_kms_alias.this.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "^${alibabacloudstack_kms_alias.this.alias_name}-fake",
			"ids":        []string{"${alibabacloudstack_kms_alias.this.id}-fake"},
		}),
	}
	var existKmsCiphertextMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                "1",
			"ids.0":                CHECKSET,
			"names.#":              "1",
			"names.0":              CHECKSET,
			"aliases.#":            "1",
			"aliases.0.id":         CHECKSET,
			"aliases.0.alias_name": CHECKSET,
			"aliases.0.key_id":     CHECKSET,
		}
	}

	var fakeKmsCiphertextMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":     "0",
			"names.#":   "0",
			"aliases.#": "0",
		}
	}

	var kmsCipherCheckInfo = dataSourceAttr{
		resourceId:   resourceId,
		existMapFunc: existKmsCiphertextMapFunc,
		fakeMapFunc:  fakeKmsCiphertextMapFunc,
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
		kmsCipherCheckInfo.Providers = map[string]*schema.Provider{
			"alibabacloudstack": kmsDataGatewayProvider(),
		}
	} else {
		kmsCipherCheckInfo.Providers = map[string]*schema.Provider{
			"alibabacloudstack": kmsCachedProvider(),
		}
	}

	kmsCipherCheckInfo.dataSourceTestCheck(t, 0, NameRegexConf, idsConf, allConf)
}

func dataSourceKmsAliasesDependence(name string) string {
	return fmt.Sprintf(`
    resource "alibabacloudstack_kms_key" "this" {}

	resource "alibabacloudstack_kms_alias" "this" {
  		alias_name = "%s"
  		key_id = "${alibabacloudstack_kms_key.this.id}"
	}
	`, name)
}
