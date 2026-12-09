package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioOnlineServiceJSONAttrs maps the schema attributes backing a POP
// parameter declared as type="Json" onto their wire names.
var aistudioOnlineServiceJSONAttrs = map[string]string{
	"ha_placement":             "haPlacement",
	"scale_config":             "scaleConfig",
	"ai_gateway":               "aiGateway",
	"rate_limit_rule":          "rateLimitRule",
	"async_service":            "asyncService",
	"deploy_type":              "deployType",
	"load_balance":             "loadBalance",
	"content_security":         "contentSecurity",
	"aspeed_service":           "aspeedService",
	"server_runtime_template":  "serverRuntimeTemplate",
	"aspeed_crd_config_list":   "aspeedCRDConfigList",
	"dataset_mount_list":       "datasetMountList",
	"model_mount_list":         "modelMountList",
	"code_mount_list":          "codeMountList",
	"storage_mount_list":       "storageMountList",
	"node_config_list":         "nodeConfigList",
	"hyperparameter_config":    "hyperparameterConfig",
	"component_inputs":         "componentInputs",
	"component_outputs":        "componentOutputs",
	"inference_runtime_config": "inferenceRuntimeConfig",
	"speculative_config":       "speculativeConfig",
	"kv_cache_config":          "kvCacheConfig",
}

// aistudioOnlineServiceStringAttrs maps the String-typed schema attributes.
var aistudioOnlineServiceStringAttrs = map[string]string{
	"service_name":        "serviceName",
	"service_desc":        "serviceDesc",
	"service_deploy_mode": "serviceDeployMode",
	"router_policy":       "routerPolicy",
	"component_id":        "componentId",
	"draft_model_id":      "draftModelId",
	"draft_model_version": "draftModelVersion",
	"speculative_method":  "speculativeMethod",
	"image_id":            "imageId",
	"image_version":       "imageVersion",
	"quota_id":            "quotaId",
	"start_command":       "startCommand",
	"service_port":        "servicePort",
	"api_port":            "apiPort",
}

// aistudioOnlineServiceIntAttrs maps the Integer-typed schema attributes.
var aistudioOnlineServiceIntAttrs = map[string]string{
	"ha_type":                "haType",
	"cpu_count":              "cpuCount",
	"mem_count":              "memCount",
	"shared_mem_count":       "sharedMemCount",
	"gpu_mem_count":          "gpuMemCount",
	"gpu_count":              "gpuCount",
	"instance_count":         "instanceCount",
	"replicas_count":         "replicasCount",
	"num_speculative_tokens": "numSpeculativeTokens",
}

// aistudioOnlineServiceBoolAttrs maps the Boolean-typed schema attributes.
var aistudioOnlineServiceBoolAttrs = map[string]string{
	"rdma_switch":                  "rdmaSwitch",
	"open_statistic":               "openStatistic",
	"access_type":                  "accessType",
	"speculative_sampling_enabled": "speculativeSamplingEnabled",
}

// aistudioOnlineServiceComputedAttrs maps the read-only attributes onto the
// field names carried by the ListOnlineService item.
var aistudioOnlineServiceComputedAttrs = map[string]string{
	"quota_name":       "quotaName",
	"resource_pool_id": "resourcePoolId",
	"cluster_id":       "clusterId",
	"service_dns":      "svcName",
	"image_name":       "imageName",
	"region_id":        "regionId",
	"aliyun_uid":       "aliyunUid",
	"service_address":  "serviceAddress",
}

// aistudioOnlineServiceComputedIntAttrs are the computed attributes the gateway
// returns as numbers rather than strings.
var aistudioOnlineServiceComputedIntAttrs = map[string]string{
	"gpu_type": "gpuType",
}

// aistudioOnlineServiceConfigAttrs are handled by ModifyOnlineServiceConfig.
var aistudioOnlineServiceConfigAttrs = []string{
	"image_id", "image_version", "start_command", "api_port",
	"cpu_count", "mem_count", "shared_mem_count", "gpu_mem_count", "gpu_count",
	"instance_count", "replicas_count", "model_mount_list", "storage_mount_list",
	"aspeed_crd_config_list",
}

