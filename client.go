package gozillow

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	azuretls "github.com/Noooste/azuretls-client"
	fhttp "github.com/Noooste/fhttp"
)

const propertyQueryHash = "f067bfaa3668be5e0d18ff05cf7a7dfb41ee11d1c6b49e51a1ba0a4c163a1f56"

var ErrZillowBlocked = errors.New("zillow returned a captcha/bot challenge")

func newZillowSession(proxyURL *url.URL) (*azuretls.Session, error) {
	session := azuretls.NewSession()
	session.Browser = azuretls.Chrome
	session.TimeOut = time.Minute
	session.Header = fhttp.Header{
		"Accept":          []string{"text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8"},
		"Accept-Language": []string{"en"},
		"Cache-Control":   []string{"no-cache"},
		"Pragma":          []string{"no-cache"},
	}
	if proxyURL != nil {
		if err := session.SetProxy(proxyURL.String()); err != nil {
			return nil, err
		}
	}
	return session, nil
}

func checkZillowResponse(response *azuretls.Response) error {
	if response == nil {
		return errors.New("empty zillow response")
	}
	if response.StatusCode == http.StatusForbidden || response.StatusCode == http.StatusTooManyRequests ||
		strings.Contains(strings.ToLower(string(response.Body)), "px-captcha") ||
		strings.Contains(strings.ToLower(string(response.Body)), "access to this page has been denied") {
		return fmt.Errorf("%w: status %d", ErrZillowBlocked, response.StatusCode)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d", response.StatusCode)
	}
	return nil
}

func fillPriceHistory(session *azuretls.Session, property *PropertyInfo, homeURL string) {
	if len(property.PriceHistory) > 0 || property.ZipID == 0 {
		return
	}
	extensions := map[string]any{
		"persistedQuery": map[string]any{"version": 1, "sha256Hash": propertyQueryHash},
	}
	variables := map[string]any{
		"zpid":     property.ZipID,
		"platform": "DESKTOP_WEB",
		"formType": "OPAQUE",
		"contactFormRenderParameter": map[string]any{
			"zpid":           property.ZipID,
			"platform":       "desktop",
			"isDoubleScroll": true,
		},
		"skipCFRD": false,
	}
	rawExtensions, _ := json.Marshal(extensions)
	rawVariables, _ := json.Marshal(variables)
	query := url.Values{}
	query.Set("extensions", string(rawExtensions))
	query.Set("variables", string(rawVariables))
	headers := fhttp.Header{
		"Accept":                      []string{"*/*"},
		"client-id":                   []string{"for-sale-sub-app-browser-client"},
		"content-type":                []string{"application/json"},
		"Sec-Fetch-Dest":              []string{"empty"},
		"Sec-Fetch-Mode":              []string{"cors"},
		"Sec-Fetch-Site":              []string{"same-origin"},
		"x-enabled-listings-flag":     []string{"restricted"},
		"x-z-enable-oauth-conversion": []string{"true"},
		"Referer":                     []string{homeURL},
	}
	session.Header = headers
	response, err := session.Get("https://www.zillow.com/graphql/?" + query.Encode())
	if err != nil || response.StatusCode != http.StatusOK {
		return
	}
	var payload struct {
		Data struct {
			Property struct {
				PriceHistory []PriceHistory `json:"priceHistory"`
			} `json:"property"`
		} `json:"data"`
	}
	if json.Unmarshal(response.Body, &payload) == nil {
		property.PriceHistory = payload.Data.Property.PriceHistory
	}
}

func toFHTTPHeader(header http.Header) fhttp.Header {
	converted := fhttp.Header{}
	for key, values := range header {
		converted[key] = append([]string(nil), values...)
	}
	return converted
}
