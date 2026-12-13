package main

type forbiddenError struct {
	resource string
}

func (err *forbiddenError) Error() string {
	return err.resource + " forbidden"
}

type malformedRequest struct {
	msg string
}

func (err *malformedRequest) Error() string {
	return err.msg
}

type unauthorizedError struct {
	field  string
	reason string
}

func (err *unauthorizedError) Error() string {
	return err.field + " " + err.reason
}

var (
	errTokenMissing       = &unauthorizedError{field: "token", reason: "is missing"}
	errTokenInvalid       = &unauthorizedError{field: "token", reason: "is invalid"}
	errInvalidCredentials = &unauthorizedError{field: "credentials", reason: "invalid"}
)