// aistudioOnlineServiceJSONConfigAttrs is the subset of aistudioOnlineServiceConfigAttrs
// that carries JSON payloads.
var aistudioOnlineServiceJSONConfigAttrs = []string{
	"model_mount_list", "storage_mount_list", "aspeed_crd_config_list",
}

func resourceAlibabacloudStackAistudioOnlineService() *schema.Resource {
	resourceSchema := map[string]*schema.Schema{
		"service_name": {
			Type:     schema.TypeString,
			Required: true,
		},
		"quota_id": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		// serviceDesc is accepted by Create and ModifyOnlineService but is not
		// part of the ListOnlineService item, so it is never reconciled back.
		"service_desc": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"image_id": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"image_version": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"start_command": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"api_port": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"service_port": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"access_type": {
			Type:     schema.TypeBool,
			Optional: true,
			Computed: true,
		},
		"cpu_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		"mem_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		"shared_mem_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		"gpu_mem_count": {
			Type:     schema.TypeInt,
			Optional: true,
			Computed: true,
		},
		"gpu_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		"instance_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		"replicas_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validation.IntAtLeast(0),
		},
		// Attributes below have no update endpoint and force replacement.
		"service_deploy_mode": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
			ForceNew: true,
		},
		"ha_type": {
			Type:         schema.TypeInt,
			Optional:     true,
			Computed:     true,
			ForceNew:     true,
			ValidateFunc: validation.IntInSlice([]int{0, 1}),
		},
		"rdma_switch": {
			Type:     schema.TypeBool,
			Optional: true,
			Computed: true,
			ForceNew: true,
		},
		"speculative_sampling_enabled": {
			Type:     schema.TypeBool,
			Optional: true,
			Computed: true,
			ForceNew: true,
		},
		"router_policy": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"component_id": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"draft_model_id": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"draft_model_version": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"speculative_method": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"num_speculative_tokens": {
			Type:     schema.TypeInt,
			Optional: true,
			ForceNew: true,
		},
		"open_statistic": {
			Type:     schema.TypeBool,
			Optional: true,
			ForceNew: true,
		},
		"quota_name": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"resource_pool_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"cluster_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"service_dns": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"image_name": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"service_address": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"gpu_type": {
			Type:     schema.TypeInt,
			Computed: true,
		},
		"region_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"aliyun_uid": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}

	// The JSON-shaped attributes are all Optional. Those that also belong to
	// ModifyOnlineServiceConfig stay mutable, the rest force replacement.
	mutable := map[string]bool{}
	for _, attr := range aistudioOnlineServiceConfigAttrs {
		mutable[attr] = true
	}
	for attr, wire := range aistudioOnlineServiceJSONAttrs {
		wireName := wire
		resourceSchema[attr] = &schema.Schema{
			Type:             schema.TypeString,
			Optional:         true,
			ForceNew:         !mutable[attr],
			ValidateFunc:     validation.StringIsJSON,
			DiffSuppressFunc: aistudioOnlineServiceJSONDiffSuppress(wireName),
		}
	}

	svcResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(90 * time.Minute),
			Update: schema.DefaultTimeout(45 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: resourceSchema,
	}
	setResourceFunc(svcResource, resourceAlibabacloudStackAistudioOnlineServiceCreate,
		resourceAlibabacloudStackAistudioOnlineServiceRead,
		resourceAlibabacloudStackAistudioOnlineServiceUpdate,
		resourceAlibabacloudStackAistudioOnlineServiceDelete)
	return svcResource
}

