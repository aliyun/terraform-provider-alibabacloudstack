package alibabacloudstack

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"io/ioutil"
	"path/filepath"

	"github.com/PaesslerAG/jsonpath"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	schemaHelper "github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/helper/schema"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testAccProviders map[string]*schema.Provider
var testAccExternalProviders map[string]resource.ExternalProvider
var testAccProvider, testYundunProvider *schema.Provider
var testAccOrgProviders map[string]*schema.Provider
var testAccOrgProvider *schema.Provider
var defaultRegionToTest = os.Getenv("ALIBABACLOUDSTACK_REGION")

// resolveTestCredentials returns AK/SK based on priority:
// TEST_USER > TEST_ORG > ALIBABACLOUDSTACK_ACCESS_KEY/SECRET_KEY
// If forceOrg is true, skip TEST_USER level.
// TODO: After 3.21.0, ACC tests will no longer support reading ALIBABACLOUDSTACK_ACCESS_KEY and ALIBABACLOUDSTACK_SECRET_KEY as fallback.
func resolveTestCredentials(forceOrg bool) (string, string) {
	if !forceOrg {
		if ak := os.Getenv("ALIBABACLOUDSTACK_TEST_USER_AK"); ak != "" {
			if sk := os.Getenv("ALIBABACLOUDSTACK_TEST_USER_SK"); sk != "" {
				return ak, sk
			}
		}
	}
	if ak := os.Getenv("ALIBABACLOUDSTACK_TEST_ORG_AK"); ak != "" {
		if sk := os.Getenv("ALIBABACLOUDSTACK_TEST_ORG_SK"); sk != "" {
			return ak, sk
		}
	}
	// TODO: After 3.21.0, remove fallback to ALIBABACLOUDSTACK_ACCESS_KEY/SECRET_KEY.
	return os.Getenv("ALIBABACLOUDSTACK_ACCESS_KEY"), os.Getenv("ALIBABACLOUDSTACK_SECRET_KEY")
}

// createTestProviderWithCredentials creates a provider with the given AK/SK override.
func createTestProviderWithCredentials(ak, sk string) *schema.Provider {
	p := Provider()
	if ak != "" {
		p.Schema["access_key"].Default = ak
	}
	if sk != "" {
		p.Schema["secret_key"].Default = sk
	}
	return p
}

func init() {
	rand.Seed(time.Now().UnixNano())
	ak, sk := resolveTestCredentials(false)
	testAccProvider = createTestProviderWithCredentials(ak, sk)
	testAccProviders = map[string]*schema.Provider{
		"alibabacloudstack": testAccProvider,
	}
	// ORG provider is created only when TEST_ORG_AK/SK are both set; otherwise it stays nil
	// and ORG-level tests are skipped in testAccPreCheckOrg (no ACCESS_KEY fallback after 3.21.0).
	if orgAK, orgSK := os.Getenv("ALIBABACLOUDSTACK_TEST_ORG_AK"), os.Getenv("ALIBABACLOUDSTACK_TEST_ORG_SK"); orgAK != "" && orgSK != "" {
		testAccOrgProvider = createTestProviderWithCredentials(orgAK, orgSK)
		testAccOrgProviders = map[string]*schema.Provider{
			"alibabacloudstack": testAccOrgProvider,
		}
	}
	testAccExternalProviders = map[string]resource.ExternalProvider{
		"random": {
			Source: "hashicorp/random",
		},
	}
}

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func testYunDunProviders() map[string]*schema.Provider {
	testYundunProvider = Provider()
	testYundunProvider.Schema["access_key"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		DefaultFunc: testYundunAccessKeyDefaultFunc(),
		Description: descriptions["access_key"],
	}
	testYundunProvider.Schema["secret_key"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		DefaultFunc: testYundunSecretKeyDefaultFunc(),
		Description: descriptions["secret_key"],
	}
	testYundunProvider.Schema["role_arn"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		Description: descriptions["assume_role_role_arn"],
		DefaultFunc: schema.EnvDefaultFunc("ALIBABACLOUDSTACK_YUNDUN_ASSUME_ROLE_ARN", nil),
	}
	return map[string]*schema.Provider{
		"alibabacloudstack":        testYundunProvider,
		"alibabacloudstack-common": testAccProvider,
	}
}

