package apierrors

import "errors"

type JsonErrorType int

const (
	SyntaxJsonError JsonErrorType = iota + 1
	RequiredJsonError
	FormatValueJsonError
	EnumValueJsonError
)

type JsonError struct {
	t     JsonErrorType
	inner error
}

func (e *JsonError) Type() JsonErrorType {
	return e.t
}

func (e *JsonError) Error() string {
	return e.inner.Error()
}

func WrapJSONError(t JsonErrorType, err error) error {
	if err == nil {
		return nil
	}
	return &JsonError{t: t, inner: err}
}

func IsJSONError(err error, t JsonErrorType) bool {
	e, ok := errors.AsType[*JsonError](err)
	return ok && e != nil && e.t == t
}

func WrapSyntaxJsonError(err error) *JsonError {
	return &JsonError{inner: err, t: SyntaxJsonError}
}
func WrapRequiredJsonError(err error) *JsonError {
	return &JsonError{inner: err, t: RequiredJsonError}
}
func WrapFormatValueJsonError(err error) *JsonError {
	return &JsonError{inner: err, t: FormatValueJsonError}
}

func WrapEnumValueJsonError(err error) *JsonError {
	return &JsonError{inner: err, t: EnumValueJsonError}
}

func IsSyntaxJsonError(err error) bool {
	if e, ok := IsJsonError(err); ok {
		return e.t == SyntaxJsonError
	}
	return false
}

func IsRequiredJsonError(err error) bool {
	if e, ok := IsJsonError(err); ok {
		return e.t == RequiredJsonError
	}
	return false
}

func IsFormatValueJsonError(err error) bool {
	if e, ok := IsJsonError(err); ok {
		return e.t == FormatValueJsonError
	}
	return false
}

func IsEnumValueJsonError(err error) bool {
	if e, ok := IsJsonError(err); ok {
		return e.t == EnumValueJsonError
	}
	return false
}

func IsJsonError(err error) (*JsonError, bool) {
	e, ok := err.(*JsonError)
	if ok {
		return e, ok
	} else {
		return nil, ok
	}
}