// aistudioOnlineServiceJSONDiffSuppress hides formatting-only edits of a JSON
// attribute. wireName is only used to make the debug line attributable.
func aistudioOnlineServiceJSONDiffSuppress(wireName string) schema.SchemaDiffSuppressFunc {
	return func(k, oldValue, newValue string, d *schema.ResourceData) bool {
		if oldValue == "" || newValue == "" {
			return oldValue == newValue
		}
		var probe interface{}
		if err := json.Unmarshal([]byte(oldValue), &probe); err != nil {
			log.Printf("[DEBUG] stored value of %s is not valid JSON: %v", wireName, err)
			return false
		}
		if err := json.Unmarshal([]byte(newValue), &probe); err != nil {
			log.Printf("[DEBUG] configured value of %s is not valid JSON: %v", wireName, err)
			return false
		}
		return aistudioJSONEquivalent(oldValue, newValue)
	}
}

func buildAistudioOnlineServiceRequest(d *schema.ResourceData) (map[string]interface{}, error) {
	request := map[string]interface{}{}

	for attr, wire := range aistudioOnlineServiceStringAttrs {
		if v, ok := d.GetOk(attr); ok {
			request[wire] = v.(string)
		}
	}
	for attr, wire := range aistudioOnlineServiceIntAttrs {
		v, ok := d.GetOkExists(attr)
		if !ok {
			continue
		}
		number, convErr := toInt(v)
		if convErr != nil {
			return nil, errmsgs.WrapErrorf(convErr, "Invalid %s", attr)
		}
		// Zero is never a meaningful value for these sizing fields, and the API
		// distinguishes "absent" from "zero", so an unset number is left out.
		if number != 0 {
			request[wire] = number
		}
	}
	for attr, wire := range aistudioOnlineServiceBoolAttrs {
		if v, ok := d.GetOkExists(attr); ok {
			request[wire] = v.(bool)
		}
	}
	for attr, wire := range aistudioOnlineServiceJSONAttrs {
		v, ok := d.GetOk(attr)
		if !ok {
			continue
		}
		value, convErr := aistudioJSONParam(attr, v.(string))
		if convErr != nil {
			return nil, errmsgs.WrapError(convErr)
		}
		request[wire] = value
	}
	return request, nil
}

func resourceAlibabacloudStackAistudioOnlineServiceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request, err := buildAistudioOnlineServiceRequest(d)
	if err != nil {
		return err
	}

	id, err := aistudioService.CreateAistudioOnlineService(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(id)

	stateConf := BuildStateConf(
		[]string{aistudioOnlineStatusTransitioned},
		[]string{aistudioOnlineStatusRunning, aistudioOnlineStatusStopped},
		d.Timeout(schema.TimeoutCreate), 15*time.Second,
		aistudioService.OnlineServiceStateRefreshFunc(id, []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return resourceAlibabacloudStackAistudioOnlineServiceRead(d, meta)
}

func resourceAlibabacloudStackAistudioOnlineServiceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	object, err := aistudioService.DescribeAistudioOnlineService(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[INFO] AistudioOnlineService %s is not found, removing it from state", d.Id())
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	// serviceDesc plus every JSON-shaped attribute are deliberately not written
	// back: the former is absent from the list item, and the latter are enriched
	// with server-side keys that were never configured, which would produce a
	// permanent difference.
	for attr, wire := range aistudioOnlineServiceComputedAttrs {
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}
	for attr, wire := range aistudioOnlineServiceComputedIntAttrs {
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, mustToInt(v))
		}
	}
	for _, attr := range []string{"service_name", "service_deploy_mode", "quota_id",
		"image_id", "image_version", "start_command", "api_port", "service_port",
		"router_policy", "component_id", "draft_model_id", "draft_model_version",
		"speculative_method"} {
		wire := aistudioOnlineServiceStringAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}
	for _, attr := range []string{"ha_type", "cpu_count", "mem_count", "shared_mem_count",
		"gpu_mem_count", "gpu_count", "instance_count", "replicas_count", "num_speculative_tokens"} {
		wire := aistudioOnlineServiceIntAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, mustToInt(v))
		}
	}
	for _, attr := range []string{"rdma_switch", "access_type", "open_statistic",
		"speculative_sampling_enabled"} {
		wire := aistudioOnlineServiceBoolAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, v)
		}
	}

	return nil
}

