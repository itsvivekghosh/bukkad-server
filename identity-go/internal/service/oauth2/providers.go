package oauth2

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type OAuth2Provider interface {
	GetAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*ProviderTokens, error)
	GetUserInfo(ctx context.Context, accessToken string) (*ProviderUserInfo, error)
	GetName() string
}

type ProviderTokens struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	ExpiresIn    int
	TokenType    string
	Scope        string
}

type ProviderUserInfo struct {
	ProviderID string
	Email      string
	Name       string
	Picture    string
}

type GoogleProvider struct {
	clientID     string
	clientSecret string
	redirectURI  string
	scopes       []string
}

func NewGoogleProvider(clientID, clientSecret, redirectURI string) *GoogleProvider {
	return &GoogleProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       []string{"openid", "email", "profile"},
	}
}

func (p *GoogleProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(p.scopes, " "))
	params.Set("state", state)
	params.Set("access_type", "offline")
	params.Set("prompt", "consent")
	return "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
}

func (p *GoogleProvider) ExchangeCode(ctx context.Context, code string) (*ProviderTokens, error) {
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("redirect_uri", p.redirectURI)
	data.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, "POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		TokenType    string `json:"token_type"`
		Scope        string `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderTokens{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		TokenType:    result.TokenType,
		Scope:        result.Scope,
	}, nil
}

func (p *GoogleProvider) GetUserInfo(ctx context.Context, accessToken string) (*ProviderUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		VerifiedEmail bool   `json:"verified_email"`
		Name          string `json:"name"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Picture       string `json:"picture"`
		Locale        string `json:"locale"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderUserInfo{
		ProviderID: result.ID,
		Email:      result.Email,
		Name:       result.Name,
		Picture:    result.Picture,
	}, nil
}

func (p *GoogleProvider) GetName() string {
	return "google"
}

type GitHubProvider struct {
	clientID     string
	clientSecret string
	redirectURI  string
	scopes       []string
}

func NewGitHubProvider(clientID, clientSecret, redirectURI string) *GitHubProvider {
	return &GitHubProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       []string{"read:user", "user:email"},
	}
}

func (p *GitHubProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(p.scopes, " "))
	params.Set("state", state)
	return "https://github.com/login/oauth/authorize?" + params.Encode()
}

func (p *GitHubProvider) ExchangeCode(ctx context.Context, code string) (*ProviderTokens, error) {
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("redirect_uri", p.redirectURI)
	data.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, "POST", "https://github.com/login/oauth/access_token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		TokenType    string `json:"token_type"`
		Scope        string `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderTokens{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		TokenType:    result.TokenType,
		Scope:        result.Scope,
	}, nil
}

func (p *GitHubProvider) GetUserInfo(ctx context.Context, accessToken string) (*ProviderUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		ID        int    `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderUserInfo{
		ProviderID: fmt.Sprintf("%d", result.ID),
		Email:      result.Email,
		Name:       result.Name,
		Picture:    result.AvatarURL,
	}, nil
}

func (p *GitHubProvider) GetName() string {
	return "github"
}

// AppleProvider for Sign in with Apple
type AppleProvider struct {
	clientID     string
	clientSecret string
	redirectURI  string
	scopes       []string
}

func NewAppleProvider(clientID, clientSecret, redirectURI string) *AppleProvider {
	return &AppleProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       []string{"name", "email"},
	}
}

func (p *AppleProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(p.scopes, " "))
	params.Set("state", state)
	return "https://appleid.apple.com/auth/authorize?" + params.Encode()
}

func (p *AppleProvider) ExchangeCode(ctx context.Context, code string) (*ProviderTokens, error) {
	// Apple requires a signed JWT as client_secret. In production the caller
	// supplies a pre-generated JWT via clientSecret; here we send it as-is.
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("redirect_uri", p.redirectURI)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://appleid.apple.com/auth/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("apple token exchange failed: status %d", resp.StatusCode)
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
		ExpiresIn    int    `json:"expires_in"`
		TokenType    string `json:"token_type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderTokens{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		IDToken:      result.IDToken,
		ExpiresIn:    result.ExpiresIn,
		TokenType:    result.TokenType,
	}, nil
}

func (p *AppleProvider) GetUserInfo(ctx context.Context, accessToken string) (*ProviderUserInfo, error) {
	// Apple returns identity claims in the ID token (JWT). The accessToken
	// passed here is the id_token from the token exchange.
	claims, err := decodeJWTClaims(accessToken)
	if err != nil {
		return nil, err
	}
	userID, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)
	return &ProviderUserInfo{
		ProviderID: userID,
		Email:      email,
	}, nil
}

