package docs

import (
	"github.com/swaggo/swag"
)

var doc = `{
    "swagger": "2.0",
    "info": {
        "title": "Go-Gin Example API",
        "description": "A blog management API built with Go and Gin",
        "version": "1.0"
    },
    "basePath": "/api/v1",
    "paths": {
        "/tags": {
            "get": {
                "produces": ["application/json"],
                "summary": "Get multiple tags",
                "parameters": [
                    {"name": "name", "in": "query", "type": "string"},
                    {"name": "state", "in": "query", "type": "integer"},
                    {"name": "page", "in": "query", "type": "integer"}
                ],
                "responses": {"200": {"description": "ok"}}
            },
            "post": {
                "produces": ["application/json"],
                "summary": "Add a tag",
                "parameters": [
                    {"name": "name", "in": "formData", "type": "string", "required": true},
                    {"name": "state", "in": "formData", "type": "integer"},
                    {"name": "created_by", "in": "formData", "type": "string"}
                ],
                "responses": {"200": {"description": "ok"}}
            }
        }
    }
}`

type s struct{}

func (s *s) ReadDoc() string {
	return doc
}

func init() {
	swag.Register(swag.Name, &s{})
}
