package neptune

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// UploadedImage is one file accepted by /wxn/uploadFile. The server stores it
// under the returned name; the web client submits that name as imgurl.
type UploadedImage struct {
	Name string `json:"-"`
}

// UploadImage uploads one local image file and returns its stored name.
func (c *Client) UploadImage(ctx context.Context, path string) (UploadedImage, error) {
	f, err := os.Open(path)
	if err != nil {
		return UploadedImage{}, err
	}
	defer f.Close()
	names, err := c.uploadFiles(ctx, []namedReader{{name: filepath.Base(path), r: f}})
	if err != nil {
		return UploadedImage{}, err
	}
	if len(names) == 0 {
		return UploadedImage{}, ErrEmptyResponse
	}
	return UploadedImage{Name: names[0]}, nil
}

// UploadImages uploads several local image files in one multipart request.
func (c *Client) UploadImages(ctx context.Context, paths []string) ([]UploadedImage, error) {
	var readers []namedReader
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		readers = append(readers, namedReader{name: filepath.Base(p), r: f})
	}
	names, err := c.uploadFiles(ctx, readers)
	if err != nil {
		return nil, err
	}
	out := make([]UploadedImage, len(names))
	for i, n := range names {
		out[i] = UploadedImage{Name: n}
	}
	return out, nil
}

// UploadImageBytes uploads an in-memory image and returns its stored name.
func (c *Client) UploadImageBytes(ctx context.Context, filename string, data []byte) (UploadedImage, error) {
	names, err := c.uploadFiles(ctx, []namedReader{{name: filename, r: bytes.NewReader(data)}})
	if err != nil {
		return UploadedImage{}, err
	}
	if len(names) == 0 {
		return UploadedImage{}, ErrEmptyResponse
	}
	return UploadedImage{Name: names[0]}, nil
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
	var env Envelope
	if err := decodeJSON(body, &env); err != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(body), Err: err}
	}
	names, err := decodeNames(env.Obj)
	if err != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(env.Obj), Err: err}
	}
	if !env.Success && len(names) == 0 {
		return nil, &ServiceError{Message: firstNonEmpty(env.Msg, "upload failed")}
	}
	return names, nil
}

func decodeNames(raw []byte) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var fields map[string]string
	if err := decodeJSON(raw, &fields); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(fields))
	for _, v := range fields {
		names = append(names, v)
	}
	return names, nil
}

// ImageRef renders the reference the web client submits in the imgurl field.
func (u UploadedImage) ImageRef() string { return u.Name }

// String implements fmt.Stringer.
func (u UploadedImage) String() string { return fmt.Sprintf("%s", u.Name) }
