package server

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"engine5/internal/common"
	"fmt"
	"strings"
	"time"
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	AuthSecret     []byte
	RequireAuth    bool
	TokenExpiry    time.Duration
	AllowedClients map[string]ClientPermissions
}

// ClientPermissions defines what a client can do
type ClientPermissions struct {
	CanPublish      bool     `json:"can_publish"`
	CanSubscribe    bool     `json:"can_subscribe"`
	CanRequest      bool     `json:"can_request"`
	AllowedSubjects []string `json:"allowed_subjects"`
	RateLimit       int      `json:"rate_limit"` // requests per minute
}

// AuthToken represents a JWT-like token
type AuthToken struct {
	ClientID    string            `json:"client_id"`
	Permissions ClientPermissions `json:"permissions"`
	IssuedAt    time.Time         `json:"issued_at"`
	ExpiresAt   time.Time         `json:"expires_at"`
}

// AuthenticatedClient extends ConnectedClient with auth info
type AuthenticatedClient struct {
	*ConnectedClient
	Token       *AuthToken
	RateLimiter *RateLimiter
	IsAuth      bool
}

func commandToAction(command string) string {
	switch command {
	case CtEvent, CtRetryEvent:
		return "publish"
	case CtListen:
		return "subscribe"
	case CtRequest:
		return "request"
	default:
		return ""
	}
}

// AuthorizePayload performs auth, permission, and rate-limit checks for incoming payloads.
func (connCl *ConnectedClient) AuthorizePayload(pl Payload) error {
	if connCl == nil || connCl.operator == nil || connCl.operator.authConfig == nil {
		return nil
	}

	if !connCl.operator.authConfig.RequireAuth {
		return nil
	}

	action := commandToAction(pl.Command)
	if action == "" {
		return nil
	}

	if connCl.authClient == nil {
		return fmt.Errorf("authentication required")
	}

	return connCl.authClient.EnsureAuthorized(action, pl.Subject)
}

// RateLimiter, son timeWindow içinde en fazla limit kadar isteğe izin verir.
// Yalnızca client'ın okuma goroutine'inden kullanılır.
type RateLimiter struct {
	start      time.Time
	accepted   []time.Duration // kabul zamanları, start'a göre ve sıralı
	head       int             // pencere içindeki ilk kayıt
	limit      int
	timeWindow time.Duration
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(limit int) *RateLimiter {
	return &RateLimiter{
		start:      time.Now(),
		limit:      limit,
		timeWindow: time.Minute,
	}
}

// Allow checks if request is allowed
func (rl *RateLimiter) Allow() bool {
	return rl.allowAt(time.Since(rl.start))
}

func (rl *RateLimiter) allowAt(now time.Duration) bool {
	for rl.head < len(rl.accepted) && now-rl.accepted[rl.head] >= rl.timeWindow {
		rl.head++
	}
	if len(rl.accepted)-rl.head >= rl.limit {
		return false
	}
	// Dizi dolduysa ve en az yarısı eskidiyse yeni yer ayırmak yerine başa kaydır.
	if len(rl.accepted) == cap(rl.accepted) && rl.head > 0 && rl.head >= len(rl.accepted)/2 {
		n := copy(rl.accepted, rl.accepted[rl.head:])
		rl.accepted, rl.head = rl.accepted[:n], 0
	}
	rl.accepted = append(rl.accepted, now)
	return true
}

// LoadAuthConfig loads authentication configuration
func LoadAuthConfig() *AuthConfig {
	serverCfg := common.GetServerConfig()
	secret := serverCfg.Auth.Secret
	if secret == "" {
		secret = generateRandomSecret()
		fmt.Printf("Generated new AUTH_SECRET: %s\n", secret)
	}

	config := &AuthConfig{
		AuthSecret:     []byte(secret),
		RequireAuth:    serverCfg.Auth.RequireAuth,
		TokenExpiry:    time.Hour * 24, // 24 hours default
		AllowedClients: make(map[string]ClientPermissions),
	}

	// Load client permissions from environment or config file
	clientsConfig := serverCfg.Auth.ClientPermissionsJSON
	if clientsConfig != "" {
		json.Unmarshal([]byte(clientsConfig), &config.AllowedClients)
	} else {
		// Default permissions
		config.AllowedClients["default"] = ClientPermissions{
			CanPublish:      true,
			CanSubscribe:    true,
			CanRequest:      true,
			AllowedSubjects: []string{"*"}, // all subjects
			RateLimit:       60,            // 60 requests per minute
		}
	}

	return config
}

// ValidateAuthKey validates the provided auth key against configured keys
// TLS already handles encryption, so we only need simple key validation
func (ac *AuthConfig) ValidateAuthKey(authKey string, clientID string) (ClientPermissions, error) {
	if authKey == "" {
		return ClientPermissions{}, fmt.Errorf("auth key is required")
	}

	// Check if auth key matches the secret (simple validation)
	if authKey != string(ac.AuthSecret) {
		return ClientPermissions{}, fmt.Errorf("invalid auth key")
	}

	// Get permissions for the client
	permissions, exists := ac.AllowedClients[clientID]
	if !exists {
		permissions = ac.AllowedClients["default"]
	}

	return permissions, nil
}

// CheckPermission checks if client has permission for an action
func (ac *AuthenticatedClient) CheckPermission(action string, subject string) bool {
	if !ac.IsAuth {
		return false
	}

	switch action {
	case "publish":
		if !ac.Token.Permissions.CanPublish {
			return false
		}
	case "subscribe":
		if !ac.Token.Permissions.CanSubscribe {
			return false
		}
	case "request":
		if !ac.Token.Permissions.CanRequest {
			return false
		}
	}

	// Check subject permissions
	for _, allowedSubject := range ac.Token.Permissions.AllowedSubjects {
		if allowedSubject == "*" || allowedSubject == subject {
			return true
		}
		// Simple wildcard matching
		if strings.HasSuffix(allowedSubject, "*") {
			prefix := strings.TrimSuffix(allowedSubject, "*")
			if strings.HasPrefix(subject, prefix) {
				return true
			}
		}
	}

	return false
}

// EnsureAuthorized enforces auth state, token validity, permission checks and rate limits.
func (ac *AuthenticatedClient) EnsureAuthorized(action string, subject string) error {
	if ac == nil || !ac.IsAuth || ac.Token == nil {
		return fmt.Errorf("client is not authenticated")
	}

	if !ac.Token.ExpiresAt.IsZero() && time.Now().After(ac.Token.ExpiresAt) {
		return fmt.Errorf("authentication token expired")
	}

	if ac.RateLimiter != nil && !ac.RateLimiter.Allow() {
		return fmt.Errorf("rate limit exceeded")
	}

	if !ac.CheckPermission(action, subject) {
		return fmt.Errorf("permission denied for action: %s", action)
	}

	return nil
}

func generateRandomSecret() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}
