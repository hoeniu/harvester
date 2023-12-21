package aggregation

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
