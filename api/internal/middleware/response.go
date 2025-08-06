package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"school/api/common"
	"school/api/internal/types"
)

var encode = json.Marshal
var contentType = "application/json; charset=utf-8"

// EncodeHTTPGenericResponse ....
func EncodeHTTPGenericResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	if response == nil {
		return responseToServer(ctx, types.Response{Msg: "success"}, w)
	}
	return responseToServer(ctx, types.Response{Msg: "success", Data: response}, w)
}

// ServerErrorEncoder ...
func ServerErrorEncoder(ctx context.Context, w http.ResponseWriter, err error) {
	resp := common.Convert2Response(err)
	_ = responseToServer(ctx, resp, w)
}

func responseToServer(_ context.Context, resp types.Response, w http.ResponseWriter) error {
	data, err := []byte{}, (error)(nil)
	switch resp.Data.(type) {
	case []byte:
		data = resp.Data.([]byte)
	default:
		data, err = encode(resp)
		w.Header().Set("Content-Type", contentType)
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(data)
	return err
}
