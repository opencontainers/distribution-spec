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
	"bytes"
	"io"
	"strings"
	"testing"

	digest "github.com/opencontainers/go-digest"
)

func TestReportResultsYAMLWithPushDisabled(t *testing.T) {
	c := config{
		Registry:  "localhost:5000",
		Repo1:     "conformance/repo1",
		Repo2:     "conformance/repo2",
		LogWriter: io.Discard,
		APIs: configAPI{
			Pull: true,
			Push: false,
		},
	}
	r, err := runnerNew(c)
	if err != nil {
		t.Fatalf("failed to create runner: %v", err)
	}
	tdName := "blobs-" + digest.SHA256.String()
	tdDesc := "Blobs " + digest.SHA256.String()
	if err := r.TestBlobAPIs(r.Results, tdName, tdDesc, digest.SHA256, r.Config.Repo1, r.Config.Repo2); err == nil {
		t.Fatalf("expected %s tests to be skipped when push is disabled", tdName)
	}
	var buf bytes.Buffer
	if err := r.ReportResultsYAML(&buf); err != nil {
		t.Fatalf("failed to generate results.yaml: %v", err)
	}
	if want := tdDesc + ": Disabled"; !strings.Contains(buf.String(), want) {
		t.Errorf("results.yaml missing %q entry:\n%s", want, buf.String())
	}
}
