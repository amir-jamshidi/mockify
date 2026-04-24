package template

type Context struct {
	Params  map[string]string
	Query   map[string]string
	Body    map[string]interface{}
	Headers map[string]string
}

func Resolve(data interface{}, ctx *Context) interface{} {

	return nil

}

func resolveString(s string, ctx *Context) string {
	return ""
}

func resolvePlaceholder(placeholder string, ctx *Context) string {
	return ""
}
