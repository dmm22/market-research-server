package services

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
)

type HttpMethod string

const (
	HttpGet     HttpMethod = "GET"
	HttpPost    HttpMethod = "POST"
	HttpPut     HttpMethod = "PUT"
	HttpDelete  HttpMethod = "DELETE"
	HttpPatch   HttpMethod = "PATCH"
	HttpHead    HttpMethod = "HEAD"
	HttpOptions HttpMethod = "OPTIONS"
)

type HttpRequestParams struct {
	Method      HttpMethod
	BaseUrl     string
	Headers     map[string]string
	QueryParams map[string]string
	Body        string
	Stream      bool
	Ctx         context.Context
}

func HttpRequest(request HttpRequestParams) ([]byte, error) {
	parsedUrl, err := url.Parse(request.BaseUrl)
	if err != nil {
		return nil, err
	}

	query := parsedUrl.Query()
	for key, value := range request.QueryParams {
		query.Set(key, value)
	}
	parsedUrl.RawQuery = query.Encode()

	bodyReader := bytes.NewBufferString(request.Body)

	ctx := request.Ctx
	if ctx == nil {
		ctx = context.Background() // fallback to avoid panic
	}

	req, err := http.NewRequestWithContext(ctx, string(request.Method), parsedUrl.String(), bodyReader)
	if err != nil {
		return nil, err
	}

	for key, value := range request.Headers {
		req.Header.Set(key, value)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if request.Stream {
		return nil, nil
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}
