package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioImageStringAttrs maps the String-typed schema attributes onto their
// wire names for CreateCustomImage.
var aistudioImageStringAttrs = map[string]string{
	"image_name":          "imageName",
	"image_version":       "imageVersion",
	"image_desc":          "imageDesc",
	"image_namespace":     "imageNamespace",
	"image_repo":          "imageRepo",
	"image_repo_tag":      "imageRepoTag",
	"image_address":       "imageAddress",
	"gpu_driver":          "gpuDriver",
	"gpu_hardware_driver": "gpuHardwareDriver",
	"image_size":          "imageSize",
	"target_version":      "targetVersion",
}

// aistudioImageIntAttrs maps the Integer-typed schema attributes.
var aistudioImageIntAttrs = map[string]string{
	"frame_work":        "frameWork",
	"cluster_type":      "clusterType",
	"available_service": "availableService",
}

// aistudioImageJSONAttrs maps the Json-typed schema attributes.
var aistudioImageJSONAttrs = map[string]string{
	"gpu_manufacturer_list": "gpuManufacturerList",
	"use_case_list":         "useCaseList",
	"component_list":        "componentList",
}

// aistudioImageComputedAttrs maps read-only attributes returned by ListImages.
var aistudioImageComputedAttrs = map[string]string{
	"image_version_count": "imageVersionCount",
	"region_id":           "regionId",
	"aliyun_uid":          "aliyunUid",
}

// aistudioImageCollectionJSONAttrs lists the tag-shaped attributes that ListImages
// reports on the collection rather than on a version.
var aistudioImageCollectionJSONAttrs = map[string]string{
	"use_case_list":         "useCaseList",
	"gpu_manufacturer_list": "gpuManufacturerList",
	"archs":                 "archs",
}

// aistudioImageCollectionListAttrs holds the collection-scoped attributes that
// ListImages returns as plain strings instead of tag objects.
var aistudioImageCollectionListAttrs = map[string]string{
	"image_usage":       "imageUsage",
	"image_usage_label": "imageUsageLabel",
}

// CreateCustomImage cannot produce a version-less collection: the backend rejects
// a null imageVersion. alicloud_stack_aistudio_image therefore materialises the
// collection through a throwaway version and deletes that version immediately,
// leaving an empty collection as its steady state. The namespace, repo, tag and
// address below are version-scoped and vanish with that delete, so they never
// point at a real image. frameWork and imageDesc are collection-scoped and keep
// the configured values.
const (
	aistudioImagePlaceholderVersion   = "tf-collection-placeholder"
	aistudioImagePlaceholderNamespace = "terraform"
	aistudioImagePlaceholderRepo      = "terraform-placeholder"
	aistudioImagePlaceholderRepoTag   = "latest"
	aistudioImagePlaceholderAddress   = "terraform-placeholder"
)

func resourceAlibabacloudStackAistudioImage() *schema.Resource {
	resourceSchema := map[string]*schema.Schema{
		"image_name": {
			Type:         schema.TypeString,
			Required:     true,
			ValidateFunc: validation.StringLenBetween(1, 64),
		},
		"image_desc": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 256),
		},
		"frame_work": {
			Type:     schema.TypeInt,
			Optional: true,
			ForceNew: true,
		},
		"use_case_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"gpu_manufacturer_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"archs": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"image_usage": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"image_usage_label": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsJSON,
		},

		"image_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"image_version_count": {
			Type:     schema.TypeInt,
			Computed: true,
		},
		"latest_version": {
			Type:     schema.TypeString,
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

	imageResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: resourceSchema,
	}
	setResourceFunc(imageResource, resourceAlibabacloudStackAistudioImageCreate,
		resourceAlibabacloudStackAistudioImageRead,
		resourceAlibabacloudStackAistudioImageUpdate,
		resourceAlibabacloudStackAistudioImageDelete)
	return imageResource
}

