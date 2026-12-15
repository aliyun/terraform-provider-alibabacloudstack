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

func resourceAlibabacloudStackAistudioImageVersion() *schema.Resource {
	resourceSchema := map[string]*schema.Schema{
		"image_id": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_version": {
			Type:     schema.TypeString,
			Required: true,
			// image_version is part of the composite ID (imageId:version). Changing
			// it would create a new version rather than update the existing one.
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
		"target_version": {
			Type:     schema.TypeString,
			Optional: true,
		},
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
		"image_version_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"image_status": {
			Type:     schema.TypeString,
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
	}

	versionResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: resourceSchema,
	}
	setResourceFunc(versionResource, resourceAlibabacloudStackAistudioImageVersionCreate,
		resourceAlibabacloudStackAistudioImageVersionRead,
		resourceAlibabacloudStackAistudioImageVersionUpdate,
		resourceAlibabacloudStackAistudioImageVersionDelete)
	return versionResource
}

func resourceAlibabacloudStackAistudioImageVersionCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId := d.Get("image_id").(string)
	version := d.Get("image_version").(string)

	// Check whether the version already exists.
	_, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err == nil {
		return errmsgs.Error("AistudioImageVersion %s already exists for image %s", version, imageId)
	}
	if !errmsgs.NotFoundError(err) {
		return errmsgs.WrapError(err)
	}

	// Fetch the collection-level imageName because the backend still
	// requires it even when appending a version via imageId.
	imageObj, err := aistudioService.DescribeAistudioImage(imageId)
	if err != nil {
		return errmsgs.WrapErrorf(err, "failed to describe image %s", imageId)
	}
	imageName, _ := imageObj["imageName"].(string)
	if imageName == "" {
		return errmsgs.Error("image %s has no imageName", imageId)
	}

	request, err := buildAistudioImageRequest(d, imageId)
	if err != nil {
		return err
	}
	request["imageName"] = imageName

	if _, err := aistudioService.CreateAistudioImage(request); err != nil {
		return errmsgs.WrapError(err)
	}

	log.Printf("[DEBUG] AistudioImageVersion Create waiting for version %s of %s to be visible", version, imageId)

	// Wait until the new version is visible.
	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
		obj, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				log.Printf("[DEBUG] AistudioImageVersion version %s not found yet, retrying...", version)
				return resource.RetryableError(fmt.Errorf("waiting for image version to be created"))
			}
			return resource.NonRetryableError(err)
		}
		log.Printf("[DEBUG] AistudioImageVersion version %s found, status=%v", version, obj["imageStatus"])
		return nil
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, fmt.Sprintf("%s:%s", imageId, version))
	}

	d.SetId(fmt.Sprintf("%s:%s", imageId, version))
	return resourceAlibabacloudStackAistudioImageVersionRead(d, meta)
}

func resourceAlibabacloudStackAistudioImageVersionRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId, version, err := parseAistudioImageVersionId(d.Id())
	if err != nil {
		return err
	}

	object, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[INFO] AistudioImageVersion %s:%s is not found, removing from state", imageId, version)
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("image_id", imageId)
	d.Set("image_version", version)

	for _, attr := range []string{"image_desc", "image_namespace", "image_repo",
		"image_repo_tag", "image_address", "image_size", "target_version"} {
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
	if v, ok := object["imageVersionId"].(string); ok && v != "" {
		d.Set("image_version_id", v)
	}
	if v, ok := object["imageStatus"]; ok && v != nil {
		d.Set("image_status", fmt.Sprint(v))
	}
	if gmtCreated, ok := object["gmtCreated"]; ok && gmtCreated != nil {
		d.Set("gmt_created", fmt.Sprint(gmtCreated))
	}
	if gmtModified, ok := object["gmtModified"]; ok && gmtModified != nil {
		d.Set("gmt_modified", fmt.Sprint(gmtModified))
	}
	if gpuDriver, ok := object["gpuDriver"].(map[string]interface{}); ok {
		if tagCode, ok := gpuDriver["tagCode"].(string); ok && tagCode != "" {
			d.Set("gpu_driver", tagCode)
		}
	}
	if componentList, ok := object["componentList"].([]interface{}); ok && len(componentList) > 0 {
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

	return nil
}

func resourceAlibabacloudStackAistudioImageVersionUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId, version, err := parseAistudioImageVersionId(d.Id())
	if err != nil {
		return err
	}

	object, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err != nil {
		return errmsgs.WrapError(err)
	}

	versionId, _ := object["imageVersionId"].(string)
	if versionId == "" {
		return errmsgs.Error("AistudioImageVersion %s:%s missing imageVersionId", imageId, version)
	}

	body := map[string]interface{}{
		"imageId":        imageId,
		"imageVersion":   version,
		"imageVersionId": versionId,
	}

	// String attributes
	for _, attr := range []string{"image_desc", "image_namespace", "image_repo",
		"image_repo_tag", "image_address", "gpu_driver", "image_size", "target_version"} {
		if d.HasChange(attr) {
			wire := aistudioImageStringAttrs[attr]
			body[wire] = d.Get(attr).(string)
		}
	}

	// Int attributes
	for _, attr := range []string{"frame_work", "available_service"} {
		if d.HasChange(attr) {
			wire := aistudioImageIntAttrs[attr]
			body[wire] = d.Get(attr).(int)
		}
	}

	// JSON attributes
	for _, attr := range []string{"gpu_manufacturer_list", "use_case_list", "component_list"} {
		if d.HasChange(attr) {
			v, ok := d.GetOk(attr)
			if ok {
				wire := aistudioImageJSONAttrs[attr]
				value, convErr := aistudioJSONParam(attr, v.(string))
				if convErr != nil {
					return errmsgs.WrapError(convErr)
				}
				body[wire] = value
			}
		}
	}

	if err := aistudioService.ModifyAistudioImage(body); err != nil {
		return errmsgs.WrapError(err)
	}

	return resourceAlibabacloudStackAistudioImageVersionRead(d, meta)
}

func resourceAlibabacloudStackAistudioImageVersionDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId, version, err := parseAistudioImageVersionId(d.Id())
	if err != nil {
		return err
	}

	object, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}

	versionId, ok := object["imageVersionId"].(string)
	if !ok || versionId == "" {
		return errmsgs.Error("AistudioImageVersion %s:%s missing imageVersionId", imageId, version)
	}

	if err := aistudioService.DeleteAistudioImageVersion(imageId, versionId); err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}

	// Wait until the version is no longer visible.
	err = resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		_, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return nil
			}
			return resource.NonRetryableError(err)
		}
		return resource.RetryableError(fmt.Errorf("waiting for image version %s to be deleted", version))
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return nil
}
