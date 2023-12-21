package aggregation

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/harvester/harvester/pkg/config"
	"github.com/harvester/harvester/pkg/util"
	"k8s.io/apimachinery/pkg/labels"

	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
)

const (
	SYSTEM = "harvesterhci.io/system"
	VOLUME = "harvesterhci.io/volumeClaimTemplates"
)

type VMDetailAggregationHandler struct {
	context      context.Context
	vmCache      ctlkubevirtv1.VirtualMachineCache
	vmICache     ctlkubevirtv1.VirtualMachineInstanceCache
	vmImageCache ctlharvesterv1.VirtualMachineImageCache
	httpClient   *http.Client
}

func NewVMDetailAggregationHandler(scaled *config.Scaled, option config.Options) *VMDetailAggregationHandler {
	return &VMDetailAggregationHandler{
		context:      scaled.Ctx,
		vmCache:      scaled.VirtFactory.Kubevirt().V1().VirtualMachine().Cache(),
		vmICache:     scaled.VirtFactory.Kubevirt().V1().VirtualMachineInstance().Cache(),
		vmImageCache: scaled.HarvesterFactory.Harvesterhci().V1beta1().VirtualMachineImage().Cache(),
		httpClient: &http.Client{
			Timeout: 24 * time.Hour,
		},
	}
}

func (h *VMDetailAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	namespace := util.EncodeVars(mux.Vars(r))["namespace"]

	vms, err := h.vmCache.List(namespace, labels.Everything())
	if err != nil {
		util.ResponseError(rw, 400, err)
	}
	for _, vm := range vms {
		// 获取镜像信息

		imageID := vm.Spec.Template.Spec.Volumes[0].PersistentVolumeClaim.ClaimName
		imageNamespace, imageName := h.ParseImageID(imageID)
		vmImage, err := h.vmImageCache.Get(imageNamespace, imageName)
		if err != nil {
			util.ResponseError(rw, 400, err)
			continue
		}
		vm.ObjectMeta.Annotations[SYSTEM] = vmImage.ObjectMeta.Labels["harvesterhci.io/os-type"]

		// 获取ip信息
		// vmi, err := h.vmICache.Get(vm.Name, namespace)
	}

	util.ResponseOKWithBody(rw, map[string]interface{}{
		"apiVersion": "kubevirt.io/v1",
		"items":      vms,
		"kind":       "VirtualMachineInstanceList",
	})
}

func (h *VMDetailAggregationHandler) ParseImageID(imageID string) (namespace, name string) {
	imageIDSplie := strings.Split(imageID, "/")
	return imageIDSplie[0], imageIDSplie[1]
}
