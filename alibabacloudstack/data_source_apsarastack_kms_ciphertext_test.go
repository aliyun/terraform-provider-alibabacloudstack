package alibabacloudstack

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccAlibabacloudStackKmsCiphertextDataSource(t *testing.T) {
	testKmsCiphertextDataSourceCase(t, false)
}

// TestAccAlibabacloudStackKmsCiphertextDataSource_DataGateway reads the same data source
// through the KMS data gateway.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccAlibabacloudStackKmsCiphertextDataSource_DataGateway(t *testing.T) {
	testKmsCiphertextDataSourceCase(t, true)
}

func testKmsCiphertextDataSourceCase(t *testing.T, dataGateway bool) {
	resourceId := "data.alibabacloudstack_kms_ciphertexts.default"

	testAccConfig := dataSourceTestAccConfigFunc(resourceId, "", dataSourceKmsCiphertextDependence)

	plaintextConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"key_id":    "${alibabacloudstack_kms_key.default.id}",
			"plaintext": "plaintext",
		}),
	}
	allConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"key_id":    "${alibabacloudstack_kms_key.default.id}",
			"plaintext": "plaintext",
			"encryption_context": map[string]string{
				"key": "value",
			},
		}),
	}

	var existKmsCiphertextMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ciphertext_blob": CHECKSET,
		}
	}

	var fakeKmsCiphertextMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ciphertext_blob": NOSET,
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
				testAccPreCheckKmsPopApis(t, "Encrypt", "Decrypt")
			}
		},
	}
	if dataGateway {
		kmsCipherCheckInfo.Providers = map[string]*schema.Provider{
			"alibabacloudstack": kmsDataGatewayProvider(),
		}
	}

	kmsCipherCheckInfo.dataSourceTestCheck(t, 0, plaintextConf, allConf)
}

func dataSourceKmsCiphertextDependence(name string) string {
	return `
	resource "alibabacloudstack_kms_key" "default" {
    	is_enabled = true
	}
	`
}
