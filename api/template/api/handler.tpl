package {{.PkgName}}

import (
	"net/http"

	{{.ImportPackages}}

	"school/api/internal/middleware"

	{{if .HasRequest}}"github.com/zeromicro/go-zero/rest/httpx"{{end}}
)

{{if .HasDoc}}{{.Doc}}{{end}}
func {{.HandlerName}}(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		{{if .HasRequest}}var req types.{{.RequestType}}
		if err := httpx.Parse(r, &req); err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
			return
		}

		{{end}}l := {{.LogicName}}.New{{.LogicType}}(r.Context(), svcCtx)
		{{if .HasResp}}resp, {{end}}err := l.{{.Call}}(r.Context(), {{if .HasRequest}}&req{{end}})
		if err != nil {
			middleware.ServerErrorEncoder(r.Context(), w, err)
		} else {
			{{if .HasResp}}middleware.EncodeHTTPGenericResponse(r.Context(), w, resp){{else}}middleware.EncodeHTTPGenericResponse(r.Context(), w, nil){{end}}
		}
	}
}