func buildAistudioImageRequest(d *schema.ResourceData, imageId ...string) (map[string]interface{}, error) {
	request := map[string]interface{}{}

	if len(imageId) > 0 && imageId[0] != "" {
		request["imageId"] = imageId[0]
	}

	for attr, wire := range aistudioImageStringAttrs {
		v, ok := d.GetOk(attr)
		if !ok {
			continue
		}
		s, ok := v.(string)
		if !ok || s == "" {
			continue
		}
		request[wire] = s
	}
	for attr, wire := range aistudioImageIntAttrs {
		v, ok := d.GetOkExists(attr)
		if !ok {
			continue
		}
		number, convErr := toInt(v)
		if convErr != nil {
			return nil, errmsgs.WrapErrorf(convErr, "Invalid %s", attr)
		}
		request[wire] = number
	}
	// imageAccelerationType is mandatory on the backend even though the
	// POP parameter declares it optional. Default to 0 (no acceleration).
	if _, ok := request["imageAccelerationType"]; !ok {
		request["imageAccelerationType"] = 0
	}
	for attr, wire := range aistudioImageJSONAttrs {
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

func resourceAlibabacloudStackAistudioImageCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	request := map[string]interface{}{
		"imageName":             d.Get("image_name").(string),
		"imageVersion":          aistudioImagePlaceholderVersion,
		"imageNamespace":        aistudioImagePlaceholderNamespace,
		"imageRepo":             aistudioImagePlaceholderRepo,
		"imageRepoTag":          aistudioImagePlaceholderRepoTag,
		"imageAddress":          aistudioImagePlaceholderAddress,
		"imageAccelerationType": 0,
		"frameWork":             d.Get("frame_work").(int),
	}
	if v, ok := d.GetOk("image_desc"); ok {
		request["imageDesc"] = v.(string)
	}
	for _, attrs := range []map[string]string{
		aistudioImageCollectionJSONAttrs, aistudioImageCollectionListAttrs,
	} {
		for attr, wire := range attrs {
			v, ok := d.GetOk(attr)
			if !ok {
				continue
			}
			value, convErr := aistudioJSONParam(attr, v.(string))
			if convErr != nil {
				return errmsgs.WrapError(convErr)
			}
			request[wire] = value
		}
	}

	id, err := aistudioService.CreateAistudioImage(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(id)

	removeErr := resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		versions, err := aistudioService.ListAistudioImageVersions(id)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		for _, version := range versions {
			if fmt.Sprint(version["imageVersion"]) != aistudioImagePlaceholderVersion {
				continue
			}
			versionId, _ := version["imageVersionId"].(string)
			if versionId == "" {
				return resource.NonRetryableError(errmsgs.Error(
					"aistudio image %s placeholder version carries no imageVersionId", id))
			}
			if err := aistudioService.DeleteAistudioImageVersion(id, versionId); err != nil {
				if errmsgs.NotFoundError(err) {
					return nil
				}
				return resource.NonRetryableError(err)
			}
			return nil
		}
		return resource.RetryableError(
			fmt.Errorf("waiting for placeholder version of aistudio image %s", id))
	})
	if removeErr != nil {
		if delErr := aistudioService.DeleteAistudioImageCollection(id); delErr != nil {
			log.Printf("[WARN] Failed to roll back aistudio image %s: %v", id, delErr)
		}
		d.SetId("")
		return errmsgs.WrapErrorf(removeErr, errmsgs.IdMsg, id)
	}

	return resourceAlibabacloudStackAistudioImageRead(d, meta)
}

func resourceAlibabacloudStackAistudioImageRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	object, err := aistudioService.DescribeAistudioImage(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[INFO] AistudioImage %s is not found, removing it from state", d.Id())
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("image_id", d.Id())
	if v, ok := object["imageName"].(string); ok {
		d.Set("image_name", v)
	}
	if v, ok := object["imageDesc"].(string); ok {
		d.Set("image_desc", v)
	}
	if v, ok := object["frameWork"]; ok {
		d.Set("frame_work", mustToInt(v))
	}
	for attr, wire := range aistudioImageCollectionJSONAttrs {
		if v, ok := object[wire]; ok {
			d.Set(attr, aistudioTagCodesJSON(v))
		}
	}
	for attr, wire := range aistudioImageCollectionListAttrs {
		if v, ok := object[wire]; ok {
			d.Set(attr, aistudioStringListJSON(v))
		}
	}
	for attr, wire := range aistudioImageComputedAttrs {
		v, ok := object[wire]
		if !ok || v == nil {
			continue
		}
		if attr == "image_version_count" {
			d.Set(attr, mustToInt(v))
		} else {
			d.Set(attr, fmt.Sprint(v))
		}
	}

	versions, err := aistudioService.ListAistudioImageVersions(d.Id())
	if err != nil {
		return errmsgs.WrapError(err)
	}
	if latest := findLatestAistudioImageVersion(versions); latest != nil {
		if v, ok := latest["imageVersion"].(string); ok {
			d.Set("latest_version", v)
		}
	}
	return nil
}

