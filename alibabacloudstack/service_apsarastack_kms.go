package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/kms"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Every KmsService method has two branches: POP gateway (DoTeaRequest, keyed by
// KmsCode) selected by ShouldUseKmsPopGateway, and the legacy KMS data gateway
// (WithKmsClient, keyed by KmsDataCode). Only upgraded nodes serve POP, while every
// deployed KMS has the data gateway, so the data gateway branch is the compatibility
// floor.
//
// remove in 3.21.0: once all nodes serve KMS through POP, delete the data gateway
// branches (each logs "using legacy path (data gateway, removed in 3.21.0)"), the
// KmsDataCode endpoint, CheckKmsPopGateway/ShouldUseKmsPopGateway, the kms_endpoint
// argument and every *_DataGateway acceptance case.
type KmsService struct {
	client *connectivity.AlibabacloudStackClient
}

// kmsPopApiVersion is the POP API version the KMS registrations below belong to; together
// with product "Kms" and the action name it forms the API triple a case checks.
const kmsPopApiVersion = "2016-01-20"

// kmsPopRegisteredApis lists the KMS actions the POP gateway actually serves today. Nodes
// such as ECE-H-210E register key management only, so anything absent here keeps using the
// data gateway instead of burning a round trip on InvalidAction.NotFound. Encryption and
// Secret actions are intentionally missing.
var kmsPopRegisteredApis = map[string]bool{
	"CancelKeyDeletion": true, "CreateAlias": true, "CreateKey": true, "CreateKeyVersion": true,
	"DeleteAlias": true, "DeleteKeyMaterial": true, "DescribeKey": true, "DescribeKeyVersion": true,
	"DescribeRegions": true, "DescribeService": true, "DisableKey": true, "EnableKey": true, "GetParametersForImport": true,
	"GetPublicKey": true, "ImportKeyMaterial": true, "ListAliases": true, "ListAliasesByKeyId": true,
	"ListKeyVersions": true, "ListKeys": true, "ListResourceTags": true, "ListTags": true,
	"ReplicateKey": true, "ScheduleKeyDeletion": true, "SetDeletionProtection": true,
	"TagResource": true, "UntagResource": true, "UpdateAlias": true,
	"UpdateKeyDescription": true, "UpdatePrimaryRegion": true, "UpdateRotationPolicy": true,
}

// kmsPopSupportsApi reports whether action may be sent to the POP gateway.
func kmsPopSupportsApi(action string) bool { return kmsPopRegisteredApis[action] }

// ---------------------------------------------------------------------------
// POP response conversion helpers
// ---------------------------------------------------------------------------

func getMap(data map[string]interface{}, key string) map[string]interface{} {
	if v, ok := data[key]; ok {
		if m, ok := v.(map[string]interface{}); ok {
			return m
		}
	}
	return nil
}

func getSlice(data map[string]interface{}, key string) []interface{} {
	if v, ok := data[key]; ok {
		if s, ok := v.([]interface{}); ok {
			return s
		}
	}
	return nil
}

func flattenKmsKeyMetadata(response map[string]interface{}) kms.KeyMetadata {
	meta := getMap(response, "KeyMetadata")
	if meta == nil {
		return kms.KeyMetadata{}
	}
	return kms.KeyMetadata{
		KeyId:                         formatAnyToString(meta["KeyId"]),
		Arn:                           formatAnyToString(meta["Arn"]),
		Description:                   formatAnyToString(meta["Description"]),
		KeyState:                      formatAnyToString(meta["KeyState"]),
		KeyUsage:                      formatAnyToString(meta["KeyUsage"]),
		CreationDate:                  formatAnyToString(meta["CreationDate"]),
		DeleteDate:                    formatAnyToString(meta["DeleteDate"]),
		Creator:                       formatAnyToString(meta["Creator"]),
		Origin:                        formatAnyToString(meta["Origin"]),
		ProtectionLevel:               formatAnyToString(meta["ProtectionLevel"]),
		PrimaryKeyVersion:             formatAnyToString(meta["PrimaryKeyVersion"]),
		AutomaticRotation:             formatAnyToString(meta["AutomaticRotation"]),
		RotationInterval:              formatAnyToString(meta["RotationInterval"]),
		LastRotationDate:              formatAnyToString(meta["LastRotationDate"]),
		NextRotationDate:              formatAnyToString(meta["NextRotationDate"]),
		MaterialExpireTime:            formatAnyToString(meta["MaterialExpireTime"]),
		KeySpec:                       formatAnyToString(meta["KeySpec"]),
		DKMSInstanceId:                formatAnyToString(meta["DKMSInstanceId"]),
		DeletionProtection:            formatAnyToString(meta["DeletionProtection"]),
		DeletionProtectionDescription: formatAnyToString(meta["DeletionProtectionDescription"]),
	}
}

