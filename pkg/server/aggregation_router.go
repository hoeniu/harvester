package server

import (
	"github.com/gorilla/mux"
	"github.com/harvester/harvester/pkg/api/aggregation"
)

func RegisterAggregationRouter(r *Router, m *mux.Router) {
	// 自定义虚拟机列表页和详情页接口
	vmAggregation := aggregation.NewVMListAggregationHandler(r.scaled, r.options)
	m.Path("/v1/harvester/virtualmachines/{namespace}/{name}").Handler(vmAggregation)
	m.Path("/v1/harvester/virtualmachines/{namespace}").Handler(vmAggregation)

	// 磁盘列表、详情
	volumeAggregation := aggregation.NewVolumeAggregationHandler(r.scaled, r.options)
	m.Path("/v1/harvester/volume/{namespace}/{name}").Handler(volumeAggregation)
	m.Path("/v1/harvester/volume/{namespace}").Handler(volumeAggregation)

	// 镜像列表、详情
	imageAggregation := aggregation.NewImageAggregationHandler(r.scaled, r.options)
	m.Path("/v1/harvester/image/{namespace}/{name}").Handler(imageAggregation)
	m.Path("/v1/harvester/image/{namespace}").Handler(imageAggregation)

	// vm secret
	vmSecretAggregation := aggregation.NewVmSecretAggregationHandler(r.scaled, r.options)
	m.Path("/v1/harvester/vmsecret/{namespace}").Handler(vmSecretAggregation)
}
