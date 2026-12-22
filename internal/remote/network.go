// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package remote

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var remoteHTTPGet = http.Get

func downloadURL(url string) ([]byte, *http.Response, error) {
	return downloadURLWithLimit(url, 0)
}

func downloadURLWithLimit(url string, maxBytes int64) ([]byte, *http.Response, error) {
	response, err := remoteHTTPGet(url)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()

	if err := validateHTTPResponse(response, url); err != nil {
		return nil, response, err
	}

	reader := io.Reader(response.Body)
	if maxBytes > 0 {
		reader = io.LimitReader(response.Body, maxBytes+1)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, response, err
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return nil, response, fmt.Errorf("remote response exceeds maximum size of %d bytes", maxBytes)
	}

	return data, response, nil
}

func validateHTTPResponse(response *http.Response, url string) error {
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("unexpected response downloading %s: %s", url, response.Status)
	}

	return nil
}

func validateJSONContentType(response *http.Response) error {
	contentType := response.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") {
		return fmt.Errorf("invalid content-type for index file: %s", contentType)
	}

	return nil
}

func downloadFile(url, path string) error {
	data, _, err := downloadURL(url)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
