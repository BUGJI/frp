package config

import (
	"fmt"
	"github.com/fatedier/frp/pkg/msg"
)

// EndpointConfigurer 端点代理配置接口
type EndpointConfigurer interface {
	ProxyConfigurer
	GetSubEndpoint() string
	GetLocalPort() int
}

// BaseEndpointConfig 端点代理基础配置
type BaseEndpointConfig struct {
	BaseProxyConfig `ini:",extends"`
	SubEndpoint     string `ini:"sub_endpoint" json:"sub_endpoint"` // 端点路径前缀，如 /ollama1
	LocalPort       int    `ini:"local_port" json:"local_port"`
}

func (cfg *BaseEndpointConfig) GetType() string {
	return msg.ProxyTypeEndpoint
}

func (cfg *BaseEndpointConfig) GetSubEndpoint() string {
	return cfg.SubEndpoint
}

func (cfg *BaseEndpointConfig) GetLocalPort() int {
	return cfg.LocalPort
}

// MarshalToMsg 将配置转换为消息
func (cfg *BaseEndpointConfig) MarshalToMsg(m *msg.NewProxy) {
	m.ProxyName = cfg.Name
	m.ProxyType = cfg.GetType()
	m.SubDomain = "" // 不使用 subdomain
	m.SubEndpoint = cfg.SubEndpoint
	m.UseEncryption = cfg.Transport.UseEncryption
	m.UseCompression = cfg.Transport.UseCompression
}

// UnmarshalFromMsg 从消息还原配置
func (cfg *BaseEndpointConfig) UnmarshalFromMsg(m *msg.NewProxy) {
	cfg.Name = m.ProxyName
	cfg.SubEndpoint = m.SubEndpoint
	cfg.Transport.UseEncryption = m.UseEncryption
	cfg.Transport.UseCompression = m.UseCompression
}

// Validate 验证配置
func (cfg *BaseEndpointConfig) Validate() error {
	if cfg.SubEndpoint == "" {
		return fmt.Errorf("sub_endpoint is required for endpoint proxy")
	}
	if cfg.LocalPort <= 0 || cfg.LocalPort > 65535 {
		return fmt.Errorf("invalid local_port: %d", cfg.LocalPort)
	}
	// 检查路径格式
	if cfg.SubEndpoint[0] != '/' {
		return fmt.Errorf("sub_endpoint must start with '/'")
	}
	return nil
}
