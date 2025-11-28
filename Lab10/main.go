package main

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"hash"
	"io"
	"io/ioutil"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func hashString(algo, s string) (string, error) {
	var h hash.Hash
	switch algo {
	case "md5":
		h = md5.New()
	case "sha256":
		h = sha256.New()
	case "sha512":
		h = sha512.New()
	default:
		return "", fmt.Errorf("unsupported algo")
	}
	h.Write([]byte(s))
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func verifyHash(algo, s, h string) (bool, error) {
	calced, err := hashString(algo, s)
	if err != nil {
		return false, err
	}
	return strings.EqualFold(calced, h), nil
}

func pad(src []byte, blockSize int) []byte {
	padLen := blockSize - len(src)%blockSize
	b := bytes.Repeat([]byte{byte(padLen)}, padLen)
	return append(src, b...)
}

func unpad(src []byte) ([]byte, error) {
	if len(src) == 0 {
		return nil, errors.New("empty")
	}
	n := int(src[len(src)-1])
	if n > len(src) || n == 0 {
		return nil, errors.New("invalid padding")
	}
	for _, v := range src[len(src)-n:] {
		if int(v) != n {
			return nil, errors.New("invalid padding")
		}
	}
	return src[:len(src)-n], nil
}

func aesEncrypt(key, plaintext []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	p := pad(plaintext, aes.BlockSize)
	ciphertext := make([]byte, len(p))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, p)
	out := append(iv, ciphertext...)
	return base64.StdEncoding.EncodeToString(out), nil
}

func aesDecrypt(key []byte, ct64 string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ct64)
	if err != nil {
		return "", err
	}
	if len(data) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}
	iv := data[:aes.BlockSize]
	ct := data[aes.BlockSize:]
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	if len(ct)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext not multiple of blocksize")
	}
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ct, ct)
	plain, err := unpad(ct)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func genRSA(bits int, privFile, pubFile string) error {
	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return err
	}
	privBytes := x509.MarshalPKCS1PrivateKey(priv)
	privPem := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes}
	if err := ioutil.WriteFile(privFile, pem.EncodeToMemory(privPem), 0600); err != nil {
		return err
	}
	pubBytes, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return err
	}
	pubPem := &pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}
	return ioutil.WriteFile(pubFile, pem.EncodeToMemory(pubPem), 0644)
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	b, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, errors.New("no pem")
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	b, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, errors.New("no pem")
	}
	pk, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	switch v := pk.(type) {
	case *rsa.PublicKey:
		return v, nil
	default:
		return nil, errors.New("not rsa pub")
	}
}

func signMessage(priv *rsa.PrivateKey, msg []byte) (string, error) {
	h := sha256.Sum256(msg)
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, h[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func verifySignature(pub *rsa.PublicKey, msg []byte, sig64 string) error {
	sig, err := base64.StdEncoding.DecodeString(sig64)
	if err != nil {
		return err
	}
	h := sha256.Sum256(msg)
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, h[:], sig)
}

func cryptoHashSHA256() cryptoHash {
	return cryptoHash(cryptoSHA256)
}

type cryptoHash int

const (
	cryptoSHA256 = 5
)

func (c cryptoHash) HashFunc() cryptoHash { return c }
func (c cryptoHash) String() string       { return "SHA256" }

func buildSelfSigned(certFile, keyFile string, isCA bool) {
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)

	template := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:                  isCA,
		BasicConstraintsValid: true,

		// 🔥 главное — SAN
		DNSNames: []string{"localhost"},
		IPAddresses: []net.IP{
			net.ParseIP("127.0.0.1"),
		},
	}

	derBytes, _ := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)

	certOut, _ := os.Create(certFile)
	pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	certOut.Close()

	keyOut, _ := os.Create(keyFile)
	pem.Encode(keyOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	keyOut.Close()
}

func startTLSServer(certFile, keyFile string, requireClientCert bool) error {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return err
	}
	config := &tls.Config{Certificates: []tls.Certificate{cert}}
	if requireClientCert {
		caCert, err := ioutil.ReadFile(certFile)
		if err != nil {
			return err
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(caCert)
		config.ClientCAs = pool
		config.ClientAuth = tls.RequireAndVerifyClientCert
	}
	ln, err := tls.Listen("tcp", ":8443", config)
	if err != nil {
		return err
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go func(c net.Conn) {
			defer c.Close()
			io.Copy(c, c)
		}(conn)
	}
}

