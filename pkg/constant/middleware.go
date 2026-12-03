package constant

const (
	HeaderRequestID     = "X-Request-ID"
	ContextRequestIDKey = "request_id"
)

const (
	// HeaderProxySecret proves a request came through the trusted frontend proxy.
	HeaderProxySecret = "X-Proxy-Secret"
	// HeaderClientIP carries the browser IP, set by the trusted frontend proxy.
	HeaderClientIP = "X-Client-IP"
)
