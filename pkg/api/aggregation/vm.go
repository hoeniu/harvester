package aggregation

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/harvester/harvester/pkg/config"
	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	"github.com/harvester/harvester/pkg/util"
	ctlcorev1 "github.com/rancher/wrangler/pkg/generated/controllers/core/v1"
	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/labels"
)

const (
	SYSTEM = "harvesterhci.io/system"
	VOLUME = "harvesterhci.io/volumeClaimTemplates"
	ADDRESS = "harvesterhci.io/ipAddress"
	STORAGE = "harvesterhci.io/storage"
)

type VMListAggregationHandler struct {
	context      context.Context
	vmCache      ctlkubevirtv1.VirtualMachineCache
	vmICache     ctlkubevirtv1.VirtualMachineInstanceCache
	vmImageCache ctlharvesterv1.VirtualMachineImageCache
	pvcCache     ctlcorev1.PersistentVolumeClaimCache
	httpClient   *http.Client
}

func NewVMListAggregationHandler(scaled *config.Scaled, option config.Options) *VMListAggregationHandler {
	return &VMListAggregationHandler{
		context:      scaled.Ctx,
		vmCache:      scaled.VirtFactory.Kubevirt().V1().VirtualMachine().Cache(),
		vmICache:     scaled.VirtFactory.Kubevirt().V1().VirtualMachineInstance().Cache(),
		vmImageCache: scaled.HarvesterFactory.Harvesterhci().V1beta1().VirtualMachineImage().Cache(),
		pvcCache:     scaled.CoreFactory.Core().V1().PersistentVolumeClaim().Cache(),
		httpClient: &http.Client{
			Timeout: 24 * time.Hour,
		},
	}
}

func (h *VMListAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	namespace := util.EncodeVars(mux.Vars(r))["namespace"]

	vms, err := h.vmCache.List(namespace, labels.Everything())
	if err != nil {
		util.ResponseError(rw, 400, err)
	}
	for _, vm := range vms {
		// 获取镜像信息
		pvcID := vm.Spec.Template.Spec.Volumes[0].PersistentVolumeClaim.ClaimName
		pvc, err := h.pvcCache.Get(namespace, pvcID)
		if err != nil {
			logrus.Error(err)
			continue
		}
		imageIDStr := pvc.ObjectMeta.Annotations["harvesterhci.io/imageId"]
		imageNamespace, imageID := h.ParseImageID(imageIDStr)
		vmImage, err := h.vmImageCache.Get(imageNamespace, imageID)
		if err != nil {
			logrus.Error(err)
			continue
		}
		vm.ObjectMeta.Annotations[SYSTEM] = vmImage.ObjectMeta.Labels["harvesterhci.io/os-type"]
		vm.ObjectMeta.Annotations[STORAGE] = pvc.Spec.Resources.Requests.Storage().String()

		// 获取ip信息
		vmi, err := h.vmICache.Get(vm.Name, namespace)
		if err != nil {
			logrus.Error(err)			
			continue
		}
		if vmi.Status.Interfaces != nil && len(vmi.Status.Interfaces) > 0 {
			vm.ObjectMeta.Annotations[ADDRESS] = vmi.Status.Interfaces[0].IP
		}
	}

	util.ResponseOKWithBody(rw, map[string]interface{}{
		"apiVersion": "kubevirt.io/v1",
		"items":      vms,
		"kind":       "VirtualMachineInstanceList",
	})
}

func (h *VMListAggregationHandler) ParseImageID(imageID string) (namespace, name string) {
	imageIDSplie := strings.Split(imageID, "/")
	return imageIDSplie[0], imageIDSplie[1]
}
