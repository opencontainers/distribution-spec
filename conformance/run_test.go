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

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTestListAcceptsLexicalOrASCIIOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		tags []string
	}{
		{
			name: "lexical",
			tags: []string{"1.0", "alpha", "beta", "Edge"},
		},
		{
			name: "ASCII",
			tags: []string{"1.0", "Edge", "alpha", "beta"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v2/repo/tags/list" {
					http.NotFound(w, r)
					return
				}
				tags := tc.tags
				if last := r.URL.Query().Get("last"); last != "" {
					for i, tag := range tc.tags {
						if tag == last {
							tags = tc.tags[i+1:]
							break
						}
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"name": "repo",
					"tags": tags,
				})
			}))
			defer server.Close()

			c := config{
				Registry:  strings.TrimPrefix(server.URL, "http://"),
				Repo1:     "repo",
				LogWriter: io.Discard,
				APIs: configAPI{
					Tags: configTags{List: true},
				},
			}
			c.schemeReg = server.URL
			r, err := runnerNew(c)
			if err != nil {
				t.Fatalf("failed to create runner: %v", err)
			}
			r.State.Data["test"] = newTestData("test")
			for _, tag := range tc.tags {
				r.State.Data["test"].tags[tag] = ""
			}

			if err := r.TestList(r.Results, "test", "repo"); err != nil {
				t.Fatalf("TestList failed for %s tag order: %v", tc.name, err)
			}
		})
	}
}
