package errors

type CodeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *CodeError) Error() string {
	return e.Message
}

func New(code, message string) *CodeError {
	return &CodeError{Code: code, Message: message}
}