func flattenKmsDescribeSecretResponse(response map[string]interface{}) kms.DescribeSecretResponse {
	obj := kms.DescribeSecretResponse{
		UpdateTime:        formatAnyToString(response["UpdateTime"]),
		CreateTime:        formatAnyToString(response["CreateTime"]),
		NextRotationDate:  formatAnyToString(response["NextRotationDate"]),
		EncryptionKeyId:   formatAnyToString(response["EncryptionKeyId"]),
		RotationInterval:  formatAnyToString(response["RotationInterval"]),
		Arn:               formatAnyToString(response["Arn"]),
		ExtendedConfig:    formatAnyToString(response["ExtendedConfig"]),
		LastRotationDate:  formatAnyToString(response["LastRotationDate"]),
		RequestId:         formatAnyToString(response["RequestId"]),
		Description:       formatAnyToString(response["Description"]),
		SecretName:        formatAnyToString(response["SecretName"]),
		AutomaticRotation: formatAnyToString(response["AutomaticRotation"]),
		SecretType:        formatAnyToString(response["SecretType"]),
		PlannedDeleteTime: formatAnyToString(response["PlannedDeleteTime"]),
		DKMSInstanceId:    formatAnyToString(response["DKMSInstanceId"]),
	}

	tags := kms.TagsInDescribeSecret{}
	if tagsMap := getMap(response, "Tags"); tagsMap != nil {
		if tagSlice := getSlice(tagsMap, "Tag"); tagSlice != nil {
			for _, t := range tagSlice {
				if tagMap, ok := t.(map[string]interface{}); ok {
					tags.Tag = append(tags.Tag, kms.Tag{
						TagKey:   formatAnyToString(tagMap["TagKey"]),
						TagValue: formatAnyToString(tagMap["TagValue"]),
					})
				}
			}
		}
	}
	obj.Tags = tags
	return obj
}

func flattenKmsGetSecretValueResponse(response map[string]interface{}) kms.GetSecretValueResponse {
	obj := kms.GetSecretValueResponse{
		SecretDataType:    formatAnyToString(response["SecretDataType"]),
		CreateTime:        formatAnyToString(response["CreateTime"]),
		VersionId:         formatAnyToString(response["VersionId"]),
		NextRotationDate:  formatAnyToString(response["NextRotationDate"]),
		SecretData:        formatAnyToString(response["SecretData"]),
		RotationInterval:  formatAnyToString(response["RotationInterval"]),
		ExtendedConfig:    formatAnyToString(response["ExtendedConfig"]),
		LastRotationDate:  formatAnyToString(response["LastRotationDate"]),
		RequestId:         formatAnyToString(response["RequestId"]),
		SecretName:        formatAnyToString(response["SecretName"]),
		AutomaticRotation: formatAnyToString(response["AutomaticRotation"]),
		SecretType:        formatAnyToString(response["SecretType"]),
	}

	versionStages := kms.VersionStagesInGetSecretValue{}
	if vsMap := getMap(response, "VersionStages"); vsMap != nil {
		if vsSlice := getSlice(vsMap, "VersionStage"); vsSlice != nil {
			for _, v := range vsSlice {
				if s, ok := v.(string); ok {
					versionStages.VersionStage = append(versionStages.VersionStage, s)
				}
			}
		}
	}
	obj.VersionStages = versionStages
	return obj
}

func flattenKmsListKeysResponse(response map[string]interface{}) kms.ListKeysResponse {
	obj := kms.ListKeysResponse{
		PageNumber: formatAnyToInt(response["PageNumber"]),
		PageSize:   formatAnyToInt(response["PageSize"]),
		RequestId:  formatAnyToString(response["RequestId"]),
		TotalCount: formatAnyToInt(response["TotalCount"]),
	}

	keys := kms.Keys{}
	if keysMap := getMap(response, "Keys"); keysMap != nil {
		if keySlice := getSlice(keysMap, "Key"); keySlice != nil {
			for _, k := range keySlice {
				if keyMap, ok := k.(map[string]interface{}); ok {
					keys.Key = append(keys.Key, kms.Key{
						KeyId:  formatAnyToString(keyMap["KeyId"]),
						KeyArn: formatAnyToString(keyMap["KeyArn"]),
					})
				}
			}
		}
	}
	obj.Keys = keys
	return obj
}

func flattenKmsListAliasesResponse(response map[string]interface{}) kms.ListAliasesResponse {
	obj := kms.ListAliasesResponse{
		PageNumber: formatAnyToInt(response["PageNumber"]),
		PageSize:   formatAnyToInt(response["PageSize"]),
		RequestId:  formatAnyToString(response["RequestId"]),
		TotalCount: formatAnyToInt(response["TotalCount"]),
	}

	aliases := kms.AliasesInListAliases{}
	if aliasesMap := getMap(response, "Aliases"); aliasesMap != nil {
		if aliasSlice := getSlice(aliasesMap, "Alias"); aliasSlice != nil {
			for _, a := range aliasSlice {
				if aliasMap, ok := a.(map[string]interface{}); ok {
					aliases.Alias = append(aliases.Alias, kms.Alias{
						AliasArn:  formatAnyToString(aliasMap["AliasArn"]),
						AliasName: formatAnyToString(aliasMap["AliasName"]),
						KeyId:     formatAnyToString(aliasMap["KeyId"]),
					})
				}
			}
		}
	}
	obj.Aliases = aliases
	return obj
}

func flattenKmsListSecretsResponse(response map[string]interface{}) kms.ListSecretsResponse {
	obj := kms.ListSecretsResponse{
		PageNumber: formatAnyToInt(response["PageNumber"]),
		PageSize:   formatAnyToInt(response["PageSize"]),
		RequestId:  formatAnyToString(response["RequestId"]),
		TotalCount: formatAnyToInt(response["TotalCount"]),
	}

	secretList := kms.SecretList{}
	if slMap := getMap(response, "SecretList"); slMap != nil {
		if secretSlice := getSlice(slMap, "Secret"); secretSlice != nil {
			for _, s := range secretSlice {
				if secretMap, ok := s.(map[string]interface{}); ok {
					secret := kms.Secret{
						SecretName:        formatAnyToString(secretMap["SecretName"]),
						UpdateTime:        formatAnyToString(secretMap["UpdateTime"]),
						SecretType:        formatAnyToString(secretMap["SecretType"]),
						PlannedDeleteTime: formatAnyToString(secretMap["PlannedDeleteTime"]),
						CreateTime:        formatAnyToString(secretMap["CreateTime"]),
					}

					tags := kms.TagsInListSecrets{}
					if tagsMap := getMap(secretMap, "Tags"); tagsMap != nil {
						if tagSlice := getSlice(tagsMap, "Tag"); tagSlice != nil {
							for _, t := range tagSlice {
								if tagMap, ok := t.(map[string]interface{}); ok {
									tags.Tag = append(tags.Tag, kms.Tag{
										TagKey:   formatAnyToString(tagMap["TagKey"]),
										TagValue: formatAnyToString(tagMap["TagValue"]),
									})
								}
							}
						}
					}
					secret.Tags = tags
					secretList.Secret = append(secretList.Secret, secret)
				}
			}
		}
	}
	obj.SecretList = secretList
	return obj
}

