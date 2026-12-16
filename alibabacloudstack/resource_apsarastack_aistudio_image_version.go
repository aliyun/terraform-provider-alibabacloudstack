package alibabacloudstack

import (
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
		},
		"image_namespace": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_repo": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_repo_tag": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_address": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_size": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"component_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsJSON,
		},
		"gpu_driver": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(0, 128),
		},
		"gpu_hardware_driver": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringLenBetween(0, 128),
		},

		"image_version_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"image_status": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}

	versionResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: resourceSchema,
	}
	// UpdateCustomImage reaches the version only to rename it, so this resource
	// updates in place for image_version and keeps ForceNew on everything else.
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

	_, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err == nil {
		return errmsgs.Error("AistudioImageVersion %s already exists for image %s", version, imageId)
	}
	if !errmsgs.NotFoundError(err) {
		return errmsgs.WrapError(err)
	}

	// The collection lookup also yields the attributes CreateCustomImage demands
	// but this resource does not own: imageName is required even when appending
	// through imageId, and frameWork lives on the collection yet is rejected as
	// null on create.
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
	if v, ok := imageObj["frameWork"]; ok {
		request["frameWork"] = mustToInt(v)
	}

	if _, err := aistudioService.CreateAistudioImage(request); err != nil {
		return errmsgs.WrapError(err)
	}

	log.Printf("[DEBUG] AistudioImageVersion Create waiting for version %s of %s to be visible", version, imageId)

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

	for _, attr := range []string{"image_namespace", "image_repo",
		"image_repo_tag", "image_address", "image_size"} {
		wire := aistudioImageStringAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}
	if v, ok := object["imageVersionId"].(string); ok && v != "" {
		d.Set("image_version_id", v)
	}
	if v, ok := object["imageStatus"]; ok && v != nil {
		d.Set("image_status", fmt.Sprint(v))
	}
	if v, ok := object["componentList"]; ok {
		d.Set("component_list", aistudioStringListJSON(v))
	}
	if v, ok := object["gpuDriver"]; ok {
		d.Set("gpu_driver", aistudioTagCodeValue(v))
	}
	if v, ok := object["gpuHardwareDriver"]; ok {
		d.Set("gpu_hardware_driver", aistudioTagCodeValue(v))
	}

	return nil
}

// resourceAlibabacloudStackAistudioImageVersionDelete removes only this version.
// The collection itself belongs to alicloud_stack_aistudio_image, so it stays
// behind with imageVersionCount reduced by one even when this was the last
// version; Terraform's dependency graph destroys the collection afterwards.
// Renaming carries the new number in targetVersion while imageVersion still
// holds the current one, which is how the ASCM console performs it. Swapping the
// two makes the backend look up the new number as if it already existed and
// reject the call with "The resource does not exist".
func resourceAlibabacloudStackAistudioImageVersionUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	if !d.HasChange("image_version") {
		return resourceAlibabacloudStackAistudioImageVersionRead(d, meta)
	}

	imageId, _, err := parseAistudioImageVersionId(d.Id())
	if err != nil {
		return err
	}
	previous, current := d.GetChange("image_version")
	previousVersion, _ := previous.(string)
	newVersion, _ := current.(string)
	// setResourceFunc runs Update straight after Create, where there is no previous
	// version to rename away from.
	if previousVersion == "" || previousVersion == newVersion {
		return resourceAlibabacloudStackAistudioImageVersionRead(d, meta)
	}

	if err := aistudioService.ModifyAistudioImage(map[string]interface{}{
		"imageId":       imageId,
		"imageVersion":  previousVersion,
		"targetVersion": newVersion,
	}); err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, imageId+":"+previousVersion)
	}

	d.SetId(imageId + ":" + newVersion)

	err = resource.Retry(d.Timeout(schema.TimeoutUpdate), func() *resource.RetryError {
		obj, err := aistudioService.DescribeAistudioImageVersion(imageId, newVersion)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return resource.RetryableError(fmt.Errorf(
					"waiting for aistudio image version %s to be renamed", newVersion))
			}
			return resource.NonRetryableError(err)
		}
		log.Printf("[DEBUG] AistudioImageVersion %s renamed from %s, id=%v",
			newVersion, previousVersion, obj["imageVersionId"])
		return nil
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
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
