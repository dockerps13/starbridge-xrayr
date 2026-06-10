package mydispatcher

import (
	"context"

	"github.com/xtls/xray-core/common/errors"
)

type xrayError struct {
	err *errors.Error
}

func newError(values ...interface{}) *xrayError {
	return &xrayError{err: errors.New(values...)}
}

func (e *xrayError) Error() string {
	return e.err.Error()
}

func (e *xrayError) Unwrap() error {
	return e.err.Unwrap()
}

func (e *xrayError) Base(err error) *xrayError {
	e.err.Base(err)
	return e
}

func (e *xrayError) AtDebug() *xrayError {
	e.err.AtDebug()
	return e
}

func (e *xrayError) AtInfo() *xrayError {
	e.err.AtInfo()
	return e
}

func (e *xrayError) AtWarning() *xrayError {
	e.err.AtWarning()
	return e
}

func (e *xrayError) AtError() *xrayError {
	e.err.AtError()
	return e
}

func (e *xrayError) WriteToLog(...errors.ExportOption) {
	errors.LogInfo(context.Background(), e.err)
}
