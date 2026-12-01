package k8s

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"k8s-ui-admin/internal/model"
)

// CertificateInfo 证书过期信息
type CertificateInfo struct {
	Name          string `json:"name"`
	NotAfter      string `json:"not_after"`      // RFC3339
	DaysRemaining int    `json:"days_remaining"` // 负数表示已过期
	Expired       bool   `json:"expired"`
	Error         string `json:"error,omitempty"`
}

// kubeClusterData / kubeUserData 证书解析所需的最小 kubeconfig 片段结构
type kubeClusterData struct {
	Server                   string `yaml:"server"`
	CertificateAuthorityData string `yaml:"certificate-authority-data"`
}

type kubeUserData struct {
	ClientCertificateData string `yaml:"client-certificate-data"`
	ClientKeyData         string `yaml:"client-key-data"`
}

type kubeconfigData struct {
	CurrentContext string `yaml:"current-context"`
	Contexts       []struct {
		Name    string `yaml:"name"`
		Context struct {
			Cluster string `yaml:"cluster"`
			User    string `yaml:"user"`
		} `yaml:"context"`
	} `yaml:"contexts"`
	Clusters []struct {
		Name    string          `yaml:"name"`
		Cluster kubeClusterData `yaml:"cluster"`
	} `yaml:"clusters"`
	Users []struct {
		Name string       `yaml:"name"`
		User kubeUserData `yaml:"user"`
	} `yaml:"users"`
}

// resolveKubeconfigContext 解析 kubeconfig，返回当前上下文的集群与用户配置
func resolveKubeconfigContext(kc *kubeconfigData) (*kubeClusterData, *kubeUserData) {
	for _, ctx := range kc.Contexts {
		if ctx.Name != kc.CurrentContext {
			continue
		}
		var clusterData *kubeClusterData
		var userData *kubeUserData
		for i := range kc.Clusters {
			if kc.Clusters[i].Name == ctx.Context.Cluster {
				clusterData = &kc.Clusters[i].Cluster
				break
			}
		}
		for i := range kc.Users {
			if kc.Users[i].Name == ctx.Context.User {
				userData = &kc.Users[i].User
				break
			}
		}
		return clusterData, userData
	}
	return nil, nil
}

// decodeCertField 解码证书字段：优先 base64（kubeconfig 内嵌格式），失败则视为原始 PEM 文本
func decodeCertField(field string) []byte {
	if field == "" {
		return nil
	}
	if data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(field)); err == nil {
		return data
	}
	return []byte(field)
}

// splitPEMCerts 从 PEM 文本中拆出所有证书的 DER 数据
func splitPEMCerts(data []byte) [][]byte {
	var result [][]byte
	for len(data) > 0 {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			break
		}
		if block.Type == "CERTIFICATE" {
			result = append(result, block.Bytes)
		}
	}
	return result
}

// buildCertInfo 根据 DER 数据构建证书信息
func buildCertInfo(name string, der []byte) CertificateInfo {
	info := CertificateInfo{Name: name}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		info.Error = "证书解析失败: " + err.Error()
		return info
	}
	info.NotAfter = cert.NotAfter.UTC().Format(time.RFC3339)
	info.DaysRemaining = int(time.Until(cert.NotAfter).Hours() / 24)
	info.Expired = time.Now().After(cert.NotAfter)
	return info
}

// GetClusterCertificates 获取集群关键证书（CA/客户端/APIServer 服务证书）的过期时间
func GetClusterCertificates(cluster *model.Cluster) []CertificateInfo {
	certs := make([]CertificateInfo, 0)

	// 解析 kubeconfig（可能为空：仅 token/CACert 方式添加的集群）
	var kc *kubeconfigData
	if cluster.Kubeconfig != "" {
		var parsed kubeconfigData
		if err := yaml.Unmarshal([]byte(cluster.Kubeconfig), &parsed); err == nil {
			kc = &parsed
		}
	}
	var clusterData *kubeClusterData
	var userData *kubeUserData
	if kc != nil {
		clusterData, userData = resolveKubeconfigContext(kc)
	}

	// CA 证书：优先 kubeconfig 的 certificate-authority-data，其次独立的 CACert 字段
	var caPEM []byte
	if clusterData != nil {
		caPEM = decodeCertField(clusterData.CertificateAuthorityData)
	}
	if len(caPEM) == 0 && cluster.CACert != "" {
		caPEM = decodeCertField(cluster.CACert)
	}
	caCerts := splitPEMCerts(caPEM)
	for i, der := range caCerts {
		name := "CA 证书"
		if len(caCerts) > 1 {
			name = fmt.Sprintf("CA 证书 %d", i+1)
		}
		certs = append(certs, buildCertInfo(name, der))
	}

	// 客户端证书：kubeconfig 的 client-certificate-data（token 认证时无此证书，跳过）
	if userData != nil {
		for _, der := range splitPEMCerts(decodeCertField(userData.ClientCertificateData)) {
			certs = append(certs, buildCertInfo("客户端证书", der))
		}
	}

	// APIServer 服务证书：TLS 握手获取服务端在用证书
	certs = append(certs, apiServerCertInfo(cluster, clusterData, userData))

	return certs
}

// apiServerCertInfo 通过 TLS 握手获取 APIServer 服务证书的过期信息
func apiServerCertInfo(cluster *model.Cluster, clusterData *kubeClusterData, userData *kubeUserData) CertificateInfo {
	info := CertificateInfo{Name: "APIServer 服务证书"}

	// 集群记录未存 Server 时，从 kubeconfig 当前上下文解析
	server := cluster.Server
	if server == "" && clusterData != nil {
		server = clusterData.Server
	}

	host := server
	if u, err := url.Parse(server); err == nil && u.Host != "" {
		host = u.Host
	}
	if host == "" {
		info.Error = "集群 Server 地址为空"
		return info
	}
	if !strings.Contains(host, ":") {
		host = host + ":443"
	}

	tlsConfig := &tls.Config{InsecureSkipVerify: true}

	// 部分 APIServer / 代理要求客户端证书（mTLS），带上 kubeconfig 中的客户端证书重试握手
	if userData != nil && userData.ClientCertificateData != "" && userData.ClientKeyData != "" {
		if cert, err := tls.X509KeyPair(decodeCertField(userData.ClientCertificateData), decodeCertField(userData.ClientKeyData)); err == nil {
			tlsConfig.Certificates = []tls.Certificate{cert}
		}
	}

	// 设置 SNI，域名直连时握手需要携带 ServerName
	if h, _, err := net.SplitHostPort(host); err == nil && h != "" {
		tlsConfig.ServerName = h
	}

	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", host, tlsConfig)
	if err != nil {
		info.Error = "连接失败: " + err.Error()
		return info
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		info.Error = "未获取到服务端证书"
		return info
	}

	cert := state.PeerCertificates[0]
	info.NotAfter = cert.NotAfter.UTC().Format(time.RFC3339)
	info.DaysRemaining = int(time.Until(cert.NotAfter).Hours() / 24)
	info.Expired = time.Now().After(cert.NotAfter)
	return info
}

// GetKubeletCertExpiry 直连节点 10250 端口 TLS 握手，读取 kubelet 服务证书的过期时间
func GetKubeletCertExpiry(nodeIP string) (time.Time, error) {
	addr := net.JoinHostPort(nodeIP, "10250")
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", addr, &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		return time.Time{}, err
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return time.Time{}, fmt.Errorf("未获取到 kubelet 服务证书")
	}
	return state.PeerCertificates[0].NotAfter, nil
}
