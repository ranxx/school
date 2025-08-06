package user

import (
	"net/http"

	"school/api/internal/logic/user"
	"school/api/internal/svc"
	"school/api/internal/types"

	"school/api/internal/middleware"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RegisterReq
		if err := httpx.Parse(r, &req); err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
			return
		}

		l := user.NewRegisterLogic(r.Context(), svcCtx)
		err := l.Register(r.Context(), &req)
		if err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
		} else {
			middleware.EncodeHTTPGenericResponse(r.Context(), w, nil)
		}
	}
}
