type {{ $.InterfaceName }} interface {
{{- range .MethodSet}}
	{{.Name}}(context.Context, *{{.Request}}) (*{{.Reply}}, error)
{{- end}}
}

func Register{{ $.InterfaceName }}(h {{ $.InterfaceName }}) *{{$.Name}} {
	return &{{.Name}}{
		handler: h,
	}
}

type {{$.Name}} struct{
	handler {{ $.InterfaceName }}
}

{{range .Methods}}
func (s *{{$.Name}}) {{ .HandlerName }} (c *gin.Context) {
	var in {{.Request}}
	if err := c.ShouldBind(&in); err != nil {
	    response.StandardJSON(c, nil, errors.Wrapf(errcode.InvalidParams, "%s", err))
        return
	}

	{{if .HasPathParams }}
    	if err := c.ShouldBindUri(&in); err != nil {
    		response.StandardJSON(c, nil, errors.Wrapf(errcode.InvalidParams, "%s", err))
            return
    	}
    {{end}}

    if err := c.ShouldBindHeader(&in); err != nil {
        response.StandardJSON(c, nil, errors.Wrapf(errcode.InvalidParams, "%s", err))
        return
    }

	out, err := s.handler.{{.Name}}(c, &in)
	if err != nil {
		response.StandardJSON(c, nil, errors.Wrapf(errcode.InternalError, "%s", err))
		return
	}

	response.StandardJSON(c, out, nil)
}
{{end}}

func (s *{{$.Name}}) RegisterRouter(e *gin.Engine) {
{{- range .Methods}}
	e.Handle("{{.Method}}", "{{.Path}}", s.{{ .HandlerName }})
{{- end}}
}