func testYundunAccessKeyDefaultFunc() schema.SchemaDefaultFunc {
	return func() (interface{}, error) {
		if v := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_ACCESS_KEY"); v != "" {
			return v, nil
		}
		if v := os.Getenv("ALIBABACLOUDSTACK_TEST_USER_AK"); v != "" {
			return v, nil
		}
		if v := os.Getenv("ALIBABACLOUDSTACK_TEST_ORG_AK"); v != "" {
			return v, nil
		}
		if v := os.Getenv("ALIBABACLOUDSTACK_ACCESS_KEY"); v != "" {
			return v, nil
		}
		return nil, nil
	}
}

func testYundunSecretKeyDefaultFunc() schema.SchemaDefaultFunc {
	return func() (interface{}, error) {
		if v := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_SECRET_KEY"); v != "" {
			return v, nil
		}
		if v := os.Getenv("ALIBABACLOUDSTACK_TEST_USER_SK"); v != "" {
			return v, nil
		}
		if v := os.Getenv("ALIBABACLOUDSTACK_TEST_ORG_SK"); v != "" {
			return v, nil
		}
		if v := os.Getenv("ALIBABACLOUDSTACK_SECRET_KEY"); v != "" {
			return v, nil
		}
		return nil, nil
	}
}

// extractResourceTypeName extracts the resource/data source type name from a resourceId.
// e.g. "data.alibabacloudstack_api_gateway_service.current" -> "alibabacloudstack_api_gateway_service"
// e.g. "alibabacloudstack_arms_dispatch_rule.default" -> "alibabacloudstack_arms_dispatch_rule"
func extractResourceTypeName(resourceId string) string {
	parts := strings.Split(resourceId, ".")
	if len(parts) < 2 {
		return ""
	}
	if parts[0] == "data" {
		return parts[1]
	}
	return parts[0]
}

func testAccPreCheck(t *testing.T, resourceId string) {
	ak, sk := resolveTestCredentials(false)
	if ak == "" {
		// TODO: After 3.21.0, only check TEST_USER and TEST_ORG credentials.
		t.Fatal("One of ALIBABACLOUDSTACK_TEST_USER_AK, ALIBABACLOUDSTACK_TEST_ORG_AK, or ALIBABACLOUDSTACK_ACCESS_KEY must be set for acceptance tests")
	}
	if sk == "" {
		// TODO: After 3.21.0, only check TEST_USER and TEST_ORG credentials.
		t.Fatal("One of ALIBABACLOUDSTACK_TEST_USER_SK, ALIBABACLOUDSTACK_TEST_ORG_SK, or ALIBABACLOUDSTACK_SECRET_KEY must be set for acceptance tests")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_REGION"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_REGION must be set for acceptance tests")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_INSECURE"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_INSECURE must be set for acceptance tests")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_POPGW_DOMAIN"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_POPGW_DOMAIN must be set for acceptance tests")
	}
	//	if v := os.Getenv("ALIBABACLOUDSTACK_DEPARTMENT"); v == "" {
	//		t.Fatal("ALIBABACLOUDSTACK_DEPARTMENT must be set for acceptance tests")
	//	}
	//	if v := os.Getenv("ALIBABACLOUDSTACK_RESOURCE_GROUP"); v == "" {
	//		t.Fatal("ALIBABACLOUDSTACK_RESOURCE_GROUP must be set for acceptance tests")
	//	}
	//if v := os.Getenv("ALIBABACLOUDSTACK_RESOURCE_GROUP_SET"); v == "" {
	//	t.Fatal("ALIBABACLOUDSTACK_RESOURCE_GROUP_SET must be set for acceptance tests")
	//}

	// Skip deprecated or unregistered resources/data sources
	resourceName := extractResourceTypeName(resourceId)
	if resourceName != "" {
		if r, ok := testAccProvider.ResourcesMap[resourceName]; ok && r != nil && r.DeprecationMessage != "" {
			t.Skipf("Skipping test: resource %s is deprecated: %s", resourceName, r.DeprecationMessage)
		}
		if d, ok := testAccProvider.DataSourcesMap[resourceName]; ok && d != nil && d.DeprecationMessage != "" {
			t.Skipf("Skipping test: data source %s is deprecated: %s", resourceName, d.DeprecationMessage)
		}
		// Skip if the resource/data source is not registered in the provider at all
		if _, inResources := testAccProvider.ResourcesMap[resourceName]; !inResources {
			if _, inDataSources := testAccProvider.DataSourcesMap[resourceName]; !inDataSources {
				t.Skipf("Skipping test: %s is not registered in the provider", resourceName)
			}
		}
	}
}

