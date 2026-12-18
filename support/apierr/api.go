package apierr

import (
	"errors"
	"maps"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

const APIPrefix = "/api"

type APIFailure struct {
	Error  map[string]any      `json:"error"`
	Errors map[string][]string `json:"errors,omitempty"`
}

func IsAPI(r *web.Request) bool {
	return r.URL.Path == APIPrefix || strings.HasPrefix(r.URL.Path, APIPrefix+"/")
}

func RenderAPI(r *web.Request, res *web.Response, err error) *web.Response {
	if !IsAPI(r) {
		return nil
	}
	status := res.Status
	failure := APIFailure{Error: map[string]any{"code": statusCode(status), "message": http.StatusText(status)}}
	if e, ok := errors.AsType[*Error](err); ok {
		failure.Error["code"], failure.Error["message"] = e.Code, e.Message
		for key, value := range e.Extra {
			if key != "errors" {
				failure.Error[key] = value
			}
		}
		if fields, ok := e.Extra["errors"].(map[string][]string); ok {
			failure.Errors = maps.Clone(fields)
		}
		if e.Field != "" {
			if failure.Errors == nil {
				failure.Errors = map[string][]string{}
			}
			failure.Errors[e.Field] = append(failure.Errors[e.Field], e.Message)
		}
	} else if invalid, ok := errors.AsType[*web.InputError](err); ok {
		failure.Error["code"], failure.Error["message"] = "VALIDATION_FAILED", invalid.Error()
		failure.Errors = map[string][]string{}
		for _, f := range invalid.Fields {
			failure.Errors[f.Field] = f.Messages
		}
	} else if status == http.StatusForbidden {
		failure.Error["message"] = web.PublicMessage(r, err)
	}
	res = res.WithBody(web.JSON(failure))
	if status == http.StatusUnauthorized {
		res = res.WithHeader("WWW-Authenticate", "Bearer")
	}
	return res
}

func statusCode(status int) string {
	if status >= http.StatusInternalServerError {
		return "SERVER_ERROR"
	}
	return strings.ToUpper(strings.ReplaceAll(http.StatusText(status), " ", "_"))
}
