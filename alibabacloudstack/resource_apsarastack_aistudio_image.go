package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// aistudioImageStringAttrs maps the String-typed schema attributes onto their
// wire names for CreateCustomImage and UpdateCustomImage.
var aistudioImageStringAttrs = map[string]string{
	"image_name":      "imageName",
	"image_version":   "imageVersion",
	"image_desc":      "imageDesc",
	"image_namespace": "imageNamespace",
	"image_repo":      "imageRepo",
	"image_repo_tag":  "imageRepoTag",
	"image_address":   "imageAddress",
	"gpu_driver":      "gpuDriver",
	"image_size":      "imageSize",
	"target_version":  "targetVersion",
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

func resourceAlibabacloudStackAistudioImage() *schema.Resource {
	resourceSchema := map[string]*schema.Schema{
		// Configurable string attributes.
		"image_name": {
			Type:     schema.TypeString,
			Required: true,
			// UpdateCustomImage does not support modifying imageName; the backend
			// ignores the parameter. ForceNew ensures Terraform recreates the
			// resource when the name changes.
			ForceNew: true,
		},
		// image_version is the version number the user wants Terraform to manage.
		// During Read it acts as a "selector": Terraform tries to find a version
		// in ListImageVersions whose imageVersion equals this value. If the
		// configured version no longer exists (e.g. deleted or superseded), Read
		// falls back to the latest version (determined by gmtCreated) so the
		// state stays in sync with the backend rather than producing a perpetual
		// diff. During Create it is passed to CreateCustomImage as the first
		// version of the new image collection.
		"image_version": {
			Type:     schema.TypeString,
			Required: true,
		},
		"image_desc": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 256),
		},
		// image_namespace is required when the image source is an ACR image
		// (image_namespace + image_repo + image_repo_tag). In that case it must
		// be an existing namespace in ACR or ACR-EE; the backend validates it.
		// Not required for third-party images via image_address.
		"image_namespace": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"image_repo": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"image_repo_tag": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"image_address": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"gpu_driver": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"image_size": {
			Type:     schema.TypeString,
			Optional: true,
		},
		// target_version is used only during Update. When set, UpdateCustomImage
		// creates a new version with this version number while keeping the old
		// version intact. The backend treats it as a version upgrade operation.
		// After a successful update the new version becomes the latest_version.
		"target_version": {
			Type:     schema.TypeString,
			Optional: true,
		},

		// Configurable int attributes.
		"frame_work": {
			Type:     schema.TypeInt,
			Optional: true,
		},
		"cluster_type": {
			Type:     schema.TypeInt,
			Optional: true,
			ForceNew: true,
		},
		"available_service": {
			Type:     schema.TypeInt,
			Optional: true,
		},

		// JSON-shaped attributes.
		"gpu_manufacturer_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"use_case_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"component_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringIsJSON,
		},

		// Computed attributes.
		"image_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		// image_version_id is the backend-generated ID of the version currently
		// matched by Read. If image_version exists in the backend list, it is the
		// ID of that version; otherwise it is the ID of the latest version that
		// Read fell back to.
		"image_version_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		// image_version_count is the total number of versions belonging to this
		// image collection, returned by ListImages.
		"image_version_count": {
			Type:     schema.TypeInt,
			Computed: true,
		},
		"gmt_created": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"gmt_modified": {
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
		"image_status": {
			Type:     schema.TypeString,
			Computed: true,
		},
		// latest_version is the version number of the most recently created
		// version in this image collection, determined by comparing gmtCreated
		// across all items returned by ListImageVersions. It is purely
		// informational and helps users see when a target_version upgrade has
		// produced a new version.
		"latest_version": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}

	imageResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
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
		v := d.Get(attr).(string)
		if v == "" {
			continue
		}
		request[wire] = v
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

	request, err := buildAistudioImageRequest(d)
	if err != nil {
		return err
	}

	id, err := aistudioService.CreateAistudioImage(request)
	if err != nil {
		return errmsgs.WrapError(err)
	}
	d.SetId(id)

	// CreateCustomImage is asynchronous. Wait until the image is visible.
	err = resource.Retry(d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		_, err := aistudioService.DescribeAistudioImage(id)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return resource.RetryableError(fmt.Errorf("waiting for image to be created"))
			}
			return resource.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return nil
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

	for attr, wire := range aistudioImageComputedAttrs {
		if v, ok := object[wire]; ok && v != nil {
			if attr == "image_version_count" {
				d.Set(attr, mustToInt(v))
			} else {
				d.Set(attr, fmt.Sprint(v))
			}
		}
	}
	for _, attr := range []string{"image_name", "image_desc"} {
		wire := aistudioImageStringAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}
	for _, attr := range []string{"frame_work", "available_service"} {
		wire := aistudioImageIntAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			n := mustToInt(v)
			if n != 0 {
				d.Set(attr, n)
			}
		}
	}

	d.Set("image_id", d.Id())
	if gmtCreated, ok := object["gmtCreated"]; ok && gmtCreated != nil {
		d.Set("gmt_created", fmt.Sprint(gmtCreated))
	}
	if gmtModified, ok := object["gmtModified"]; ok && gmtModified != nil {
		d.Set("gmt_modified", fmt.Sprint(gmtModified))
	}

	// ListImages returns image-level data; version-specific fields must come
	// from ListImageVersions.
	versions, err := aistudioService.ListAistudioImageVersions(d.Id())
	if err != nil {
		return errmsgs.WrapError(err)
	}
	if len(versions) == 0 {
		log.Printf("[INFO] AistudioImage %s has no versions, removing it from state", d.Id())
		d.SetId("")
		return nil
	}

	// Version resolution strategy:
	// 1. Try to match the user-configured image_version against the list.
	// 2. If the configured version no longer exists (e.g. deleted by a console
	//    operation or superseded by a target_version upgrade), fall back to the
	//    latest version determined by gmtCreated. This keeps Terraform state
	//    in sync with the backend and avoids a perpetual diff.
	// 3. The latest_version computed field is always set to the newest version
	//    regardless of which version was matched for the other fields.
	var version map[string]interface{}
	configuredVersion := d.Get("image_version").(string)
	if configuredVersion != "" {
		for _, v := range versions {
			if vv, ok := v["imageVersion"].(string); ok && vv == configuredVersion {
				version = v
				break
			}
		}
	}
	latestVersion := findLatestAistudioImageVersion(versions)
	if version == nil {
		version = latestVersion
	}

	if latestVersion != nil {
		if lv, ok := latestVersion["imageVersion"].(string); ok && lv != "" {
			d.Set("latest_version", lv)
		}
	}

	if version != nil {
		for _, attr := range []string{"image_version", "image_namespace", "image_repo",
			"image_repo_tag", "image_address", "image_size"} {
			wire := aistudioImageStringAttrs[attr]
			if v, ok := version[wire]; ok && v != nil {
				d.Set(attr, fmt.Sprint(v))
			}
		}
		if v, ok := version["imageVersionId"].(string); ok && v != "" {
			d.Set("image_version_id", v)
		}
		if v, ok := version["imageStatus"]; ok && v != nil {
			d.Set("image_status", fmt.Sprint(v))
		}
		if gpuDriver, ok := version["gpuDriver"].(map[string]interface{}); ok {
			if tagCode, ok := gpuDriver["tagCode"].(string); ok && tagCode != "" {
				d.Set("gpu_driver", tagCode)
			}
		}
		if componentList, ok := version["componentList"].([]interface{}); ok && len(componentList) > 0 {
			components := make([]string, 0, len(componentList))
			for _, c := range componentList {
				if s, ok := c.(string); ok {
					components = append(components, s)
				}
			}
			if len(components) > 0 {
				jsonBytes, _ := json.Marshal(components)
				d.Set("component_list", string(jsonBytes))
			}
		}
	}

	return nil
}

func resourceAlibabacloudStackAistudioImageUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	versions, err := aistudioService.ListAistudioImageVersions(d.Id())
	if err != nil {
		return errmsgs.WrapError(err)
	}
	if len(versions) == 0 {
		return errmsgs.Error("AistudioImage %s has no versions to update", d.Id())
	}

	configuredVersion := d.Get("image_version").(string)

	// Check whether the configured version already exists in the backend.
	var existingVersion map[string]interface{}
	if configuredVersion != "" {
		for _, v := range versions {
			if vv, ok := v["imageVersion"].(string); ok && vv == configuredVersion {
				existingVersion = v
				break
			}
		}
	}

	if existingVersion == nil {
		// The configured version does not exist yet: append a new version by
		// calling CreateCustomImage with the existing imageId. This matches the
		// console "add version" behaviour.
		log.Printf("[DEBUG] AistudioImage %s version %s does not exist, appending new version", d.Id(), configuredVersion)
		request, err := buildAistudioImageRequest(d, d.Id())
		if err != nil {
			return err
		}
		if _, err := aistudioService.CreateAistudioImage(request); err != nil {
			return errmsgs.WrapError(err)
		}
		// Wait until the new version is visible.
		err = resource.Retry(d.Timeout(schema.TimeoutUpdate), func() *resource.RetryError {
			vers, err := aistudioService.ListAistudioImageVersions(d.Id())
			if err != nil {
				return resource.NonRetryableError(err)
			}
			for _, v := range vers {
				if vv, ok := v["imageVersion"].(string); ok && vv == configuredVersion {
					return nil
				}
			}
			return resource.RetryableError(fmt.Errorf("waiting for new version %s to be created", configuredVersion))
		})
		if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
		}
		return resourceAlibabacloudStackAistudioImageRead(d, meta)
	}

	// The configured version already exists: update its attributes via
	// UpdateCustomImage.
	log.Printf("[DEBUG] AistudioImage %s version %s exists, updating attributes", d.Id(), configuredVersion)
	versionId, _ := existingVersion["imageVersionId"].(string)

	body := map[string]interface{}{
		"imageId":        d.Id(),
		"imageVersion":   configuredVersion,
		"imageVersionId": versionId,
	}
	if d.HasChange("target_version") {
		body["targetVersion"] = d.Get("target_version").(string)
	}
	if d.HasChange("use_case_list") {
		v, ok := d.GetOk("use_case_list")
		if ok {
			value, convErr := aistudioJSONParam("use_case_list", v.(string))
			if convErr != nil {
				return errmsgs.WrapError(convErr)
			}
			body["useCaseList"] = value
		}
	}

	if err := aistudioService.ModifyAistudioImage(body); err != nil {
		return errmsgs.WrapError(err)
	}

	return resourceAlibabacloudStackAistudioImageRead(d, meta)
}

func resourceAlibabacloudStackAistudioImageDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	// DeleteCustomImage requires imageVersionId, so first list all versions
	// belonging to this image and delete them one by one.
	versions, err := aistudioService.ListAistudioImageVersions(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}
	log.Printf("[DEBUG] AistudioImage Delete found %d versions for %s", len(versions), d.Id())

	for _, version := range versions {
		versionId, ok := version["imageVersionId"].(string)
		if !ok || versionId == "" {
			log.Printf("[WARN] AistudioImage version missing imageVersionId: %v", version)
			continue
		}
		log.Printf("[DEBUG] AistudioImage Delete version %s of %s", versionId, d.Id())
		if err := aistudioService.DeleteAistudioImageVersion(d.Id(), versionId); err != nil {
			if errmsgs.NotFoundError(err) {
				continue
			}
			return errmsgs.WrapError(err)
		}
	}

	return nil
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