// testAccPreCheckOrg validates credentials forcing ORG level (skipping TEST_USER).
func testAccPreCheckOrg(t *testing.T) {
	ak, sk := resolveTestCredentials(true)
	if ak == "" {
		// TODO: After 3.21.0, remove the ACCESS_KEY/SECRET_KEY fallback; only check TEST_ORG credentials.
		t.Fatal("One of ALIBABACLOUDSTACK_TEST_ORG_AK or ALIBABACLOUDSTACK_ACCESS_KEY must be set")
	}
	if sk == "" {
		// TODO: After 3.21.0, remove the ACCESS_KEY/SECRET_KEY fallback; only check TEST_ORG credentials.
		t.Fatal("One of ALIBABACLOUDSTACK_TEST_ORG_SK or ALIBABACLOUDSTACK_SECRET_KEY must be set")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_REGION"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_REGION must be set for acceptance tests")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_INSECURE"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_INSECURE must be set for acceptance tests")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_POPGW_DOMAIN"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_POPGW_DOMAIN must be set for acceptance tests")
	}
}

// testAccPreCheckYundunCredentials skips the test if no credentials are available for Yundun tests.
// It checks Yundun-specific credentials first, then falls back to regular credentials.
func testAccPreCheckYundunCredentials(t *testing.T) {
	hasYundunAK := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_ACCESS_KEY") != ""
	hasYundunSK := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_SECRET_KEY") != ""

	if hasYundunAK && hasYundunSK {
		return
	}

	ak, sk := resolveTestCredentials(false)
	if ak == "" || sk == "" {
		t.Skip("Skipping test: no credentials available for Yundun tests (checked ALIBABACLOUDSTACK_YUNDUN_ACCESS_KEY/SECRET_KEY and fallback credentials)")
	}
}

func testAccPreCheckOssEndpointList(t *testing.T) {
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Fatalf("Init Provider failed: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)
	ossService := OssService{client}
	if _, err := ossService.GetOssEndpointList(); err != nil {
		if errmsgs.IsHostNotFound(err) {
			t.Skipf("Skipping OSS cluster test case: GetOssEndpointList API not support")
		}
		t.Fatalf("GetOssEndpointList failed: %s", err)
	}
}

func testAccPreCheckOss(t *testing.T) {
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Fatalf("Init Provider failed: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)
	ossService := OssService{client}
	if data, err := ossService.GetOssEndpointList(); err == nil {
		if len(data) > 0 {
			return
		}
		t.Skipf("No OSS product deployed in the environment")
	}
	endpoint, err := ossService.GetDefaultOssEndpoint()
	if err != nil {
		t.Fatalf("Lost popgw_domain")
	}
	ossclient, err := ossService.GetOssClient(endpoint)
	if err != nil {
		t.Fatalf("Init oss client failed")
	}
	request := &oss.ListBucketsRequest{}
	if _, err := ossclient.ListBuckets(context.TODO(), request); err != nil {
		t.Skipf("No OSS product deployed in the environment")
	}
}

func testAccPreYunCheck(t *testing.T) {
	if v := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_ACCESS_KEY"); v == "" {
		t.Skipf("ALIBABACLOUDSTACK_YUNDUN_ACCESS_KEY must be set for acceptance tests")
		t.Skipped()
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_SECRET_KEY"); v == "" {
		t.Skipf("ALIBABACLOUDSTACK_YUNDUN_SECRET_KEY must be set for acceptance tests")
		t.Skipped()
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_YUNDUN_ASSUME_ROLE_ARN"); v == "" {
		t.Skipf("ALIBABACLOUDSTACK_YUNDUN_ASSUME_ROLE_ARN must be set for acceptance tests")
		t.Skipped()
	}
}

func testAccApigwV2ServicePreCheck(t *testing.T) {
	if v := os.Getenv("ALIBABACLOUDSTACK_EDAS_ACCESS_KEY"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_EDAS_ACCESS_KEY must be set for create service with service source test")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_EDAS_SECRET_KEY"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_EDAS_ACCESS_KEY must be set for create service with service source test")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_EDAS_ENDPOINT_PORT"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_EDAS_ENDPOINT_PORT must be set for create service with service source test")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_EDAS_ENDPOINT"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_EDAS_ENDPOINT must be set for create service with service source test")
	}
	if v := os.Getenv("ALIBABACLOUDSTACK_EDAS_NAMESPACE_ID"); v == "" {
		t.Fatal("ALIBABACLOUDSTACK_EDAS_NAMESPACE_ID must be set for create service with service source test")
	}
}

func testAccPreCheckWithAccountSiteType(t *testing.T, account AccountSite) {
	defaultAccount := string(DomesticSite)
	if v := strings.TrimSpace(os.Getenv("ALIBABACLOUDSTACK_ACCOUNT_SITE")); v != "" {
		defaultAccount = v
	}
	if defaultAccount != string(account) {
		t.Skipf("Skipping unsupported account type %s-Site. It only supports %s-Site.", defaultAccount, account)
		t.Skipped()
	}
}

func testAccCheckAlibabacloudStackDataSourceID(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Can't find data source: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("data source ID not set")
		}
		return nil
	}
}

