package socialcdn

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// Client proxies authenticated uploads to the social CDN.
type Client struct {
	Config Config
	HTTP   *http.Client
}

func NewClient(cfg Config) *Client {
	return &Client{
		Config: cfg,
		HTTP:   &http.Client{Timeout: 120 * time.Second},
	}
}

func setTrustedSubjectHeaders(req *http.Request, subject, consumer string) {
	req.Header.Set("X-0Trust-Subject", subject)
	req.Header.Set("X-0Trust-Consumer", consumer)
	// Product gateways already validated DBSC; social CDN trusts these server-side proxies.
	req.Header.Set("X-0Trust-DBSC", "bound")
	// Satisfy product_security CSRF when Origin is omitted on server-to-server proxy hops.
	req.Header.Set("X-Requested-With", "fetch")
	req.Header.Set("Accept", "application/json")
}

// Upload forwards a multipart file upload to 0trust.social on behalf of subject.
func (c *Client) Upload(subject string, r *http.Request) (map[string]interface{}, int, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, http.StatusUnauthorized, fmt.Errorf("subject required")
	}
	origin := c.Config.Origin()
	if origin == "" {
		return nil, http.StatusBadGateway, fmt.Errorf("cdn url not configured")
	}

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var body io.Reader
	var outCT string

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(70 << 20); err != nil {
			return nil, http.StatusBadRequest, err
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		part, err := w.CreateFormFile("file", header.Filename)
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		if _, err := part.Write(data); err != nil {
			return nil, http.StatusInternalServerError, err
		}
		if title := strings.TrimSpace(r.FormValue("title")); title != "" {
			_ = w.WriteField("title", title)
		}
		_ = w.Close()
		body = &buf
		outCT = w.FormDataContentType()
	} else {
		data, err := io.ReadAll(io.LimitReader(r.Body, 70<<20))
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		if len(data) == 0 {
			return nil, http.StatusBadRequest, fmt.Errorf("empty body")
		}
		body = bytes.NewReader(data)
		outCT = r.Header.Get("Content-Type")
		if outCT == "" {
			outCT = "application/octet-stream"
		}
	}

	req, err := http.NewRequest(http.MethodPost, origin+"/api/v1/content/upload", body)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	req.Header.Set("Content-Type", outCT)
	setTrustedSubjectHeaders(req, subject, c.Config.ConsumerID)
	if title := strings.TrimSpace(r.Header.Get("X-0Trust-Title")); title != "" {
		req.Header.Set("X-0Trust-Title", title)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if msg == "" {
			msg = resp.Status
		}
		return nil, resp.StatusCode, fmt.Errorf("%s", msg)
	}
	var out map[string]interface{}
	if json.Unmarshal(raw, &out) != nil {
		return map[string]interface{}{"raw": string(raw)}, resp.StatusCode, nil
	}
	return out, resp.StatusCode, nil
}

// ListMine returns content uploaded by subject (proxied to the CDN).
func (c *Client) ListMine(subject string) ([]map[string]interface{}, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, fmt.Errorf("subject required")
	}
	origin := c.Config.Origin()
	if origin == "" {
		return nil, fmt.Errorf("cdn url not configured")
	}
	req, err := http.NewRequest(http.MethodGet, origin+"/api/v1/content/mine", nil)
	if err != nil {
		return nil, err
	}
	setTrustedSubjectHeaders(req, subject, c.Config.ConsumerID)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("list failed: %s", strings.TrimSpace(string(raw)))
	}
	var payload struct {
		Items []map[string]interface{} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	return payload.Items, nil
}

// Policy fetches embed/upload policy from the CDN (public).
func (c *Client) Policy() (map[string]interface{}, error) {
	origin := c.Config.Origin()
	if origin == "" {
		return nil, fmt.Errorf("cdn url not configured")
	}
	resp, err := c.HTTP.Get(origin + "/api/v1/embed-policy")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("policy fetch failed: %s", resp.Status)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Share records a SHARE attribution link when content is embedded in this consumer.
func (c *Client) Share(subject, contentID, parentToken string) (map[string]interface{}, error) {
	subject = strings.TrimSpace(subject)
	contentID = strings.TrimSpace(contentID)
	if subject == "" || contentID == "" {
		return nil, fmt.Errorf("subject and content id required")
	}
	origin := c.Config.Origin()
	payload, _ := json.Marshal(map[string]string{"parent_token": parentToken})
	req, err := http.NewRequest(http.MethodPost, origin+"/api/v1/content/"+contentID+"/share", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	setTrustedSubjectHeaders(req, subject, c.Config.ConsumerID)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("share failed: %s", strings.TrimSpace(string(raw)))
	}
	var out map[string]interface{}
	if json.Unmarshal(raw, &out) != nil {
		return map[string]interface{}{"raw": string(raw)}, nil
	}
	return out, nil
}