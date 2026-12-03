package ldutils

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// httpClientTimeout bounds every request of the HTTP clients of the server
// APIs, as their methods take no context.
const httpClientTimeout = 30 * time.Second

// HttpError is the error of a request the server answered with a status
// that is not 2xx.
type HttpError struct {
	// StatusCode is the HTTP status of the response.
	StatusCode int
	// Message is the message of the error body, or the body itself when it
	// is not a JSON error.
	Message string
}

func (e *HttpError) Error() string {
	return fmt.Sprintf("http status %d: %s", e.StatusCode, e.Message)
}

// NewHttpError returns the HttpError of a response with the status and the
// body, taking the message from an echo or an API JSON error.
func NewHttpError(statusCode int, body []byte) error {
	var errBody struct {
		Message string `json:"message"`
	}
	msg := strings.TrimSpace(string(body))
	if err := json.Unmarshal(body, &errBody); err == nil && errBody.Message != "" {
		msg = errBody.Message
	}
	return &HttpError{StatusCode: statusCode, Message: msg}
}

// NewHttpClient returns the HTTP client the clients of the server APIs use.
// It skips the verification of the TLS certificate, as the servers they test
// use self-signed ones.
func NewHttpClient() *http.Client {
	return &http.Client{
		Timeout: httpClientTimeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
}

// JoinURL joins the base url of a server with the path.
func JoinURL(baseUrl string, path string) string {
	return strings.TrimSuffix(baseUrl, "/") + "/" + strings.TrimPrefix(path, "/")
}

// DoHttpRequest sends a request with the method to the url, with reqBody as
// JSON when it is not nil, and returns the body of the response; it fails
// with an HttpError when the status is not 2xx.
func DoHttpRequest(client *http.Client, method string, url string, reqBody any) ([]byte, error) {
	var body io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request %s %s: %w", method, url, err)
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request %s %s: %w", method, url, err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response of %s %s: %w", method, url, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, NewHttpError(resp.StatusCode, respBody)
	}
	return respBody, nil
}

// DoJSONRequest sends the request as DoHttpRequest and parses the JSON body
// of the response into a T.
func DoJSONRequest[T any](client *http.Client, method string, url string, reqBody any) (T, error) {
	var res T
	respBody, err := DoHttpRequest(client, method, url, reqBody)
	if err != nil {
		return res, err
	}
	if err = json.Unmarshal(respBody, &res); err != nil {
		return res, fmt.Errorf("failed to parse response of %s %s: %w", method, url, err)
	}
	return res, nil
}

// BearerAuth is the value of the Authorization header with the token.
func BearerAuth(token string) string {
	return "Bearer " + token
}
