package aggregation

import (
	corev1 "k8s.io/api/core/v1"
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

type Pvc struct {
	Kind       string `json:"kind"`
	ApiVersion string `json:"apiVersion"`
	corev1.PersistentVolumeClaim
}

type PvcList struct {
	Kind       string `json:"kind"`
	ApiVersion string `json:"apiVersion"`
	Items      []*Pvc `json:"items"`
}