func flattenKmsDescribeKeyVersionResponse(response map[string]interface{}) kms.DescribeKeyVersionResponse {
	obj := kms.DescribeKeyVersionResponse{
		RequestId: formatAnyToString(response["RequestId"]),
	}
	if kvMap := getMap(response, "KeyVersion"); kvMap != nil {
		obj.KeyVersion = kms.KeyVersion{
			CreationDate: formatAnyToString(kvMap["CreationDate"]),
			KeyVersionId: formatAnyToString(kvMap["KeyVersionId"]),
			KeyId:        formatAnyToString(kvMap["KeyId"]),
		}
	}
	return obj
}

// ---------------------------------------------------------------------------
// Existing Service methods (dual-path)
// ---------------------------------------------------------------------------

func (s *KmsService) describeKmsKeyRaw(id string) (object kms.KeyMetadata, err error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DescribeKey") {
		log.Printf("[DEBUG] KmsService.DescribeKmsKey: using POP gateway path")
		request := map[string]interface{}{
			"KeyId": id,
		}
		response, popErr := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DescribeKey", "", nil, nil, request)
		if popErr != nil {
			if errmsgs.IsExpectedErrors(popErr, "Forbidden.AliasNotFound", "Forbidden.KeyNotFound") || errmsgs.NotFoundError(popErr) {
				err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsKey", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
				return
			}
			err = errmsgs.WrapErrorf(popErr, errmsgs.RequestV1ErrorMsg, id, "DescribeKey", errmsgs.AlibabacloudStackSdkGoERROR, "")
			return
		}
		return flattenKmsKeyMetadata(response), nil
	}

	log.Printf("[DEBUG] KmsService.DescribeKmsKey: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDescribeKeyRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = id

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DescribeKey(request)
	})
	bresponse, ok := raw.(*kms.DescribeKeyResponse)
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "Forbidden.AliasNotFound", "Forbidden.KeyNotFound") {
			err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsKey", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
			return
		}
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		return
	}
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	return bresponse.KeyMetadata, nil
}

// DescribeKmsKey reports a key scheduled for deletion as gone, which is what the resource
// Read needs in order to drop it from state.
func (s *KmsService) DescribeKmsKey(id string) (kms.KeyMetadata, error) {
	object, err := s.describeKmsKeyRaw(id)
	if err != nil {
		return object, err
	}
	if object.KeyState == "PendingDeletion" {
		log.Printf("[WARN] Removing KmsKey %s because it's already gone", id)
		return object, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsKey", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return object, nil
}

// DescribeKmsKeyForList keeps PendingDeletion keys readable so the data source can still
// filter by status="PendingDeletion", matching the pre-POP behaviour.
func (s *KmsService) DescribeKmsKeyForList(id string) (kms.KeyMetadata, error) {
	return s.describeKmsKeyRaw(id)
}

const kmsDescribeConcurrency = 10

// DescribeKmsKeysForList fetches details for many keys, preserving the input order.
// Keys reported as gone are dropped from the result, matching what a listing without
// them used to yield; any other failure aborts the whole call.
//
// tolerateInvalidParameter widens that drop to InvalidParameter, which this KMS
// gateway answers for an unknown KeyId when it is queried directly instead of
// through ListKeys. Callers pass it only for ids taken straight from configuration:
// on a listed key the same code means a real bad request, and swallowing it would
// hide a provider bug behind an empty data source result.
//
// Both gateways fan out under a bounded worker pool: a serial loop over a few dozen keys
// costs minutes per refresh, and one POP DescribeKey alone takes about 6s.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func (s *KmsService) DescribeKmsKeysForList(ids []string, tolerateInvalidParameter bool) ([]kms.KeyMetadata, error) {
	objects := make([]kms.KeyMetadata, len(ids))
	found := make([]bool, len(ids))
	describe := func(i int, id string) error {
		object, err := s.DescribeKmsKeyForList(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return nil
			}
			if tolerateInvalidParameter && errmsgs.IsExpectedErrors(err, "InvalidParameter") {
				return nil
			}
			return err
		}
		objects[i] = object
		found[i] = true
		return nil
	}

	if len(ids) <= kmsDescribeConcurrency {
		for i, id := range ids {
			if err := describe(i, id); err != nil {
				return nil, err
			}
		}
	} else {
		var wg sync.WaitGroup
		var mu sync.Mutex
		var firstErr error
		sem := make(chan struct{}, kmsDescribeConcurrency)
		for i, id := range ids {
			wg.Add(1)
			go func(i int, id string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				mu.Lock()
				failed := firstErr != nil
				mu.Unlock()
				if failed {
					return
				}
				if err := describe(i, id); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
				}
			}(i, id)
		}
		wg.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}

	keyMetadatas := make([]kms.KeyMetadata, 0, len(ids))
	for i := range objects {
		if found[i] {
			keyMetadatas = append(keyMetadatas, objects[i])
		}
	}
	return keyMetadatas, nil
}

