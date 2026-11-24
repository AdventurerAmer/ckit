package errs

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

var (
	NotFound        = errors.New("not found")
	Conflict        = errors.New("conflict")
	Unauthenticated = errors.New("unauthenticated")
)

type Validation struct {
	Fields map[string]string
}

func NewValidation() *Validation {
	return &Validation{
		Fields: make(map[string]string),
	}
}

func (v *Validation) Add(field, message string) {
	if v.Fields == nil {
		v.Fields = make(map[string]string)
	}
	v.Fields[field] = message
}

func (v *Validation) Err() error {
	if len(v.Fields) == 0 {
		return nil
	}
	return v
}

func (v *Validation) Error() string {
	fields := slices.Sorted(maps.Keys(v.Fields))
	return "validation error: " + strings.Join(fields, ", ")
}

type Rule struct {
	Code    string
	Message string
}

func NewRule(code, message string) *Rule {
	return &Rule{Code: code, Message: message}
}

func (r *Rule) Error() string {
	return r.Message
}

func GetCode(err error) string {
	var (
		validation *Validation
		rule       *Rule
	)
	switch {
	case errors.As(err, &validation):
		return "invalid_input"
	case errors.As(err, &rule):
		return rule.Code
	case errors.Is(err, NotFound):
		return "not_found"
	case errors.Is(err, Conflict):
		return "conflict"
	case errors.Is(err, Unauthenticated):
		return "unauthenticated"
	default:
		return "internal"
	}
}
