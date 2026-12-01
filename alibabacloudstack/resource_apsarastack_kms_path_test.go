package alibabacloudstack

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
)

// isKmsActionNotSupported checks if the error indicates the KMS gateway
// (POP or legacy data gateway) does not support the requested Action.
func isKmsActionNotSupported(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Action is not valid") ||
		strings.Contains(msg, "InvalidParameter") ||
		strings.Contains(msg, "InvalidAction.NotFound") ||
		strings.Contains(msg, "Specified api is not found")
}

// TestAccKmsLegacyDataGatewayPath verifies KMS operations work through the data gateway
// (legacy path) when the POP gateway endpoint is empty.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func TestAccKmsLegacyDataGatewayPath(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Skipping: TF_ACC not set")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_POPGW_DOMAIN"); v == "" {
		t.Skip("ALIBABACLOUDSTACK_POPGW_DOMAIN must be set for KMS path tests")
	}

	rawClient, err := sharedClientForRegion(os.Getenv("ALIBABACLOUDSTACK_REGION"))
	if err != nil {
		t.Skipf("Skipping: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)

	// Clear POP endpoint to force legacy path
	client.Config.Endpoints[connectivity.KmsCode] = ""

	// Ensure data gateway endpoint is set
	if client.Config.Endpoints[connectivity.KmsDataCode] == "" {
		popgwDomain := os.Getenv("ALIBABACLOUDSTACK_POPGW_DOMAIN")
		region := os.Getenv("ALIBABACLOUDSTACK_REGION")
		if popgwDomain != "" && region != "" {
			client.Config.Endpoints[connectivity.KmsDataCode] =
				connectivity.GeneratorEndpoint(connectivity.KmsDataCode, region, popgwDomain, false)
		}
	}

	// Assert POP is unavailable
	if client.ShouldUseKmsPopGateway() {
		t.Fatal("expected ShouldUseKmsPopGateway() == false when KmsCode endpoint is empty")
	}

	kmsService := KmsService{client}
	ts := time.Now().Unix()

	// === kms_key 全套 ===
	t.Run("kms_key", func(t *testing.T) {
		request := map[string]interface{}{
			"Description": fmt.Sprintf("tf-test-legacy-key-%d", ts),
			"KeyUsage":    "ENCRYPT/DECRYPT",
			"Origin":      "Aliyun_KMS",
		}
		keyMeta, err := kmsService.CreateKmsKey(request)
		if err != nil {
			t.Fatalf("CreateKmsKey via legacy path failed: %v", err)
		}
		keyId := keyMeta.KeyId
		defer kmsService.ScheduleKmsKeyDeletion(keyId, 7)

		_, err = kmsService.DescribeKmsKey(keyId)
		if err != nil {
			t.Fatalf("DescribeKmsKey via legacy path failed: %v", err)
		}

		err = kmsService.DisableKmsKey(keyId)
		if err != nil {
			t.Fatalf("DisableKmsKey via legacy path failed: %v", err)
		}

		err = kmsService.EnableKmsKey(keyId)
		if err != nil {
			t.Fatalf("EnableKmsKey via legacy path failed: %v", err)
		}

		err = kmsService.UpdateKmsKeyDescription(keyId, fmt.Sprintf("updated-legacy-%d", ts))
		if err != nil {
			t.Fatalf("UpdateKmsKeyDescription via legacy path failed: %v", err)
		}
	})

	// === kms_alias ===
	t.Run("kms_alias", func(t *testing.T) {
		request := map[string]interface{}{
			"Description": fmt.Sprintf("tf-test-legacy-alias-%d", ts),
			"KeyUsage":    "ENCRYPT/DECRYPT",
			"Origin":      "Aliyun_KMS",
		}
		keyMeta, err := kmsService.CreateKmsKey(request)
		if err != nil {
			t.Fatalf("CreateKmsKey for alias test failed: %v", err)
		}
		keyId := keyMeta.KeyId
		defer kmsService.ScheduleKmsKeyDeletion(keyId, 7)

		aliasName := fmt.Sprintf("alias/tf-test-legacy-%d", ts)
		err = kmsService.CreateKmsAlias(aliasName, keyId)
		if err != nil {
			t.Fatalf("CreateKmsAlias via legacy path failed: %v", err)
		}
		defer kmsService.DeleteKmsAlias(aliasName)

		_, err = kmsService.DescribeKmsAlias(keyId)
		if err != nil {
			t.Fatalf("DescribeKmsAlias via legacy path failed: %v", err)
		}
	})

	// === kms_secret ===
	t.Run("kms_secret", func(t *testing.T) {
		secretName := fmt.Sprintf("tf-test-legacy-%d", ts)
		request := map[string]interface{}{
			"SecretName": secretName,
			"SecretData": "test-data",
			"VersionId":  "v1",
		}
		_, err := kmsService.CreateKmsSecret(request)
		if err != nil {
			if isKmsActionNotSupported(err) {
				t.Skipf("CreateKmsSecret skipped: KMS data gateway does not support CreateSecret action: %v", err)
			}
			t.Fatalf("CreateKmsSecret via legacy path failed: %v", err)
		}
		defer kmsService.DeleteKmsSecret(secretName, true, 0)

		_, err = kmsService.DescribeKmsSecret(secretName)
		if err != nil {
			t.Fatalf("DescribeKmsSecret via legacy path failed: %v", err)
		}

		_, err = kmsService.GetSecretValue(secretName)
		if err != nil {
			t.Fatalf("GetSecretValue via legacy path failed: %v", err)
		}
	})

	// === kms_ciphertext ===
	t.Run("kms_ciphertext", func(t *testing.T) {
		request := map[string]interface{}{
			"Description": fmt.Sprintf("tf-test-legacy-ciphertext-%d", ts),
			"KeyUsage":    "ENCRYPT/DECRYPT",
			"Origin":      "Aliyun_KMS",
		}
		keyMeta, err := kmsService.CreateKmsKey(request)
		if err != nil {
			t.Fatalf("CreateKmsKey for ciphertext test failed: %v", err)
		}
		keyId := keyMeta.KeyId
		defer kmsService.ScheduleKmsKeyDeletion(keyId, 7)

		plaintext := "test-plaintext"
		encrypted, err := kmsService.EncryptKms(plaintext, keyId, nil)
		if err != nil {
			t.Fatalf("EncryptKms via legacy path failed: %v", err)
		}

		_, err = kmsService.Decrypt(encrypted, nil)
		if err != nil {
			t.Fatalf("Decrypt via legacy path failed: %v", err)
		}
	})

	// === data sources ===
	t.Run("data_sources", func(t *testing.T) {
		_, err := kmsService.ListKmsKeys(1, 10)
		if err != nil {
			t.Fatalf("ListKmsKeys via legacy path failed: %v", err)
		}

		_, err = kmsService.ListKmsAliases(1, 10)
		if err != nil {
			t.Fatalf("ListKmsAliases via legacy path failed: %v", err)
		}

		_, err = kmsService.ListKmsSecrets(1, 10, "")
		if err != nil {
			if isKmsActionNotSupported(err) {
				t.Skipf("ListKmsSecrets skipped: KMS data gateway does not support ListSecrets action: %v", err)
			}
			t.Fatalf("ListKmsSecrets via legacy path failed: %v", err)
		}
	})
}

// TestAccKmsPopGatewayPath verifies KMS operations work through the POP gateway
// when it is available. This serves as a positive control for the legacy path test.
func TestAccKmsPopGatewayPath(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Skipping: TF_ACC not set")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_POPGW_DOMAIN"); v == "" {
		t.Skip("ALIBABACLOUDSTACK_POPGW_DOMAIN must be set for KMS path tests")
	}

	rawClient, err := sharedClientForRegion(os.Getenv("ALIBABACLOUDSTACK_REGION"))
	if err != nil {
		t.Skipf("Skipping: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)

	// Skip if POP gateway is not available
	if !client.ShouldUseKmsPopGateway() {
		t.Skip("POP gateway is not available, skipping POP path test")
	}

	kmsService := KmsService{client}
	ts := time.Now().Unix()

	// === kms_key 全套 ===
	t.Run("kms_key", func(t *testing.T) {
		request := map[string]interface{}{
			"Description": fmt.Sprintf("tf-test-pop-key-%d", ts),
			"KeyUsage":    "ENCRYPT/DECRYPT",
			"Origin":      "Aliyun_KMS",
		}
		keyMeta, err := kmsService.CreateKmsKey(request)
		if err != nil {
			t.Fatalf("CreateKmsKey via POP failed: %v", err)
		}
		keyId := keyMeta.KeyId
		defer kmsService.ScheduleKmsKeyDeletion(keyId, 7)

		_, err = kmsService.DescribeKmsKey(keyId)
		if err != nil {
			t.Fatalf("DescribeKmsKey via POP failed: %v", err)
		}

		err = kmsService.DisableKmsKey(keyId)
		if err != nil {
			t.Fatalf("DisableKmsKey via POP failed: %v", err)
		}

		err = kmsService.EnableKmsKey(keyId)
		if err != nil {
			t.Fatalf("EnableKmsKey via POP failed: %v", err)
		}

		err = kmsService.UpdateKmsKeyDescription(keyId, fmt.Sprintf("updated-pop-%d", ts))
		if err != nil {
			t.Fatalf("UpdateKmsKeyDescription via POP failed: %v", err)
		}
	})

	// === kms_alias ===
	t.Run("kms_alias", func(t *testing.T) {
		request := map[string]interface{}{
			"Description": fmt.Sprintf("tf-test-pop-alias-%d", ts),
			"KeyUsage":    "ENCRYPT/DECRYPT",
			"Origin":      "Aliyun_KMS",
		}
		keyMeta, err := kmsService.CreateKmsKey(request)
		if err != nil {
			t.Fatalf("CreateKmsKey for alias test failed: %v", err)
		}
		keyId := keyMeta.KeyId
		defer kmsService.ScheduleKmsKeyDeletion(keyId, 7)

		aliasName := fmt.Sprintf("alias/tf-test-pop-%d", ts)
		err = kmsService.CreateKmsAlias(aliasName, keyId)
		if err != nil {
			t.Fatalf("CreateKmsAlias via POP failed: %v", err)
		}
		defer kmsService.DeleteKmsAlias(aliasName)

		_, err = kmsService.DescribeKmsAlias(keyId)
		if err != nil {
			t.Fatalf("DescribeKmsAlias via POP failed: %v", err)
		}
	})

	// === kms_secret ===
	t.Run("kms_secret", func(t *testing.T) {
		secretName := fmt.Sprintf("tf-test-pop-%d", ts)
		request := map[string]interface{}{
			"SecretName": secretName,
			"SecretData": "test-data",
			"VersionId":  "v1",
		}
		_, err := kmsService.CreateKmsSecret(request)
		if err != nil {
			if isKmsActionNotSupported(err) {
				t.Skipf("CreateKmsSecret skipped: KMS POP gateway does not support CreateSecret action: %v", err)
			}
			t.Fatalf("CreateKmsSecret via POP failed: %v", err)
		}
		defer kmsService.DeleteKmsSecret(secretName, true, 0)

		_, err = kmsService.DescribeKmsSecret(secretName)
		if err != nil {
			t.Fatalf("DescribeKmsSecret via POP failed: %v", err)
		}

		_, err = kmsService.GetSecretValue(secretName)
		if err != nil {
			t.Fatalf("GetSecretValue via POP failed: %v", err)
		}
	})

	// === kms_ciphertext ===
	t.Run("kms_ciphertext", func(t *testing.T) {
		request := map[string]interface{}{
			"Description": fmt.Sprintf("tf-test-pop-ciphertext-%d", ts),
			"KeyUsage":    "ENCRYPT/DECRYPT",
			"Origin":      "Aliyun_KMS",
		}
		keyMeta, err := kmsService.CreateKmsKey(request)
		if err != nil {
			t.Fatalf("CreateKmsKey for ciphertext test failed: %v", err)
		}
		keyId := keyMeta.KeyId
		defer kmsService.ScheduleKmsKeyDeletion(keyId, 7)

		plaintext := "test-plaintext"
		encrypted, err := kmsService.EncryptKms(plaintext, keyId, nil)
		if err != nil {
			if isKmsActionNotSupported(err) {
				t.Skipf("EncryptKms skipped: KMS POP gateway does not support Encrypt action: %v", err)
			}
			t.Fatalf("EncryptKms via POP failed: %v", err)
		}

		_, err = kmsService.Decrypt(encrypted, nil)
		if err != nil {
			if isKmsActionNotSupported(err) {
				t.Skipf("Decrypt skipped: KMS POP gateway does not support Decrypt action: %v", err)
			}
			t.Fatalf("Decrypt via POP failed: %v", err)
		}
	})

	// === data sources ===
	t.Run("data_sources", func(t *testing.T) {
		_, err := kmsService.ListKmsKeys(1, 10)
		if err != nil {
			t.Fatalf("ListKmsKeys via POP failed: %v", err)
		}

		_, err = kmsService.ListKmsAliases(1, 10)
		if err != nil {
			t.Fatalf("ListKmsAliases via POP failed: %v", err)
		}

		_, err = kmsService.ListKmsSecrets(1, 10, "")
		if err != nil {
			if isKmsActionNotSupported(err) {
				t.Skipf("ListKmsSecrets skipped: KMS POP gateway does not support ListSecrets action: %v", err)
			}
			t.Fatalf("ListKmsSecrets via POP failed: %v", err)
		}
	})
}