func (s *KmsService) Decrypt(ciphertextBlob string, encryptionContext map[string]interface{}) (*kms.DecryptResponse, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("Decrypt") {
		log.Printf("[DEBUG] KmsService.Decrypt: using POP gateway path")
		context, err := json.Marshal(encryptionContext)
		if err != nil {
			return nil, errmsgs.WrapError(err)
		}
		request := map[string]interface{}{
			"CiphertextBlob":    ciphertextBlob,
			"EncryptionContext": string(context[:]),
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "Decrypt", "", nil, nil, request)
		if err != nil {
			return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, context, "Decrypt", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		plaintext, _ := jsonpath.Get("$.Plaintext", response)
		keyId, _ := jsonpath.Get("$.KeyId", response)
		return &kms.DecryptResponse{
			RequestId: formatAnyToString(response["RequestId"]),
			Plaintext: fmt.Sprint(plaintext),
			KeyId:     fmt.Sprint(keyId),
		}, nil
	}

	context, err := json.Marshal(encryptionContext)
	if err != nil {
		return nil, errmsgs.WrapError(err)
	}
	log.Printf("[DEBUG] KmsService.Decrypt: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDecryptRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.CiphertextBlob = ciphertextBlob
	request.EncryptionContext = string(context)

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.Decrypt(request)
	})
	bresponse, ok := raw.(*kms.DecryptResponse)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, context, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return bresponse, err
}

func (s *KmsService) Decrypt2(ciphertextBlob string, encryptionContext map[string]interface{}) (plaintext string, err error) {
	context, err := json.Marshal(encryptionContext)
	if err != nil {
		return plaintext, errmsgs.WrapError(err)
	}

	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("Decrypt") {
		log.Printf("[DEBUG] KmsService.Decrypt2: using POP gateway path")
		request := map[string]interface{}{
			"CiphertextBlob":    ciphertextBlob,
			"EncryptionContext": string(context[:]),
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "Decrypt", "", nil, nil, request)
		if err != nil {
			return plaintext, err
		}
		v, err := jsonpath.Get("$.Plaintext", response)
		if err != nil {
			return plaintext, errmsgs.WrapErrorf(err, errmsgs.FailedGetAttributeMsg, context, "$.Plaintext", response)
		}
		return fmt.Sprint(v), nil
	}

	log.Printf("[DEBUG] KmsService.Decrypt2: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDecryptRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.CiphertextBlob = ciphertextBlob
	request.EncryptionContext = string(context)

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.Decrypt(request)
	})
	bresponse, ok := raw.(*kms.DecryptResponse)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return plaintext, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, context, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return bresponse.Plaintext, nil
}

func (s *KmsService) DescribeKmsSecret(id string) (object kms.DescribeSecretResponse, err error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DescribeSecret") {
		log.Printf("[DEBUG] KmsService.DescribeKmsSecret: using POP gateway path")
		request := map[string]interface{}{
			"SecretName": id,
			"FetchTags":  "true",
		}
		response, popErr := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DescribeSecret", "", nil, nil, request)
		if popErr != nil {
			if errmsgs.IsExpectedErrors(popErr, "Forbidden.ResourceNotfound") || errmsgs.NotFoundError(popErr) {
				err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsSecret", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
				return
			}
			err = errmsgs.WrapErrorf(popErr, errmsgs.RequestV1ErrorMsg, id, "DescribeSecret", errmsgs.AlibabacloudStackSdkGoERROR, "")
			return
		}
		return flattenKmsDescribeSecretResponse(response), nil
	}

	log.Printf("[DEBUG] KmsService.DescribeKmsSecret: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDescribeSecretRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.SecretName = id
	request.FetchTags = "true"

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DescribeSecret(request)
	})
	bresponse, ok := raw.(*kms.DescribeSecretResponse)
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "Forbidden.errmsgs.ResourceNotfound") {
			err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsSecret", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
			return
		}
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		return
	}
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	return *bresponse, nil
}

func (s *KmsService) GetSecretValue(id string) (object kms.GetSecretValueResponse, err error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("GetSecretValue") {
		log.Printf("[DEBUG] KmsService.GetSecretValue: using POP gateway path")
		request := map[string]interface{}{
			"SecretName": id,
		}
		response, popErr := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "GetSecretValue", "", nil, nil, request)
		if popErr != nil {
			if errmsgs.IsExpectedErrors(popErr, "Forbidden.ResourceNotfound") || errmsgs.NotFoundError(popErr) {
				err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("kmssecret", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
				return
			}
			err = errmsgs.WrapErrorf(popErr, errmsgs.RequestV1ErrorMsg, id, "GetSecretValue", errmsgs.AlibabacloudStackSdkGoERROR, "")
			return
		}
		return flattenKmsGetSecretValueResponse(response), nil
	}

	log.Printf("[DEBUG] KmsService.GetSecretValue: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateGetSecretValueRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.SecretName = id

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.GetSecretValue(request)
	})
	bresponse, ok := raw.(*kms.GetSecretValueResponse)
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "Forbidden.errmsgs.ResourceNotfound") {
			err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("kmssecret", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
			return
		}
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		return
	}
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	return *bresponse, nil
}

