package msg

import (
	"github.com/fatedier/frp/pkg/util/xlog"
)

const (
	// Endpoint 类型标识
	ProxyTypeEndpoint = "endpoint"
)

// NewEndpoint 客户端发起的新端点代理请求
type NewEndpoint struct {
	ProxyName   string `json:"proxy_name"`
	SubEndpoint string `json:"sub_endpoint"` // 端点路径前缀，如 /ollama1
	LocalPort   int    `json:"local_port"`
	// 继承基础消息字段
	ProxyType string `json:"proxy_type"`
	UseEncryption bool `json:"use_encryption"`
	UseCompression bool `json:"use_compression"`
}

func (m *NewEndpoint) GetType() string {
	return string(TypeNewProxy)
}

// NewEndpointResp 服务端响应
type NewEndpointResp struct {
	Error string `json:"error"`
}

func (m *NewEndpointResp) GetType() string {
	return string(TypeNewProxyResp)
}

// StartEndpoint 客户端通知服务端开始服务（可选，视具体实现而定）
type StartEndpoint struct {
	ProxyName string `json:"proxy_name"`
}

func (m *StartEndpoint) GetType() string {
	return string(TypeStartEndpoint)
}

// StartEndpointResp 服务端响应
type StartEndpointResp struct {
	Error string `json:"error"`
}

func (m *StartEndpointResp) GetType() string {
	return string(TypeStartEndpointResp)
}

// 辅助函数：在日志中记录端点信息
func LogEndpointInfo(xl *xlog.Logger, subEndpoint string, localPort int) {
	xl.Infof("endpoint mapped: path=%s, local_port=%d", subEndpoint, localPort)
}
