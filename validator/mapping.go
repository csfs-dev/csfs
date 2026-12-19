package validator

import (
	"reflect"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var messagePrinter = message.NewPrinter(language.English)

// transparentKinds are *jsonschema.ValidationError wrapper nodes with no
// ajv keyword of their own: the compiled-schema-failed wrapper, a plain
// oneOf/anyOf branch group, and a $ref/$dynamicRef traversal marker. They
// are never emitted as their own Error, only recursed through.
var transparentKinds = map[reflect.Type]bool{
	reflect.TypeOf(&kind.Schema{}):    true,
	reflect.TypeOf(&kind.Group{}):     true,
	reflect.TypeOf(&kind.Reference{}): true,
}

// ajvKeyword maps this library's concrete ErrorKind types to ajv's
// vocabulary keyword names (see design.md's "ajv-parity mapping layer").
var ajvKeyword = map[reflect.Type]string{
	reflect.TypeOf(&kind.Not{}):                  "not",
	reflect.TypeOf(&kind.AllOf{}):                "allOf",
	reflect.TypeOf(&kind.AnyOf{}):                "anyOf",
	reflect.TypeOf(&kind.OneOf{}):                "oneOf",
	reflect.TypeOf(&kind.FalseSchema{}):          "false schema",
	reflect.TypeOf(&kind.Type{}):                 "type",
	reflect.TypeOf(&kind.Enum{}):                 "enum",
	reflect.TypeOf(&kind.Const{}):                "const",
	reflect.TypeOf(&kind.Format{}):               "format",
	reflect.TypeOf(&kind.MinProperties{}):        "minProperties",
	reflect.TypeOf(&kind.MaxProperties{}):        "maxProperties",
	reflect.TypeOf(&kind.MinItems{}):             "minItems",
	reflect.TypeOf(&kind.MaxItems{}):             "maxItems",
	reflect.TypeOf(&kind.AdditionalItems{}):      "additionalItems",
	reflect.TypeOf(&kind.Required{}):             "required",
	reflect.TypeOf(&kind.Dependency{}):           "dependencies",
	reflect.TypeOf(&kind.DependentRequired{}):    "dependentRequired",
	reflect.TypeOf(&kind.AdditionalProperties{}): "additionalProperties",
	reflect.TypeOf(&kind.PropertyNames{}):        "propertyNames",
	reflect.TypeOf(&kind.UniqueItems{}):          "uniqueItems",
	reflect.TypeOf(&kind.Contains{}):             "contains",
	reflect.TypeOf(&kind.MinContains{}):          "minContains",
	reflect.TypeOf(&kind.MaxContains{}):          "maxContains",
	reflect.TypeOf(&kind.MinLength{}):            "minLength",
	reflect.TypeOf(&kind.MaxLength{}):            "maxLength",
	reflect.TypeOf(&kind.Pattern{}):              "pattern",
	reflect.TypeOf(&kind.ContentEncoding{}):      "contentEncoding",
	reflect.TypeOf(&kind.ContentMediaType{}):     "contentMediaType",
	reflect.TypeOf(&kind.ContentSchema{}):        "contentSchema",
	reflect.TypeOf(&kind.Minimum{}):              "minimum",
	reflect.TypeOf(&kind.Maximum{}):              "maximum",
	reflect.TypeOf(&kind.ExclusiveMinimum{}):     "exclusiveMinimum",
	reflect.TypeOf(&kind.ExclusiveMaximum{}):     "exclusiveMaximum",
	reflect.TypeOf(&kind.MultipleOf{}):           "multipleOf",
}

// flattenValidationError walks a *jsonschema.ValidationError tree and
// emits one Error per non-transparent node, in ajv's keyword vocabulary
// and schemaPath/instancePath conventions, so it can be matched against
// conformance/invalid/expectations.json without translation. ref is the
// schemaRef the failing schema was compiled from (e.g. "agent", "root"),
// used to compute each node's SchemaPath relative to that compiled
// schema, mirroring ajv's "relative to the schema passed to validate()"
// convention. lines maps an ajv-style instance path to a source line
// number (nil for JSON documents, which carry no line tracking).
func flattenValidationError(file, ref string, lines map[string]int, ve *jsonschema.ValidationError) Errors {
	var out Errors
	walkValidationError(file, ref, lines, ve, &out)
	return out
}

func walkValidationError(file, ref string, lines map[string]int, ve *jsonschema.ValidationError, out *Errors) {
	t := reflect.TypeOf(ve.ErrorKind)
	if !transparentKinds[t] {
		keyword, ok := ajvKeyword[t]
		if !ok {
			keyword = fallbackKeyword(t)
		}
		instPath := ajvInstancePath(ve.InstanceLocation)
		*out = append(*out, Error{
			File:         file,
			Line:         lines[instPath],
			InstancePath: instPath,
			SchemaPath:   ajvSchemaPath(ref, ve.SchemaURL, keyword),
			Keyword:      keyword,
			Message:      ve.ErrorKind.LocalizedString(messagePrinter),
		})
	}
	for _, cause := range ve.Causes {
		walkValidationError(file, ref, lines, cause, out)
	}
}

// fallbackKeyword covers any future jsonschema/v6 kind type with no entry
// in ajvKeyword: derive a best-effort name from the Go type rather than
// drop the error silently.
func fallbackKeyword(t reflect.Type) string {
	name := t.Elem().Name()
	if name == "" {
		return "unknown"
	}
	return strings.ToLower(name[:1]) + name[1:]
}

// ajvInstancePath renders a *jsonschema.ValidationError's InstanceLocation
// (a sequence of object keys and array indexes, as strings) in ajv's
// instancePath form: "" for the document root, otherwise "/" plus every
// segment joined by "/".
func ajvInstancePath(loc []string) string {
	if len(loc) == 0 {
		return ""
	}
	return "/" + strings.Join(loc, "/")
}

// ajvSchemaPath renders a *jsonschema.ValidationError node's absolute
// SchemaURL relative to the compiled schema named by ref, the way ajv
// reports schemaPath relative to the schema object passed to validate():
// when the node's fragment is still inside that compiled schema's own
// $defs entry, the entry's own prefix is stripped; when the node was
// reached via $ref into a distinct, separately-addressable $defs entry
// (e.g. "notEnd", "stageName"), the absolute form is kept as-is. Either
// way, the final segment is the ajv keyword name, matching ajv's
// convention of always ending schemaPath with the keyword.
func ajvSchemaPath(ref, schemaURL, keyword string) string {
	frag := schemaFragment(schemaURL)
	prefix := defsPrefix(ref)
	rel := frag
	if prefix != "" && (frag == prefix || strings.HasPrefix(frag, prefix+"/")) {
		rel = strings.TrimPrefix(frag, prefix)
	}
	return "#" + rel + "/" + keyword
}

func schemaFragment(schemaURL string) string {
	if i := strings.IndexByte(schemaURL, '#'); i >= 0 {
		return schemaURL[i+1:]
	}
	return schemaURL
}

func defsPrefix(ref string) string {
	if ref == "root" || ref == "evidence" {
		return ""
	}
	return "/$defs/" + ref
}