// testAccPreCheckApiAvailable checks whether a given API is available in the current environment
// by directly probing the target API. If the API returns a "not found" error, the test is skipped.
// Parameters:
//   - method: the HTTP method (e.g. "POST", "GET")
//   - popcode: the product code (e.g. "Vpc", "Ecs")
//   - version: the API version (e.g. "2016-04-28")
//   - name: the API action name (e.g. "DescribeVpcs")
//   - pattern: the ROA path pattern, empty for RPC-style APIs
func testAccPreCheckApiAvailable(t *testing.T, method, popcode, version, name, pattern string) {
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping test: failed to initialize client: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)

	// Step 1: Check if the product is deployed using GetProductEndpoint
	// Only skip if we get a clear "not deployed" response; empty/ambiguous results proceed to Step 2
	productDeployed, err := checkProductDeployed(client, popcode)
	if err == nil && !productDeployed {
		t.Skipf("Skipping test: product %s is not deployed in the environment", popcode)
	}
	// If check failed or returned ambiguous result, proceed to Step 2

	// Step 2: Probe the target API to check if it exists
	_, err = client.DoTeaRequest(method, popcode, version, name, pattern, nil, nil, nil)
	if err != nil {
		if isApiNotFoundError(err) {
			t.Skipf("Skipping test: API %s_%s_%s is not available in the environment: %s", popcode, version, name, err)
		}
		// For other errors (auth, network, etc.), the API might still exist;
		// let the actual test handle those errors.
	}
}

// checkProductDeployed checks if a product is deployed using GetProductEndpoint API.
// Returns (true, nil) if clearly deployed, (false, nil) if clearly not deployed,
// (false, err) if the check itself failed (ambiguous result, caller should proceed to Step 2).
func checkProductDeployed(client *connectivity.AlibabacloudStackClient, popcode string) (bool, error) {
	// Call ApiDevelop_2025-06-20_GetProductEndpoint (ROA style POST API)
	resp, err := client.DoTeaRequest("POST", "ApiDevelop", "2025-06-20", "GetProductEndpoint",
		"/apidevelop/openapi/getProductEndpoint",
		nil, nil,
		map[string]interface{}{
			"apiProduct": popcode,
			"platform":   "ASCM",
			"Date":       time.Now().Format("2006-01-02"),
		})
	if err != nil {
		// API call failed (network, auth, etc.) - ambiguous, proceed to Step 2
		return false, err
	}
	// API call succeeded, check if data array is empty
	if isProductEndpointEmpty(resp) {
		// Empty data means product is not deployed
		return false, nil
	}
	return true, nil
}

// isProductEndpointEmpty checks if the GetProductEndpoint response data array is empty.
// Response format: {"success": true, "data": [{"popEndpoint": "...", "region": "..."}]}
// Empty data array means product is not deployed.
func isProductEndpointEmpty(resp map[string]interface{}) bool {
	if resp == nil {
		return true
	}
	data, ok := resp["data"]
	if !ok {
		return true
	}
	// data should be an array
	if arr, ok := data.([]interface{}); ok {
		return len(arr) == 0
	}
	return true
}

// isApiNotFoundError checks whether the error indicates the API does not exist in the environment.
func isApiNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	// Check known error codes that indicate API is not registered
	if errmsgs.IsExpectedErrors(err, "InvalidAction.NotFound", "NotSupportApi", "UnsupportedApi", "InvalidApi") {
		return true
	}
	// Check error message for common "API not found" patterns
	errMsg := err.Error()
	notFoundPatterns := []string{
		"not found",
		"not support",
		"unsupported api",
		"api not exist",
		"action not found",
		"invalid action",
		"missing the product",
		"user.invalid",
	}
	errMsgLower := strings.ToLower(errMsg)
	for _, pattern := range notFoundPatterns {
		if strings.Contains(errMsgLower, pattern) {
			return true
		}
	}
	return false
}

