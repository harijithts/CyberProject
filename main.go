package main

import (
	"crypto/rand"
	p "demo/spake2p"
	"encoding/base64"
	"filippo.io/edwards25519"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"log"
	"net/http"
	"regexp"
	"sync"
	"time"
)

const address = "127.0.0.1:8080"
const cookie = "relay"
const lifetime = 900
const siteOrigin = "https://cyberproject.0003600.xyz"
const localOrigin = "http://127.0.0.1:8080"
const backendHost = "cyberprojectbackend.0003600.xyz"

var public = p.DerivePublicParameter()
var pool = sync.Pool{New: func() any { return new(edwards25519.Point) }}

type account struct {
	salt   string
	record p.ServerSecrets
}
type ticket struct {
	name    string
	expires time.Time
	proof   *p.ServerSpake2pData
}

var accounts = map[string]account{}
var pending = map[string]ticket{}
var sessions = map[string]ticket{}
var mu sync.Mutex
var limit = rate.NewLimiter(10, 30)
var username = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

type request struct {
	Name, Salt, ID string
	Record, U, K2  []byte
}

func prune() {
	now := time.Now()
	for _, store := range []map[string]ticket{pending, sessions} {
		for id, t := range store {
			if !now.Before(t.expires) {
				delete(store, id)
			}
		}
	}
}
func guard(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !limit.Allow() {
		c.AbortWithStatus(429)
		return
	}
	var r request
	if c.Request.Method == "POST" {
		if (c.GetHeader("Origin") != siteOrigin && c.GetHeader("Origin") != localOrigin) || c.ContentType() != "application/json" {
			c.AbortWithStatus(403)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
		if c.ShouldBindJSON(&r) != nil {
			c.AbortWithStatus(400)
			return
		}
		c.Set("input", r)
	}
	mu.Lock()
	defer mu.Unlock()
	prune()
	c.Next()
}
func register(c *gin.Context) {
	r := c.MustGet("input").(request)
	salt, err := base64.StdEncoding.Strict().DecodeString(r.Salt)
	record, e := p.ParseRecord(r.Record)
	if !username.MatchString(r.Name) || err != nil || len(salt) != 16 || len(r.Salt) != 24 || e != nil {
		c.Status(400)
		return
	}
	if _, ok := accounts[r.Name]; ok {
		c.Status(409)
		return
	}
	if len(accounts) >= 1000 {
		c.Status(503)
		return
	}
	accounts[r.Name] = account{r.Salt, record}
	c.Status(204)
}
func parameters(c *gin.Context) {
	a, ok := accounts[c.MustGet("input").(request).Name]
	if !ok {
		c.Status(401)
		return
	}
	c.JSON(200, gin.H{"salt": a.salt, "a": public.Bytes()})
}
func start(c *gin.Context) {
	r := c.MustGet("input").(request)
	a, ok := accounts[r.Name]
	u, err := p.Point(r.U)
	if !ok || err != nil {
		c.Status(401)
		return
	}
	s := p.ServerInitSpake2p(&pool, *u, a.record, &public, []byte(r.Name), []byte("relay.local"), []byte(a.salt))
	id := rand.Text()
	pending[id] = ticket{r.Name, time.Now().Add(time.Minute), s}
	c.JSON(200, gin.H{"id": id, "v": s.V(), "k1": s.K1()})
}
func finish(c *gin.Context) {
	r := c.MustGet("input").(request)
	t, ok := pending[r.ID]
	delete(pending, r.ID)
	if !ok || len(r.K2) != 64 || !p.ServerValidateK2([64]byte(r.K2), t.proof) {
		c.Status(401)
		return
	}
	old, _ := c.Cookie(cookie)
	delete(sessions, old)
	id := rand.Text()
	sessions[id] = ticket{t.name, time.Now().Add(lifetime * time.Second), nil}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookie, id, lifetime, "/", "", c.Request.Host != address, true)
	c.Status(204)
}
func session(c *gin.Context) {
	id, _ := c.Cookie(cookie)
	t, ok := sessions[id]
	if !ok {
		c.Status(401)
		return
	}
	c.JSON(200, gin.H{"name": t.name, "expires": t.expires})
}
func logout(c *gin.Context) {
	id, _ := c.Cookie(cookie)
	delete(sessions, id)
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookie, "", -1, "/", "", c.Request.Host != address, true)
	c.Status(204)
}
func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), func(c *gin.Context) {
		if c.Request.Host != address && c.Request.Host != "cyberproject.0003600.xyz" && c.Request.Host != backendHost {
			c.AbortWithStatus(403)
			return
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "default-src 'self'; connect-src 'self' https://"+backendHost+"; script-src 'self' 'wasm-unsafe-eval'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if origin := c.GetHeader("Origin"); origin == siteOrigin || origin == localOrigin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type")
		}
		if c.Request.Method == http.MethodOptions {
			if c.GetHeader("Origin") != siteOrigin && c.GetHeader("Origin") != localOrigin {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
	})
	r.StaticFile("/", "web/dist/index.html")
	r.Static("/assets", "web/dist/assets")
	for _, f := range []string{"client.wasm", "worker.js", "wasm_exec.js"} {
		r.StaticFile("/"+f, "web/dist/"+f)
	}
	r.GET("/healthz", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Status(http.StatusNoContent)
	})
	api := r.Group("/api", guard)
	api.POST("/register", register)
	api.POST("/parameters", parameters)
	api.POST("/start", start)
	api.POST("/finish", finish)
	api.GET("/session", session)
	api.POST("/logout", logout)
	srv := http.Server{Addr: address, Handler: r, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Print("http://" + address)
	log.Fatal(srv.ListenAndServe())
}
