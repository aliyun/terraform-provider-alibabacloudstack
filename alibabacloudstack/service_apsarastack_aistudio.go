package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// AistudioService wraps the AI Studio (popcode "aipaas") online service family.
// Every operation is a ROA call whose parameters travel in the request body:
// the POP gateway declares them with tagPosition="Body" and the backend
// controller binds them with @RequestBody, so passing them as query arguments
// makes Spring fail with "Required request body is missing".
type AistudioService struct {
	client *connectivity.AlibabacloudStackClient
}

const (
	aistudioPopcode    = "aipaas"
	aistudioApiVersion = "2024-06-24"
	// DeleteCustomImage is the only aipaas action registered under this version;
	// every other action returns InvalidAction.NotFound if switched over. Here it
	// takes a bare imageId and removes the whole collection, whereas the
	// 2024-06-24 variant deletes one version at a time and leaves the empty
	// collection behind.
	aistudioCollectionApiVersion = "2025-01-15"
)

// Online service lifecycle states reported by the "serviceStatus" field.
// Only 1 and 2 have been observed on a live environment; the backend keeps the
// service in another value while it is still being deployed.
const (
	AistudioOnlineServiceRunning = "1"
	AistudioOnlineServiceStopped = "2"
)

// Derived vocabulary handed to resource.StateChangeConf. It is deliberately
// narrower than serviceStatus so that an unlisted backend value is treated as
// "still transitioning" instead of aborting the wait with "unexpected state".
const (
	aistudioOnlineStatusRunning      = "Running"
	aistudioOnlineStatusStopped      = "Stopped"
	aistudioOnlineStatusTransitioned = "Transitioning"
	aistudioOnlineStatusDeleted      = ""
)

// aistudioJSONParam decodes a Terraform JSON string into the native structure
// expected by a POP parameter declared as type="Json". Sending the raw string
// instead makes the backend reject it with
// "JSON parse error: Cannot deserialize value of type java.util.ArrayList<...>
// from String value".
func aistudioJSONParam(name, configured string) (interface{}, error) {
	var value interface{}
	if err := json.Unmarshal([]byte(configured), &value); err != nil {
		return nil, fmt.Errorf("invalid JSON in %s: %w", name, err)
	}
	return value, nil
}

// aistudioJSONEquivalent reports whether two JSON documents carry the same
// value, ignoring key order and insignificant whitespace.
func aistudioJSONEquivalent(oldValue, newValue string) bool {
	var a, b interface{}
	if err := json.Unmarshal([]byte(oldValue), &a); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(newValue), &b); err != nil {
		return false
	}
	canonicalA, err := json.Marshal(a)
	if err != nil {
		return false
	}
	canonicalB, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return string(canonicalA) == string(canonicalB)
}

// ListAistudioOnlineServices calls ListOnlineService with the supplied query
// parameters and hands back the raw response, which carries "data" and
// "totalCount".
func (s *AistudioService) ListAistudioOnlineServices(query map[string]interface{}) (map[string]interface{}, error) {
	return s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListOnlineService",
		"/online-service/list", nil, query, nil)
}

// DescribeAistudioOnlineService reads one online service through
// ListOnlineService. GetOnlineService is not usable here: it resolves the
// owning sub-account first and answers "You are not authorized to get subuid ."
// for callers without one. The ASCM resource metadata for this product uses
// ListOnlineService as its describeApi for the same reason.
func (s *AistudioService) DescribeAistudioOnlineService(id string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"serviceId": id,
	}

	response, err := s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListOnlineService",
		"/online-service/list", nil, request, nil)
	if err != nil {
		return nil, err
	}

	items, ok := response["data"].([]interface{})
	if !ok || len(items) == 0 {
		return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioOnlineService", id))
	}

	object, ok := items[0].(map[string]interface{})
	if !ok {
		return nil, errmsgs.Error("ListOnlineService returned an unexpected item type for %s", id)
	}
	return object, nil
}

// OnlineServiceStateRefreshFunc maps the raw serviceStatus onto the derived
// vocabulary. A non-empty failedMsg is raised as a hard failure so that the
// wait does not run until the timeout when the deployment already broke.
func (s *AistudioService) OnlineServiceStateRefreshFunc(id string, failStates []string) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAistudioOnlineService(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return nil, aistudioOnlineStatusDeleted, nil
			}
			return nil, "", errmsgs.WrapError(err)
		}

		status := strings.TrimSpace(fmt.Sprint(object["serviceStatus"]))
		if msg, ok := object["failedMsg"].(string); ok && strings.TrimSpace(msg) != "" {
			for _, failState := range failStates {
				if status == failState {
					return object, aistudioOnlineStatusTransitioned, errmsgs.Error(
						"AistudioOnlineService %s failed with serviceStatus %s: %s", id, status, msg)
				}
			}
			return object, aistudioOnlineStatusTransitioned, errmsgs.Error(
				"AistudioOnlineService %s failed: %s", id, msg)
		}

		switch status {
		case AistudioOnlineServiceRunning:
			return object, aistudioOnlineStatusRunning, nil
		case AistudioOnlineServiceStopped:
			return object, aistudioOnlineStatusStopped, nil
		}
		return object, aistudioOnlineStatusTransitioned, nil
	}
}

