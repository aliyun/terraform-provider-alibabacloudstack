package alibabacloudstack

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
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
		},
		"image_version": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_desc": {
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 256),
		},
		"image_namespace": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"image_repo": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"image_repo_tag": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"image_address": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"gpu_driver": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"image_size": {
			Type:     schema.TypeString,
			Optional: true,
		},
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
		"image_version_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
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

func buildAistudioImageRequest(d *schema.ResourceData) (map[string]interface{}, error) {
	request := map[string]interface{}{}

	for attr, wire := range aistudioImageStringAttrs {
		request[wire] = d.Get(attr).(string)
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

	for attr, wire := range aistudioImageComputedAttrs {
		if v, ok := object[wire]; ok && v != nil {
			if attr == "image_version_count" {
				d.Set(attr, mustToInt(v))
			} else {
				d.Set(attr, fmt.Sprint(v))
			}
		}
	}
	for _, attr := range []string{"image_name", "image_namespace", "image_repo",
		"image_repo_tag", "image_address", "gpu_driver", "image_size"} {
		wire := aistudioImageStringAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}
	for _, attr := range []string{"frame_work", "cluster_type", "available_service"} {
		wire := aistudioImageIntAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			n := mustToInt(v)
			if n != 0 {
				d.Set(attr, n)
			}
		}
	}

	// ListImages does not return imageVersion, imageDesc, or JSON-shaped
	// attributes in a directly usable form, so they are deliberately not
	// written back to avoid permanent differences.

	d.Set("image_id", d.Id())
	if gmtCreated, ok := object["gmtCreated"]; ok && gmtCreated != nil {
		d.Set("gmt_created", fmt.Sprint(gmtCreated))
	}
	if gmtModified, ok := object["gmtModified"]; ok && gmtModified != nil {
		d.Set("gmt_modified", fmt.Sprint(gmtModified))
	}

	return nil
}

func resourceAlibabacloudStackAistudioImageUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	body := map[string]interface{}{
		"imageId": d.Id(),
	}
	if v, ok := d.GetOk("image_version"); ok {
		body["imageVersion"] = v.(string)
	}
	if d.HasChange("image_name") {
		body["imageName"] = d.Get("image_name").(string)
	}
	if d.HasChange("image_desc") {
		body["imageDesc"] = d.Get("image_desc").(string)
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

	for _, version := range versions {
		versionId, ok := version["imageVersionId"].(string)
		if !ok || versionId == "" {
			continue
		}
		if err := aistudioService.DeleteAistudioImageVersion(d.Id(), versionId); err != nil {
			if errmsgs.NotFoundError(err) {
				continue
			}
			return errmsgs.WrapError(err)
		}
	}

	return nil
}