func testAccPreCheckWithTime2(t *testing.T, days []int) {
	if !slices.Contains(days, time.Now().Day()) {
		t.Skipf("Skipping the test case when not in specified days %#v of every month", days)
		t.Skipped()
	}
}

func testAccPreCheckWithMultiAZ(t *testing.T) {
	req := ecs.CreateDescribeZonesRequest()
	rawClient, err := sharedClientForRegion(os.Getenv("ALIBABACLOUDSTACK_REGION"))
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)
	client.InitRpcRequest(*req.RpcRequest)

	raw, err := client.WithEcsClient(func(ecsClient *ecs.Client) (interface{}, error) {
		return ecsClient.DescribeZones(req)
	})
	resp, ok := raw.(*ecs.DescribeZonesResponse)
	if err != nil {
		errmsg := ""
		if ok {
			errmsg = errmsgs.GetBaseResponseErrorMessage(resp.BaseResponse)
		}
		err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_zones", req.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		t.Fatalf("%v", err)
		t.Failed()
	}
	addDebug(req.GetActionName(), raw, req.RpcRequest, req)
	if resp == nil {
		t.Fatalf("There are no availability zones in the region: %#v.", client.Region)
		t.Failed()
	}

	if len(resp.Zones.Zone) < 3 {
		t.Skipf("Insufficient number of zones")
		t.Skipped()
	}
}

var (
	kmsServerProbeOnce     sync.Once
	kmsServerProbeErr      error
	kmsDataGatewayOnce     sync.Once
	kmsDataGatewayProbeErr error
)

func testAccPreCheckKmsServer(t *testing.T) {
	kmsServerProbeOnce.Do(func() {
		rawClient, err := sharedClientForRegion(os.Getenv("ALIBABACLOUDSTACK_REGION"))
		if err != nil {
			kmsServerProbeErr = err
			return
		}
		client := rawClient.(*connectivity.AlibabacloudStackClient)
		kmsService := KmsService{client}
		_, kmsServerProbeErr = kmsService.ListKmsKeys(1, 1)
	})
	if kmsServerProbeErr != nil {
		t.Skipf("Skipping the test case with Kms Server err: %s", kmsServerProbeErr)
	}
}

// kmsCachedProvider returns a provider whose configured client is built once and reused
// by every later Configure call. The SDK reconfigures the provider for each test step,
// and each fresh client probes the KMS POP gateway on its own, which is where dozens of
// ListKeys(PageSize=1) calls in one case come from.
//
// Reusing the meta assumes the provider block is identical across the steps of a case;
// the KMS cases all take their settings from the environment, so that holds here.
func kmsCachedProvider() *schema.Provider {
	provider := Provider()
	configure := provider.ConfigureFunc
	var once sync.Once
	var meta interface{}
	var configureErr error
	provider.ConfigureFunc = func(d *schema.ResourceData) (interface{}, error) {
		once.Do(func() { meta, configureErr = configure(d) })
		return meta, configureErr
	}
	return provider
}

// kmsDataGatewayProvider returns a provider cleared of its KMS POP endpoint after
// configuration, forcing KMS calls onto the data gateway. The same instance is returned
// for resource checks, which otherwise would read back through the POP provider.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func kmsDataGatewayProvider() *schema.Provider {
	provider := Provider()
	configure := provider.ConfigureFunc
	var once sync.Once
	var meta interface{}
	var configureErr error
	provider.ConfigureFunc = func(d *schema.ResourceData) (interface{}, error) {
		once.Do(func() {
			meta, configureErr = configure(d)
			if client, ok := meta.(*connectivity.AlibabacloudStackClient); ok {
				client.Config.Endpoints[connectivity.KmsCode] = ""
			}
		})
		return meta, configureErr
	}
	return provider
}

// kmsProviderFactories binds one provider instance to a resource.TestCase, so the case
// and its resource checks share the same configured client.
func kmsProviderFactories(provider *schema.Provider) map[string]func() (*schema.Provider, error) {
	return map[string]func() (*schema.Provider, error){
		"alibabacloudstack": func() (*schema.Provider, error) { return provider, nil },
	}
}

