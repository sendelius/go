package server

const (
	EndpointTypeHTTP      = "http"
	EndpointTypeWebSocket = "websocket"

	EndpointAccessPublic    = "public"
	EndpointAccessProtected = "protected"

	EndpointStatusActive       = "active"
	EndpointStatusDeprecated   = "deprecated"
	EndpointStatusExperimental = "experimental"

	EndpointParameterPath   = "path"
	EndpointParameterQuery  = "query"
	EndpointParameterHeader = "header"
	EndpointParameterCookie = "cookie"
)

type Endpoint struct {
	Method          string              `json:"method"`
	Path            string              `json:"path"`
	Type            string              `json:"type"`
	Access          string              `json:"access"`
	Title           string              `json:"title,omitempty"`
	Description     string              `json:"description,omitempty"`
	Status          string              `json:"status"`
	Since           string              `json:"since,omitempty"`
	DeprecatedSince string              `json:"deprecated_since,omitempty"`
	SunsetAt        string              `json:"sunset_at,omitempty"`
	Replacement     string              `json:"replacement,omitempty"`
	Tags            []string            `json:"tags,omitempty"`
	Parameters      []EndpointParameter `json:"parameters,omitempty"`
	Request         *EndpointBody       `json:"request,omitempty"`
	Responses       []EndpointResponse  `json:"responses,omitempty"`
	Errors          []EndpointError     `json:"errors,omitempty"`
	Messages        *EndpointMessages   `json:"messages,omitempty"`
}

type EndpointParameter struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description,omitempty"`
	Example     any    `json:"example,omitempty"`
	Default     any    `json:"default,omitempty"`
}

type EndpointField struct {
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	Required    bool            `json:"required"`
	Description string          `json:"description,omitempty"`
	Example     any             `json:"example,omitempty"`
	Fields      []EndpointField `json:"fields,omitempty"`
}

type EndpointBody struct {
	Required    bool            `json:"required"`
	ContentType string          `json:"content_type,omitempty"`
	Description string          `json:"description,omitempty"`
	Fields      []EndpointField `json:"fields,omitempty"`
	Example     any             `json:"example,omitempty"`
}

type EndpointResponse struct {
	Status      int             `json:"status"`
	Description string          `json:"description,omitempty"`
	ContentType string          `json:"content_type,omitempty"`
	Fields      []EndpointField `json:"fields,omitempty"`
	Example     any             `json:"example,omitempty"`
}

type EndpointError struct {
	Code        string `json:"code"`
	Status      int    `json:"status,omitempty"`
	Description string `json:"description,omitempty"`
}

type EndpointMessages struct {
	Incoming []EndpointMessage `json:"incoming,omitempty"`
	Outgoing []EndpointMessage `json:"outgoing,omitempty"`
}

type EndpointMessage struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Fields      []EndpointField `json:"fields,omitempty"`
	Example     any             `json:"example,omitempty"`
}
