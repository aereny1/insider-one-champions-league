package errors

type GenericError struct {
	Message   string
	Status    int
	BaseError error
}

func (e GenericError) Error() string {
	return e.Message
}

func NewGenericError(message string, status int, baseError error) GenericError {
	return GenericError{
		Message:   message,
		Status:    status,
		BaseError: baseError,
	}
}

var (
	NotFoundError            = NewGenericError("Resource not found", 404, nil)
	UnprocessableEntityError = NewGenericError("Unprocessable entity", 422, nil)
)
