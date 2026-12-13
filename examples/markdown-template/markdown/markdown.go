//go:build dbtpl

package markdown

import (
	"context"
	"text/template"

	xo "github.com/xo/dbtpl/types"
)

// Init registers the template.
func Init(ctx context.Context, f func(xo.TemplateType)) error {
	f(xo.TemplateType{
		Modes: []string{"schema"},
		Funcs: func(ctx context.Context, _ string) (template.FuncMap, error) {
			return template.FuncMap{}, nil
		},
		Process: func(ctx context.Context, _ string, set *xo.Set, emit func(xo.Template)) error {
			for _, schema := range set.Schemas {
				emit(xo.Template{
					Partial:  "schema",
					Dest:     "schema.md",
					SortName: schema.Name,
					Data:     schema,
				})
			}
			return nil
		},
	})
	return nil
}