func (s *KmsService) setResourceTags(d *schema.ResourceData, resourceType string) error {
	oldItems, newItems := d.GetChange("tags")
	added := make([]JsonTag, 0)
	for key, value := range newItems.(map[string]interface{}) {
		added = append(added, JsonTag{
			TagKey:   key,
			TagValue: value.(string),
		})
	}
	removed := make([]string, 0)
	for key, _ := range oldItems.(map[string]interface{}) {
		removed = append(removed, key)
	}

	if len(removed) > 0 {
		if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("UntagResource") {
			log.Printf("[DEBUG] KmsService.setResourceTags: using POP gateway path")
			request := map[string]interface{}{
				"TagKeys": string(mustJsonMarshal(removed)),
			}
			if resourceType == "key" {
				request["KeyId"] = d.Id()
			}
			if resourceType == "secret" {
				request["SecretName"] = d.Id()
			}
			_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "UntagResource", "", nil, nil, request)
			if err != nil {
				return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), "UntagResource", errmsgs.AlibabacloudStackSdkGoERROR, "")
			}
		} else {
			request := kms.CreateUntagResourceRequest()
			s.client.InitRpcRequest(*request.RpcRequest)
			if resourceType == "key" {
				request.KeyId = d.Id()
			}
			if resourceType == "secret" {
				request.SecretName = d.Id()
			}
			remove, err := json.Marshal(removed)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			request.TagKeys = string(remove)
			raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
				return kmsClient.UntagResource(request)
			})
			addDebug(request.GetActionName(), raw)
			bresponse, ok := raw.(*kms.UntagResourceResponse)
			if err != nil {
				errmsg := ""
				if ok {
					errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
				}
				return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
			}
		}
	}
	if len(added) > 0 {
		if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("TagResource") {
			log.Printf("[DEBUG] KmsService.setResourceTags: using POP gateway path")
			request := map[string]interface{}{
				"Tags": string(mustJsonMarshal(added)),
			}
			if resourceType == "key" {
				request["KeyId"] = d.Id()
			}
			if resourceType == "secret" {
				request["SecretName"] = d.Id()
			}
			_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "TagResource", "", nil, nil, request)
			if err != nil {
				return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), "TagResource", errmsgs.AlibabacloudStackSdkGoERROR, "")
			}
		} else {
			request := kms.CreateTagResourceRequest()
			s.client.InitRpcRequest(*request.RpcRequest)
			if resourceType == "key" {
				request.KeyId = d.Id()
			}
			if resourceType == "secret" {
				request.SecretName = d.Id()
			}
			add, err := json.Marshal(added)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			request.Tags = string(add)
			raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
				return kmsClient.TagResource(request)
			})
			addDebug(request.GetActionName(), raw)
			bresponse, ok := raw.(*kms.TagResourceResponse)
			if err != nil {
				errmsg := ""
				if ok {
					errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
				}
				return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
			}
		}
	}
	return nil
}

func mustJsonMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

func (s *KmsService) DescribeKmsAlias(id string) (object kms.KeyMetadata, err error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DescribeKey") {
		log.Printf("[DEBUG] KmsService.DescribeKmsAlias: using POP gateway path")
		request := map[string]interface{}{
			"KeyId": id,
		}
		response, popErr := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DescribeKey", "", nil, nil, request)
		if popErr != nil {
			if errmsgs.IsExpectedErrors(popErr, "Forbidden.AliasNotFound", "Forbidden.KeyNotFound") || errmsgs.NotFoundError(popErr) {
				err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsAlias", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
				return
			}
			err = errmsgs.WrapErrorf(popErr, errmsgs.RequestV1ErrorMsg, id, "DescribeKey", errmsgs.AlibabacloudStackSdkGoERROR, "")
			return
		}
		return flattenKmsKeyMetadata(response), nil
	}

	log.Printf("[DEBUG] KmsService.DescribeKmsAlias: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDescribeKeyRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = id

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DescribeKey(request)
	})
	bresponse, ok := raw.(*kms.DescribeKeyResponse)
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "Forbidden.AliasNotFound", "Forbidden.KeyNotFound") {
			err = errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("KmsAlias", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
			return
		}
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		return
	}
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	return bresponse.KeyMetadata, nil
}

func (s *KmsService) DescribeKmsKeyVersion(id string) (object kms.DescribeKeyVersionResponse, err error) {
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		err = errmsgs.WrapError(err)
		return
	}
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DescribeKeyVersion") {
		log.Printf("[DEBUG] KmsService.DescribeKmsKeyVersion: using POP gateway path")
		request := map[string]interface{}{
			"KeyId":        parts[0],
			"KeyVersionId": parts[1],
		}
		response, popErr := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DescribeKeyVersion", "", nil, nil, request)
		if popErr != nil {
			err = errmsgs.WrapErrorf(popErr, errmsgs.RequestV1ErrorMsg, id, "DescribeKeyVersion", errmsgs.AlibabacloudStackSdkGoERROR, "")
			return
		}
		return flattenKmsDescribeKeyVersionResponse(response), nil
	}

	log.Printf("[DEBUG] KmsService.DescribeKmsKeyVersion: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDescribeKeyVersionRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = parts[0]
	request.KeyVersionId = parts[1]

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DescribeKeyVersion(request)
	})
	bresponse, ok := raw.(*kms.DescribeKeyVersionResponse)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		return
	}
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	return *bresponse, nil
}

// ---------------------------------------------------------------------------
// New Resource-level Service methods (dual-path)
// ---------------------------------------------------------------------------