// CreateAistudioOnlineService posts the whole create request body and returns
// the serviceId handed back in the "data" field.
func (s *AistudioService) CreateAistudioOnlineService(request map[string]interface{}) (string, error) {
	response, err := s.client.DoTeaRequest("POST", aistudioPopcode, aistudioApiVersion, "CreateOnlineService",
		"/online-service/create", nil, nil, request)
	if err != nil {
		return "", err
	}

	id, ok := response["data"].(string)
	if !ok || id == "" {
		return "", errmsgs.Error("CreateOnlineService did not return a serviceId, response: %v", response)
	}
	return id, nil
}

// ModifyAistudioOnlineService sends one of the update bodies. The aipaas API
// family splits updates over several endpoints, all keyed by serviceId. Most
// parameters are declared tagPosition="Body"; ModifyOnlineServiceConfig is the
// exception and needs gpuMemCount in the query string.
func (s *AistudioService) ModifyAistudioOnlineService(method, action, pattern string, query, body map[string]interface{}) error {
	response, err := s.client.DoTeaRequest(method, aistudioPopcode, aistudioApiVersion, action,
		pattern, nil, query, body)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("%s failed: %v", action, response["errorMessage"])
	}
	return nil
}

// DeleteAistudioOnlineService removes the service. serviceId is the only
// parameter this endpoint declares as required, and it sits in the query string.
func (s *AistudioService) DeleteAistudioOnlineService(id string) error {
	request := map[string]interface{}{
		"serviceId": id,
	}
	_, err := s.client.DoTeaRequest("DELETE", aistudioPopcode, aistudioApiVersion, "DeleteOnlineService",
		"/online-service/delete", nil, request, nil)
	return err
}

// ============================================================================
// Aistudio Image
// ============================================================================

// ListAistudioImages calls ListImages with the supplied query parameters.
func (s *AistudioService) ListAistudioImages(query map[string]interface{}) (map[string]interface{}, error) {
	return s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListImages",
		"/image/listImages", nil, query, nil)
}

// DescribeAistudioImage reads one image through ListImages. GetImage is not
// registered, so filtering by imageId is the only viable describe path.
func (s *AistudioService) DescribeAistudioImage(id string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"imageId": id,
	}

	response, err := s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListImages",
		"/image/listImages", nil, request, nil)
	if err != nil {
		return nil, err
	}

	items, ok := response["data"].([]interface{})
	if !ok || len(items) == 0 {
		return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioImage", id))
	}

	// ListImages may return multiple images; match by imageId.
	for _, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		imageIdVal, ok := object["imageId"].(string)
		if !ok || imageIdVal != id {
			continue
		}
		// A collection with imageVersionCount=0 is the normal steady state of
		// alicloud_stack_aistudio_image: the resource owns the collection, while
		// versions are separate resources that may all be removed. Existence is
		// therefore decided by presence in ListImages only.
		return object, nil
	}

	return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioImage", id))
}

// CreateAistudioImage posts the create request body and returns the imageId
// handed back in the "data" field.
func (s *AistudioService) CreateAistudioImage(request map[string]interface{}) (string, error) {
	response, err := s.client.DoTeaRequest("POST", aistudioPopcode, aistudioApiVersion, "CreateCustomImage",
		"/image/createCustomImage", nil, nil, request)
	if err != nil {
		return "", err
	}

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return "", errmsgs.Error("CreateCustomImage did not return data object, response: %v", response)
	}
	id, ok := data["imageId"].(string)
	if !ok || id == "" {
		return "", errmsgs.Error("CreateCustomImage did not return an imageId, response: %v", response)
	}
	return id, nil
}

// ModifyAistudioImage sends the update body for UpdateCustomImage.
func (s *AistudioService) ModifyAistudioImage(body map[string]interface{}) error {
	imageId, ok := body["imageId"].(string)
	if !ok || imageId == "" {
		return errmsgs.Error("ModifyAistudioImage missing imageId")
	}
	response, err := s.client.DoTeaRequest("PUT", aistudioPopcode, aistudioApiVersion, "UpdateCustomImage",
		"/image/updateCustomImage", nil, map[string]interface{}{"imageId": imageId}, body)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("UpdateCustomImage failed: %v", response["errorMessage"])
	}
	return nil
}

