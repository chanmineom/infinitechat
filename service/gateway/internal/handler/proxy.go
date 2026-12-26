package handler

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/chanmineom/infinitechat/service/gateway/internal/config"
	"github.com/chanmineom/infinitechat/service/gateway/internal/discovery"
	"github.com/zeromicro/go-zero/core/logx"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// Route 是一条编译完成的路由规则。
type Route struct {
	Id       string
	Prefixes []string
	Resolver *discovery.Resolver
	Proxy    *httputil.ReverseProxy
}

// Router 按路径前缀分发请求。
type Router struct {
	routes []*Route
}

// NewRouter 编译配置中的路由。无法构建的路由会被记录日志并跳过，
// 以免单个配置错误导致整个网关不可用。
func NewRouter(routes []config.RouteConf, timeout config.TimeoutConf, etcdCli *clientv3.Client) *Router {
	r := &Router{}
	for _, rc := range routes {
		route, err := buildRoute(rc, timeout, etcdCli)
		if err != nil {
			logx.Errorf("gateway: build route %s (%s): %v", rc.Id, rc.Upstream, err)
			continue
		}
		r.routes = append(r.routes, route)
		logx.Infof("gateway: route %s -> %s %v", rc.Id, rc.Upstream, rc.Prefixes)
	}
	return r
}

func buildRoute(rc config.RouteConf, timeout config.TimeoutConf, etcdCli *clientv3.Client) (*Route, error) {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: time.Duration(timeout.Connect) * time.Millisecond,
		}).DialContext,
		ResponseHeaderTimeout: time.Duration(timeout.Response) * time.Millisecond,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
	}

	errorHandler := func(w http.ResponseWriter, r *http.Request, err error) {
		logx.Errorf("gateway: proxy %s %s: %v", rc.Id, r.URL.Path, err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"code":502,"message":"网关错误，上游服务不可用"}`))
	}

	route := &Route{
		Id:       rc.Id,
		Prefixes: rc.Prefixes,
	}

	if strings.HasPrefix(rc.Upstream, "etcd://") {
		if etcdCli == nil {
			return nil, fmt.Errorf("etcd is not configured")
		}
		prefix := strings.TrimPrefix(rc.Upstream, "etcd://")
		resolver, err := discovery.NewResolver(etcdCli, prefix)
		if err != nil {
			return nil, err
		}
		route.Resolver = resolver
		route.Proxy = &httputil.ReverseProxy{
			Transport:    transport,
			ErrorHandler: errorHandler,
			Director: func(req *http.Request) {
				u := resolver.Next()
				if u == nil {
					req.URL.Scheme, req.URL.Host, req.Host = "", "", ""
					return
				}
				req.URL.Scheme, req.URL.Host, req.Host = u.Scheme, u.Host, u.Host
			},
		}
		return route, nil
	}

	if !strings.HasPrefix(rc.Upstream, "http://") && !strings.HasPrefix(rc.Upstream, "https://") {
		return nil, fmt.Errorf("unsupported upstream %q", rc.Upstream)
	}
	upstream, err := url.Parse(rc.Upstream)
	if err != nil {
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(upstream)
	proxy.Transport = transport
	proxy.ErrorHandler = errorHandler
	original := proxy.Director
	proxy.Director = func(r *http.Request) {
		original(r)
		r.Host = upstream.Host
	}
	route.Proxy = proxy
	return route, nil
}

// ServeHTTP 转发请求，或返回 404/503。
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	var matched *Route
	for _, route := range r.routes {
		for _, prefix := range route.Prefixes {
			if strings.HasPrefix(req.URL.Path, prefix) {
				matched = route
				break
			}
		}
		if matched != nil {
			break
		}
	}

	if matched == nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"message":"未找到对应的服务路由"}`))
		return
	}

	if matched.Resolver != nil && !matched.Resolver.HasInstances() {
		logx.Errorf("gateway: no instance for %s, path=%s", matched.Id, req.URL.Path)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":503,"message":"服务暂时不可用"}`))
		return
	}

	matched.Proxy.ServeHTTP(w, req)
}

// Close 释放各个 Resolver。
func (r *Router) Close() {
	for _, route := range r.routes {
		if route.Resolver != nil {
			route.Resolver.Close()
		}
	}
}
