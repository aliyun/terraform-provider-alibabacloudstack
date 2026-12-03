package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

var SlsClientTimeoutCatcher = Catcher{errmsgs.LogClientTimeout, 15, 5}

// slsEndpointCache caches the mapping from project name to data endpoint to avoid repeated API calls.
var (
	slsEndpointCache   = make(map[string]string)
	slsEndpointCacheMu sync.RWMutex
)

// slsClusterEndpoints caches the globally resolved SLS cluster endpoints to avoid repeated API calls.
var (
	slsClusterEndpoints   *SlsClusterEndpoint
	slsClusterEndpointsMu sync.RWMutex
)

type SlsClusterEndpoint struct {
	Name       string `json:"name"`
	RegionId   string `json:"regionId"`
	DataServer string `json:"dataServer"`
	ScmServer  string `json:"scmServer"`
	Status     string `json:"status"`
	Zone       string `json:"zone"`
}

type SlsListClustersResponse struct {
	Count    int                  `json:"count"`
	Total    int                  `json:"total"`
	Clusters []SlsClusterEndpoint `json:"clusters"`
}

type LogService struct {
	client *connectivity.AlibabacloudStackClient
}

type LogProject struct {
	CreateTime         string   `json:"createTime"`
	LastModifyTime     string   `json:"lastModifyTime"`
	Description        string   `json:"description"`
	Owner              string   `json:"owner"`
	ProjectName        string   `json:"projectName"`
	Region             string   `json:"region"`
	Status             string   `json:"status"`
	ResourceGroupId    string   `json:"resourceGroupId"`
	DataRedundancyType string   `json:"dataRedundancyType"`
	ClusterName        string   `json:"clusterName"`
	DataEndpoint       string   `json:"dataEndpoint"`
	RecycleBinEnabled  bool     `json:"recycleBinEnabled"`
	Location           string   `json:"location"`
	Quota              LogQuota `json:"quota"`
}

type LogQuota struct {
	LogStore       int `json:"LogStore"`
	Report         int `json:"Report"`
	SavedSearch    int `json:"SavedSearch"`
	Config         int `json:"Config"`
	MinWriteQuota  int `json:"MinWriteQuota"`
	Dashboard      int `json:"Dashboard"`
	MinReadQuota   int `json:"MinReadQuota"`
	Ingestion      int `json:"Ingestion"`
	MachineGroup   int `json:"MachineGroup"`
	ScheduledSQL   int `json:"ScheduledSQL"`
	Export         int `json:"Export"`
	Alert          int `json:"Alert"`
	ETL            int `json:"ETL"`
	Shard          int `json:"Shard"`
	Chart          int `json:"Chart"`
	MinLengthQuota int `json:"MinLengthQuota"`
}

