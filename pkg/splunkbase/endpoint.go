// Package splunkbase is a client for the Splunkbase v2 REST API.
//
// Every documented endpoint is described by an Endpoint in the catalogue
// returned by Endpoints; Client.Call sends a request for any of them.
// See https://dev.splunk.com/enterprise/reference/splunkbase/api/
package splunkbase

import (
	"regexp"
	"slices"
)

// ParamType is the type of a query parameter or body field.
type ParamType int

const (
	String  ParamType = iota // string
	Int                      // int
	Bool                     // bool
	Strings                  // []string
	Ints                     // []int
	File                     // string: path of a local file to upload
	JSON                     // json.RawMessage: an arbitrary JSON value
)

// Encoding is how an endpoint expects its request body.
type Encoding int

const (
	NoBody Encoding = iota
	JSONBody
	Multipart
)

// Param describes a query parameter or body field of an endpoint.
type Param struct {
	Name     string // name on the wire
	Type     ParamType
	Required bool
	Enum     []string // accepted values, when the API documents them
	Help     string
}

// Endpoint describes one operation of the Splunkbase API.
type Endpoint struct {
	Group string // resource the operation belongs to; nested groups are space separated
	Name  string // operation name, unique within its group

	Method string
	Path   string // below /api/v2; "{name}" marks a path parameter
	Auth   bool   // documented as requiring authentication

	Summary     string
	Description string // longer text, when it says more than Summary

	Query    []Param
	Body     []Param
	Encoding Encoding
}

var pathParam = regexp.MustCompile(`\{(\w+)\}`)

// PathParams returns the names of the path parameters, in URL order.
func (e Endpoint) PathParams() []string {
	var names []string
	for _, m := range pathParam.FindAllStringSubmatch(e.Path, -1) {
		names = append(names, m[1])
	}
	return names
}

// Endpoints returns the catalogue of every documented endpoint.
func Endpoints() []Endpoint {
	return slices.Concat(
		appEndpoints,
		releaseEndpoints,
		metadataEndpoints,
		referenceEndpoints,
		agreementEndpoints,
		accessEndpoints,
	)
}

// Lookup returns the endpoint with the given group and name.
func Lookup(group, name string) (Endpoint, bool) {
	for _, e := range Endpoints() {
		if e.Group == group && e.Name == name {
			return e, true
		}
	}
	return Endpoint{}, false
}