func (s *KmsService) CreateKmsKey(request map[string]interface{}) (*kms.KeyMetadata, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("CreateKey") {
		log.Printf("[DEBUG] KmsService.CreateKmsKey: using POP gateway path")
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "CreateKey", "", nil, nil, request)
		if err != nil {
			return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_key", "CreateKey", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		obj := flattenKmsKeyMetadata(response)
		return &obj, nil
	}

	log.Printf("[DEBUG] KmsService.CreateKmsKey: using legacy path (data gateway, removed in 3.21.0)")
	legacyReq := kms.CreateCreateKeyRequest()
	s.client.InitRpcRequest(*legacyReq.RpcRequest)
	if v, ok := request["Description"]; ok {
		legacyReq.Description = fmt.Sprint(v)
	}
	if v, ok := request["KeyUsage"]; ok {
		legacyReq.KeyUsage = fmt.Sprint(v)
	}
	if v, ok := request["Origin"]; ok {
		legacyReq.Origin = fmt.Sprint(v)
	}
	if v, ok := request["ProtectionLevel"]; ok {
		legacyReq.ProtectionLevel = fmt.Sprint(v)
	}
	if v, ok := request["EnableAutomaticRotation"]; ok {
		if b, ok := v.(bool); ok {
			legacyReq.EnableAutomaticRotation = requests.NewBoolean(b)
		}
	}
	if v, ok := request["RotationInterval"]; ok {
		legacyReq.RotationInterval = fmt.Sprint(v)
	}

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.CreateKey(legacyReq)
	})
	bresponse, ok := raw.(*kms.CreateKeyResponse)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_key", legacyReq.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	addDebug(legacyReq.GetActionName(), raw)
	return &bresponse.KeyMetadata, nil
}

