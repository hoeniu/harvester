package aggregation

import (
	"context"
	"net/http"
	"time"

	"github.com/harvester/harvester/pkg/config"
	"github.com/harvester/harvester/pkg/util"
	"k8s.io/apimachinery/pkg/labels"

	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
)

type VMDetailAggregationHandler struct {
	context            context.Context
	vmCache      ctlkubevirtv1.VirtualMachineCache
	vmICache    ctlkubevirtv1.VirtualMachineInstanceCache

	httpClient *http.Client
}

func NewVMDetailAggregationHandler(scaled *config.Scaled, option config.Options) *VMDetailAggregationHandler {
	return &VMDetailAggregationHandler{
		context:            scaled.Ctx,
		vmCache:             scaled.VirtFactory.Kubevirt().V1().VirtualMachine().Cache(),
		vmICache: scaled.VirtFactory.Kubevirt().V1().VirtualMachineInstance().Cache(),
		httpClient: &http.Client{
			Timeout: 24 * time.Hour,
		},
	}
}

func (h *VMDetailAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	vm, err := h.vmCache.List("1db494353360464aa12becb7939835b5", labels.Everything())
	if err != nil {
		util.ResponseError(rw, 400, err)
	}
    util.ResponseOKWithBody(rw, vm)
}
