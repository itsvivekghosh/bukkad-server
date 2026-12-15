package channel

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"net/http"
	"strings"
	"time"

	"github.com/bhukkad/notification/internal/domain"
)

type PushChannel struct {
	fcmServiceAccountJSON string
	apnsKeyID             string
	apnsTeamID            string
	apnsPrivateKey        string
	apnsTopic             string
	apnsUseSandbox        bool

	// Internal clients
	fcmClient  *http.Client
	apnsClient *http.Client

	// Cached tokens
	fcmToken     string
	fcmTokenExp  time.Time
	apnsToken    string
	apnsTokenExp time.Time
}

type fcmMessage struct {
	Message struct {
		Token        string            `json:"token"`
		Notification *fcmNotification  `json:"notification,omitempty"`
		Data         map[string]string `json:"data,omitempty"`
		Android      *fcmAndroidConfig `json:"android,omitempty"`
		APNS         *fcmAPNSConfig    `json:"apns,omitempty"`
		Webpush      *fcmWebpushConfig `json:"webpush,omitempty"`
	} `json:"message"`
}

type fcmNotification struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	Image string `json:"image,omitempty"`
}

type fcmAndroidConfig struct {
	CollapseKey           string                  `json:"collapse_key,omitempty"`
	Priority              string                  `json:"priority,omitempty"`
	TTL                   string                  `json:"ttl,omitempty"`
	RestrictedPackageName string                  `json:"restricted_package_name,omitempty"`
	Data                  map[string]string       `json:"data,omitempty"`
	Notification          *fcmAndroidNotification `json:"notification,omitempty"`
}

