package services

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type AlipayConfig struct {
	AppID           string `json:"app_id"`
	PrivateKeyPEM   string `json:"private_key"`
	AlipayPublicKey string `json:"alipay_public_key"`
	NotifyURL       string `json:"notify_url"`
	ReturnURL       string `json:"return_url"`
	Gateway         string `json:"gateway"`
}

type AlipayService struct {
	paymentConfigService *PaymentConfigService
}

func NewAlipayService() *AlipayService {
	return &AlipayService{paymentConfigService: NewPaymentConfigService()}
}

func (s *AlipayService) BuildPagePayURL(orderNo string, amount int, subject string) (string, error) {
	cfgModel, err := s.paymentConfigService.GetEnabled("alipay")
	if err != nil {
		return "", err
	}
	var cfg AlipayConfig
	if err := json.Unmarshal([]byte(cfgModel.ConfigJSON), &cfg); err != nil {
		return "", err
	}
	if cfg.Gateway == "" {
		cfg.Gateway = "https://openapi.alipay.com/gateway.do"
	}
	priv, err := parseRSAPrivateKey(cfg.PrivateKeyPEM)
	if err != nil {
		return "", err
	}
	params := map[string]string{
		"app_id":     cfg.AppID,
		"method":     "alipay.trade.page.pay",
		"format":     "JSON",
		"charset":    "utf-8",
		"sign_type":  "RSA2",
		"timestamp":  time.Now().Format("2006-01-02 15:04:05"),
		"version":    "1.0",
		"notify_url": cfg.NotifyURL,
	}
	if cfg.ReturnURL != "" {
		params["return_url"] = cfg.ReturnURL
	}
	biz := map[string]string{
		"out_trade_no":    orderNo,
		"product_code":    "FAST_INSTANT_TRADE_PAY",
		"total_amount":    fmt.Sprintf("%.2f", float64(amount)/100),
		"subject":         subject,
		"timeout_express": "15m",
	}
	bizJSON, _ := json.Marshal(biz)
	params["biz_content"] = string(bizJSON)

	signContent := buildSignContent(params)
	sign, err := rsa2Sign(priv, signContent)
	if err != nil {
		return "", err
	}
	params["sign"] = sign

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}
	return cfg.Gateway + "?" + values.Encode(), nil
}

func (s *AlipayService) VerifyNotify(form url.Values) (string, string, string, error) {
	cfgModel, err := s.paymentConfigService.GetEnabled("alipay")
	if err != nil {
		return "", "", "", err
	}
	var cfg AlipayConfig
	if err := json.Unmarshal([]byte(cfgModel.ConfigJSON), &cfg); err != nil {
		return "", "", "", err
	}
	if got := form.Get("app_id"); got != "" && cfg.AppID != "" && got != cfg.AppID {
		return "", "", "", fmt.Errorf("app_id mismatch")
	}
	pub, err := parseRSAPublicKey(cfg.AlipayPublicKey)
	if err != nil {
		return "", "", "", err
	}

	sign := form.Get("sign")
	signType := form.Get("sign_type")
	if sign == "" || strings.ToUpper(signType) != "RSA2" {
		return "", "", "", fmt.Errorf("invalid sign")
	}

	data := map[string]string{}
	for k := range form {
		if k == "sign" || k == "sign_type" {
			continue
		}
		data[k] = form.Get(k)
	}
	content := buildSignContent(data)
	if err := rsa2Verify(pub, content, sign); err != nil {
		return "", "", "", err
	}

	return form.Get("out_trade_no"), form.Get("trade_no"), form.Get("total_amount"), nil
}