// testAccPreCheckKmsPopApis skips a POP path case whose API triple (product "Kms", version
// kmsPopApiVersion, name action) is not registered on this node, so the case states the
// reason instead of failing on InvalidAction.NotFound.
func testAccPreCheckKmsPopApis(t *testing.T, actions ...string) {
	t.Helper()
	for _, action := range actions {
		if !kmsPopSupportsApi(action) {
			t.Skipf("skipping: KMS POP gateway does not register the API triple (Kms, %s, %s) on this node", kmsPopApiVersion, action)
		}
	}
}

// testAccPreCheckKmsDataGateway skips nodes that have no KMS data gateway reachable, so
// the data gateway cases never fail on an environment that only serves POP.
// remove in 3.21.0 when all nodes have KMS POP gateway deployed and legacy path is removed.
func testAccPreCheckKmsDataGateway(t *testing.T) {
	kmsDataGatewayOnce.Do(func() {
		rawClient, err := sharedClientForRegion(os.Getenv("ALIBABACLOUDSTACK_REGION"))
		if err != nil {
			kmsDataGatewayProbeErr = err
			return
		}
		client := rawClient.(*connectivity.AlibabacloudStackClient)
		client.Config.Endpoints[connectivity.KmsCode] = ""
		kmsService := KmsService{client}
		_, kmsDataGatewayProbeErr = kmsService.ListKmsKeys(1, 1)
	})
	if kmsDataGatewayProbeErr != nil {
		t.Skipf("Skipping the test case with KMS data gateway err: %s", kmsDataGatewayProbeErr)
	}
}

func testAccPreCheckWithEnvVariable(t *testing.T, envVariableName string) {
	if v := strings.TrimSpace(os.Getenv(envVariableName)); v == "" {
		t.Skipf("Skipping the test case with no env variable %s", envVariableName)
		t.Skipped()
	}
}

func testAccPreCheckWithCrEe(t *testing.T) {
	testAccPreCheck(t, "")
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping cr ee test case with err: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)
	crService := &CrService{client}
	resp, err := crService.ListCrEeInstances(1, 10)
	if err != nil {
		//Maybe crEE has not opened int the region
		t.Skipf("Skipping cr ee test case with err: %s", err)
	}
	instances := resp["Instances"].([]interface{})
	if len(instances) == 0 {
		t.Skipf("Skipping cr ee test case without default instances")
	}
}

func testAccPreCheckPhysicalConnection(t *testing.T) {
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping cr ee test case with err: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)
	action := "DescribePhysicalConnections"
	// PageSize is left to the server default: this API rejects values above 50
	// with InvalidParameter, and the precheck only needs to know whether at least
	// one physical connection is visible, so one page is always enough.
	request := map[string]interface{}{
		"PageNumber": 1,
	}
	response, err := client.DoTeaRequest("POST", "Vpc", "2016-04-28", action, "", nil, nil, request)
	if err != nil {
		t.Skipf("Skipping test case for PhysicalConnection because an error: %s", err)
	}
	resp, err := jsonpath.Get("$.PhysicalConnectionSet.PhysicalConnectionType", response)
	if err != nil {
		t.Skipf("Skipping test case for PhysicalConnection because an error: %s", err)
	}
	result, _ := resp.([]interface{})
	if len(result) == 0 {
		t.Skipf("Skipping test case for PhysicalConnection because Lacks example instances.")
	}
}

