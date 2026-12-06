package config

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/go-sql-driver/mysql"
	"software.sslmate.com/src/go-pkcs12"
)

func applyTLS(cfg *mysql.Config, query url.Values, host string) error {
	accept := query.Get("sslaccept")
	if accept != "" && accept != "strict" && accept != "accept_invalid_certs" {
		return errors.New("sslaccept 只能是 strict 或 accept_invalid_certs")
	}
	caFile, identity := query.Get("sslcert"), query.Get("sslidentity")
	if root := query.Get("sslrootcert"); root != "" {
		if caFile != "" && caFile != root {
			return errors.New("sslcert 和 sslrootcert 不能指定不同的 CA 证书")
		}
		caFile = root
	}
	if query.Has("sslpassword") && identity == "" {
		return errors.New("sslpassword 需要同时指定 sslidentity")
	}
	options := caFile != "" || identity != "" || accept != ""
	mode := strings.ToLower(query.Get("sslmode"))
	if query.Has("ssl") {
		value := strings.ToLower(query.Get("ssl"))
		if value != "true" && value != "false" {
			return errors.New("ssl 只能是 true 或 false")
		}
		if mode == "" {
			mode = "require"
			if value == "false" {
				mode = "disable"
			}
		} else if (value == "false") != (mode == "disable") {
			return errors.New("ssl 和 sslmode 配置冲突")
		}
	}
	if mode == "" {
		mode = "disable"
		if options {
			mode = "verify-full"
			if accept == "accept_invalid_certs" {
				mode = "require"
			}
		}
	}
	if mode == "disable" {
		if options {
			return errors.New("禁用 TLS 时不能设置证书或 sslaccept")
		}
		cfg.TLSConfig = "false"
		return nil
	}
	if mode != "prefer" && mode != "require" && mode != "verify-ca" && mode != "verify-full" {
		return fmt.Errorf("不支持的 sslmode：%q（可用 disable、prefer、require、verify-ca、verify-full）", mode)
	}
	if accept == "strict" {
		if mode == "prefer" {
			return errors.New("sslaccept=strict 不允许 sslmode=prefer 回退到明文连接")
		}
		mode = "verify-full"
	}
	if accept == "accept_invalid_certs" && (mode == "verify-ca" || mode == "verify-full") {
		return errors.New("sslaccept=accept_invalid_certs 和证书校验模式冲突")
	}

	clientTLS := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host}
	if caFile != "" {
		data, err := os.ReadFile(caFile)
		if err != nil {
			return fmt.Errorf("读取 sslcert/sslrootcert 失败: %w", err)
		}
		roots, err := x509.SystemCertPool()
		if err != nil {
			roots = x509.NewCertPool()
		}
		if !roots.AppendCertsFromPEM(data) {
			return errors.New("sslcert/sslrootcert 文件里没有可用的 PEM CA 证书")
		}
		clientTLS.RootCAs = roots
	}
	if identity != "" {
		certificate, err := loadIdentity(identity, query.Get("sslpassword"))
		if err != nil {
			return err
		}
		clientTLS.Certificates = []tls.Certificate{certificate}
	}

	switch mode {
	case "prefer", "require":
		clientTLS.InsecureSkipVerify = true
		cfg.AllowFallbackToPlaintext = mode == "prefer"
	case "verify-ca":

		clientTLS.InsecureSkipVerify = true
		clientTLS.VerifyConnection = func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 {
				return errors.New("MySQL 没有提供服务器证书")
			}
			intermediates := x509.NewCertPool()
			for _, cert := range state.PeerCertificates[1:] {
				intermediates.AddCert(cert)
			}
			_, err := state.PeerCertificates[0].Verify(x509.VerifyOptions{
				Roots: clientTLS.RootCAs, Intermediates: intermediates,
			})
			return err
		}
	}
	cfg.TLS = clientTLS
	return nil
}

func loadIdentity(path, password string) (tls.Certificate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("读取 sslidentity 失败: %w", err)
	}
	key, leaf, chain, err := pkcs12.DecodeChain(data, password)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("解析 sslidentity 失败（请检查 PKCS#12 文件和 sslpassword）: %w", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("读取 sslidentity 私钥失败: %w", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leaf.Raw})
	for _, cert := range chain {
		certPEM = append(certPEM, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})...)
	}
	certificate, err := tls.X509KeyPair(certPEM, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("sslidentity 的证书和私钥不匹配: %w", err)
	}
	return certificate, nil
}
