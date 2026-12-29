// Package docs embeds the OpenAPI document. It is maintained by hand (the framework has no
// OpenAPI generator): update openapi.yaml whenever a route changes.
package docs

import _ "embed"

//go:embed openapi.yaml
var Spec []byte