func testAccPreCheckElasticsearchInstanceExists(t *testing.T) {
	instanceId := os.Getenv("ALIBABACLOUDSTACK_TEST_EXISTED_ES_ID")
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping test: failed to initialize client: %s", err)
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)

	if instanceId == "" {
		request := map[string]interface{}{
			"Size": 50,
			"Page": 1,
		}
		response, err := client.DoTeaRequest("GET", "elasticsearch-k8s", "2017-06-13", "ListInstance", "/openapi/instances", nil, request, nil)
		if err != nil {
			t.Skipf("Skipping test: failed to list Elasticsearch instances: %s", err)
		}
		if fmt.Sprint(response["Success"]) == "false" {
			t.Skipf("Skipping test: failed to list Elasticsearch instances, response: %v", response)
		}
		r, err := jsonpath.Get("$.Result", response)
		if err != nil {
			t.Skipf("Skipping test: failed to parse Elasticsearch instances response: %s", err)
		}
		results, ok := r.([]interface{})
		if !ok || len(results) == 0 {
			t.Skipf("Skipping test: no Elasticsearch instances found in the environment")
		}

		for _, result := range results {
			instance, ok := result.(map[string]interface{})
			if !ok {
				continue
			}
			status, _ := instance["status"].(string)
			if status == "active" {
				if id, ok := instance["instanceId"].(string); ok && id != "" {
					instanceId = id
					break
				}
			}
		}

		if instanceId == "" {
			t.Skipf("Skipping test: no active Elasticsearch instances found in the environment")
		}
		os.Setenv("ALIBABACLOUDSTACK_TEST_EXISTED_ES_ID", instanceId)
	}

	elasticsearchService := &ElasticsearchService{client}
	object, err := elasticsearchService.DescribeElasticsearchInstance(instanceId)
	if err != nil {
		if errmsgs.NotFoundError(err) {
			t.Skipf("Skipping test: Elasticsearch instance %s does not exist: %s", instanceId, err)
		}
		t.Skipf("Skipping test: failed to query Elasticsearch instance %s: %s", instanceId, err)
	}
	if object == nil || object["instanceId"] == nil || object["instanceId"].(string) == "" {
		t.Skipf("Skipping test: Elasticsearch instance %s does not exist", instanceId)
	}
}

func getAccTestRandInt(min, max int) int {
	if v := os.Getenv("ALIBABACLOUDSTACK_ACCRANDINT"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}

	return acctest.RandIntRange(min, max)
}

// shuffle function: randomly shuffle character order
func shuffle(chars []rune) []rune {
	copyChars := make([]rune, len(chars))
	copy(copyChars, chars)
	for i := range copyChars {
		j := rand.Intn(i + 1)
		copyChars[i], copyChars[j] = copyChars[j], copyChars[i]
	}
	return copyChars
}

func getAccTestPassword(length int) string {
	// Deprecated method, please use RandomPasswordTestCase instead
	if v := os.Getenv("ALIBABACLOUDSTACK_ACCRANDPWD"); v != "" {
		return v
	}
	if v, err := stringToBool(os.Getenv("ALIBABACLOUDSTACK_DRYRUN_TEST")); err != nil && v {
		if v, err := stringToBool(os.Getenv("ALIBABACLOUDSTACK_DRYRUN_SENSITIVE")); err == nil && v {
			return "<YOUR PASSWORD>"
		}
	}

	// Define character sets
	const (
		upperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		lowerLetters = "abcdefghijklmnopqrstuvwxyz"
		digits       = "0123456789"
		symbols      = "!@#$^&*()_"
	)

	// Convert to rune arrays
	var (
		upperRunes  = []rune(upperLetters)
		lowerRunes  = []rune(lowerLetters)
		digitRunes  = []rune(digits)
		symbolRunes = []rune(symbols)
		allRunes    = append(upperRunes, append(lowerRunes, append(digitRunes, symbolRunes...)...)...)
	)

	// First character: force uppercase letter
	firstChar := upperRunes[rand.Intn(len(upperRunes))]

	// Required characters (digits, lowercase letters, symbols)
	mustHave := []rune{
		digitRunes[rand.Intn(len(digitRunes))],   // digit
		lowerRunes[rand.Intn(len(lowerRunes))],   // lowercase letter
		symbolRunes[rand.Intn(len(symbolRunes))], // symbol
	}

	// Remaining characters (optional all types)
	remaining := length - 1 - 3 //  - 1(first char) - 3(required chars)
	others := make([]rune, remaining)
	for i := range others {
		others[i] = allRunes[rand.Intn(len(allRunes))]
	}

	// Merge required characters and random characters
	allChars := append(mustHave, others...)
	shuffled := shuffle(allChars)

	// Combine final password
	password := append([]rune{firstChar}, shuffled...)
	return string(password)
}

func getAccTestOsEnv(keyName string) string {
	if v, err := stringToBool(os.Getenv("ALIBABACLOUDSTACK_DRYRUN_TEST")); err != nil && v {
		if v, err := stringToBool(os.Getenv("ALIBABACLOUDSTACK_DRYRUN_SENSITIVE")); err == nil && v {
			return fmt.Sprintf("<%s>", keyName)
		}
	}
	return os.Getenv(keyName)
}