// decodeJWTClaims decodes the payload of a JWT without verifying the signature
// (signature verification is handled by the token exchange over TLS with Apple).
func decodeJWTClaims(token string) (map[string]interface{}, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid id_token format")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode id_token payload: %w", err)
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}
	return claims, nil
}

func (p *AppleProvider) GetName() string {
	return "apple"
}

// MicrosoftProvider for Azure AD / Microsoft
type MicrosoftProvider struct {
	clientID     string
	clientSecret string
	redirectURI  string
	scopes       []string
	tenantID     string
}

func NewMicrosoftProvider(clientID, clientSecret, redirectURI, tenantID string) *MicrosoftProvider {
	return &MicrosoftProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       []string{"openid", "profile", "email"},
		tenantID:     tenantID,
	}
}

func (p *MicrosoftProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(p.scopes, " "))
	params.Set("state", state)
	params.Set("response_mode", "form_post")
	return fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize?%s", p.tenantID, params.Encode())
}

func (p *MicrosoftProvider) ExchangeCode(ctx context.Context, code string) (*ProviderTokens, error) {
	data := url.Values{}
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("redirect_uri", p.redirectURI)
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", p.tenantID), strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		TokenType    string `json:"token_type"`
		Scope        string `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderTokens{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		TokenType:    result.TokenType,
		Scope:        result.Scope,
	}, nil
}

func (p *MicrosoftProvider) GetUserInfo(ctx context.Context, accessToken string) (*ProviderUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://graph.microsoft.com/v1.0/me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		ID              string `json:"id"`
		DisplayName     string `json:"displayName"`
		Mail            string `json:"mail"`
		UserPrincipalName string `json:"userPrincipalName"`
		GivenName       string `json:"givenName"`
		Surname         string `json:"surname"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	email := result.Mail
	if email == "" {
		email = result.UserPrincipalName
	}

	return &ProviderUserInfo{
		ProviderID: result.ID,
		Email:      email,
		Name:       result.DisplayName,
	}, nil
}

func (p *MicrosoftProvider) GetName() string {
	return "microsoft"
}

// FacebookProvider
type FacebookProvider struct {
	clientID     string
	clientSecret string
	redirectURI  string
	scopes       []string
}

func NewFacebookProvider(clientID, clientSecret, redirectURI string) *FacebookProvider {
	return &FacebookProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       []string{"email", "public_profile"},
	}
}

func (p *FacebookProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(p.scopes, " "))
	params.Set("state", state)
	return "https://www.facebook.com/v18.0/dialog/oauth?" + params.Encode()
}

func (p *FacebookProvider) ExchangeCode(ctx context.Context, code string) (*ProviderTokens, error) {
	data := url.Values{}
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("redirect_uri", p.redirectURI)
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://graph.facebook.com/v18.0/oauth/access_token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderTokens{
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
	}, nil
}

func (p *FacebookProvider) GetUserInfo(ctx context.Context, accessToken string) (*ProviderUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://graph.facebook.com/me?fields=id,name,email,picture", nil)
	if err != nil {
		return nil, err
	}
req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Email   string `json:"email"`
		Picture struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		} `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &ProviderUserInfo{
		ProviderID: result.ID,
		Email:      result.Email,
		Name:       result.Name,
		Picture:    result.Picture.Data.URL,
	}, nil
}

func (p *FacebookProvider) GetName() string {
	return "facebook"
}

// OAuth2ProviderRegistry manages multiple OAuth2 providers
type OAuth2ProviderRegistry struct {
	providers map[string]OAuth2Provider
	mu        sync.RWMutex
}

func NewOAuth2ProviderRegistry() *OAuth2ProviderRegistry {
	return &OAuth2ProviderRegistry{
		providers: make(map[string]OAuth2Provider),
	}
}

func (r *OAuth2ProviderRegistry) Register(provider OAuth2Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[provider.GetName()] = provider
}

func (r *OAuth2ProviderRegistry) Get(providerName string) (OAuth2Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	provider, ok := r.providers[providerName]
	return provider, ok
}

func (r *OAuth2ProviderRegistry) GetAuthURL(providerName, state string) (string, error) {
	r.mu.RLock()
	provider, ok := r.providers[providerName]
	r.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("provider not found: %s", providerName)
	}
	return provider.GetAuthURL(state), nil
}

func (r *OAuth2ProviderRegistry) ExchangeCode(ctx context.Context, providerName, code string) (*ProviderTokens, error) {
	r.mu.RLock()
	provider, ok := r.providers[providerName]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}
	return provider.ExchangeCode(ctx, code)
}

func (r *OAuth2ProviderRegistry) GetUserInfo(ctx context.Context, providerName, accessToken string) (*ProviderUserInfo, error) {
	r.mu.RLock()
	provider, ok := r.providers[providerName]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}
	return provider.GetUserInfo(ctx, accessToken)
}