func (s *LogService) DescribeLogProject(id string) (*LogProject, error) {
	var err error
	var logProject *LogProject

	// Attempt 1: New API (2019-10-23)
	requestBody := map[string]interface{}{"ProjectName": id}
	requestHeaders := map[string]string{"AccessKeyId": s.client.AccessKey}
	response, err := s.client.DoTeaRequest("GET", "Sls", "2020-03-31", "GetProject", "/sls/v1/project/getProject", requestHeaders, requestBody, nil)

	// If new API fails, fallback to old API
	if err != nil && errmsgs.IsExpectedErrors(err, "InvalidVersion") {
		// DEPRECATED: This ASAPI fallback path is deprecated and will be removed in version 3.21.0.
		// ASAPI is closed in 3.18+. Please migrate to the POP ListClusters API for automatic endpoint resolution.
		log.Printf("[WARN] SLS 2019-10-23 GetProject failed: %v, fallback to 2020-03-31 API", err)

		// Attempt 2: Old API (2020-03-31) - will be removed in 3.21.0
		request := s.client.NewCommonRequest("POST", "SLS", "2020-03-31", "GetProject", "")
		request.SetDomain(s.client.Config.Endpoints[connectivity.ASAPICode])
		request.QueryParams["ProjectName"] = id

		bresponse, err := s.client.ProcessCommonRequest(request)
		addDebug(request.GetActionName(), bresponse, request, request.QueryParams)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "ProjectNotExist") {
				return logProject, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
			}
			if bresponse == nil {
				return logProject, errmsgs.WrapErrorf(err, "Process Common Request Failed")
			}
			errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			return logProject, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		}
		err = json.Unmarshal(bresponse.GetHttpContentBytes(), &logProject)
	} else if err != nil {
		if errcode, ok := response["errorCode"]; ok && (errcode.(string) == "ProjectNotExist" || errcode.(string) == "BadRequest") {
			return logProject, errmsgs.GetNotFoundErrorFromString("LogProject not found")
		}
		// Also treat SCMG invocation failure as not found (project does not exist on SLS endpoint)
		if strings.Contains(err.Error(), "invoke SCMG failed") {
			return logProject, errmsgs.GetNotFoundErrorFromString("LogProject not found")
		}
		if strings.Contains(err.Error(), "BadRequest") {
			return logProject, errmsgs.GetNotFoundErrorFromString("LogProject not found")
		}
		return logProject, errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, id, "GetProject", errmsgs.AlibabacloudStackSdkGoERROR, err)
	} else {
		// Parse response from DoTeaRequest
		if responseBytes, err := json.Marshal(response); err != nil {
			return logProject, err
		} else {
			err = json.Unmarshal(responseBytes, &logProject)
		}
	}

	// if logProject != nil && logProject.ProjectName == "" && len(logProject.LogQuota) > 0 {
	// 	for _, k := range logProject.LogQuota {
	// 		if k.ProjectName == id {
	// 			logProject.ProjectName = k.ProjectName
	// 			logProject.Description = k.Description
	// 			logProject.ClusterName = k.ClusterName
	// 			break
	// 		}
	// 	}
	// }
	if logProject == nil || logProject.ProjectName == "" {
		return logProject, errmsgs.GetNotFoundErrorFromString("LogProject not found")
	}
	return logProject, nil
}

// IsSlsClusterListUnavailable checks if the error indicates that ListClusters POP API is not available.
func IsSlsClusterListUnavailable(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// HTTP 404, DNS failure, gateway-level errors, or permission errors indicating the API/endpoint is not available
	unavailablePatterns := []string{
		"404",
		"InvalidApi",
		"InvalidAction.NotFound",
		"MissingParameter",
		"InvalidAction",
		"UnsupportedOperation",
		"The specified api is not found",
		"no such host",
		"ERR_DNS_FAIL",
		"Unable to determine IP address",
		"Server Failure",
		"NameResolutionError",
		"dial tcp: lookup",
		"No permission",
		"ascm.manage.InternalError",
		"Forbidden",
		"InvalidProduct.NotFound",
	}
	for _, pattern := range unavailablePatterns {
		if strings.Contains(errStr, pattern) {
			return true
		}
	}
	return false
}

