package controllers

import (
	"net/http"

	"go.laravel.com/web"

	"app/docs"
	"app/services"
)

const swaggerUI = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Role-Based Auth API</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script src="/api/docs/init.js"></script>
</body>
</html>`

const swaggerInit = `window.ui = SwaggerUIBundle({
  url: '/api/docs/openapi.yaml',
  dom_id: '#swagger-ui',
  persistAuthorization: false,
  tryItOutEnabled: true
});`

// DocsController serves Swagger UI. Disabled unless DOCS_ENABLED=true, so production exposes
// nothing by default.
type DocsController struct{}

func (DocsController) UI(r *web.Request) *web.Response {
	return serve(r, "text/html; charset=utf-8", []byte(swaggerUI))
}

func (DocsController) Init(r *web.Request) *web.Response {
	return serve(r, "text/javascript; charset=utf-8", []byte(swaggerInit))
}

func (DocsController) Spec(r *web.Request) *web.Response {
	return serve(r, "application/yaml; charset=utf-8", docs.Spec)
}

func serve(r *web.Request, contentType string, body []byte) *web.Response {
	if !services.From(r).Security.DocsEnabled {
		return web.Abort(http.StatusNotFound)
	}

	response := web.Text(string(body)).WithStatus(http.StatusOK)
	response.Header.Set("Content-Type", contentType)

	return response
}
