package operations

import (
	"fmt"
)

type SchemaOperation struct{}

const jsonSchema = `{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "title": "pdfcpu Create/Form Schema",
  "type": "object",
  "properties": {
    "source": { "type": "string", "description": "Path to an optional base PDF file." },
    "paper": { "type": "string", "default": "A4", "description": "Standard paper size (e.g., A4, Letter)." },
    "bgcol": { "type": "string", "description": "Background color in Hex (#FFFFFF) or name." },
    "fonts": {
      "type": "object",
      "additionalProperties": {
        "type": "object",
        "properties": {
          "name": { "type": "string" },
          "size": { "type": "integer" },
          "col": { "type": "string" }
        }
      }
    },
    "pages": {
      "type": "object",
      "patternProperties": {
        "^[0-9]+$": {
          "type": "object",
          "properties": {
            "content": {
              "type": "array",
              "items": { "$ref": "#/definitions/contentItem" }
            },
            "bgcol": { "type": "string" }
          }
        }
      }
    },
    "forms": {
      "type": "array",
      "items": { "$ref": "#/definitions/formFields" }
    }
  },
  "definitions": {
    "contentItem": {
      "type": "object",
      "properties": {
        "text": {
          "type": "object",
          "properties": {
            "value": { "type": "string" },
            "pos": { "type": "array", "items": { "type": "number" }, "minItems": 2 },
            "font": { "type": "string" }
          }
        },
        "image": {
          "type": "object",
          "properties": {
            "file": { "type": "string" },
            "pos": { "type": "array", "items": { "type": "number" }, "minItems": 2 },
            "width": { "type": "number" }
          }
        }
      }
    },
    "formFields": {
      "type": "object",
      "properties": {
        "textfield": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "name": { "type": "string" },
              "value": { "type": "string" },
              "page": { "type": "integer" },
              "locked": { "type": "boolean" }
            }
          }
        },
        "checkbox": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "name": { "type": "string" },
              "value": { "type": "boolean" }
            }
          }
        }
      }
    }
  }
}`

func (o *SchemaOperation) Run(args []string) error {
	fmt.Println(jsonSchema)
	return nil
}

func (o *SchemaOperation) Name() string { return "schema" }

func (o *SchemaOperation) Description() string {
	return "Output the JSON schema for pdfcpu create/form."
}
