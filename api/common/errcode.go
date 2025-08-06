package common

import (
	"school/api/internal/types"
	"school/errors"
)

// Convert2Response ...
func Convert2Response(err error) types.Response {
	resp := types.Response{Data: ""}
	switch e := err.(type) {
	case errors.Error:
		resp.Code = int(e.Code)
		resp.Msg = e.Message
	case *errors.Error:
		resp.Code = int(e.Code)
		resp.Msg = e.Message
	default:
		resp.Code = int(errors.ErrInternalServer)
		resp.Msg = err.Error()
	}
	return resp
}
