package errs

import "fmt"


type AppError struct {
	StatusCode int
	Message string
	Code string
	Err error
}


func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v",e.Code,e.Message,e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code,message string,statusCode int,err error) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message: message,
		Code: code,
		Err: err,
	}
}

func NotFound(message string, err error) *AppError {
    return New("ERR_NOT_FOUND", message, 404, err)
}

func BadRequest(message string, err error) *AppError {
    return New("ERR_BAD_REQUEST", message, 400, err)
}

func Unauthorized(message string, err error) *AppError {
    return New("ERR_UNAUTHORIZED", message, 401, err)
}

func Forbidden(message string, err error) *AppError {
    return New("ERR_FORBIDDEN", message, 403, err)
}

func Internal(message string, err error) *AppError {
    return New("ERR_INTERNAL", message, 500, err)
}

func UnUnprocessable(message string, err error) *AppError {
    return New("ERR_Unprocessable_Entity", message, 422, err)
}

func Conflict( message string, err error) *AppError {
	return New("ERR_CONFLICT",message,409,err)
}
