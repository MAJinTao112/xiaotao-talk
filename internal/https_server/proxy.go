package https_server

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

func proxyTo(endpoint string) gin.HandlerFunc {
	target, err := url.Parse(endpoint)
	if err != nil || target.Host == "" || target.User != nil ||
		(target.Scheme != "http" && target.Scheme != "https") ||
		target.Path != "" || target.RawQuery != "" || target.Fragment != "" {
		panic("invalid internal HTTP service URL")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			// Retain the browser-facing host for the downstream WS/CSRF origin
			// check. The dial address still comes from the fixed service URL.
			r.Out.Host = r.In.Host
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":503,"message":"业务服务暂不可用，请稍后再试"}`))
		},
	}
	return gin.WrapH(proxy)
}
