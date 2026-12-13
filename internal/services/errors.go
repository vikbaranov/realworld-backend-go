package services

// AlreadyExistsError reports a unique value that is taken; Field names the request field.
type AlreadyExistsError struct {
	Field string
}

func (err *AlreadyExistsError) Error() string {
	return err.Field + " has already been taken"
}

// InvalidArgumentError reports a rejected request field with a RealWorld-style reason.
type InvalidArgumentError struct {
	Field  string
	Reason string
}

func (err *InvalidArgumentError) Error() string {
	return err.Field + " " + err.Reason
}

// NotFoundError reports a missing resource such as "article" or "profile".
type NotFoundError struct {
	Resource string
}

func (err *NotFoundError) Error() string {
	return err.Resource + " not found"
}

func blank(field string) error {
	return &InvalidArgumentError{Field: field, Reason: "can't be blank"}
}