// GetSlsEndpointViaClusterList attempts to resolve SLS endpoints via ListClusters POP API.
// It falls back to ListClusters via ASAPI endpoint if ListClusters is unavailable.
// If the configured SLS endpoint fails with DNS/connection errors, it tries an alternate
// SLS management endpoint pattern: sls-management-pop.{region}.intra.{domain}
func (s *LogService) GetSlsEndpointViaClusterList() (*SlsClusterEndpoint, error) {
	var result SlsListClustersResponse
	var err error

	// Attempt 1: Try ListClusters via DoTeaRequest (new Tea SDK style)
	requestHeaders := map[string]string{"AccessKeyId": s.client.AccessKey}
	response, teaErr := s.client.DoTeaRequest("GET", "Sls", "2020-03-31", "ListClusters", "/sls/v1/cluster/listClusters", requestHeaders, nil, nil)
	if teaErr == nil {
		responseBytes, marshalErr := json.Marshal(response)
		if marshalErr == nil {
			err = json.Unmarshal(responseBytes, &result)
		}
	} else {
		err = teaErr
	}

	// Attempt 2: If DoTeaRequest failed with API unavailable, try ProcessCommonRequest style
	if err != nil && !IsSlsClusterListUnavailable(err) {
		request := s.client.NewCommonRequest("GET", "Sls", "2020-03-31", "ListClusters", "/sls/v1/cluster/listClusters")
		bresponse, commonErr := s.client.ProcessCommonRequest(request)
		if commonErr == nil && bresponse != nil {
			err = json.Unmarshal(bresponse.GetHttpContentBytes(), &result)
		} else {
			err = commonErr
		}
	}

	// Attempt 2b: If both failed with DNS/connection errors, try alternate SLS management endpoint.
	// Some environments use sls-management-pop.{region}.intra.{domain} instead of the template-generated endpoint.
	if err != nil && IsSlsClusterListUnavailable(err) && s.client.Config.PopgwDomain != "" {
		domainSuffix := strings.TrimPrefix(s.client.Config.PopgwDomain, "inter.")
		alternateEndpoint := fmt.Sprintf("sls-management-pop.%s.intra.%s", s.client.Config.RegionId, domainSuffix)
		log.Printf("[WARN] Configured SLS endpoint unavailable, trying alternate endpoint: %s", alternateEndpoint)

		request := s.client.NewCommonRequest("GET", "Sls", "2020-03-31", "ListClusters", "/sls/v1/cluster/listClusters")
		request.SetDomain(alternateEndpoint)
		bresponse, altErr := s.client.ProcessCommonRequest(request)
		if altErr == nil && bresponse != nil {
			respBody := string(bresponse.GetHttpContentBytes())
			if len(respBody) > 200 {
				respBody = respBody[:200] + "..."
			}
			log.Printf("[DEBUG] Alternate endpoint ListClusters response: status=%d, body=%s", bresponse.GetHttpStatus(), respBody)
			if unmarshalErr := json.Unmarshal(bresponse.GetHttpContentBytes(), &result); unmarshalErr == nil {
				err = nil
				log.Printf("[INFO] ListClusters succeeded via alternate endpoint: %s", alternateEndpoint)
			} else {
				log.Printf("[WARN] Alternate endpoint ListClusters unmarshal failed: %v", unmarshalErr)
			}
		} else if altErr != nil {
			log.Printf("[WARN] Alternate endpoint ListClusters request failed: %v", altErr)
		}
		if err != nil {
			// Also try ListClusters via alternate endpoint
			request2 := s.client.NewCommonRequest("GET", "Sls", "2020-03-31", "ListClusters", "/sls/v1/cluster/listClusters")
			request2.SetDomain(alternateEndpoint)
			bresponse2, altErr2 := s.client.ProcessCommonRequest(request2)
			if altErr2 == nil && bresponse2 != nil {
				respBody2 := string(bresponse2.GetHttpContentBytes())
				if len(respBody2) > 200 {
					respBody2 = respBody2[:200] + "..."
				}
				log.Printf("[DEBUG] Alternate endpoint ListClusters response: status=%d, body=%s", bresponse2.GetHttpStatus(), respBody2)
				var listResult ListClustersResponse
				if unmarshalErr := json.Unmarshal(bresponse2.GetHttpContentBytes(), &listResult); unmarshalErr == nil {
					result.Clusters = make([]SlsClusterEndpoint, 0, len(listResult.Clusters))
					for _, c := range listResult.Clusters {
						result.Clusters = append(result.Clusters, SlsClusterEndpoint{
							Name:       c.Name,
							RegionId:   c.RegionId,
							DataServer: c.DataServer,
							Status:     c.Status,
							Zone:       c.Zone,
						})
					}
					err = nil
					log.Printf("[INFO] ListClusters succeeded via alternate endpoint: %s", alternateEndpoint)
				} else {
					log.Printf("[WARN] Alternate endpoint ListClusters unmarshal failed: %v", unmarshalErr)
				}
			} else if altErr2 != nil {
				log.Printf("[WARN] Alternate endpoint ListClusters request failed: %v", altErr2)
			}
		}
	}

	// Attempt 3: If ListClusters is unavailable, fallback to ListClusters via ASAPI endpoint
	if err != nil && IsSlsClusterListUnavailable(err) {
		log.Printf("[WARN] ListClusters POP API is not available, falling back to ListClusters via ASAPI endpoint")
		request := s.client.NewCommonRequest("GET", "Sls", "2020-03-31", "ListClusters", "/sls/v1/cluster/listClusters")
		bresponse, listErr := s.client.ProcessCommonRequest(request)
		if listErr == nil && bresponse != nil {
			var listResult ListClustersResponse
			if unmarshalErr := json.Unmarshal(bresponse.GetHttpContentBytes(), &listResult); unmarshalErr == nil {
				// Convert ListClusters result to SlsListClustersResponse format (scmServer will be empty)
				result.Clusters = make([]SlsClusterEndpoint, 0, len(listResult.Clusters))
				for _, c := range listResult.Clusters {
					result.Clusters = append(result.Clusters, SlsClusterEndpoint{
						Name:       c.Name,
						RegionId:   c.RegionId,
						DataServer: c.DataServer,
						Status:     c.Status,
						Zone:       c.Zone,
					})
				}
				err = nil
			} else {
				err = listErr
			}
		} else {
			err = listErr
		}
	}

	if err != nil {
		return nil, err
	}

	// Filter clusters by regionId and status
	var matchedClusters []SlsClusterEndpoint
	for _, cluster := range result.Clusters {
		if cluster.RegionId != s.client.Config.RegionId {
			continue
		}
		if cluster.Status != "Normal" {
			continue
		}
		matchedClusters = append(matchedClusters, cluster)
	}

	// Further filter by cluster name if specified
	if s.client.Config.SlsClusterName != "" {
		var nameMatched []SlsClusterEndpoint
		for _, cluster := range matchedClusters {
			if cluster.Name == s.client.Config.SlsClusterName {
				nameMatched = append(nameMatched, cluster)
			}
		}
		matchedClusters = nameMatched
	}

	// Further filter by cluster zone if specified
	if s.client.Config.SlsClusterZone != "" {
		var zoneMatched []SlsClusterEndpoint
		for _, cluster := range matchedClusters {
			if cluster.Zone == s.client.Config.SlsClusterZone {
				zoneMatched = append(zoneMatched, cluster)
			}
		}
		matchedClusters = zoneMatched
	}

	if len(matchedClusters) == 0 {
		return nil, fmt.Errorf("no available SLS cluster found for region %s with status Normal", s.client.Config.RegionId)
	}

	if len(matchedClusters) == 1 {
		return &matchedClusters[0], nil
	}

	// Multiple clusters matched: return error with available cluster list
	var clusterList strings.Builder
	clusterList.WriteString("multiple SLS clusters found, please specify one via sls_cluster_name or sls_cluster_zone. Available clusters:\n")
	for _, c := range matchedClusters {
		clusterList.WriteString(fmt.Sprintf("  - name: %s, zone: %s, regionId: %s\n", c.Name, c.Zone, c.RegionId))
	}
	return nil, fmt.Errorf(clusterList.String())
}

