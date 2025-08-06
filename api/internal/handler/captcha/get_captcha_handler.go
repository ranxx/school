package captcha

import (
	"net/http"

	"school/api/internal/logic/captcha"
	"school/api/internal/svc"

	"school/api/internal/middleware"
)

func GetCaptchaHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := captcha.NewGetCaptchaLogic(r.Context(), svcCtx)
		resp, err := l.GetCaptcha(r.Context())
		if err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
		} else {
			middleware.EncodeHTTPGenericResponse(r.Context(), w, resp)
		}
	}
}