// ListAistudioImageVersions returns all versions belonging to the given imageId.
func (s *AistudioService) ListAistudioImageVersions(imageId string) ([]map[string]interface{}, error) {
	request := map[string]interface{}{
		"imageId":  imageId,
		"pageSize": 100,
	}

	var results []map[string]interface{}
	pageIndex := 1
	for {
		request["pageIndex"] = pageIndex
		response, err := s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListImageVersions",
			"/image/listImageVersions", nil, request, nil)
		if err != nil {
			return nil, err
		}

		items, ok := response["data"].([]interface{})
		if !ok {
			break
		}
		for _, item := range items {
			if obj, ok := item.(map[string]interface{}); ok {
				results = append(results, obj)
			}
		}

		total := mustToInt(response["totalCount"])
		if len(items) == 0 || pageIndex*100 >= total {
			break
		}
		pageIndex++
	}
	return results, nil
}

// DescribeAistudioImageVersion reads one version through ListImageVersions.
func (s *AistudioService) DescribeAistudioImageVersion(imageId, version string) (map[string]interface{}, error) {
	versions, err := s.ListAistudioImageVersions(imageId)
	if err != nil {
		return nil, err
	}
	for _, v := range versions {
		if vv, ok := v["imageVersion"].(string); ok && vv == version {
			return v, nil
		}
	}
	return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioImageVersion", version))
}

// DescribeAistudioImageVersionById is a single-argument wrapper for the test
// framework, which expects describe methods to take one id string.
// The id format is "imageId:version".
func (s *AistudioService) DescribeAistudioImageVersionById(id string) (map[string]interface{}, error) {
	imageId, version, err := parseAistudioImageVersionId(id)
	if err != nil {
		return nil, err
	}
	return s.DescribeAistudioImageVersion(imageId, version)
}

// parseAistudioImageVersionId splits the compound id "imageId:version".
func parseAistudioImageVersionId(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return "", "", errmsgs.Error("invalid AistudioImageVersion id %s, expected imageId:version", id)
	}
	return parts[0], parts[1], nil
}

// DeleteAistudioImageVersion removes a single image version by imageVersionId.
// The backend requires both imageId and imageVersionId even though the POP
// parameter only declares imageVersionId.
func (s *AistudioService) DeleteAistudioImageVersion(imageId, versionId string) error {
	request := map[string]interface{}{
		"imageId":        imageId,
		"imageVersionId": versionId,
	}
	response, err := s.client.DoTeaRequest("DELETE", aistudioPopcode, aistudioApiVersion, "DeleteCustomImage",
		"/image/deleteCustomImage", nil, request, nil)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("DeleteCustomImage failed: %v", response["errorMessage"])
	}
	return nil
}

// DeleteAistudioImageCollection removes an image collection and all its
// versions. The imageId must be passed as a query parameter; placing it in the
// request body makes the call fail.
func (s *AistudioService) DeleteAistudioImageCollection(imageId string) error {
	if imageId == "" {
		return errmsgs.Error("DeleteAistudioImageCollection missing imageId")
	}
	response, err := s.client.DoTeaRequest("DELETE", aistudioPopcode, aistudioCollectionApiVersion,
		"DeleteCustomImage", "/image/deleteCustomImage", nil,
		map[string]interface{}{"imageId": imageId}, nil)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("DeleteCustomImage(collection) failed: %v", response["errorMessage"])
	}
	return nil
}

// ============================================================================
// Aistudio Dataset
// ============================================================================

// ListAistudioDatasets calls ListDatasets with the supplied query parameters.
func (s *AistudioService) ListAistudioDatasets(query map[string]interface{}) (map[string]interface{}, error) {
	return s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListDatasets",
		"/dataset/listDatasets", nil, query, nil)
}

// DescribeAistudioDataset reads one dataset through GetDataset.
func (s *AistudioService) DescribeAistudioDataset(id string) (map[string]interface{}, error) {
	response, err := s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "GetDataset",
		"/dataset/getDataset/"+id, nil, nil, nil)
	if err != nil {
		if errmsgs.NotFoundError(err) || errmsgs.IsThrottling(err) {
			return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioDataset", id))
		}
		if strings.Contains(err.Error(), "You are not authorized to do this action") {
			return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioDataset", id))
		}
		// The backend returns aipaas.dataset.dataset.NotExist when the dataset has been deleted.
		if strings.Contains(err.Error(), "aipaas.dataset.dataset.NotExist") ||
			strings.Contains(err.Error(), "The dataset does not exist") {
			return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioDataset", id))
		}
		return nil, err
	}

	object, ok := response["data"].(map[string]interface{})
	if !ok {
		return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioDataset", id))
	}
	return object, nil
}