// ResolveSlsEndpoints attempts to auto-resolve SLS endpoints via ListClusters.
// It caches the result globally to avoid repeated API calls.
// ListClusters result takes precedence over auto-generated template endpoints.
func (s *LogService) ResolveSlsEndpoints() error {
	// Check global cache first
	slsClusterEndpointsMu.RLock()
	cached := slsClusterEndpoints
	slsClusterEndpointsMu.RUnlock()
	if cached != nil {
		if cached.ScmServer != "" {
			s.client.Config.Endpoints[connectivity.SLSCode] = cached.ScmServer
		}
		if cached.DataServer != "" {
			s.client.Config.Endpoints[connectivity.SlSDataCode] = cached.DataServer
		}
		return nil
	}

	// Call ListClusters (with fallback to ASAPI endpoint)
	endpoint, err := s.GetSlsEndpointViaClusterList()
	if err != nil {
		if IsSlsClusterListUnavailable(err) {
			log.Printf("[WARN] SLS ListClusters POP API is not available in this environment. " +
				"Falling back to existing endpoint configuration (template-generated or explicitly set). " +
				"If SLS operations fail, please explicitly configure correct endpoints. " +
				"Example: endpoints { sls = \"<scm-server>\" slsdata = \"<data-server>\" }")
			return nil
		}
		return err
	}

	// Cache the result
	slsClusterEndpointsMu.Lock()
	slsClusterEndpoints = endpoint
	slsClusterEndpointsMu.Unlock()

	// Write endpoints to client config (overwrite template-generated or existing values)
	if endpoint.ScmServer != "" {
		s.client.Config.Endpoints[connectivity.SLSCode] = endpoint.ScmServer
	}
	if endpoint.DataServer != "" {
		s.client.Config.Endpoints[connectivity.SlSDataCode] = endpoint.DataServer
	}

	log.Printf("[INFO] SLS endpoints auto-resolved via ListClusters: SLSCode=%s, SlSDataCode=%s",
		s.client.Config.Endpoints[connectivity.SLSCode], s.client.Config.Endpoints[connectivity.SlSDataCode])
	return nil
}

