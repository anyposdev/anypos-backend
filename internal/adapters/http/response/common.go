package response

type StandardResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

func OK(data any) StandardResponse {
	return StandardResponse{
		Success: true,
		Data:    data,
	}
}

func Fail(message string, errors any) StandardResponse {
	return StandardResponse{
		Success: false,
		Message: message,
		Errors:  errors,
	}
}
