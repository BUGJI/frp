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
	"reflect"

	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func init() {
	// Register endpoint proxy type using reflect.TypeOf for Go 1.19 compatibility
	cfg := &v1.EndpointProxyConfig{}
	RegisterProxyFactory(reflect.TypeOf(cfg), NewEndpointProxy)
}

// EndpointProxy handles endpoint proxy connections
type EndpointProxy struct {
	*BaseProxy
	cfg *v1.EndpointProxyConfig
}

func NewEndpointProxy(baseProxy *BaseProxy, pxyConf v1.ProxyConfigurer) Proxy {
	return &EndpointProxy{
		BaseProxy: baseProxy,
		cfg:       pxyConf.(*v1.EndpointProxyConfig),
	}
}
