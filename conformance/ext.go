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

import "errors"

// TestExtensions runs the tests for each of the optional extensions.
// The tests for an extension are in a separate ext_<extension>.go file, and report under "extensions/_<extension>".
func (r *runner) TestExtensions(parent *results, repo, repo2 string) error {
	return r.ChildRun("extensions", parent, func(r *runner, res *results) error {
		errs := []error{}
		if err := r.TestExtCatalog(res, repo, repo2); err != nil {
			errs = append(errs, err)
		}
		return errors.Join(errs...)
	})
}