func startTLSClient(addr, serverCertFile, clientCertFile, clientKeyFile string, message string) error {
	rootCAs := x509.NewCertPool()
	b, err := ioutil.ReadFile(serverCertFile)
	if err != nil {
		return err
	}
	rootCAs.AppendCertsFromPEM(b)
	tlsConfig := &tls.Config{RootCAs: rootCAs}
	if clientCertFile != "" && clientKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(clientCertFile, clientKeyFile)
		if err != nil {
			return err
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte(message))
	if err != nil {
		return err
	}
	resp := make([]byte, 1024)
	n, _ := conn.Read(resp)
	fmt.Println("echo:", string(resp[:n]))
	return nil
}

type userRecord struct {
	Username string
	Password string
	Role     string
}

var users = map[string]userRecord{
	"admin": {"admin", "adminpass", "admin"},
	"user":  {"user", "userpass", "user"},
}

var jwtSecret = []byte("supersecret_jwt_key_change")

func createJWT(username, role string, ttl time.Duration) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadStruct := map[string]interface{}{
		"sub":  username,
		"role": role,
		"exp":  time.Now().Add(ttl).Unix(),
	}
	payloadBytes, _ := json.Marshal(payloadStruct)
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	unsigned := header + "." + payload
	h := hmac.New(sha256.New, jwtSecret)
	h.Write([]byte(unsigned))
	sig := base64.RawURLEncoding.EncodeToString(h.Sum(nil))
	return unsigned + "." + sig, nil
}

func verifyJWT(token string) (map[string]interface{}, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token")
	}
	unsigned := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, err
	}
	h := hmac.New(sha256.New, jwtSecret)
	h.Write([]byte(unsigned))
	expected := h.Sum(nil)
	if !hmac.Equal(expected, sig) {
		return nil, errors.New("invalid signature")
	}
	plb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(plb, &payload); err != nil {
		return nil, err
	}
	if exp, ok := payload["exp"].(float64); ok {
		if int64(exp) < time.Now().Unix() {
			return nil, errors.New("expired")
		}
	}
	return payload, nil
}

type session struct {
	User      string
	ExpiresAt time.Time
	CSRFToken string
	Role      string
}

var sessionStore = struct {
	m map[string]session
	sync.RWMutex
}{m: map[string]session{}}

func newSession(w http.ResponseWriter, username, role string) string {
	b := make([]byte, 32)
	rand.Read(b)
	id := base64.RawURLEncoding.EncodeToString(b)
	cs := make([]byte, 32)
	rand.Read(cs)
	csrf := base64.RawURLEncoding.EncodeToString(cs)
	sessionStore.Lock()
	sessionStore.m[id] = session{User: username, ExpiresAt: time.Now().Add(30 * time.Minute), CSRFToken: csrf, Role: role}
	sessionStore.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: id, HttpOnly: true, Path: "/", Expires: time.Now().Add(30 * time.Minute)})
	return id
}

func getSession(r *http.Request) (*session, string, error) {
	c, err := r.Cookie("session_id")
	if err != nil {
		return nil, "", err
	}
	id := c.Value
	sessionStore.RLock()
	s, ok := sessionStore.m[id]
	sessionStore.RUnlock()
	if !ok {
		return nil, "", errors.New("no session")
	}
	if s.ExpiresAt.Before(time.Now()) {
		sessionStore.Lock()
		delete(sessionStore.m, id)
		sessionStore.Unlock()
		return nil, "", errors.New("expired")
	}
	return &s, id, nil
}