func (s *LogService) GetSlsDataClient(projectName string) (slsClient sls.ClientInterface, err error) {
	var endpoint string
	if s.client.Config.SlsDataEndpoint != "" {
		// Priority 1: Explicitly configured sls_openapi_endpoint (backward compatible)
		endpoint = s.client.Config.SlsDataEndpoint
	} else if s.client.Config.Endpoints[connectivity.SlSDataCode] != "" {
		// Priority 2: Auto-resolved via ListClusters or explicitly configured endpoints.slsdata
		endpoint = s.client.Config.Endpoints[connectivity.SlSDataCode]
	} else {
		// Priority 3: Check cache with read lock first
		slsEndpointCacheMu.RLock()
		cachedEndpoint, hit := slsEndpointCache[projectName]
		slsEndpointCacheMu.RUnlock()

		if hit {
			// Cache hit: use cached endpoint directly
			endpoint = cachedEndpoint
		} else {
			// Priority 4: Cache miss, fallback to DescribeLogProject (legacy path)
			project, err := s.DescribeLogProject(projectName)
			if err != nil {
				return slsClient, errmsgs.WrapErrorf(err,
					"failed to resolve SLS data endpoint. Please explicitly configure 'endpoints { sls = \"<control-plane>\" slsdata = \"<data-plane>\" }' "+
						"or set 'popgw_domain' for automatic resolution via ListClusters")
			}
			endpoint = project.DataEndpoint

			// Write endpoint into cache under write lock
			slsEndpointCacheMu.Lock()
			slsEndpointCache[projectName] = endpoint
			slsEndpointCacheMu.Unlock()
		}
	}
	// Remove protocol prefix from endpoint to avoid signature mismatch
	endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	slsClient = sls.CreateNormalInterface(endpoint, s.client.Config.AccessKey, s.client.Config.SecretKey, s.client.Config.SecurityToken)

	// Configure proxy via SetHTTPClient for precise control without polluting global env
	if s.client.Config.Proxy != "" {
		proxyURL, err := url.Parse(s.client.Config.Proxy)
		if err == nil {
			slsClient.SetHTTPClient(&http.Client{
				Transport: &http.Transport{
					Proxy: http.ProxyURL(proxyURL),
				},
			})
		}
	}

	return slsClient, nil
}