func (s *KmsService) DisableKmsKey(keyId string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DisableKey") {
		log.Printf("[DEBUG] KmsService.DisableKmsKey: using POP gateway path")
		request := map[string]interface{}{"KeyId": keyId}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DisableKey", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, "DisableKey", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.DisableKmsKey: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDisableKeyRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = keyId
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DisableKey(request)
	})
	bresponse, ok := raw.(*kms.DisableKeyResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) EnableKmsKey(keyId string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("EnableKey") {
		log.Printf("[DEBUG] KmsService.EnableKmsKey: using POP gateway path")
		request := map[string]interface{}{"KeyId": keyId}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "EnableKey", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, "EnableKey", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.EnableKmsKey: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateEnableKeyRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = keyId
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.EnableKey(request)
	})
	bresponse, ok := raw.(*kms.EnableKeyResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) UpdateKmsKeyDescription(keyId, description string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("UpdateKeyDescription") {
		log.Printf("[DEBUG] KmsService.UpdateKmsKeyDescription: using POP gateway path")
		request := map[string]interface{}{
			"KeyId":       keyId,
			"Description": description,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "UpdateKeyDescription", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, "UpdateKeyDescription", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.UpdateKmsKeyDescription: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateUpdateKeyDescriptionRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = keyId
	request.Description = description
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.UpdateKeyDescription(request)
	})
	bresponse, ok := raw.(*kms.UpdateKeyDescriptionResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) UpdateKmsKeyRotationPolicy(keyId string, enableAutoRotation bool, rotationInterval string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("UpdateRotationPolicy") {
		log.Printf("[DEBUG] KmsService.UpdateKmsKeyRotationPolicy: using POP gateway path")
		request := map[string]interface{}{
			"KeyId":                   keyId,
			"EnableAutomaticRotation": enableAutoRotation,
			"RotationInterval":        rotationInterval,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "UpdateRotationPolicy", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, "UpdateRotationPolicy", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.UpdateKmsKeyRotationPolicy: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateUpdateRotationPolicyRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = keyId
	request.EnableAutomaticRotation = requests.NewBoolean(enableAutoRotation)
	request.RotationInterval = rotationInterval
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.UpdateRotationPolicy(request)
	})
	bresponse, ok := raw.(*kms.UpdateRotationPolicyResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) ScheduleKmsKeyDeletion(keyId string, pendingWindowInDays int) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("ScheduleKeyDeletion") {
		log.Printf("[DEBUG] KmsService.ScheduleKmsKeyDeletion: using POP gateway path")
		request := map[string]interface{}{
			"KeyId":               keyId,
			"PendingWindowInDays": pendingWindowInDays,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "ScheduleKeyDeletion", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, "ScheduleKeyDeletion", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.ScheduleKmsKeyDeletion: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateScheduleKeyDeletionRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = keyId
	request.PendingWindowInDays = requests.NewInteger(pendingWindowInDays)
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.ScheduleKeyDeletion(request)
	})
	bresponse, ok := raw.(*kms.ScheduleKeyDeletionResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) CreateKmsAlias(aliasName, keyId string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("CreateAlias") {
		log.Printf("[DEBUG] KmsService.CreateKmsAlias: using POP gateway path")
		request := map[string]interface{}{
			"AliasName": aliasName,
			"KeyId":     keyId,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "CreateAlias", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_alias", "CreateAlias", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.CreateKmsAlias: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateCreateAliasRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.AliasName = aliasName
	request.KeyId = keyId
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.CreateAlias(request)
	})
	response, ok := raw.(*kms.CreateAliasResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_alias", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) UpdateKmsAlias(aliasName, keyId string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("UpdateAlias") {
		log.Printf("[DEBUG] KmsService.UpdateKmsAlias: using POP gateway path")
		request := map[string]interface{}{
			"AliasName": aliasName,
			"KeyId":     keyId,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "UpdateAlias", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, aliasName, "UpdateAlias", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.UpdateKmsAlias: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateUpdateAliasRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.AliasName = aliasName
	request.KeyId = keyId
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.UpdateAlias(request)
	})
	response, ok := raw.(*kms.UpdateAliasResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, aliasName, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) DeleteKmsAlias(aliasName string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DeleteAlias") {
		log.Printf("[DEBUG] KmsService.DeleteKmsAlias: using POP gateway path")
		request := map[string]interface{}{
			"AliasName": aliasName,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DeleteAlias", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, aliasName, "DeleteAlias", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.DeleteKmsAlias: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDeleteAliasRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.AliasName = aliasName
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DeleteAlias(request)
	})
	response, ok := raw.(*kms.DeleteAliasResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, aliasName, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) CreateKmsSecret(request map[string]interface{}) (string, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("CreateSecret") {
		log.Printf("[DEBUG] KmsService.CreateKmsSecret: using POP gateway path")
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "CreateSecret", "", nil, nil, request)
		if err != nil {
			return "", errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_secret", "CreateSecret", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return formatAnyToString(response["SecretName"]), nil
	}

	log.Printf("[DEBUG] KmsService.CreateKmsSecret: using legacy path (data gateway, removed in 3.21.0)")
	legacyReq := kms.CreateCreateSecretRequest()
	s.client.InitRpcRequest(*legacyReq.RpcRequest)
	if v, ok := request["Description"]; ok {
		legacyReq.Description = fmt.Sprint(v)
	}
	if v, ok := request["EncryptionKeyId"]; ok {
		legacyReq.EncryptionKeyId = fmt.Sprint(v)
	}
	if v, ok := request["SecretData"]; ok {
		legacyReq.SecretData = fmt.Sprint(v)
	}
	if v, ok := request["SecretDataType"]; ok {
		legacyReq.SecretDataType = fmt.Sprint(v)
	}
	if v, ok := request["SecretName"]; ok {
		legacyReq.SecretName = fmt.Sprint(v)
	}
	if v, ok := request["Tags"]; ok {
		legacyReq.Tags = fmt.Sprint(v)
	}
	if v, ok := request["VersionId"]; ok {
		legacyReq.VersionId = fmt.Sprint(v)
	}

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.CreateSecret(legacyReq)
	})
	if err != nil {
		errmsg := ""
		if response, ok := raw.(*kms.CreateSecretResponse); ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return "", errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_secret", legacyReq.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	addDebug(legacyReq.GetActionName(), raw)
	resp, _ := raw.(*kms.CreateSecretResponse)
	return resp.SecretName, nil
}

func (s *KmsService) UpdateKmsSecret(secretName, description string) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("UpdateSecret") {
		log.Printf("[DEBUG] KmsService.UpdateKmsSecret: using POP gateway path")
		request := map[string]interface{}{
			"SecretName":  secretName,
			"Description": description,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "UpdateSecret", "", nil, nil, request)
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, secretName, "UpdateSecret", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.UpdateKmsSecret: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateUpdateSecretRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.SecretName = secretName
	request.Description = description
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.UpdateSecret(request)
	})
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if response, ok := raw.(*kms.UpdateSecretResponse); ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, secretName, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) PutKmsSecretValue(request map[string]interface{}) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("PutSecretValue") {
		log.Printf("[DEBUG] KmsService.PutKmsSecretValue: using POP gateway path")
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "PutSecretValue", "", nil, nil, request)
		if err != nil {
			secretName, _ := request["SecretName"].(string)
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, secretName, "PutSecretValue", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.PutKmsSecretValue: using legacy path (data gateway, removed in 3.21.0)")
	legacyReq := kms.CreatePutSecretValueRequest()
	s.client.InitRpcRequest(*legacyReq.RpcRequest)
	if v, ok := request["SecretName"]; ok {
		legacyReq.SecretName = fmt.Sprint(v)
	}
	if v, ok := request["SecretData"]; ok {
		legacyReq.SecretData = fmt.Sprint(v)
	}
	if v, ok := request["VersionId"]; ok {
		legacyReq.VersionId = fmt.Sprint(v)
	}
	if v, ok := request["SecretDataType"]; ok {
		legacyReq.SecretDataType = fmt.Sprint(v)
	}
	if v, ok := request["VersionStages"]; ok {
		legacyReq.VersionStages = fmt.Sprint(v)
	}

	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.PutSecretValue(legacyReq)
	})
	addDebug(legacyReq.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if response, ok := raw.(*kms.PutSecretValueResponse); ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, legacyReq.SecretName, legacyReq.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) DeleteKmsSecret(secretName string, forceDelete bool, recoveryWindow int) error {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("DeleteSecret") {
		log.Printf("[DEBUG] KmsService.DeleteKmsSecret: using POP gateway path")
		request := map[string]interface{}{
			"SecretName":                 secretName,
			"ForceDeleteWithoutRecovery": forceDelete,
			"RecoveryWindowInDays":       recoveryWindow,
		}
		_, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "DeleteSecret", "", nil, nil, request)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "Forbidden.ResourceNotfound") || errmsgs.NotFoundError(err) {
				return nil
			}
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, secretName, "DeleteSecret", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return nil
	}

	log.Printf("[DEBUG] KmsService.DeleteKmsSecret: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateDeleteSecretRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.SecretName = secretName
	request.ForceDeleteWithoutRecovery = fmt.Sprintf("%v", forceDelete)
	request.RecoveryWindowInDays = fmt.Sprintf("%v", recoveryWindow)
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.DeleteSecret(request)
	})
	addDebug(request.GetActionName(), raw)
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "Forbidden.errmsgs.ResourceNotfound") {
			return nil
		}
		errmsg := ""
		if response, ok := raw.(*kms.DeleteSecretResponse); ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, secretName, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return nil
}

func (s *KmsService) EncryptKms(plaintext, keyId string, encryptionContext map[string]interface{}) (string, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("Encrypt") {
		log.Printf("[DEBUG] KmsService.EncryptKms: using POP gateway path")
		request := map[string]interface{}{
			"Plaintext": plaintext,
			"KeyId":     keyId,
		}
		if len(encryptionContext) > 0 {
			ctxJson, err := json.Marshal(encryptionContext)
			if err != nil {
				return "", errmsgs.WrapError(err)
			}
			request["EncryptionContext"] = string(ctxJson)
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "Encrypt", "", nil, nil, request)
		if err != nil {
			return "", errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_ciphertext", "Encrypt", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		return formatAnyToString(response["CiphertextBlob"]), nil
	}

	log.Printf("[DEBUG] KmsService.EncryptKms: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateEncryptRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.Plaintext = plaintext
	request.KeyId = keyId
	if len(encryptionContext) > 0 {
		ctxJson, err := json.Marshal(encryptionContext)
		if err != nil {
			return "", errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, "alibabacloudstack_kms_ciphertext", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR)
		}
		request.EncryptionContext = string(ctxJson)
	}
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.Encrypt(request)
	})
	if err != nil {
		errmsg := ""
		if response, ok := raw.(*kms.EncryptResponse); ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return "", errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_ciphertext", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*kms.EncryptResponse)
	return response.CiphertextBlob, nil
}