func ResourceTest(t *testing.T, c resource.TestCase) {
	if v, err := stringToBool(os.Getenv("ALIBABACLOUDSTACK_DRYRUN_TEST")); err == nil && v {
		dateFolderName := "dryrun_" + time.Now().Format("2006_01_02")
		err := os.MkdirAll(dateFolderName, 0755)
		if err != nil {
			t.Skipf("Failed to create date folder: %v", err)
		}
		subFolderPath := filepath.Join(dateFolderName, t.Name())
		err = os.MkdirAll(subFolderPath, 0755)
		if err != nil {
			t.Skipf("Failed to create sub folder: %v", err)
		}
		for index, step := range c.Steps {
			filePath := filepath.Join(subFolderPath, fmt.Sprintf("Step%d.tf", index))
			err = ioutil.WriteFile(filePath, []byte(step.Config), 0644)
			if err != nil {
				t.Skipf("Failed to write to file: %v", err)
			}
		}
		t.Skip("Print Terraform .tf file only!")
	} else {
		resource.Test(t, c)
	}
}

func TestProviderSchema(t *testing.T) {
	outputDir := filepath.Join("dryrun_provider")
	outputPath := filepath.Join(outputDir, "TestProviderSchema.json")

	// Prepare test environment
	require.NoError(t, os.MkdirAll(outputDir, 0755), "Failed to create directory")

	// Generate schema
	providerSchema := schemaHelper.ConvertAndWrapProviderSchema(DefaultProviderName, testAccProvider)

	data, err := json.MarshalIndent(providerSchema, "", "  ")
	require.NoError(t, err, "JSON formatting failed")
	require.NoError(t, os.WriteFile(outputPath, data, 0644), "Failed to write file")

	// Validate output
	fileInfo, err := os.Stat(outputPath)
	require.NoError(t, err, "File not found")
	require.True(t, fileInfo.Mode().IsRegular(), "Not a regular file")
	require.Greater(t, fileInfo.Size(), int64(100), "File content too short")

	jsonData, err := os.ReadFile(outputPath)
	require.NoError(t, err, "Failed to read JSON file")

	var parsed map[string]interface{}
	require.NoError(t, json.Unmarshal(jsonData, &parsed), "JSON parsing failed")

	assert.Contains(t, parsed, "format_version", "Missing format_version field")
	assert.Equal(t, "1.0", parsed["format_version"], "Version mismatch")

	assert.Contains(t, parsed, "provider_schemas", "Missing provider_schemas")
	providerSchemas := parsed["provider_schemas"].(map[string]interface{})
	assert.Contains(t, providerSchemas, DefaultProviderName, "Provider entry missing")

}

func InitPreCreateMaxcomputeUser(t *testing.T, username string) (string, string) {
	region := os.Getenv("ALIBABACLOUDSTACK_REGION")
	rawClient, err := sharedClientForRegion(region)
	if err != nil {
		t.Skip("Failed to initialize MaxcomputeUser: unable to create sharedClient")
	}
	client := rawClient.(*connectivity.AlibabacloudStackClient)
	maxcomputeService := &MaxcomputeService{client}
	userId, userPk, err := maxcomputeService.GetOrCreateMaxcomputeUser(username)
	if err != nil {
		t.Skip("Failed to initialize MaxcomputeUser: GetOrCreateMaxcomputeUser request failed")
	}
	return userId, userPk
}

func TestKmsEndpointDescriptionsMatchGateway(t *testing.T) {
	endpoints := endpointsSchema().Elem.(*schema.Resource).Schema
	if desc := endpoints["kms"].Description; !strings.HasPrefix(desc, "The address of the KMS POP gateway") {
		t.Errorf("endpoints.kms must describe the POP gateway first, got %q", desc)
	}
	if desc := endpoints["kmsdata"].Description; !strings.HasPrefix(desc, "The address of the KMS data gateway") || strings.Contains(desc, "Must be configured together with `kms`") {
		t.Errorf("endpoints.kmsdata must describe the data gateway first and not overstate the pairing rule, got %q", desc)
	}
	topLevel := Provider().Schema["kms_endpoint"].Description
	if !strings.HasPrefix(topLevel, "The address of the KMS data gateway") {
		t.Errorf("top-level kms_endpoint must describe the data gateway, got %q", topLevel)
	}
	if topLevel == endpoints["kms"].Description {
		t.Error("endpoints.kms and the deprecated top-level kms_endpoint address different gateways and must not share one description")
	}
}
