package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/google/uuid"
)

func NewServiceProxy(targetURL string) (http.Handler, error) {
	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid service url: %s", targetURL)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	original := proxy.Director

	proxy.Director = func(req *http.Request) {
		original(req)

		req.Header.Del("Authorization")

		userID := req.Context().Value("user_id")

		if id, ok := userID.(uuid.UUID); ok {
			req.Header.Set("X-User-ID", id.String())
		}

	}

	return proxy, nil
}

func NewWebSocketProxy(targetURL string) (http.Handler, error) {
	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid service url: %s", targetURL)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	original := proxy.Director

	proxy.Director = func(req *http.Request) {
		original(req)
		// TODO: удалять не нужно?
		//req.Header.Del("Authorization")
		req.Header.Set("Connection", req.Header.Get("Connection"))
		req.Header.Set("Upgrade", req.Header.Get("Upgrade"))
	}

	return proxy, nil

}