func (s *KmsService) ListKmsKeys(pageSize, pageNumber int) (*kms.ListKeysResponse, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("ListKeys") {
		log.Printf("[DEBUG] KmsService.ListKmsKeys: using POP gateway path")
		request := map[string]interface{}{
			"PageSize":   pageSize,
			"PageNumber": pageNumber,
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "ListKeys", "", nil, nil, request)
		if err != nil {
			return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_keys", "ListKeys", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		obj := flattenKmsListKeysResponse(response)
		return &obj, nil
	}

	log.Printf("[DEBUG] KmsService.ListKmsKeys: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateListKeysRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.PageSize = requests.NewInteger(pageSize)
	request.PageNumber = requests.NewInteger(pageNumber)
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.ListKeys(request)
	})
	response, ok := raw.(*kms.ListKeysResponse)
	addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_keys", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return response, nil
}

func (s *KmsService) ListKmsAliases(pageSize, pageNumber int) (*kms.ListAliasesResponse, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("ListAliases") {
		log.Printf("[DEBUG] KmsService.ListKmsAliases: using POP gateway path")
		request := map[string]interface{}{
			"PageSize":   pageSize,
			"PageNumber": pageNumber,
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "ListAliases", "", nil, nil, request)
		if err != nil {
			return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_aliases", "ListAliases", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		obj := flattenKmsListAliasesResponse(response)
		return &obj, nil
	}

	log.Printf("[DEBUG] KmsService.ListKmsAliases: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateListAliasesRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.PageSize = requests.NewInteger(pageSize)
	request.PageNumber = requests.NewInteger(pageNumber)
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.ListAliases(request)
	})
	response, ok := raw.(*kms.ListAliasesResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_aliases", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return response, nil
}

// ListKmsAliasesByKeyId returns the alias names currently bound to keyId.
//
// DescribeKmsAlias borrows DescribeKey, which on the POP gateway answers 503 rather than
// NotFound once the alias has been deleted, so callers that only need to know whether an
// alias is still bound use this listing instead.
func (s *KmsService) ListKmsAliasesByKeyId(keyId string) ([]string, error) {
	var names []string
	collect := func(from map[string]interface{}) {
		aliasesMap := getMap(from, "Aliases")
		if aliasesMap == nil {
			return
		}
		for _, a := range getSlice(aliasesMap, "Alias") {
			if aliasMap, ok := a.(map[string]interface{}); ok {
				names = append(names, formatAnyToString(aliasMap["AliasName"]))
			}
		}
	}

	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("ListAliasesByKeyId") {
		log.Printf("[DEBUG] KmsService.ListKmsAliasesByKeyId: using POP gateway path")
		request := map[string]interface{}{
			"KeyId":      keyId,
			"PageSize":   PageSizeLarge,
			"PageNumber": 1,
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "ListAliasesByKeyId", "", nil, nil, request)
		if err != nil {
			return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, "ListAliasesByKeyId", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		collect(response)
		return names, nil
	}

	log.Printf("[DEBUG] KmsService.ListKmsAliasesByKeyId: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateListAliasesByKeyIdRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.KeyId = keyId
	request.PageSize = requests.NewInteger(PageSizeLarge)
	request.PageNumber = requests.NewInteger(1)
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.ListAliasesByKeyId(request)
	})
	bresponse, ok := raw.(*kms.ListAliasesByKeyIdResponse)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, keyId, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	for _, alias := range bresponse.Aliases.Alias {
		names = append(names, alias.AliasName)
	}
	return names, nil
}

func (s *KmsService) ListKmsSecrets(pageSize, pageNumber int, fetchTags string) (*kms.ListSecretsResponse, error) {
	if s.client.ShouldUseKmsPopGateway() && kmsPopSupportsApi("ListSecrets") {
		log.Printf("[DEBUG] KmsService.ListKmsSecrets: using POP gateway path")
		request := map[string]interface{}{
			"PageSize":   pageSize,
			"PageNumber": pageNumber,
		}
		if fetchTags != "" {
			request["FetchTags"] = fetchTags
		}
		response, err := s.client.DoTeaRequest("POST", "Kms", "2016-01-20", "ListSecrets", "", nil, nil, request)
		if err != nil {
			return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_secrets", "ListSecrets", errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		obj := flattenKmsListSecretsResponse(response)
		return &obj, nil
	}

	log.Printf("[DEBUG] KmsService.ListKmsSecrets: using legacy path (data gateway, removed in 3.21.0)")
	request := kms.CreateListSecretsRequest()
	s.client.InitRpcRequest(*request.RpcRequest)
	request.PageSize = requests.NewInteger(pageSize)
	request.PageNumber = requests.NewInteger(pageNumber)
	if fetchTags != "" {
		request.FetchTags = fetchTags
	}
	raw, err := s.client.WithKmsClient(func(kmsClient *kms.Client) (interface{}, error) {
		return kmsClient.ListSecrets(request)
	})
	response, ok := raw.(*kms.ListSecretsResponse)
	addDebug(request.GetActionName(), raw)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(response.BaseResponse)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_kms_secrets", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	return response, nil
}