func (s *AlipayService) TradeQuery(orderNo string) (string, string, string, error) {
	cfgModel, err := s.paymentConfigService.GetEnabled("alipay")
	if err != nil {
		return "", "", "", err
	}
	var cfg AlipayConfig
	if err := json.Unmarshal([]byte(cfgModel.ConfigJSON), &cfg); err != nil {
		return "", "", "", err
	}
	if cfg.Gateway == "" {
		cfg.Gateway = "https://openapi.alipay.com/gateway.do"
	}
	priv, err := parseRSAPrivateKey(cfg.PrivateKeyPEM)
	if err != nil {
		return "", "", "", err
	}

	params := map[string]string{
		"app_id":    cfg.AppID,
		"method":    "alipay.trade.query",
		"format":    "JSON",
		"charset":   "utf-8",
		"sign_type": "RSA2",
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		"version":   "1.0",
	}
	biz := map[string]string{
		"out_trade_no": orderNo,
	}
	bizJSON, _ := json.Marshal(biz)
	params["biz_content"] = string(bizJSON)

	signContent := buildSignContent(params)
	sign, err := rsa2Sign(priv, signContent)
	if err != nil {
		return "", "", "", err
	}
	params["sign"] = sign

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}
	u := cfg.Gateway + "?" + values.Encode()
	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Get(u)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", err
	}
	var parsed struct {
		Response struct {
			Code        string `json:"code"`
			Msg         string `json:"msg"`
			SubCode     string `json:"sub_code"`
			SubMsg      string `json:"sub_msg"`
			TradeStatus string `json:"trade_status"`
			TradeNo     string `json:"trade_no"`
			TotalAmount string `json:"total_amount"`
		} `json:"alipay_trade_query_response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", "", "", err
	}
	if parsed.Response.Code != "10000" {
		return "", "", "", fmt.Errorf("%s %s %s %s", parsed.Response.Code, parsed.Response.Msg, parsed.Response.SubCode, parsed.Response.SubMsg)
	}
	return parsed.Response.TradeStatus, parsed.Response.TradeNo, parsed.Response.TotalAmount, nil
}

func (s *AlipayService) TradeRefund(orderNo string, tradeNo string, refundAmountCents int, outRequestNo string, reason string) (string, string, error) {
	cfgModel, err := s.paymentConfigService.GetEnabled("alipay")
	if err != nil {
		return "", "", err
	}
	var cfg AlipayConfig
	if err := json.Unmarshal([]byte(cfgModel.ConfigJSON), &cfg); err != nil {
		return "", "", err
	}
	if cfg.Gateway == "" {
		cfg.Gateway = "https://openapi.alipay.com/gateway.do"
	}
	priv, err := parseRSAPrivateKey(cfg.PrivateKeyPEM)
	if err != nil {
		return "", "", err
	}

	params := map[string]string{
		"app_id":    cfg.AppID,
		"method":    "alipay.trade.refund",
		"format":    "JSON",
		"charset":   "utf-8",
		"sign_type": "RSA2",
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		"version":   "1.0",
	}

	biz := map[string]string{
		"out_trade_no":  orderNo,
		"refund_amount": fmt.Sprintf("%.2f", float64(refundAmountCents)/100),
	}
	if tradeNo != "" {
		biz["trade_no"] = tradeNo
	}
	if outRequestNo != "" {
		biz["out_request_no"] = outRequestNo
	}
	if reason != "" {
		biz["refund_reason"] = reason
	}
	bizJSON, _ := json.Marshal(biz)
	params["biz_content"] = string(bizJSON)

	signContent := buildSignContent(params)
	sign, err := rsa2Sign(priv, signContent)
	if err != nil {
		return "", "", err
	}
	params["sign"] = sign

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}
	u := cfg.Gateway + "?" + values.Encode()
	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Get(u)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	var parsed struct {
		Response struct {
			Code       string `json:"code"`
			Msg        string `json:"msg"`
			SubCode    string `json:"sub_code"`
			SubMsg     string `json:"sub_msg"`
			TradeNo    string `json:"trade_no"`
			OutTradeNo string `json:"out_trade_no"`
			RefundFee  string `json:"refund_fee"`
		} `json:"alipay_trade_refund_response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", "", err
	}
	if parsed.Response.Code != "10000" {
		return "", "", fmt.Errorf("%s %s %s %s", parsed.Response.Code, parsed.Response.Msg, parsed.Response.SubCode, parsed.Response.SubMsg)
	}
	return parsed.Response.TradeNo, parsed.Response.RefundFee, nil
}

func buildSignContent(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if params[k] == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteString("&")
		}
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(params[k])
	}
	return b.String()
}

func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	// Try to add headers if missing
	if !strings.Contains(pemStr, "-----BEGIN") {
		// Assume it's just the base64 content
		pemStr = "-----BEGIN PRIVATE KEY-----\n" + pemStr + "\n-----END PRIVATE KEY-----"
	}

	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("invalid private key pem: failed to decode pem block")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		if k, ok := key.(*rsa.PrivateKey); ok {
			return k, nil
		}
	}
	key2, err2 := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err2 == nil {
		return key2, nil
	}
	return nil, fmt.Errorf("failed to parse private key: %v (PKCS8) / %v (PKCS1)", err, err2)
}

func parseRSAPublicKey(pemStr string) (*rsa.PublicKey, error) {
	if !strings.Contains(pemStr, "-----BEGIN") {
		pemStr = "-----BEGIN PUBLIC KEY-----\n" + pemStr + "\n-----END PUBLIC KEY-----"
	}

	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("invalid public key pem")
	}
	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err == nil {
		if pub, ok := pubAny.(*rsa.PublicKey); ok {
			return pub, nil
		}
	}
	cert, err2 := x509.ParseCertificate(block.Bytes)
	if err2 == nil {
		if pub, ok := cert.PublicKey.(*rsa.PublicKey); ok {
			return pub, nil
		}
	}
	return nil, err
}

func rsa2Sign(priv *rsa.PrivateKey, content string) (string, error) {
	h := sha256.Sum256([]byte(content))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, h[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func rsa2Verify(pub *rsa.PublicKey, content string, sign string) error {
	sig, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return err
	}
	h := sha256.Sum256([]byte(content))
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, h[:], sig)
}

func ParseAmountToCents(amountStr string) (int, error) {
	s := strings.TrimSpace(amountStr)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("invalid amount")
	}
	parts := strings.SplitN(s, ".", 3)
	if len(parts) > 2 {
		return 0, fmt.Errorf("invalid amount format")
	}
	intPart := parts[0]
	if intPart == "" {
		intPart = "0"
	}
	units, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil || units < 0 {
		return 0, fmt.Errorf("invalid amount")
	}
	cents := units * 100
	if len(parts) == 2 {
		frac := parts[1]
		if len(frac) > 2 {
			return 0, fmt.Errorf("invalid amount precision")
		}
		if len(frac) == 1 {
			frac += "0"
		}
		if frac == "" {
			frac = "00"
		}
		fracVal, err := strconv.ParseInt(frac, 10, 64)
		if err != nil || fracVal < 0 || fracVal > 99 {
			return 0, fmt.Errorf("invalid amount")
		}
		cents += fracVal
	}
	if cents > int64(^uint(0)>>1) {
		return 0, fmt.Errorf("amount overflow")
	}
	return int(cents), nil
}
