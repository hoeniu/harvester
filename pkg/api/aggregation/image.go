package aggregation

import (
	"context"
	"fmt"
	"github.com/harvester/harvester/pkg/apis/harvesterhci.io/v1beta1"
	"github.com/harvester/harvester/pkg/config"
	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	"github.com/harvester/harvester/pkg/util"
	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/labels"
	v1 "kubevirt.io/api/core/v1"
	"net/http"
)

type ImageAggregationHandler struct {
	context      context.Context
	vms          ctlkubevirtv1.VirtualMachineClient
	vmis         ctlkubevirtv1.VirtualMachineInstanceClient
	vmCache      ctlkubevirtv1.VirtualMachineCache
	vmiCache     ctlkubevirtv1.VirtualMachineInstanceCache
	vmImages     ctlharvesterv1.VirtualMachineImageClient
	vmImageCache ctlharvesterv1.VirtualMachineImageCache
}

func NewImageAggregationHandler(scaled *config.Scaled, option config.Options) *ImageAggregationHandler {
	vms := scaled.VirtFactory.Kubevirt().V1().VirtualMachine()
	vmis := scaled.VirtFactory.Kubevirt().V1().VirtualMachineInstance()
	vmImages := scaled.HarvesterFactory.Harvesterhci().V1beta1().VirtualMachineImage()

	return &ImageAggregationHandler{
		context:      scaled.Ctx,
		vms:          vms,
		vmis:         vmis,
		vmCache:      vms.Cache(),
		vmiCache:     vmis.Cache(),
		vmImages:     vmImages,
		vmImageCache: vmImages.Cache(),
	}
}

func (img *ImageAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	retrieveServeHttp(rw, r, img)
}

func (img *ImageAggregationHandler) Get(namespace, name string) (interface{}, error) {
	return img.get(namespace, name)
}

func (img *ImageAggregationHandler) List(namespace, labelSelector string, limit int) (interface{}, error) {
	return img.list(namespace, labelSelector, limit)
}

func (img *ImageAggregationHandler) get(namespace, name string) (*VmImage, error) {
	image, err := img.vmImageCache.Get(namespace, name)
	if err != nil {
		logrus.Errorf("get image error: %v, namespace:%s, name:%s", err, namespace, name)
		return nil, err
	}
	image = image.DeepCopy()
	vms, _ := img.listVmByImageLabel(namespace, name)
	if len(vms) != 0 {
		image = addImageUsedLabel(image)
	}

	return &VmImage{
		MetaApiKind: MetaApiKind{
			Kind:       "VirtualMachineImage",
			ApiVersion: "harvesterhci.io/v1beta1",
		},
		VirtualMachineImage: *image,
	}, nil
}

func (img *ImageAggregationHandler) list(namespace, labelSelectorStr string, limit int) (*VmImageList, error) {
	selector, err := labelSelectorStringToSelector(labelSelectorStr)
	if err != nil {
		return nil, err
	}

	images, err := img.vmImageCache.List(namespace, selector)
	if err != nil {
		logrus.Errorf("error list images:%v", err)
		return nil, err
	}

	defaultImages := make([]*v1beta1.VirtualMachineImage, 0)
	if namespace != "default" {
		defaultImages, err = img.vmImageCache.List("default", labels.Everything())
		if err != nil {
			logrus.Errorf("error list images:%v", err)
			return nil, err
		}
	}

	images = append(images, defaultImages...)

	if limit != 0 {
		if limit <= len(images) {
			images = images[:limit]
		}
	}

	var data = make([]*VmImage, 0)
	for _, image := range images {
		image = image.DeepCopy()
		vms, _ := img.listVmByImageLabel(image.Namespace, image.Name)
		if len(vms) != 0 {
			image = addImageUsedLabel(image)
		}
		data = append(data, &VmImage{
			MetaApiKind: MetaApiKind{
				Kind:       "VirtualMachineImage",
				ApiVersion: "harvesterhci.io/v1beta1",
			},
			VirtualMachineImage: *image,
		})

	}

	return &VmImageList{
		MetaApiKind: MetaApiKind{
			Kind:       "VirtualMachineImageList",
			ApiVersion: "harvesterhci.io/v1beta1",
		},
		Items: data,
	}, nil
}

func (img *ImageAggregationHandler) listVmByImageLabel(namespace, name string) ([]*v1.VirtualMachine, error) {
	selector := labels.Set{"image": fmt.Sprintf("%s.%s", namespace, name)}.AsSelector()
	vms, err := img.vmCache.List("", selector)
	if err != nil {
		logrus.Errorf("list vm error: %v, namespace:%s, name:%s", err, namespace, name)
		return nil, err
	}
	return vms, nil
}

func addImageUsedLabel(image *v1beta1.VirtualMachineImage) *v1beta1.VirtualMachineImage {
	if image.Labels == nil {
		image.Labels = make(map[string]string)
	}
	image.Labels[util.LabelImageUsedByVm] = "true"
	return image
}
