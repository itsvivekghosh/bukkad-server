package oauth2

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/github"
	"gorm.io/gorm"
)

var (
	ErrInvalidState      = errors.New("invalid OAuth2 state")
	ErrCodeExpired       = errors.New("authorization code expired")
	ErrInvalidProvider   = errors.New("unsupported OAuth2 provider")
	ErrAccountNotLinked  = errors.New("account not linked to OAuth2 provider")
)

type Provider string

const (
	ProviderGoogle  Provider = "google"
	ProviderGitHub  Provider = "github"
	ProviderApple   Provider = "apple"
	ProviderMicrosoft Provider = "microsoft"
)

type Config struct {
	Provider     Provider
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

var providerEndpoints = map[Provider]oauth2.Endpoint{
	ProviderGoogle:  google.Endpoint,
	ProviderGitHub:  github.Endpoint,
}

func GetProviderConfig(provider Provider, clientID, clientSecret, redirectURL string, scopes []string) *Config {
	_, ok := providerEndpoints[provider]
	if !ok {
		return nil
	}

	defaultScopes := []string{"openid", "profile", "email"}
	if len(scopes) > 0 {
		defaultScopes = scopes
	}

	return &Config{
		Provider:     provider,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       defaultScopes,
	}
}

func (c *Config) OAuth2Config() *oauth2.Config {
	endpoint, ok := providerEndpoints[c.Provider]
	if !ok {
		endpoint = oauth2.Endpoint{}
	}

	return &oauth2.Config{
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		RedirectURL:  c.RedirectURL,
		Scopes:       c.Scopes,
		Endpoint:     endpoint,
	}
}

type StateManager struct {
	states map[string]*oauth2State
	mu     sync.RWMutex
	ttl    time.Duration
}

type oauth2State struct {
	State       string
	Provider    Provider
	CodeVerifier string
	RedirectURI string
	CreatedAt   time.Time
}

func NewStateManager(ttl time.Duration) *StateManager {
	sm := &StateManager{
		states: make(map[string]*oauth2State),
		ttl:    ttl,
	}
	go sm.cleanup()
	return sm
}

func (sm *StateManager) GenerateState(provider Provider, redirectURI string) (string, string, error) {
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		return "", "", err
	}
	state := base64.URLEncoding.EncodeToString(stateBytes)

	verifierBytes := make([]byte, 32)
	if _, err := rand.Read(verifierBytes); err != nil {
		return "", "", err
	}
	codeVerifier := base64.URLEncoding.EncodeToString(verifierBytes)

	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.states[state] = &oauth2State{
		State:         state,
		Provider:      provider,
		CodeVerifier:  codeVerifier,
		RedirectURI:   redirectURI,
		CreatedAt:     time.Now(),
	}

	return state, codeVerifier, nil
}

func (sm *StateManager) ValidateState(state string) (*oauth2State, error) {
	sm.mu.RLock()
	oauth2State, ok := sm.states[state]
	sm.mu.RUnlock()

	if !ok {
		return nil, ErrInvalidState
	}

	if time.Since(oauth2State.CreatedAt) > sm.ttl {
		sm.mu.Lock()
		delete(sm.states, state)
		sm.mu.Unlock()
		return nil, ErrCodeExpired
	}

	sm.mu.Lock()
	delete(sm.states, state)
	sm.mu.Unlock()

	return oauth2State, nil
}

func (sm *StateManager) cleanup() {
	ticker := time.NewTicker(sm.ttl)
	defer ticker.Stop()

	for range ticker.C {
		sm.mu.Lock()
		now := time.Now()
		for state, oauth2State := range sm.states {
			if now.Sub(oauth2State.CreatedAt) > sm.ttl {
				delete(sm.states, state)
			}
		}
		sm.mu.Unlock()
	}
}

type OAuth2Service struct {
	db         *gorm.DB
	configs    map[Provider]*Config
	stateMgr   *StateManager
}

func NewOAuth2Service(db *gorm.DB) *OAuth2Service {
	return &OAuth2Service{
		db:       db,
		configs:  make(map[Provider]*Config),
		stateMgr: NewStateManager(10 * time.Minute),
	}
}

func (s *OAuth2Service) RegisterProvider(config *Config) {
	s.configs[config.Provider] = config
}

func (s *OAuth2Service) GetAuthURL(ctx context.Context, provider Provider, redirectURI string) (string, string, error) {
	config, ok := s.configs[provider]
	if !ok {
		return "", "", ErrInvalidProvider
	}

	state, codeVerifier, err := s.stateMgr.GenerateState(provider, redirectURI)
	if err != nil {
		return "", "", err
	}

	oauth2Config := config.OAuth2Config()
	authURL := oauth2Config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(codeVerifier))

	return authURL, codeVerifier, nil
}

func (s *OAuth2Service) HandleCallback(ctx context.Context, provider Provider, code, codeVerifier string) (*oauth2.Token, error) {
	_, err := s.stateMgr.ValidateState(codeVerifier)
	if err != nil {
		return nil, err
	}

	config, ok := s.configs[provider]
	if !ok {
		return nil, ErrInvalidProvider
	}

	oauth2Config := config.OAuth2Config()
	token, err := oauth2Config.Exchange(ctx, code, oauth2.SetAuthURLParam("code_verifier", codeVerifier))
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *OAuth2Service) LinkAccount(ctx context.Context, userID uuid.UUID, provider Provider, token *oauth2.Token) error {
	// Implementation would store the token in database linked to user
	return nil
}

func (s *OAuth2Service) UnlinkAccount(ctx context.Context, userID uuid.UUID, provider Provider) error {
	// Implementation would remove the linked account
	return nil
}