func (s *LogService) DescribeLogStore(id string) (*sls.LogStore, error) {
	store := &sls.LogStore{}
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return nil, errmsgs.WrapError(err)
	}
	projectName, name := parts[0], parts[1]

	slsClient, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return nil, errmsgs.WrapError(err)
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := slsClient.GetLogStore(projectName, name)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError", errmsgs.LogClientTimeout) {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetLogStore", raw, map[string]string{
				"project":  projectName,
				"logstore": name,
			})
		}
		store = raw
		return nil
	})
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "LogStoreNotExist") {
			return nil, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return nil, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetLogStore", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}
	if store == nil || store.Name == "" {
		return nil, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogStore", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return store, nil
}

func (s *LogService) DescribeLogStoreIndex(id string) (*sls.Index, error) {
	index := &sls.Index{}
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return index, errmsgs.WrapError(err)
	}
	projectName, name := parts[0], parts[1]
	client, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return index, errmsgs.WrapError(err)
	}
	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := client.GetIndex(projectName, name)

		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError", errmsgs.LogClientTimeout) {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetIndex", raw, map[string]string{
				"project":  projectName,
				"logstore": name,
			})
		}
		index = raw
		return nil
	})

	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "LogStoreNotExist", "IndexConfigNotExist") {
			return index, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return index, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetIndex", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}

	if index == nil || (index.Line == nil && index.Keys == nil) {
		return index, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogStoreIndex", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return index, nil
}

func (s *LogService) DescribeLogMachineGroup(id string) (*sls.MachineGroup, error) {
	group := &sls.MachineGroup{}
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return group, errmsgs.WrapError(err)
	}
	projectName, groupName := parts[0], parts[1]

	slsClient, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return group, errmsgs.WrapError(err)
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := slsClient.GetMachineGroup(projectName, groupName)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError", errmsgs.LogClientTimeout) {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetMachineGroup", raw, map[string]string{
				"project":      projectName,
				"machineGroup": groupName,
			})
		}
		group = raw
		return nil
	})

	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "GroupNotExist", "MachineGroupNotExist") {
			return group, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return group, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetMachineGroup", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}

	if group == nil || group.Name == "" {
		return group, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogMachineGroup", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return group, nil
}

func (s *LogService) WaitForLogMachineGroup(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	name := parts[1]
	for {
		object, err := s.DescribeLogMachineGroup(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errmsgs.WrapError(err)
			}
		}
		if object.Name == name && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errmsgs.WrapErrorf(err, errmsgs.WaitTimeoutMsg, id, GetFunc(1), timeout, object.Name, name, errmsgs.ProviderERROR)
		}
	}
}

func (s *LogService) DescribeLogtailConfig(id string) (*sls.LogConfig, error) {
	response := &sls.LogConfig{}
	parts, err := ParseResourceId(id, 3)
	if err != nil {
		return response, errmsgs.WrapError(err)
	}
	projectName, configName := parts[0], parts[2]

	slsClient, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return response, errmsgs.WrapError(err)
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := slsClient.GetConfig(projectName, configName)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError") {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetConfig", raw, map[string]string{
				"project": projectName,
				"config":  configName,
			})
		}
		response = raw
		return nil
	})
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "LogStoreNotExist", "ConfigNotExist") {
			return response, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return response, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetConfig", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}
	if response == nil || response.Name == "" {
		return response, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogTailConfig", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return response, nil
}

func (s *LogService) WaitForLogtailConfig(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	parts, err := ParseResourceId(id, 3)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	name := parts[2]
	for {
		object, err := s.DescribeLogtailConfig(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errmsgs.WrapError(err)
			}
		}
		if object.Name == name && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errmsgs.WrapErrorf(err, errmsgs.WaitTimeoutMsg, id, GetFunc(1), timeout, object.Name, name, errmsgs.ProviderERROR)
		}
	}
}

func (s *LogService) DescribeLogtailAttachment(id string) (groupName string, err error) {
	parts, err := ParseResourceId(id, 3)
	if err != nil {
		return groupName, errmsgs.WrapError(err)
	}
	projectName, configName, name := parts[0], parts[1], parts[2]

	slsClient, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return groupName, errmsgs.WrapError(err)
	}

	var groupNames []string
	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := slsClient.GetAppliedMachineGroups(projectName, configName)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError") {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetAppliedMachineGroups", raw, map[string]string{
				"project":  projectName,
				"confName": configName,
			})
		}
		groupNames = raw
		return nil
	})
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "ConfigNotExist", "MachineGroupNotExist") {
			return groupName, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return groupName, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetAppliedMachineGroups", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}
	for _, group_name := range groupNames {
		if group_name == name {
			groupName = group_name
		}
	}
	if groupName == "" {
		return groupName, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogtailAttachment", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return groupName, nil
}

func (s *LogService) WaitForLogtailAttachment(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	parts, err := ParseResourceId(id, 3)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	name := parts[2]
	for {
		object, err := s.DescribeLogtailAttachment(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errmsgs.WrapError(err)
			}
		}
		if object == name && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errmsgs.WrapErrorf(err, errmsgs.WaitTimeoutMsg, id, GetFunc(1), timeout, object, name, errmsgs.ProviderERROR)
		}
	}
}