func resourceAlibabacloudStackAistudioOnlineServiceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	waitSettled := func() error {
		stateConf := BuildStateConf(
			[]string{aistudioOnlineStatusTransitioned},
			[]string{aistudioOnlineStatusRunning, aistudioOnlineStatusStopped},
			d.Timeout(schema.TimeoutUpdate), 15*time.Second,
			aistudioService.OnlineServiceStateRefreshFunc(d.Id(), []string{}))
		_, err := stateConf.WaitForState()
		return err
	}

	if d.HasChanges("service_name", "service_desc") {
		body := map[string]interface{}{"serviceId": d.Id()}
		if v, ok := d.GetOk("service_name"); ok {
			body["serviceName"] = v.(string)
		}
		if v, ok := d.GetOk("service_desc"); ok {
			body["serviceDesc"] = v.(string)
		}
		if err := aistudioService.ModifyAistudioOnlineService("PUT", "ModifyOnlineService",
			"/online-service/modify", nil, body); err != nil {
			return errmsgs.WrapError(err)
		}
		if err := waitSettled(); err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
		}
	}

	if d.HasChanges(aistudioOnlineServiceConfigAttrs...) {
		body := map[string]interface{}{"serviceId": d.Id()}
		query := map[string]interface{}{}
		for _, attr := range aistudioOnlineServiceConfigAttrs {
			if !d.HasChange(attr) {
				continue
			}
			wire := aistudioOnlineServiceStringAttrs[attr]
			if wire == "" {
				wire = aistudioOnlineServiceIntAttrs[attr]
			}
			if wire == "" {
				wire = aistudioOnlineServiceJSONAttrs[attr]
			}
			if wire == "gpuMemCount" {
				// The gateway declares this single parameter tagPosition="Query"
				// on ModifyOnlineServiceConfig while its siblings are Body.
				query[wire] = d.Get(attr).(int)
				continue
			}
			if isAistudioConfigJSONAttr(attr) {
				v, ok := d.GetOk(attr)
				if !ok {
					continue
				}
				value, convErr := aistudioJSONParam(attr, v.(string))
				if convErr != nil {
					return errmsgs.WrapError(convErr)
				}
				body[wire] = value
				continue
			}
			if v, ok := d.GetOkExists(attr); ok {
				body[wire] = v
			}
		}
		if len(body) > 1 || len(query) > 0 {
			if err := aistudioService.ModifyAistudioOnlineService("POST", "ModifyOnlineServiceConfig",
				"/online-service/modify-online-service-config", query, body); err != nil {
				return errmsgs.WrapError(err)
			}
			if err := waitSettled(); err != nil {
				return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
			}
		}
	}

	if d.HasChanges("service_port", "access_type") {
		body := map[string]interface{}{
			"serviceId":  d.Id(),
			"accessType": d.Get("access_type").(bool),
		}
		if v, ok := d.GetOk("service_port"); ok {
			body["servicePort"] = v.(string)
		}
		if err := aistudioService.ModifyAistudioOnlineService("PUT", "ModifyOnlineServicePortSpec",
			"/online-service/modify-port-spec", nil, body); err != nil {
			return errmsgs.WrapError(err)
		}
		if err := waitSettled(); err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
		}
	}

	return resourceAlibabacloudStackAistudioOnlineServiceRead(d, meta)
}

func isAistudioConfigJSONAttr(attr string) bool {
	for _, candidate := range aistudioOnlineServiceJSONConfigAttrs {
		if candidate == attr {
			return true
		}
	}
	return false
}

func resourceAlibabacloudStackAistudioOnlineServiceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	if err := aistudioService.DeleteAistudioOnlineService(d.Id()); err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}

	// An empty Target makes WaitForState return as soon as the refresh yields a
	// nil object, which is how DescribeAistudioOnlineService signals removal.
	stateConf := BuildStateConf(
		[]string{aistudioOnlineStatusRunning, aistudioOnlineStatusStopped, aistudioOnlineStatusTransitioned},
		[]string{}, d.Timeout(schema.TimeoutDelete), 15*time.Second,
		aistudioService.OnlineServiceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}
	return nil
}
