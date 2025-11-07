package aggregation

import (
	"github.com/gorilla/mux"
	"github.com/harvester/harvester/pkg/apis/harvesterhci.io/v1beta1"
	"github.com/harvester/harvester/pkg/util"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"

	"k8s.io/apimachinery/pkg/labels"
	"net/http"
	"strconv"
)

type ErrorResponse struct {
	Type  string `json:"type"`
	Links interface {
	} `json:"links"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func NewErrorResponse(msg string, status int) *ErrorResponse {
	return &ErrorResponse{
		Type:    "error",
		Links:   nil,
		Code:    "",
		Message: msg,
		Status:  status,
	}
}

type MetaApiKind struct {
	Kind       string `json:"kind"`
	ApiVersion string `json:"apiVersion"`
}

type Pvc struct {
	MetaApiKind
	corev1.PersistentVolumeClaim
}

type PvcList struct {
	MetaApiKind
	Items []*Pvc `json:"items"`
}

type VmImage struct {
	MetaApiKind
	v1beta1.VirtualMachineImage
}

type VmImageList struct {
	MetaApiKind
	Items []*VmImage `json:"items"`
}

type Vm struct {
	MetaApiKind
	kubevirtv1.VirtualMachine
}

type VmList struct {
	MetaApiKind
	Items []*Vm `json:"items"`
}

type VmInfo struct {
	MetaApiKind
	kubevirtv1.VirtualMachine
	Interface    []kubevirtv1.VirtualMachineInstanceNetworkInterface `json:"interface"`
	VolumeStatus []kubevirtv1.VolumeStatus                           `json:"volumeStatus"`
}

type retrieveHandler interface {
	List(namespace, labelSelector string, limit int) (interface{}, error)
	Get(namespace, name string) (interface{}, error)
}

func retrieveServeHttp(rw http.ResponseWriter, r *http.Request, h retrieveHandler) {

	if !(r.Method == http.MethodGet || r.Method == "") {
		rw.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	vars := util.EncodeVars(mux.Vars(r))
	namespace := vars["namespace"]
	name := vars["name"]

	if namespace == "" {
		namespace = "default"
	}

	labelSelector := r.URL.Query().Get("labelSelector")
	var limit int
	limit, _ = strconv.Atoi(vars["limit"])
	var data interface{}
	var err error

	if name == "" {
		data, err = h.List(namespace, labelSelector, limit)
	} else {
		data, err = h.Get(namespace, name)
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

func labelSelectorStringToSelector(labelSelectorStr string) (labels.Selector, error) {
	var selector labels.Selector
	selector = labels.Everything()
	if labelSelectorStr != "" {
		labelSelector, err := metav1.ParseToLabelSelector(labelSelectorStr)
		if err != nil {
			logrus.Errorf("error parsing label selector: %v", err)
			return selector, err
		}
		selector, err = metav1.LabelSelectorAsSelector(labelSelector)
		if err != nil {
			logrus.Errorf("error converting label selector to selector: %v", err)
			return selector, err
		}
	}

	return selector, nil
}

type VmSecret struct {
	Metadata metav1.ObjectMeta `json:"metadata"`
	Password string            `json:"password"`
	Ssh      string            `json:"ssh"`
}
