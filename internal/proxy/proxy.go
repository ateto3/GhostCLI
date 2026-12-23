package proxy

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var CustomTransport http.RoundTripper

// ProxyEngine represents the core HTTP/HTTPS proxy.
type ProxyEngine struct {
	CertManager    *CertManager
	Interceptor    Interceptor
	Server         *http.Server
	InterceptHTTPS bool // true if we should decrypt HTTPS traffic, false for transparent tunnel
}

// NewProxyEngine initializes a new ProxyEngine.
func NewProxyEngine(cm *CertManager, interceptor Interceptor) *ProxyEngine {
	if interceptor == nil {
		interceptor = &DefaultInterceptor{}
	}
	engine := &ProxyEngine{
		CertManager:    cm,
		Interceptor:    interceptor,
		InterceptHTTPS: false, // default: tunnel only, no decryption
	}
	engine.Server = &http.Server{
		Handler: engine,
	}
	return engine
}

// Start runs the proxy server on the given address.
func (p *ProxyEngine) Start(address string) error {
	p.Server.Addr = address
	log.Printf("Starting proxy on %s", address)
	return p.Server.ListenAndServe()
}

// ServeHTTP handles incoming HTTP and HTTPS (CONNECT) requests.
func (p *ProxyEngine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodConnect {
		p.handleHTTPS(w, req)
	} else {
		p.handleHTTP(w, req)
	}
}

// ToggleIntercept enables/disables HTTPS decryption on the fly.
func (p *ProxyEngine) ToggleIntercept() bool {
	p.InterceptHTTPS = !p.InterceptHTTPS
	return p.InterceptHTTPS
}

// handleHTTPS decides whether to decrypt or just tunnel.
func (p *ProxyEngine) handleHTTPS(w http.ResponseWriter, req *http.Request) {
	if !p.InterceptHTTPS {
		p.handleTunnel(w, req)
		return
	}
	// --- Interception mode (MITM) ---
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer clientConn.Close()

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	host := req.URL.Hostname()
	if host == "" {
		host = req.Host
		if strings.Contains(host, ":") {
			host, _, err = net.SplitHostPort(host)
			if err != nil {
				log.Println(err.Error())
				return
			}
		}
	}

	tlsCert, err := p.CertManager.GetCertificate(host)
	if err != nil {
		log.Printf("Failed to get certificate for %s: %v", host, err)
		return
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{*tlsCert},
	}

	tlsConn := tls.Server(clientConn, tlsConfig)
	if err := tlsConn.Handshake(); err != nil {
		log.Printf("TLS handshake failed for %s: %v", host, err)
		return
	}
	defer tlsConn.Close()

	reader := bufio.NewReader(tlsConn)

	for {
		innerReq, err := http.ReadRequest(reader)
		if err != nil {
			if err != io.EOF {
				log.Printf("Error reading from TLS connection: %v", err)
			}
			break
		}

		innerReq.URL.Scheme = "https"
		innerReq.URL.Host = req.Host
		innerReq.Host = req.Host

		p.proxyRequest(tlsConn, innerReq, true)
	}
}