func (s *LogService) DescribeLogAlert(id string) (*sls.Alert, error) {
	alert := &sls.Alert{}
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return alert, errmsgs.WrapError(err)
	}
	projectName, alertName := parts[0], parts[1]

	slsClient, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return alert, errmsgs.WrapError(err)
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := slsClient.GetAlert(projectName, alertName)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError", errmsgs.LogClientTimeout) {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetLogstoreAlert", raw, map[string]string{
				"project":    projectName,
				"alert_name": alertName,
			})
		}
		alert = raw
		return nil
	})

	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "JobNotExist") {
			return alert, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return alert, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetLogstoreAlert", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}

	if alert == nil || alert.Name == "" {
		return alert, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogstoreAlert", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return alert, nil
}

func (s *LogService) WaitForLogstoreAlert(id string, status Status, timeout int) error {
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	name := parts[1]
	for {
		object, err := s.DescribeLogAlert(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				if status == Deleted {
					return nil
				}
			} else {
				return errmsgs.WrapError(err)
			}
		}
		if object.Name == name && status != Deleted {
			return nil
		}
		if time.Now().After(deadline) {
			return errmsgs.WrapErrorf(err, errmsgs.WaitTimeoutMsg, id, GetFunc(1), timeout, object.Name, name, errmsgs.ProviderERROR)
		}
	}
}

func CreateDashboard(project, name string, client sls.ClientInterface) error {
	dashboard := sls.Dashboard{
		DashboardName: name,
		ChartList:     []sls.Chart{},
	}
	err := resource.Retry(2*time.Minute, func() *resource.RetryError {
		err := client.CreateDashboard(project, dashboard)
		if err != nil {
			if err.(*sls.Error).Message == "specified dashboard already exists" {
				return nil
			}
			if errmsgs.IsExpectedErrors(err, "InternalServerError", errmsgs.LogClientTimeout) {
				return resource.RetryableError(err)
			}

		}
		if debugOn() {
			addDebug("CreateLogDashboard", dashboard, map[string]string{
				"project":        project,
				"dashboard_name": name,
			})
		}
		return nil
	})
	return err
}

func GetCharTitile(project, dashboard, char string, client *sls.Client) string {
	board, err := client.GetDashboard(project, dashboard)
	// If the query fails to ignore the error, return the original value.
	if err != nil {
		return char
	}
	for _, v := range board.ChartList {
		if v.Display.DisplayName == char {
			return v.Title
		} else {
			return char
		}

	}
	return char
}

func (s *LogService) DescribeLogDashboard(id string) (*sls.Dashboard, error) {
	dashboard := &sls.Dashboard{}
	parts, err := ParseResourceId(id, 2)
	if err != nil {
		return dashboard, errmsgs.WrapError(err)
	}
	projectName, dashboardName := parts[0], parts[1]

	slsClient, err := s.GetSlsDataClient(projectName)
	if err != nil {
		return dashboard, errmsgs.WrapError(err)
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		raw, err := slsClient.GetDashboard(projectName, dashboardName)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InternalServerError", errmsgs.LogClientTimeout) {
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(err)
		}
		if debugOn() {
			addDebug("GetLogstoreDashboard", raw, map[string]string{
				"project":        projectName,
				"dashboard_name": dashboardName,
			})
		}
		dashboard = raw
		return nil
	})

	if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist", "DashboardNotExist") {
			return dashboard, errmsgs.WrapErrorf(err, errmsgs.NotFoundMsg, errmsgs.AlibabacloudStackLogGoSdkERROR)
		}
		return dashboard, errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, id, "GetLogstoreDashboard", errmsgs.AlibabacloudStackLogGoSdkERROR)
	}

	if dashboard == nil || dashboard.DashboardName == "" {
		return dashboard, errmsgs.WrapErrorf(errmsgs.Error(errmsgs.GetNotFoundMessage("LogstoreDashboard", id)), errmsgs.NotFoundMsg, errmsgs.ProviderERROR)
	}
	return dashboard, nil
}
