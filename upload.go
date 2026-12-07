package neptune

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// UploadImage uploads one local image file to the fault reporting image host
// and returns its public URL.
func (c *Client) UploadImage(ctx context.Context, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	urls, err := c.uploadFiles(ctx, []namedReader{{name: filepath.Base(path), r: f}})
	if err != nil {
		return "", err
	}
	if len(urls) == 0 {
		return "", ErrEmptyResponse
	}
	return urls[0], nil
}

// UploadImages uploads several local image files in one multipart request.
func (c *Client) UploadImages(ctx context.Context, paths []string) ([]string, error) {
	var readers []namedReader
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		readers = append(readers, namedReader{name: filepath.Base(p), r: f})
	}
	return c.uploadFiles(ctx, readers)
}

// UploadImageBytes uploads an in-memory image.
func (c *Client) UploadImageBytes(ctx context.Context, filename string, data []byte) (string, error) {
	urls, err := c.uploadFiles(ctx, []namedReader{{name: filename, r: bytes.NewReader(data)}})
	if err != nil {
		return "", err
	}
	if len(urls) == 0 {
		return "", ErrEmptyResponse
	}
	return urls[0], nil
}

type namedReader struct {
	name string
	r    io.Reader
}

func (c *Client) uploadFiles(ctx context.Context, files []namedReader) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range files {
		part, err := w.CreateFormFile("file", f.name)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(part, f.r); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.UploadURL, &buf)
	if err != nil {
		return nil, &APIError{Err: err}
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, &APIError{Err: err}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Err: err}
	}
	var env struct {
		Success bool                       `json:"success"`
		Msg     string                     `json:"msg"`
		Obj     map[string]json.RawMessage `json:"obj"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(body), Err: err}
	}
	var urls []string
	for _, v := range env.Obj {
		var s string
		if err := json.Unmarshal(v, &s); err == nil {
			urls = append(urls, s)
			continue
		}
		var nested struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal(v, &nested); err == nil && nested.URL != "" {
			urls = append(urls, nested.URL)
			continue
		}
		urls = append(urls, string(v))
	}
	if !env.Success && len(urls) == 0 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: fmt.Sprintf("%s: %s", env.Msg, string(body))}
	}
	return urls, nil
}
