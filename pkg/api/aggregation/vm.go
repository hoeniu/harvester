package aggregation

import (
	"context"
	"net/http"
	"time"

	"github.com/harvester/harvester/pkg/config"
	"github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
)

type VMDetailAggregationHandler struct {
	context            context.Context
	supportBundles     v1beta1.SupportBundleClient
	supportBundleCache v1beta1.SupportBundleCache

	httpClient *http.Client
}

func NewVMDetailAggregationHandler(scaled *config.Scaled, option config.Options) *VMDetailAggregationHandler {
	return &VMDetailAggregationHandler{
		context:            scaled.Ctx,
		supportBundles:     scaled.HarvesterFactory.Harvesterhci().V1beta1().SupportBundle(),
		supportBundleCache: scaled.HarvesterFactory.Harvesterhci().V1beta1().SupportBundle().Cache(),
		httpClient: &http.Client{
			Timeout: 24 * time.Hour,
		},
	}
}

func (h *VMDetailAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	rw.Write([]byte("VMDetailAggregationHandler"))
}
