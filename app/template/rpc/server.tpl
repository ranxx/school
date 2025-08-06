{{.head}}

package server

import (
	{{if .notStream}}"context"{{end}}

	{{.imports}}

	"school/pkg/token"
)

type {{.server}}Server struct {
	svcCtx *svc.ServiceContext
	{{.unimplementedServer}}
}

func New{{.server}}Server(svcCtx *svc.ServiceContext) *{{.server}}Server {
	return &{{.server}}Server{
		svcCtx: svcCtx,
	}
}

func (s* {{.server}}Server) GetJwt() string {
	return s.svcCtx.Config.Jwt.AccessSecret
}

func (s* {{.server}}Server) WithContext(ctx context.Context) context.Context {
	return token.ParseRpcCtx(s.svcCtx.Config.Jwt.AccessSecret, ctx)
}

{{.funcs}}
