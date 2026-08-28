//go:build ignore

package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"text/template"
)

type GenConfig struct {
	Name          string
	Type          string
	Key           string
	NilReturn     string
	TestVal       string
	ClientMember  string
	keepNilReturn bool
}

func (c *GenConfig) setTestMembers(testMembers ...string) error {
	if len(testMembers) > 0 {
		c.ClientMember = testMembers[0]
	}

	// If adding other members to test, change this
	if len(testMembers) > 1 {
		return fmt.Errorf("GenConfig only supports one testMember (ConfigMember). Got %d", len(testMembers))
	}

	return nil

}

func NewGenConfig(name, typ, key, nilReturn, testVal string, testMembers ...string) GenConfig {
	c := &GenConfig{
		Name:          name,
		Type:          typ,
		Key:           key,
		NilReturn:     nilReturn,
		TestVal:       testVal,
		keepNilReturn: false,
	}
	c.setTestMembers(testMembers...)
	return *c

}

func (c *GenConfig) KeepNilReturn(keep bool) {
	c.keepNilReturn = keep
}

func (c GenConfig) ReturnNilBeforeCast() bool {
	return !c.keepNilReturn
}

const gettersSettersTmpl = `package poyekhali_context

// Code generated automatically; DO NOT EDIT.
{{$confs := .}}
{{$c2 := .}}
import (
	"context"
	"errors"
	"github.com/atburke/krpc-go/spacecenter"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

const (	{{ range $confs}}
	{{.Key}}Ctx    ContextKey = "{{ .Name }}"{{ end}}
)
{{range $confs}}
func With{{.Name}}(parent context.Context, value {{.Type}}) Context {
	{{ MakeChecks . }}
	return WithValue(parent, {{.Key}}Ctx, value)
}
func (ctx Context) With{{.Name}}(value {{.Type}}) Context {
	{{ MakeChecks . }}
	return WithValue(ctx, {{.Key}}Ctx, value)
}

func Get{{.Name}}(ctx context.Context) {{ .Type }} {
	raw := ctx.Value({{.Key}}Ctx)
	if raw == nil {
		{{ if .ReturnNilBeforeCast }} return {{ else }} raw = {{ end }}{{.NilReturn}}
	}
	{{ .Name | lower }}, ok := raw.({{.Type}})
	if ! ok{{ if not .ReturnNilBeforeCast }} && raw != nil{{ end }} {
		logger.Log("failed to convert {{ .Name | lower }} context to {{.Type}}: %v (%T)", raw, raw)
	}
	return {{ .Name | lower }}
}

func (ctx Context) {{ .Key }}() {{ .Type }} {
	return Get{{.Name}}(ctx)
}

{{end}}
`

const gettersSettersTestTmpl = `package context_test
import (
	"testing"

	pContext "github.com/pretty-weed/poyekhali/context"
)


{{range $confs}}

func TestRun(t *testing.T) {
	main.Cli()
}

func TestWith{{.Name}}(t *testing.T) {
	ctx := pContext.NewContext()
	return WithValue(parent, {{.Key}}Ctx, value)
}
func TestGet{{.Name}}(t *testing.T) {
	raw := ctx.Value({{.Key}}Ctx)
	if raw == nil {
		return {{.NilReturn}}
	}
	{{ .Name | lower }}, ok := raw.({{.Type}})
	if ! ok {
		logger.Log("failed to convert {{ .Name | lower }} context to {{.Type}}: %v (%T)", raw, raw)
	}
	return {{ .Name | lower }}
}

func TestGetMethod{{ .Name }}(t *testing.T) {
	return Get{{.Name}}(ctx)
}

{{end}}
`

const checkClientTmpl = `if value != nil && value.{{ .ClientMember }} == nil {
	util.FlushAndPanic(errors.New("{{ .Type }} client({{ .ClientMember }}) cannot be nil!"))
}
`

func (c GenConfig) MakeCheckClient() string {
	if c.ClientMember == "" {
		return ""
	}
	var buf bytes.Buffer

	t := template.Must(template.New("MakeCheckClient").Parse(checkClientTmpl))
	err := t.Execute(&buf, c)
	if err != nil {
		panic(fmt.Errorf("Error executing check client template: %w", err))
	}
	return buf.String()
}

func MakeChecks(c GenConfig) string {
	checks := make([]string, 0)
	for _, check := range []string{c.MakeCheckClient()} {
		if check != "" {
			checks = append(checks, check)
		}
	}
	return strings.Join(checks, "\n\n")

}

func main() {
	confs := make(map[string]GenConfig)

	confs["Install"] = NewGenConfig("Install", "string", "Install", "\"\"", "\"Sandbox\"")
	confs["Save"] = NewGenConfig("Save", "pTypes.KSPSave", "Save", "pTypes.KSPSave{}", "pTypes.KSPSave{\"sandbox\", []string{\"SSPPHH\",\"VVAABB\"}}")
	confs["GameRoot"] = NewGenConfig("GameRoot", "string", "GameRoot", "\"\"", "\"/home/foo/.steam/ksp\"")
	vConf := NewGenConfig(
		"Vehicle", "pTypes.VehicleIface", "Vehicle", "nil", "pTypes.VehicleIface(&ksp.Vehicle{})")
	vConf.KeepNilReturn(true)
	confs["Vehicle"] = vConf
	confs["Vessel"] = NewGenConfig(
		"Vessel", "*spacecenter.Vessel", "Vessel", "nil", "&spacecenter.Vessel{nil}",
	)
	scConf := NewGenConfig(
		"SpaceCenter", "pTypes.SpaceCenterInterface", "SpaceCenter",
		"&pTypes.SpaceCenterWrapper{SpaceCenter: nil}", "pTypes.SpaceCenterInterface(&spacecenter.SpaceCenter{})", "Client()",
	)
	scConf.KeepNilReturn(true)
	confs["SpaceCenter"] = scConf

	f, _ := os.Create("getters_setters.go")
	defer f.Close()
	var funcMap = template.FuncMap{
		"lower":      strings.ToLower,
		"MakeChecks": MakeChecks,
	}
	t := template.Must(template.New("gettersSetters").Funcs(funcMap).Parse(gettersSettersTmpl))
	t.Execute(f, confs)
}
