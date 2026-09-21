package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

const (
	providerUserAgentPrefix = "Nerdio-Terraform-Provider"
	defaultTokenTTLSeconds  = 3600
	tokenRefreshSkew        = time.Minute
)

type providerClients struct {
	generated *nmeapi.Client
}

type clientCredentialsSecuritySourceConfig struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	Scope        string
	TokenURL     string
	HTTPClient   *http.Client
}

type clientCredentialsSecuritySource struct {
	tokenURL     string
	clientID     string
	clientSecret string
	scope        string
	httpClient   *http.Client

	mu    sync.Mutex
	token *accessToken
}

type accessToken struct {
	value     string
	expiresAt time.Time
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

func newClientCredentialsSecuritySource(config clientCredentialsSecuritySourceConfig) *clientCredentialsSecuritySource {
	tokenURL := strings.TrimSpace(config.TokenURL)
	if tokenURL == "" {
		tokenURL = fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", url.PathEscape(config.TenantID))
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &clientCredentialsSecuritySource{
		tokenURL:     tokenURL,
		clientID:     config.ClientID,
		clientSecret: config.ClientSecret,
		scope:        config.Scope,
		httpClient:   httpClient,
	}
}

func (s *clientCredentialsSecuritySource) OAuth2(ctx context.Context, operationName nmeapi.OperationName, _ *nmeapi.Client) (nmeapi.OAuth2, error) {
	token, err := s.bearerToken(ctx)
	if err != nil {
		return nmeapi.OAuth2{}, err
	}

	return nmeapi.OAuth2{
		Token:  token,
		Scopes: nmeapi.GetOAuth2ScopesForOAuth2(string(operationName)),
	}, nil
}

func (s *clientCredentialsSecuritySource) bearerToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.token != nil && s.token.value != "" && time.Now().Add(tokenRefreshSkew).Before(s.token.expiresAt) {
		token := s.token.value
		s.mu.Unlock()
		return token, nil
	}
	s.mu.Unlock()

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", s.clientID)
	form.Set("client_secret", s.clientSecret)
	form.Set("scope", s.scope)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request access token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var token tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return "", fmt.Errorf("decode token response: %w", err)
	}
	if token.AccessToken == "" {
		return "", errors.New("token response did not include access_token")
	}

	expiresIn := token.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = defaultTokenTTLSeconds
	}

	s.mu.Lock()
	s.token = &accessToken{
		value:     token.AccessToken,
		expiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	}
	s.mu.Unlock()

	return token.AccessToken, nil
}

func providerUserAgentRequestEditor(version string) nmeapi.RequestEditor {
	trimmedVersion := strings.TrimSpace(version)
	if trimmedVersion == "" {
		trimmedVersion = "dev"
	}
	userAgent := fmt.Sprintf("%s/%s", providerUserAgentPrefix, trimmedVersion)

	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", userAgent)
		return nil
	}
}
