// Copyright 2026 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package proxy

import (
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"

	libio "github.com/fatedier/golib/io"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/limit"
	netpkg "github.com/fatedier/frp/pkg/util/net"
	"github.com/fatedier/frp/pkg/util/vhost"
	"github.com/fatedier/frp/server/metrics"
)

func init() {
	// Register endpoint proxy type using reflect.TypeOf for Go 1.19 compatibility
	cfg := &v1.EndpointProxyConfig{}
	RegisterProxyFactory(reflect.TypeOf(cfg), NewEndpointProxy)
}

type EndpointProxy struct {
	*BaseProxy
	cfg *v1.EndpointProxyConfig

	closeFuncs []func()
}

func NewEndpointProxy(baseProxy *BaseProxy) Proxy {
	unwrapped, ok := baseProxy.GetConfigurer().(*v1.EndpointProxyConfig)
	if !ok {
		return nil
	}
	return &EndpointProxy{
		BaseProxy: baseProxy,
		cfg:       unwrapped,
	}
}

func (pxy *EndpointProxy) Run() (remoteAddr string, err error) {
	xl := pxy.xl

	// Check if endpoint port is configured
	if pxy.serverCfg.EndpointPort == 0 {
		err = fmt.Errorf("endpointPort is not configured in frps")
		return
	}

	routeConfig := vhost.RouteConfig{
		RouteByHTTPUser:    "",
		Headers:            nil,
		ResponseHeaders:    nil,
		Username:           "",
		Password:           "",
		CreateConnFn:       pxy.GetRealConn,
		StripLocationPrefix: true,
	}

	defer func() {
		if err != nil {
			pxy.Close()
		}
	}()

	// Use subEndpoint as the location path
	location := pxy.cfg.SubEndpoint
	if location == "" {
		err = fmt.Errorf("sub_endpoint is required for endpoint proxy")
		return
	}

	// Ensure location starts with /
	if !strings.HasPrefix(location, "/") {
		location = "/" + location
	}

	routeConfig.Location = location
	routeConfig.Domain = "*" // Accept all domains on endpoint port

	// Register route with HTTP reverse proxy
	err = pxy.rc.HTTPReverseProxy.Register(routeConfig)
	if err != nil {
		return
	}

	pxy.closeFuncs = append(pxy.closeFuncs, func() {
		pxy.rc.HTTPReverseProxy.UnRegister(routeConfig)
	})

	xl.Infof("endpoint proxy listen on port [%d] with path [%s]", pxy.serverCfg.EndpointPort, location)
	remoteAddr = fmt.Sprintf(":%d%s", pxy.serverCfg.EndpointPort, location)
	return
}

func (pxy *EndpointProxy) GetRealConn(remoteAddr string) (workConn net.Conn, err error) {
	xl := pxy.xl
	raddr, errRet := net.ResolveTCPAddr("tcp", remoteAddr)
	if errRet != nil {
		err = errRet
		return
	}

	var localAddr net.Addr
	if pxy.cfg.LocalIP != "" && pxy.cfg.LocalPort != 0 {
		localAddr = &net.TCPAddr{
			IP:   net.ParseIP(pxy.cfg.LocalIP),
			Port: pxy.cfg.LocalPort,
		}
	}

	tmpConn, errRet := pxy.GetWorkConnFromPool(raddr, localAddr)
	if errRet != nil {
		err = errRet
		return
	}

	var rwc io.ReadWriteCloser = tmpConn
	if pxy.cfg.Transport.UseEncryption {
		rwc, err = libio.WithEncryption(rwc, pxy.encryptionKey)
		if err != nil {
			return
		}
	}
	if pxy.cfg.Transport.UseCompression {
		rwc = libio.WithCompression(rwc)
	}

	if pxy.GetLimiter() != nil {
		rwc = libio.WrapReadWriteCloser(limit.NewReader(rwc, pxy.GetLimiter()), limit.NewWriter(rwc, pxy.GetLimiter()), func() error {
			return rwc.Close()
		})
	}

	workConn = netpkg.WrapReadWriteCloserToConn(rwc, tmpConn)
	xl.Debugf("handler tcp mux request hostname: [%s], path: [%s], url: [%s]", "", pxy.cfg.SubEndpoint, "")
	metrics.Server.OpenConnection(pxy.GetName(), pxy.GetConfigurer().GetBaseConfig().Type)
	return workConn, nil
}

func (pxy *EndpointProxy) Close() {
	pxy.BaseProxy.Close()
	for _, fn := range pxy.closeFuncs {
		fn()
	}
}
