{{ define "schema" -}}
{{ $s := .Data -}}
# Schema {{ $s.Name }}
{{ range $s.Tables }}
## {{ .Name }}

| Column | Type | Null |
| --- | --- | --- |
{{ range .Columns -}}
| {{ .Name }} | {{ .Type.Type }} | {{ if .Type.Nullable }}yes{{ else }}no{{ end }} |
{{ end -}}
{{ end -}}
{{ end }}