// UpdateCustomImage is dual-mode like CreateCustomImage and DeleteCustomImage:
// it targets the collection while imageVersion and imageVersionId stay absent,
// and switches to the version branch as soon as either appears. Only the
// collection branch persists changes, and it accepts just these three
// attributes - the same set the ASCM console exposes for editing.
func resourceAlibabacloudStackAistudioImageUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	body := map[string]interface{}{"imageId": d.Id()}
	if d.HasChange("image_name") {
		body["imageName"] = d.Get("image_name").(string)
	}
	if d.HasChange("image_desc") {
		body["imageDesc"] = d.Get("image_desc").(string)
	}
	if d.HasChange("use_case_list") {
		value, convErr := aistudioCollectionTagsParam(d.Get("use_case_list").(string))
		if convErr != nil {
			return errmsgs.WrapError(convErr)
		}
		body["useCaseList"] = value
	}

	if err := aistudioService.ModifyAistudioImage(body); err != nil {
		return errmsgs.WrapError(err)
	}
	return resourceAlibabacloudStackAistudioImageRead(d, meta)
}

func resourceAlibabacloudStackAistudioImageDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	if err := aistudioService.DeleteAistudioImageCollection(d.Id()); err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}
	return nil
}

// aistudioCollectionTagsParam converts a user-supplied tag list into the wire
// shape, mapping an absent value to an explicit empty array so that dropping the
// attribute from the configuration really clears the stored tags.
func aistudioCollectionTagsParam(raw string) (interface{}, error) {
	if raw == "" {
		return []interface{}{}, nil
	}
	return aistudioJSONParam("use_case_list", raw)
}

// aistudioTagCodeValue returns the tagCode the backend stores for a single tag
// attribute such as gpuDriver, matching the value a configuration supplies.
func aistudioTagCodeValue(value interface{}) string {
	if tag, ok := value.(map[string]interface{}); ok {
		code, _ := tag["tagCode"].(string)
		return code
	}
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

// aistudioStringListJSON renders a backend string array as the sorted JSON array
// a configuration writes, so a reordered response cannot plan a replacement of a
// ForceNew attribute.
func aistudioStringListJSON(value interface{}) string {
	items, ok := value.([]interface{})
	if !ok {
		return ""
	}
	entries := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok && s != "" {
			entries = append(entries, s)
		}
	}
	sort.Strings(entries)
	if len(entries) == 0 {
		return ""
	}
	jsonBytes, _ := json.Marshal(entries)
	return string(jsonBytes)
}

// aistudioTagCodesJSON renders each backend tag as its tagCode in a JSON array,
// which is the shape a user writes into use_case_list and gpu_manufacturer_list.
// The backend stores these as objects carrying both tagCode and a normalised
// tagName, so returning the raw value would never match the configuration.
func aistudioTagCodesJSON(value interface{}) string {
	items, ok := value.([]interface{})
	if !ok {
		return ""
	}
	codes := make([]string, 0, len(items))
	for _, item := range items {
		tag, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if code, ok := tag["tagCode"].(string); ok && code != "" {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	if len(codes) == 0 {
		return ""
	}
	jsonBytes, _ := json.Marshal(codes)
	return string(jsonBytes)
}

// findLatestAistudioImageVersion returns the version with the most recent
// gmtCreated value. If gmtCreated is absent it falls back to the last element.
func findLatestAistudioImageVersion(versions []map[string]interface{}) map[string]interface{} {
	if len(versions) == 0 {
		return nil
	}
	latest := versions[0]
	latestTime := ""
	if t, ok := latest["gmtCreated"].(string); ok {
		latestTime = t
	}
	for _, v := range versions[1:] {
		t, ok := v["gmtCreated"].(string)
		if ok && t > latestTime {
			latest = v
			latestTime = t
		}
	}
	return latest
}