// handleTunnel implements a transparent CONNECT tunnel without decryption.
func (p *ProxyEngine) handleTunnel(w http.ResponseWriter, req *http.Request) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer clientConn.Close()

	destConn, err := net.DialTimeout("tcp", req.Host, 10*time.Second)
	if err != nil {
		clientConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer destConn.Close()

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// Notify the interceptor about the CONNECT (for TUI display)
	pr := &Request{
		ID:        fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Method:    "CONNECT",
		URL:       req.Host,
		Headers:   map[string]string{},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	p.Interceptor.OnRequest(pr)

	// Bidirectional copy
	go func() {
		io.Copy(destConn, clientConn)
	}()
	io.Copy(clientConn, destConn)
}

// handleHTTP forwards plain HTTP requests (unchanged).
func (p *ProxyEngine) handleHTTP(w http.ResponseWriter, req *http.Request) {
	p.proxyRequest(w, req, false)
}

func (p *ProxyEngine) proxyRequest(w any, req *http.Request, isTLS bool) {
	// Remove Hop-by-hop headers
	removeHopByHopHeaders(req.Header)

	// Prepare the request representation for interception
	pr := &Request{
		ID:        fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Method:    req.Method,
		URL:       req.URL.String(),
		Headers:   map[string]string{},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	for k, v := range req.Header {
		pr.Headers[k] = strings.Join(v, ", ")
	}

	var err error
	pr.Body, req.Body, err = readBody(req.Body)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		writeErrorResponse(w, isTLS, req, http.StatusInternalServerError, "Failed to read request body")
		return
	}

	// Apply request interceptor
	interceptedReq, err := p.Interceptor.OnRequest(pr)
	if err != nil {
		log.Printf("Interceptor OnRequest error: %v", err)
		writeErrorResponse(w, isTLS, req, http.StatusInternalServerError, "Interceptor error: "+err.Error())
		return
	}
	// Usar la petición modificada por el interceptor
	if interceptedReq != nil {
		pr = interceptedReq
	}

	// Perform the actual request
	var transport http.RoundTripper
	if CustomTransport != nil {
		transport = CustomTransport
	} else {
		transport = &http.Transport{
			Proxy:                 nil,
			TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
			MaxIdleConns:          10,
			IdleConnTimeout:       10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		}
	}
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req.RequestURI = ""
	log.Printf("Proxy: forwarding request %s %s", req.Method, req.URL)

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to perform request to %s: %v", req.URL.String(), err)
		writeErrorResponse(w, isTLS, req, http.StatusBadGateway, err.Error())
		return
	}
	log.Printf("Proxy: received response %d for %s", resp.StatusCode, req.URL)
	defer resp.Body.Close()

	removeHopByHopHeaders(resp.Header)

	pres := &Response{
		ID:         fmt.Sprintf("res_%d", time.Now().UnixNano()),
		RequestID:  pr.ID,
		StatusCode: resp.StatusCode,
		Headers:    map[string]string{},
		Timestamp:  time.Now().Format(time.RFC3339),
	}

	for k, v := range resp.Header {
		pres.Headers[k] = strings.Join(v, ", ")
	}

	// Leer el cuerpo original
	var rawBody []byte
	rawBody, resp.Body, err = readBody(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
		writeErrorResponse(w, isTLS, req, http.StatusInternalServerError, "Failed to read response body")
		return
	}

	// Descomprimir si es necesario
	contentEncoding := resp.Header.Get("Content-Encoding")
	if strings.EqualFold(contentEncoding, "gzip") {
		reader, err := gzip.NewReader(bytes.NewReader(rawBody))
		if err == nil {
			decompressed, err := io.ReadAll(reader)
			reader.Close()
			if err == nil {
				rawBody = decompressed
				resp.Header.Del("Content-Encoding") // ya no está comprimido
				resp.Header.Set("Content-Length", fmt.Sprintf("%d", len(decompressed)))
			}
		}
	} else if strings.EqualFold(contentEncoding, "deflate") {
		reader, err := zlib.NewReader(bytes.NewReader(rawBody))
		if err == nil {
			decompressed, err := io.ReadAll(reader)
			reader.Close()
			if err == nil {
				rawBody = decompressed
				resp.Header.Del("Content-Encoding")
				resp.Header.Set("Content-Length", fmt.Sprintf("%d", len(decompressed)))
			}
		}
	}

	pres.Body = rawBody

	interceptedRes, err := p.Interceptor.OnResponse(pres)
	if err != nil {
		log.Printf("Interceptor OnResponse error: %v", err)
		writeErrorResponse(w, isTLS, req, http.StatusInternalServerError, "Interceptor error: "+err.Error())
		return
	}
	if interceptedRes != nil {
		pres = interceptedRes
	}

	// Write response back to client
	if isTLS {
		tlsConn := w.(net.Conn)
		resp.Write(tlsConn)
	} else {
		rw := w.(http.ResponseWriter)
		for k, v := range resp.Header {
			for _, val := range v {
				rw.Header().Add(k, val)
			}
		}
		rw.WriteHeader(resp.StatusCode)
		if len(pres.Body) > 0 {
			rw.Write(pres.Body)
		}
	}
}

func writeErrorResponse(w any, isTLS bool, req *http.Request, status int, msg string) {
	resp := &http.Response{
		StatusCode: status,
		ProtoMajor: 1,
		ProtoMinor: 1,
		Request:    req,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(msg)),
	}
	resp.Header.Set("Content-Type", "text/plain")

	if isTLS {
		tlsConn := w.(net.Conn)
		resp.Write(tlsConn)
	} else {
		rw := w.(http.ResponseWriter)
		rw.WriteHeader(status)
		rw.Write([]byte(msg))
	}
}

var hopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"Te",
	"Trailer",
	"Transfer-Encoding",
	"Upgrade",
}

func removeHopByHopHeaders(header http.Header) {
	for _, h := range hopHeaders {
		header.Del(h)
	}
}

// SendRequest sends an HTTP request independently (used by Repeater).
func SendRequest(req *Request) (*Response, error) {
	return SendRequestWithProxy(req, "")
}

// SendRequestWithProxy sends an HTTP request through a proxy.
func SendRequestWithProxy(req *Request, proxyURL string) (*Response, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	if proxyURL != "" {
		proxyAddr, err := url.Parse(proxyURL)
		if err == nil {
			client.Transport.(*http.Transport).Proxy = http.ProxyURL(proxyAddr)
		}
	}

	var bodyReader io.Reader
	if len(req.Body) > 0 {
		bodyReader = strings.NewReader(string(req.Body))
	}

	httpReq, err := http.NewRequest(req.Method, req.URL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	respHeaders := make(map[string]string)
	for k, v := range httpResp.Header {
		respHeaders[k] = strings.Join(v, ", ")
	}

	return &Response{
		StatusCode: httpResp.StatusCode,
		Headers:    respHeaders,
		Body:       respBody,
	}, nil
}

func CloneRequest(req *Request) *Request {
	if req == nil {
		return nil
	}
	clone := req
	clone.Headers = make(map[string]string, len(req.Headers))
	for k, v := range req.Headers {
		clone.Headers[k] = v
	}
	clone.Body = make([]byte, len(req.Body))
	copy(clone.Body, req.Body)
	return clone
}

// Serve starts the proxy on an existing listener (useful for separate listener creation).
func (pe *ProxyEngine) Serve(listener net.Listener) error {
	server := &http.Server{
		Handler: pe,
		Addr:    listener.Addr().String(),
	}
	return server.Serve(listener)
}
