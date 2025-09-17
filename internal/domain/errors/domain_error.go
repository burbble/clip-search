package errors

import (
	"fmt"
)

type DomainError struct {
	Status int         `json:"status"`
	Code   string      `json:"code"`
	Detail string      `json:"detail"`
	Meta   interface{} `json:"meta,omitempty"`
}

func (e *DomainError) Error() string {
	if e.Meta != nil {
		return fmt.Sprintf("%d %s: %s (meta: %v)", e.Status, e.Code, e.Detail, e.Meta)
	}
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Detail)
}

func NewError(status int, code string, detail string) *DomainError {
	return &DomainError{
		Status: status,
		Code:   code,
		Detail: detail,
	}
}

func NewErrorWithMeta(status int, code string, detail string, meta interface{}) *DomainError {
	return &DomainError{
		Status: status,
		Code:   code,
		Detail: detail,
		Meta:   meta,
	}
}
