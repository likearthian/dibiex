package database

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// CheckBigQueryADC checks the default credential and returns display-only details.
func CheckBigQueryADC(ctx context.Context) (string, error) {
	credentials, err := google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return "", errors.New("Could not load Application Default Credentials.")
	}
	token, err := credentials.TokenSource.Token()
	if err != nil || !token.Valid() {
		return "", errors.New("Could not obtain an access token from Application Default Credentials.")
	}

	var fields struct {
		Type          string `json:"type"`
		ClientEmail   string `json:"client_email"`
		QuotaProject  string `json:"quota_project_id"`
		Impersonation string `json:"service_account_impersonation_url"`
	}
	_ = json.Unmarshal(credentials.JSON, &fields)
	account := "Email unavailable"
	kind := "Default credentials"
	switch fields.Type {
	case "authorized_user":
		kind = "Google user"
		if email := adcUserEmail(ctx, token); email != "" {
			account = email
		}
	case "service_account":
		kind = "Service account"
		if fields.ClientEmail != "" {
			account = fields.ClientEmail
		}
	case "external_account", "external_account_authorized_user":
		kind = "Federated credentials"
	}
	if target, err := url.Parse(fields.Impersonation); err == nil {
		_, principal, found := strings.Cut(target.Path, "/serviceAccounts/")
		if email, ok := strings.CutSuffix(principal, ":generateAccessToken"); found && ok && email != "" {
			kind, account = "Impersonated service account", email
		}
	}
	details := []string{kind + " · " + account}
	if credentials.ProjectID != "" {
		details = append(details, "Credential project "+credentials.ProjectID)
	}
	if fields.QuotaProject != "" {
		details = append(details, "ADC quota project "+fields.QuotaProject)
	}
	return strings.Join(details, "\n"), nil
}

func adcUserEmail(ctx context.Context, token *oauth2.Token) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		return ""
	}
	token.SetAuthHeader(req)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var profile struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&profile); err != nil {
		return ""
	}
	return profile.Email
}