func restServer(addr string) error {
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var cred struct {
			User string `json:"user"`
			Pass string `json:"pass"`
		}
		json.NewDecoder(r.Body).Decode(&cred)
		u, ok := users[cred.User]
		if !ok || u.Password != cred.Pass {
			http.Error(w, "unauth", http.StatusUnauthorized)
			return
		}
		token, _ := createJWT(u.Username, u.Role, time.Hour)
		newSession(w, u.Username, u.Role)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})
	authMiddleware := func(next http.HandlerFunc, roles ...string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" {
				http.Error(w, "no auth", http.StatusUnauthorized)
				return
			}
			if !strings.HasPrefix(auth, "Bearer ") {
				http.Error(w, "bad auth", http.StatusUnauthorized)
				return
			}
			token := strings.TrimPrefix(auth, "Bearer ")
			payload, err := verifyJWT(token)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			role := ""
			if v, ok := payload["role"].(string); ok {
				role = v
			}
			allowed := len(roles) == 0
			for _, rr := range roles {
				if rr == role {
					allowed = true
				}
			}
			if !allowed {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
	csrfMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				next(w, r)
				return
			}
			s, _, err := getSession(r)
			if err != nil {
				http.Error(w, "no session", http.StatusUnauthorized)
				return
			}
			token := r.Header.Get("X-CSRF-Token")
			if token == "" || token != s.CSRFToken {
				http.Error(w, "csrf fail", http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
	http.HandleFunc("/admin", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("admin area"))
	}, "admin"))
	http.HandleFunc("/user", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("user area"))
	}, "user", "admin"))
	http.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("public"))
	})
	http.HandleFunc("/profile", authMiddleware(csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		s, _, _ := getSession(r)
		json.NewEncoder(w).Encode(map[string]string{"user": s.User, "role": s.Role, "csrf": s.CSRFToken})
	}), "user", "admin"))
	return http.ListenAndServe(addr, nil)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: <cmd> [args]")
		fmt.Println("cmd: hash verify aes-encrypt aes-decrypt rsa-gen sign verify tls-server tls-client rest-server")
		return
	}
	switch os.Args[1] {
	case "hash":
		fs := flag.NewFlagSet("hash", flag.ExitOnError)
		algo := fs.String("algo", "sha256", "")
		s := fs.String("s", "", "")
		fs.Parse(os.Args[2:])
		h, err := hashString(*algo, *s)
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		fmt.Println(h)
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		algo := fs.String("algo", "sha256", "")
		s := fs.String("s", "", "")
		h := fs.String("h", "", "")
		fs.Parse(os.Args[2:])
		ok, err := verifyHash(*algo, *s, *h)
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		if ok {
			fmt.Println("match")
		} else {
			fmt.Println("mismatch")
		}
	case "aes-encrypt":
		fs := flag.NewFlagSet("aes-encrypt", flag.ExitOnError)
		keyStr := fs.String("key", "", "")
		s := fs.String("s", "", "")
		fs.Parse(os.Args[2:])
		key := sha256.Sum256([]byte(*keyStr))
		c, err := aesEncrypt(key[:], []byte(*s))
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		fmt.Println(c)
	case "aes-decrypt":
		fs := flag.NewFlagSet("aes-decrypt", flag.ExitOnError)
		keyStr := fs.String("key", "", "")
		ct := fs.String("ct", "", "")
		fs.Parse(os.Args[2:])
		key := sha256.Sum256([]byte(*keyStr))
		p, err := aesDecrypt(key[:], *ct)
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		fmt.Println(p)
	case "rsa-gen":
		fs := flag.NewFlagSet("rsa-gen", flag.ExitOnError)
		priv := fs.String("priv", "priv.pem", "")
		pub := fs.String("pub", "pub.pem", "")
		bits := fs.Int("bits", 2048, "")
		fs.Parse(os.Args[2:])
		if err := genRSA(*bits, *priv, *pub); err != nil {
			fmt.Println("err:", err)
			return
		}
		fmt.Println("keys written")
	case "sign":
		fs := flag.NewFlagSet("sign", flag.ExitOnError)
		priv := fs.String("priv", "priv.pem", "")
		msg := fs.String("m", "", "")
		fs.Parse(os.Args[2:])
		pk, err := loadPrivateKey(*priv)
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		sig, err := signMessage(pk, []byte(*msg))
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		fmt.Println(sig)
	case "verify-sign":
		fs := flag.NewFlagSet("verify-sign", flag.ExitOnError)
		pub := fs.String("pub", "pub.pem", "")
		msg := fs.String("m", "", "")
		sig := fs.String("sig", "", "")
		fs.Parse(os.Args[2:])
		pk, err := loadPublicKey(*pub)
		if err != nil {
			fmt.Println("err:", err)
			return
		}
		if err := verifySignature(pk, []byte(*msg), *sig); err != nil {
			fmt.Println("invalid:", err)
			return
		}
		fmt.Println("valid")
	case "tls-server":
		fs := flag.NewFlagSet("tls-server", flag.ExitOnError)
		cert := fs.String("cert", "server.crt", "")
		key := fs.String("key", "server.key", "")
		mutual := fs.Bool("mutual", false, "")
		gen := fs.Bool("gen", false, "")
		fs.Parse(os.Args[2:])
		if *gen {
			buildSelfSigned(*cert, *key, false)
		}
		if err := startTLSServer(*cert, *key, *mutual); err != nil {
			fmt.Println("err:", err)
		}
	case "tls-client":
		fs := flag.NewFlagSet("tls-client", flag.ExitOnError)
		addr := fs.String("addr", "localhost:8443", "")
		serverCert := fs.String("servercert", "server.crt", "")
		clientCert := fs.String("clientcert", "", "")
		clientKey := fs.String("clientkey", "", "")
		msg := fs.String("m", "hello", "")
		fs.Parse(os.Args[2:])
		if err := startTLSClient(*addr, *serverCert, *clientCert, *clientKey, *msg); err != nil {
			fmt.Println("err:", err)
		}
	case "rest-server":
		fs := flag.NewFlagSet("rest-server", flag.ExitOnError)
		addr := fs.String("addr", ":8080", "")
		fs.Parse(os.Args[2:])
		if err := restServer(*addr); err != nil {
			fmt.Println("err:", err)
		}
	default:
		fmt.Println("unknown cmd")
	}
}