type fcmAndroidNotification struct {
	Title       string `json:"title,omitempty"`
	Body        string `json:"body,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Color       string `json:"color,omitempty"`
	Sound       string `json:"sound,omitempty"`
	Tag         string `json:"tag,omitempty"`
	ClickAction string `json:"click_action,omitempty"`
	ChannelID   string `json:"channel_id,omitempty"`
}

type fcmAPNSConfig struct {
	Headers map[string]string `json:"headers,omitempty"`
	Payload map[string]any    `json:"payload,omitempty"`
}

type fcmWebpushConfig struct {
	Headers map[string]string `json:"headers,omitempty"`
	Data    map[string]string `json:"data,omitempty"`
}

type apnsPayload struct {
	Aps map[string]any `json:"aps"`
}

type apnsAlert struct {
	Title       string   `json:"title,omitempty"`
	Body        string   `json:"body,omitempty"`
	Subtitle    string   `json:"subtitle,omitempty"`
	LocKey      string   `json:"loc-key,omitempty"`
	LocArgs     []string `json:"loc-args,omitempty"`
	LaunchImage string   `json:"launch-image,omitempty"`
}

func NewPushChannel(fcmServiceAccountJSON, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic string) *PushChannel {
	return &PushChannel{
		fcmServiceAccountJSON: fcmServiceAccountJSON,
		apnsKeyID:             apnsKeyID,
		apnsTeamID:            apnsTeamID,
		apnsPrivateKey:        apnsPrivateKey,
		apnsTopic:             apnsTopic,
		apnsUseSandbox:        false,
		fcmClient: &http.Client{
			Timeout:   10 * time.Second,
			Transport: platformhttp.GetSharedTransport(),
		},
		apnsClient: &http.Client{
			Timeout:   10 * time.Second,
			Transport: platformhttp.GetSharedTransport(),
		},
	}
}

// WithSandbox enables APNs sandbox mode (for development)
func (c *PushChannel) WithSandbox(useSandbox bool) *PushChannel {
	c.apnsUseSandbox = useSandbox
	return c
}

func (c *PushChannel) Send(ctx context.Context, notification *domain.Notification) error {
	if notification.Recipient.DeviceToken == "" {
		return fmt.Errorf("device token required for push notification")
	}

	// Determine platform (FCM for Android, APNs for iOS)
	platform := notification.Recipient.Platform
	if platform == "" {
		platform = "android" // default
	}

	if strings.EqualFold(platform, "android") || platform == "" {
		return c.sendFCM(ctx, notification)
	}
	return c.sendAPNs(ctx, notification)
}

func (c *PushChannel) sendFCM(ctx context.Context, notification *domain.Notification) error {
	if c.fcmServiceAccountJSON == "" {
		return fmt.Errorf("FCM service account JSON not configured")
	}

	// Get access token
	token, err := c.getFCMToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to get FCM token: %w", err)
	}

	// Build FCM message
	msg := c.buildFCMMessage(notification)

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal FCM message: %w", err)
	}

	// Send to FCM
	req, err := http.NewRequestWithContext(ctx, "POST", "https://fcm.googleapis.com/v1/projects/"+c.getFCMProjectID()+"/messages:send", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create FCM request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.fcmClient.Do(req)
	if err != nil {
		return fmt.Errorf("FCM request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := platformhttp.ReadBounded(resp.Body, 1<<20)
	if err != nil {
		return fmt.Errorf("failed to read upstream response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("FCM error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *PushChannel) sendAPNs(ctx context.Context, notification *domain.Notification) error {
	if c.apnsPrivateKey == "" || c.apnsKeyID == "" || c.apnsTeamID == "" || c.apnsTopic == "" {
		return fmt.Errorf("APNs credentials not fully configured")
	}

	// Get APNs token
	token, err := c.getAPNSToken()
	if err != nil {
		return fmt.Errorf("failed to get APNs token: %w", err)
	}

	// Build APNs payload
	payload := c.buildAPNSPayload(notification)

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal APNs payload: %w", err)
	}

	// Determine APNs URL
	apnsURL := "https://api.push.apple.com/3/device/" + notification.Recipient.DeviceToken
	if c.apnsUseSandbox {
		apnsURL = "https://api.sandbox.push.apple.com/3/device/" + notification.Recipient.DeviceToken
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apnsURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create APNs request: %w", err)
	}

	req.Header.Set("Authorization", "bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apns-topic", c.apnsTopic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")

	resp, err := c.apnsClient.Do(req)
	if err != nil {
		return fmt.Errorf("APNs request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := platformhttp.ReadBounded(resp.Body, 1<<20)
	if err != nil {
		return fmt.Errorf("failed to read upstream response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("APNs error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *PushChannel) getFCMToken(ctx context.Context) (string, error) {
	if c.fcmToken != "" && time.Now().Before(c.fcmTokenExp) {
		return c.fcmToken, nil
	}

	// Parse service account JSON
	var sa struct {
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
	}
	if err := json.Unmarshal([]byte(c.fcmServiceAccountJSON), &sa); err != nil {
		return "", fmt.Errorf("invalid service account JSON: %w", err)
	}

	// Create JWT
	now := time.Now()
	exp := now.Add(55 * time.Minute)

	claims := map[string]interface{}{
		"iss":   sa.ClientEmail,
		"scope": "https://www.googleapis.com/auth/firebase.messaging",
		"aud":   "https://oauth2.googleapis.com/token",
		"iat":   now.Unix(),
		"exp":   exp.Unix(),
	}

	header := map[string]string{"alg": "RS256", "typ": "JWT"}
	headerBytes, _ := json.Marshal(header)
	claimsBytes, _ := json.Marshal(claims)

	headerB64 := base64.RawURLEncoding.EncodeToString(headerBytes)
	claimsB64 := base64.RawURLEncoding.EncodeToString(claimsBytes)

	unsigned := headerB64 + "." + claimsB64

	// Sign with private key
	privateKey, err := parsePrivateKey(sa.PrivateKey)
	if err != nil {
		return "", err
	}

	sig, err := signRS256(privateKey, []byte(unsigned))
	if err != nil {
		return "", err
	}

	sigB64 := base64.RawURLEncoding.EncodeToString(sig)
	jwt := unsigned + "." + sigB64

	// Exchange for access token
	form := map[string]string{
		"grant_type": "urn:ietf:params:oauth:grant-type:jwt-bearer",
		"assertion":  jwt,
	}

	formData := new(bytes.Buffer)
	for k, v := range form {
		formData.WriteString(k + "=" + v + "&")
	}

	req, _ := http.NewRequestWithContext(ctx, "POST", "https://oauth2.googleapis.com/token", formData)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.fcmClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := platformhttp.ReadBounded(resp.Body, 1<<20)
	if err != nil {
		return "", fmt.Errorf("failed to read upstream response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("token exchange failed: %s", string(body))
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	json.Unmarshal(body, &result)

	c.fcmToken = result.AccessToken
	c.fcmTokenExp = time.Now().Add(time.Duration(result.ExpiresIn-60) * time.Second)

	return c.fcmToken, nil
}

func (c *PushChannel) getFCMProjectID() string {
	var sa struct {
		ProjectID string `json:"project_id"`
	}
	json.Unmarshal([]byte(c.fcmServiceAccountJSON), &sa)
	return sa.ProjectID
}

func (c *PushChannel) getAPNSToken() (string, error) {
	if c.apnsToken != "" && time.Now().Before(c.apnsTokenExp) {
		return c.apnsToken, nil
	}

	// Parse private key
	privateKey, err := parsePrivateKey(c.apnsPrivateKey)
	if err != nil {
		return "", err
	}

	// Create JWT for APNs
	now := time.Now()
	exp := now.Add(55 * time.Minute)

	claims := map[string]interface{}{
		"iss": c.apnsTeamID,
		"iat": now.Unix(),
		"exp": exp.Unix(),
	}

	header := map[string]string{"alg": "ES256", "kid": c.apnsKeyID}
	headerBytes, _ := json.Marshal(header)
	claimsBytes, _ := json.Marshal(claims)

	headerB64 := base64.RawURLEncoding.EncodeToString(headerBytes)
	claimsB64 := base64.RawURLEncoding.EncodeToString(claimsBytes)

	unsigned := headerB64 + "." + claimsB64

	sig, err := signES256(privateKey, []byte(unsigned))
	if err != nil {
		return "", err
	}

	sigB64 := base64.RawURLEncoding.EncodeToString(sig)
	jwt := unsigned + "." + sigB64

	c.apnsToken = jwt
	c.apnsTokenExp = time.Now().Add(50 * time.Minute)

	return c.apnsToken, nil
}

func (c *PushChannel) buildFCMMessage(notification *domain.Notification) *fcmMessage {
	msg := &fcmMessage{}
	msg.Message.Token = notification.Recipient.DeviceToken

	// Notification payload
	if notification.Subject != "" || notification.Body != "" {
		msg.Message.Notification = &fcmNotification{
			Title: notification.Subject,
			Body:  notification.Body,
		}
	}

	// Data payload
	if notification.Data != nil {
		data := make(map[string]string)
		for k, v := range notification.Data {
			data[k] = fmt.Sprintf("%v", v)
		}
		msg.Message.Data = data
	}

	// Android config
	msg.Message.Android = &fcmAndroidConfig{
		Priority: "high",
		Data: func() map[string]string {
			if notification.Data == nil {
				return nil
			}
			data := make(map[string]string)
			for k, v := range notification.Data {
				data[k] = fmt.Sprintf("%v", v)
			}
			return data
		}(),
	}
	if notification.Subject != "" || notification.Body != "" {
		msg.Message.Android.Notification = &fcmAndroidNotification{
			Title: notification.Subject,
			Body:  notification.Body,
		}
	}

	// APNs config for iOS devices
	if notification.Recipient.Platform == "ios" {
		apnsPayload := c.buildAPNSPayload(notification)
		payloadMap := make(map[string]any)
		payloadMap["aps"] = apnsPayload.Aps
		msg.Message.APNS = &fcmAPNSConfig{
			Payload: payloadMap,
		}
	}

	return msg
}

func (c *PushChannel) buildAPNSPayload(notification *domain.Notification) *apnsPayload {
	aps := map[string]any{
		"alert": map[string]any{
			"title": notification.Subject,
			"body":  notification.Body,
		},
		"sound": "default",
		"badge": 1,
	}

	// Add custom data
	if notification.Data != nil {
		for k, v := range notification.Data {
			aps[k] = v
		}
	}

	return &apnsPayload{Aps: aps}
}

func parsePrivateKey(pemStr string) (crypto.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to parse PEM block")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
	}
	return key, nil
}

func signRS256(privateKey crypto.PrivateKey, data []byte) ([]byte, error) {
	rsaKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not RSA")
	}
	return rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, data)
}

func signES256(privateKey crypto.PrivateKey, data []byte) ([]byte, error) {
	ecdsaKey, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not ECDSA")
	}
	r, s, err := ecdsa.Sign(rand.Reader, ecdsaKey, data)
	if err != nil {
		return nil, err
	}

	// Convert to ASN.1 DER format
	return append(r.Bytes(), s.Bytes()...), nil
}

func (c *PushChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func (c *PushChannel) ChannelType() domain.ChannelType {
	return domain.ChannelPush
}

func (c *PushChannel) HealthCheck(ctx context.Context) error {
	// Check FCM/APNs connectivity
	if c.fcmServiceAccountJSON != "" {
		_, err := c.getFCMToken(ctx)
		if err != nil {
			return fmt.Errorf("FCM health check failed: %w", err)
		}
	}
	if c.apnsPrivateKey != "" {
		_, err := c.getAPNSToken()
		if err != nil {
			return fmt.Errorf("APNs health check failed: %w", err)
		}
	}
	return nil
}