// CreateAistudioDataset posts the create request body and returns the datasetId.
// CreateDataset uses API version 2025-01-15 on the 236E environment.
func (s *AistudioService) CreateAistudioDataset(request map[string]interface{}) (string, error) {
	response, err := s.client.DoTeaRequest("POST", aistudioPopcode, "2025-01-15", "CreateDataset",
		"/dataset/createDataset", nil, nil, request)
	if err != nil {
		return "", err
	}

	// Actual response wraps datasetId inside a data object:
	// {"data": {"datasetId": "...", "datasetVersion": "v1"}, "success": true}
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return "", errmsgs.Error("CreateDataset did not return data object, response: %v", response)
	}
	id, ok := data["datasetId"].(string)
	if !ok || id == "" {
		return "", errmsgs.Error("CreateDataset did not return a datasetId, response: %v", response)
	}
	return id, nil
}

// ModifyAistudioDataset sends the update body for UpdateDataset.
func (s *AistudioService) ModifyAistudioDataset(id string, body map[string]interface{}) error {
	response, err := s.client.DoTeaRequest("POST", aistudioPopcode, aistudioApiVersion, "UpdateDataset",
		"/dataset/updateDataset/"+id, nil, nil, body)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("UpdateDataset failed: %v", response["errorMessage"])
	}
	return nil
}

// DeleteAistudioDataset removes the dataset.
func (s *AistudioService) DeleteAistudioDataset(id string) error {
	_, err := s.client.DoTeaRequest("DELETE", aistudioPopcode, aistudioApiVersion, "DeleteDataset",
		"/dataset/deleteDataset/"+id, nil, nil, nil)
	return err
}

// ============================================================================
// Aistudio CodeRepo (CodeSet)
// ============================================================================

// ListAistudioCodeRepos calls ListCodeRepo with the supplied query parameters.
func (s *AistudioService) ListAistudioCodeRepos(query map[string]interface{}) (map[string]interface{}, error) {
	return s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "ListCodeRepo",
		"/codeRepo/listCodeRepo", nil, query, nil)
}

// DescribeAistudioCodeRepo reads one code repo through GetCodeRepoDetail.
func (s *AistudioService) DescribeAistudioCodeRepo(id string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"codeRepoId": id,
	}

	response, err := s.client.DoTeaRequest("GET", aistudioPopcode, aistudioApiVersion, "GetCodeRepoDetail",
		"/codeRepo/getCodeRepoDetail", nil, request, nil)
	if err != nil {
		return nil, err
	}

	object, ok := response["data"].(map[string]interface{})
	if !ok {
		return nil, errmsgs.GetNotFoundErrorFromString(errmsgs.GetNotFoundMessage("AistudioCodeRepo", id))
	}
	return object, nil
}

// CreateAistudioCodeRepo posts the create request body and returns the codeRepoId.
func (s *AistudioService) CreateAistudioCodeRepo(request map[string]interface{}) (string, error) {
	response, err := s.client.DoTeaRequest("POST", aistudioPopcode, aistudioApiVersion, "CreateCodeRepo",
		"/codeRepo/createCodeRepo", nil, nil, request)
	if err != nil {
		return "", err
	}

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return "", errmsgs.Error("CreateCodeRepo did not return data object, response: %v", response)
	}
	id, ok := data["codeRepoId"].(string)
	if !ok || id == "" {
		return "", errmsgs.Error("CreateCodeRepo did not return a codeRepoId, response: %v", response)
	}
	return id, nil
}

// ModifyAistudioCodeRepo sends the update body for UpdateCodeRepo.
func (s *AistudioService) ModifyAistudioCodeRepo(body map[string]interface{}) error {
	codeRepoId, ok := body["codeRepoId"].(string)
	if !ok || codeRepoId == "" {
		return errmsgs.Error("ModifyAistudioCodeRepo missing codeRepoId")
	}
	response, err := s.client.DoTeaRequest("PUT", aistudioPopcode, aistudioApiVersion, "UpdateCodeRepo",
		"/codeRepo/updateCodeRepo", nil, map[string]interface{}{"codeRepoId": codeRepoId}, body)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("UpdateCodeRepo failed: %v", response["errorMessage"])
	}
	return nil
}

// DeleteAistudioCodeRepo removes the code repo by codeRepoId.
func (s *AistudioService) DeleteAistudioCodeRepo(id string) error {
	request := map[string]interface{}{
		"codeRepoId": id,
	}
	response, err := s.client.DoTeaRequest("DELETE", aistudioPopcode, aistudioApiVersion, "DeleteCodeRepo",
		"/codeRepo/deleteCodeRepo", nil, request, nil)
	if err != nil {
		return err
	}
	if success, ok := response["success"].(bool); ok && !success {
		return errmsgs.Error("DeleteCodeRepo failed: %v", response["errorMessage"])
	}
	return nil
}
