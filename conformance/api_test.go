// Copyright the Open Container Initiative Contributors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build unit_tests

package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestExpectErrorResponse(t *testing.T) {
	tt := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "empty body", status: http.StatusNotFound, body: ""},
		{name: "text body", status: http.StatusNotFound, body: "404 page not found"},
		{name: "detail object", status: http.StatusBadRequest, body: `{"errors":[{"code":"DIGEST_INVALID","message":"","detail":{"digest":"sha256:1234"}}]}`},
		{name: "legacy code", status: http.StatusBadRequest, body: `{"errors":[{"code":"TAG_INVALID"}]}`},
		{name: "success body ignored", status: http.StatusOK, body: `{"schemaVersion":2}`},
		{name: "missing errors", status: http.StatusNotFound, body: `{"message":"not found"}`, wantErr: true},
		{name: "empty errors", status: http.StatusNotFound, body: `{"errors":[]}`, wantErr: true},
		{name: "not an object", status: http.StatusBadRequest, body: `["bad request"]`, wantErr: true},
		{name: "unknown code", status: http.StatusNotFound, body: `{"errors":[{"code":"NOT_FOUND"}]}`, wantErr: true},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tc.status,
				Body:       io.NopCloser(strings.NewReader(tc.body)),
			}
			err := apiExpectErrorResponse().respFn(resp)
			if tc.wantErr && err == nil {
				t.Errorf("expected an error")
			} else if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			// the body must remain readable for later checks
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("failed to read body: %v", err)
			}
			if string(body) != tc.body {
				t.Errorf("body changed, expected %q, received %q", tc.body, string(body))
			}
		})
	}
}
