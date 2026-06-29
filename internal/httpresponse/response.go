package httpresponse

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

func Success(message string, data any) Response {
	return Response{Success: true, Message: message, Data: data}
}

func Error(message string, errors any) Response {
	return Response{Success: false, Message: message, Errors: errors}
}
