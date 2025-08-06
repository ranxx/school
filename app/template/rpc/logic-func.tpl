{{if .hasComment}}{{.comment}}{{end}}
func (l *{{.logicName}}) {{.method}} (ctx context.Context, {{if .hasReq}}req {{.request}}{{if .stream}},stream {{.streamBody}}{{end}}{{else}}stream {{.streamBody}}{{end}}) ({{if .hasReply}}{{.response}},{{end}} error) {
	// todo: add your logic here and delete this line
	
	return {{if .hasReply}}&{{.responseType}}{},{{end}} nil
}
