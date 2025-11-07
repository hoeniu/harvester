package aggregation

import (
	"context"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"net/http"
	"strings"
	"time"

	"github.com/harvester/harvester/pkg/config"
	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	ctlcorev1 "github.com/rancher/wrangler/pkg/generated/controllers/core/v1"
	"github.com/sirupsen/logrus"
	kubevirtv1 "kubevirt.io/api/core/v1"
)

const (
	SYSTEM      = "harvesterhci.io/system"
	VOLUME      = "harvesterhci.io/volumeClaimTemplates"
	ADDRESS     = "harvesterhci.io/ipAddress"
	STORAGE     = "harvesterhci.io/storage"
	PASSWORDSSH = "harvesterhci.io/passwordssh"
)

type VMAggregationHandler struct {
	context      context.Context
	vmCache      ctlkubevirtv1.VirtualMachineCache
	vmICache     ctlkubevirtv1.VirtualMachineInstanceCache
	vmImageCache ctlharvesterv1.VirtualMachineImageCache
	pvcCache     ctlcorev1.PersistentVolumeClaimCache
	httpClient   *http.Client
}

func NewVMListAggregationHandler(scaled *config.Scaled, option config.Options) *VMAggregationHandler {
	return &VMAggregationHandler{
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

func (h *VMAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	retrieveServeHttp(rw, r, h)
}

func (h *VMAggregationHandler) Get(namespace, name string) (interface{}, error) {
	return h.get(namespace, name)
}

func (h *VMAggregationHandler) List(namespace, labelSelector string, limit int) (interface{}, error) {
	return h.list(namespace, labelSelector, limit)
}

func (h *VMAggregationHandler) get(namespace string, name string) (*VmInfo, error) {
	vm, err := h.vmCache.Get(namespace, name)
	if err != nil {
		return nil, err
	}
	vm = vm.DeepCopy()
	v, _ := h.Assemble(vm)

	vmi, err := h.vmICache.Get(namespace, name)
	if err == nil {
		return &VmInfo{
			MetaApiKind: MetaApiKind{
				Kind:       "VirtualMachine",
				ApiVersion: "kubevirt.io/v1",
			},
			VirtualMachine: *v,
			Interface:      vmi.Status.Interfaces,
			VolumeStatus:   vmi.Status.VolumeStatus,
		}, err
	}
	return &VmInfo{
		MetaApiKind: MetaApiKind{
			Kind:       "VirtualMachine",
			ApiVersion: "kubevirt.io/v1",
		},
		VirtualMachine: *v,
		Interface:      nil,
		VolumeStatus:   h.getVolume(namespace, v.Spec.Template.Spec.Volumes),
	}, nil
}

func (h *VMAggregationHandler) list(namespace, labelSelectorStr string, limit int) (*VmList, error) {
	selector, err := labelSelectorStringToSelector(labelSelectorStr)
	if err != nil {
		return nil, err
	}
	vms, err := h.vmCache.List(namespace, selector)
	if err != nil {
		logrus.Errorf("error list pvc: %v", err)
		return nil, err
	}

	data := make([]*Vm, 0)
	for _, vm := range vms {
		// logrus.Info(vm)
		vm = vm.DeepCopy()
		v, _ := h.Assemble(vm)
		data = append(data, &Vm{
			MetaApiKind: MetaApiKind{
				Kind:       "VirtualMachineList",
				ApiVersion: "kubevirt.io/v1",
			},
			VirtualMachine: *v,
		})
	}
	return &VmList{
		MetaApiKind: MetaApiKind{
			Kind:       "VirtualMachineList",
			ApiVersion: "kubevirt.io/v1",
		},
		Items: data,
	}, nil
}

func (h *VMAggregationHandler) ParseImageID(imageID string) (namespace, name string) {
	imageIDSplie := strings.Split(imageID, "/")
	return imageIDSplie[0], imageIDSplie[1]
}

func (h *VMAggregationHandler) Assemble(vm *kubevirtv1.VirtualMachine) (*kubevirtv1.VirtualMachine, error) {
	// 获取镜像信息
	pvcID := vm.Spec.Template.Spec.Volumes[0].PersistentVolumeClaim.ClaimName
	pvc, err := h.pvcCache.Get(vm.Namespace, pvcID)
	if err != nil {
		logrus.Error(err)
		return vm, err
	}
	imageIDStr := pvc.ObjectMeta.Annotations["harvesterhci.io/imageId"]
	imageNamespace, imageID := h.ParseImageID(imageIDStr)
	vmImage, err := h.vmImageCache.Get(imageNamespace, imageID)
	if err != nil {
		logrus.Error(err)
		return vm, err
	}
	if vm.ObjectMeta.Labels == nil {
		vm.ObjectMeta.Labels = make(map[string]string)
	}
	vm.ObjectMeta.Labels[SYSTEM] = vmImage.ObjectMeta.Labels["harvesterhci.io/os-type"]
	vm.ObjectMeta.Labels[STORAGE] = pvc.Spec.Resources.Requests.Storage().String()
	// 获取ip信息
	vmi, err := h.vmICache.Get(vm.Namespace, vm.Name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return vm, nil
		}
		logrus.Errorf("get vmi error:%v", err)
		return vm, err
	}
	vm.ObjectMeta.Labels["cpu"] = vm.Spec.Template.Spec.Domain.Resources.Limits.Cpu().String()
	vm.ObjectMeta.Labels["mem"] = vm.Spec.Template.Spec.Domain.Resources.Limits.Memory().String()

	if vmi.Status.Interfaces != nil && len(vmi.Status.Interfaces) > 0 {
		vm.ObjectMeta.Labels[ADDRESS] = vmi.Status.Interfaces[0].IP
		vm.Annotations[PASSWORDSSH] = vmi.Annotations[PASSWORDSSH]
	}
	return vm, nil
}

func (h *VMAggregationHandler) getVolume(namespace string, volumes []kubevirtv1.Volume) []kubevirtv1.VolumeStatus {
	VolumeStatus := []kubevirtv1.VolumeStatus{}
	for _, volume := range volumes {

		// 过滤掉cloudinitdisk
		if volume.PersistentVolumeClaim == nil {
			continue
		}

		pvc, err := h.pvcCache.Get(namespace, volume.PersistentVolumeClaim.ClaimName)
		if err != nil {
			logrus.Error(err)
			return VolumeStatus
		}
		VolumeStatus = append(VolumeStatus, kubevirtv1.VolumeStatus{
			Name: volume.Name,
			PersistentVolumeClaimInfo: &kubevirtv1.PersistentVolumeClaimInfo{
				AccessModes: pvc.Spec.AccessModes,
				Capacity:    pvc.Status.Capacity,
				Requests:    pvc.Spec.Resources.Requests,
			},
		})
	}
	return VolumeStatus
}
