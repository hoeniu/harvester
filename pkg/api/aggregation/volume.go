package aggregation

import (
	"context"
	"encoding/json"
	"github.com/gorilla/mux"
	"github.com/harvester/harvester/pkg/config"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	"github.com/harvester/harvester/pkg/util"
	ctlcorev1 "github.com/rancher/wrangler/pkg/generated/controllers/core/v1"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"net/http"
	"strconv"
	"strings"
)

type VolumeAggregationHandler struct {
	context  context.Context
	vms      ctlkubevirtv1.VirtualMachineClient
	vmis     ctlkubevirtv1.VirtualMachineInstanceClient
	vmCache  ctlkubevirtv1.VirtualMachineCache
	vmiCache ctlkubevirtv1.VirtualMachineInstanceCache
	pvcs     ctlcorev1.PersistentVolumeClaimClient
	pvcCache ctlcorev1.PersistentVolumeClaimCache
}

func NewVolumeAggregationHandler(scaled *config.Scaled, option config.Options) *VolumeAggregationHandler {

	vms := scaled.VirtFactory.Kubevirt().V1().VirtualMachine()
	vmis := scaled.VirtFactory.Kubevirt().V1().VirtualMachineInstance()

	pvcs := scaled.CoreFactory.Core().V1().PersistentVolumeClaim()

	return &VolumeAggregationHandler{
		context:  scaled.Ctx,
		vms:      vms,
		vmis:     vmis,
		vmCache:  vms.Cache(),
		vmiCache: vmis.Cache(),
		pvcs:     pvcs,
		pvcCache: pvcs.Cache(),
	}
}

func (v *VolumeAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	vars := util.EncodeVars(mux.Vars(r))
	namespace := vars["namespace"]
	name := vars["name"]
	labelSelector := r.URL.Query().Get("labelSelector")
	var limit int
	limit, _ = strconv.Atoi(vars["limit"])
	var data interface{}
	var err error
	if name == "" {
		data, err = v.list(namespace, labelSelector, limit)
	} else {
		data, err = v.get(namespace, name)
	}

	if err != nil {
		var status int
		logrus.Errorf("server http error:%v", err)
		status = http.StatusInternalServerError
		if apierrors.IsNotFound(err) {
			status = http.StatusNotFound
		}

		errResp := NewErrorResponse(err.Error(), status)
		util.ResponseErrorWithBody(rw, errResp, status)
		return
	}

	if data != nil {
		util.ResponseOKWithBody(rw, data)
		return
	}

	rw.WriteHeader(http.StatusOK)
}

func (v *VolumeAggregationHandler) get(namespace, name string) (*Pvc, error) {
	p := &Pvc{
		MetaApiKind: MetaApiKind{
			Kind:       "PersistentVolumeClaim",
			ApiVersion: "v1",
		},
	}
	pvc, err := v.pvcCache.Get(namespace, name)
	if err != nil {
		logrus.Errorf("get pvc error:%v, namespace:%s, name:%s", err, namespace, name)
		return nil, err
	}
	p.PersistentVolumeClaim = *pvc
	if !isVmVolume(pvc) {
		return p, nil
	}

	p.PersistentVolumeClaim = *(v.addVmStatusLabel(pvc))
	return p, nil
}

func (v *VolumeAggregationHandler) list(namespace, labelSelectorStr string, limit int) (*PvcList, error) {
	var selector labels.Selector
	if labelSelectorStr != "" {
		labelSelector, err := metav1.ParseToLabelSelector(labelSelectorStr)
		if err != nil {
			logrus.Errorf("error parsing label selector: %v", err)
			return nil, err
		}
		selector, err = metav1.LabelSelectorAsSelector(labelSelector)
		if err != nil {
			logrus.Errorf("error converting label selector to selector: %v", err)
			return nil, err
		}
	} else {
		selector = labels.Everything()
	}

	pvcs, err := v.pvcCache.List(namespace, selector)
	if err != nil {
		logrus.Errorf("error list pvc: %v", err)
		return nil, err
	}

	var data []*Pvc
	for _, pvc := range pvcs {
		if !isVmVolume(pvc) {
			continue
		}
		pvc = v.addVmStatusLabel(pvc)
		data = append(data, &Pvc{
			MetaApiKind: MetaApiKind{
				Kind:       "PersistentVolumeClaim",
				ApiVersion: "v1",
			},
			PersistentVolumeClaim: *pvc,
		})
	}

	if limit != 0 {
		if limit <= len(data) {
			data = data[:limit]
		}
	}

	return &PvcList{
		MetaApiKind: MetaApiKind{
			Kind:       "PersistentVolumeClaimList",
			ApiVersion: "v1",
		},
		Items: data,
	}, nil
}

func (v *VolumeAggregationHandler) addVmStatusLabel(pvc *corev1.PersistentVolumeClaim) *corev1.PersistentVolumeClaim {
	if pvc.Labels == nil {
		pvc.Labels = map[string]string{}
	}
	vmNamespace, vmName := ownerVm(pvc)
	if vmNamespace == "" || vmName == "" {
		// 未绑定vm,则一定是数据盘
		if _, ok := pvc.Labels[util.LabelDiskDataVolume]; !ok {
			pvc.Labels[util.LabelDiskDataVolume] = "true"
		}
		return pvc
	}

	vm, err := v.vmCache.Get(vmNamespace, vmName)
	if err != nil {
		logrus.Errorf("get vm error:%v, namespace:%s, name:%s", err, vmNamespace, vmName)
		return pvc
	}

	pvc.Labels[util.LabelVmStatus] = string(vm.Status.PrintableStatus)
	return pvc
}

func isVmVolume(pvc *corev1.PersistentVolumeClaim) bool {
	if *pvc.Spec.VolumeMode != corev1.PersistentVolumeBlock {
		return false
	}

	for _, v := range pvc.ManagedFields {
		if v.Manager == "harvester" {
			return true
		}
	}

	// for k := range pvc.Annotations {
	// 	if strings.Contains(k, "harvesterhci.io") {
	// 		return true
	// 	}
	// }

	for k := range pvc.Labels {
		if k == util.LabelDiskDataVolume {
			return true
		}
	}

	return false
}

func ownerVm(pvc *corev1.PersistentVolumeClaim) (string, string) {
	if pvc.Annotations != nil {
		if v, ok := pvc.Annotations["harvesterhci.io/owned-by"]; ok {
			var owners []ownerBy
			err := json.Unmarshal([]byte(v), &owners)
			if err != nil {
				logrus.Errorf("failed to unmarshal data: %s, error:%v", v, err)
				return "", ""
			}
			for _, owner := range owners {
				if owner.Schema == "kubevirt.io.virtualmachine" && len(owner.Refs) != 0 {
					s := strings.SplitN(owner.Refs[0], "/", 2)
					if len(s) == 2 {
						return s[0], s[1]
					}
				}
			}
		}
	}
	return "", ""
}

type ownerBy struct {
	Schema string   `json:"schema"`
	Refs   []string `json:"refs"`
}
