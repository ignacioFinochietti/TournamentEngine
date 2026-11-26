// Package api embeds the OpenAPI 3.1 contract for serving over HTTP and client generation.
package api

import _ "embed"

// OpenAPISpec holds the embedded YAML bytes of api/openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
