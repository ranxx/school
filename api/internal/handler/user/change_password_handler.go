package user

import (
	"net/http"

	"school/api/internal/logic/user"
	"school/api/internal/svc"
	"school/api/internal/types"

	"school/api/internal/middleware"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ChangePasswordHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ChangePasswordReq
		if err := httpx.Parse(r, &req); err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
			return
		}

		l := user.NewChangePasswordLogic(r.Context(), svcCtx)
		err := l.ChangePassword(r.Context(), &req)
		if err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
		} else {
			middleware.EncodeHTTPGenericResponse(r.Context(), w, nil)
		}
	}
}
