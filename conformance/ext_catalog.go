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
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	specs "github.com/opencontainers/distribution-spec/specs-go/v1"
)

const (
	// extCatalogMaxPages limits how much of a large registry is listed.
	extCatalogMaxPages = 20
	// extCatalogLimitPages is the number of pages to follow when requesting a single repository per page.
	extCatalogLimitPages = 5
)

var (
	extCatalogNameRE = regexp.MustCompile(`^[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*(\/[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*)*$`)
	extLinkRE        = regexp.MustCompile(`<([^>]*)>((?:\s*;\s*[^\s=;,]+\s*(?:=\s*(?:"[^"]*"|[^\s";,]*))?)*)`)
	extLinkRelRE     = regexp.MustCompile(`(?i);\s*rel\s*=\s*(?:"([^"]*)"|([^\s";,]+))`)
)

// extCatalogPage is a single response from the _catalog API.
type extCatalogPage struct {
	status int      // http status code
	repos  []string // repositories in the response
	next   *url.URL // location of the next page, nil when there are no more entries
}

// extCatalogListing is the repositories found by following every page, up to a limit.
type extCatalogListing struct {
	repos    []string
	complete bool // false if the listing was stopped before the last page
}

// ExtCatalogURL returns the URL for the first page of the _catalog API.
func (a *api) ExtCatalogURL(registry string, params url.Values) (*url.URL, error) {
	u, err := url.Parse(registry + "/v2/_catalog")
	if err != nil {
		return nil, err
	}
	u.RawQuery = params.Encode()
	return u, nil
}

// ExtCatalogGet requests and validates a single page of repositories.
func (a *api) ExtCatalogGet(u *url.URL, opts ...apiDoOpt) (extCatalogPage, error) {
	page := extCatalogPage{}
	err := a.Do(
		apiWithURL(u),
		apiReturnStatus(&page.status),
		apiExpectStatus(http.StatusOK),
		apiDoOpt{respFn: func(resp *http.Response) error {
			if resp.StatusCode != http.StatusOK {
				return nil // reported by apiExpectStatus
			}
			rl := specs.RepositoryList{}
			if err := json.NewDecoder(resp.Body).Decode(&rl); err != nil {
				return fmt.Errorf("failed to parse response: %w", err)
			}
			page.repos = rl.Repositories
			next, err := extLinkNext(u, resp.Header)
			if err != nil {
				return err
			}
			page.next = next
			if rl.Repositories == nil {
				return fmt.Errorf("repositories must be an array, received null or the property is missing")
			}
			errs := []error{}
			seen := map[string]bool{}
			for _, name := range rl.Repositories {
				if !extCatalogNameRE.MatchString(name) {
					errs = append(errs, fmt.Errorf("invalid repository name %q", name))
				}
				if seen[name] {
					errs = append(errs, fmt.Errorf("repository %q is listed more than once in a response", name))
				}
				seen[name] = true
			}
			return errors.Join(errs...)
		}},
		apiWithAnd(opts),
	)
	return page, err
}

// extLinkNext returns the resolved location of the rel="next" link, or nil if there isn't one.
func extLinkNext(u *url.URL, header http.Header) (*url.URL, error) {
	for _, link := range extLinkRE.FindAllStringSubmatch(strings.Join(header.Values("Link"), ", "), -1) {
		rel := extLinkRelRE.FindStringSubmatch(link[2])
		if rel == nil || !slices.Contains(strings.Fields(strings.ToLower(rel[1]+rel[2])), "next") {
			continue
		}
		next, err := u.Parse(link[1])
		if err != nil {
			return nil, fmt.Errorf("failed to parse the next link %q: %w", link[1], err)
		}
		return next, nil
	}
	return nil, nil
}

// TestExtCatalog verifies the API defined in extensions/_catalog.md.
//
// Only behavior that the extension requires results in a failure.
// In particular, registries choose which repositories are listed, so a missing repository is not a failure.
func (r *runner) TestExtCatalog(parent *results, repo, repo2 string) error {
	return r.ChildRun("_catalog", parent, func(r *runner, res *results) error {
		if err := r.APIRequire(stateExtCatalog); err != nil {
			r.TestSkip(res, err, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestSkip, err)
		}
		// previous tests may have deleted everything, push content so there are multiple repositories to list
		if r.Config.APIs.Push {
			cleanup := r.extCatalogSetup(res.Output, repo, repo2)
			defer cleanup()
		}
		listing, err := r.TestExtCatalogList(res)
		if err != nil && listing == nil {
			return err // remaining tests depend on a listing
		}
		errs := []error{err}
		errs = append(errs, r.TestExtCatalogLimit(res, *listing))
		errs = append(errs, r.TestExtCatalogLimitZero(res))
		errs = append(errs, r.TestExtCatalogLast(res, *listing))
		return errors.Join(errs...)
	})
}

// extCatalogSetup pushes an image to each repository and returns a function to remove it.
// Errors are only logged since other tests verify push and delete.
func (r *runner) extCatalogSetup(out io.Writer, repos ...string) func() {
	td := newTestData("Extension _catalog")
	dig, err := td.genManifestFull(genWithLayerCount(1))
	if err != nil {
		_, _ = fmt.Fprintf(out, "failed to generate an image: %v\n", err)
		return func() {}
	}
	reg := r.Config.schemeReg
	for _, repo := range repos {
		for blob := range td.blobs {
			if err := r.API.BlobPostPut(reg, repo, blob, td, apiSaveOutput(out)); err != nil {
				_, _ = fmt.Fprintf(out, "failed to push blob to %s: %v\n", repo, err)
			}
		}
		if err := r.API.ManifestPut(reg, repo, "catalog", dig, td, false, nil, apiSaveOutput(out)); err != nil {
			_, _ = fmt.Fprintf(out, "failed to push manifest to %s: %v\n", repo, err)
		}
	}
	return func() {
		for _, repo := range repos {
			if r.Config.APIs.Manifests.Delete {
				if err := r.API.ManifestDelete(reg, repo, dig.String(), dig, td, apiSaveOutput(out)); err != nil {
					_, _ = fmt.Fprintf(out, "failed to delete manifest from %s: %v\n", repo, err)
				}
			}
			if r.Config.APIs.Blobs.Delete {
				for blob := range td.blobs {
					if err := r.API.BlobDelete(reg, repo, blob, td, apiSaveOutput(out)); err != nil {
						_, _ = fmt.Fprintf(out, "failed to delete blob from %s: %v\n", repo, err)
					}
				}
			}
		}
	}
}

// TestExtCatalogList follows each page without any parameters.
// The returned listing is nil if the API could not be used.
func (r *runner) TestExtCatalogList(parent *results) (*extCatalogListing, error) {
	var listing *extCatalogListing
	err := r.ChildRun("list", parent, func(r *runner, res *results) error {
		u, err := r.API.ExtCatalogURL(r.Config.schemeReg, nil)
		if err != nil {
			return err
		}
		errs := []error{}
		visited := map[string]bool{}
		for u != nil && len(visited) < extCatalogMaxPages {
			visited[u.String()] = true
			page, err := r.API.ExtCatalogGet(u, apiSaveOutput(res.Output))
			if len(visited) == 1 {
				switch page.status {
				case http.StatusNotFound:
					err = fmt.Errorf("registry returned a 404%.0w", errRegUnsupported)
					r.TestSkip(res, err, "", stateExtCatalog)
					return fmt.Errorf("%.0w%w", errAPITestSkip, err)
				case http.StatusUnauthorized, http.StatusForbidden:
					err = fmt.Errorf("credentials are not permitted to list repositories, received status %d", page.status)
					r.TestSkip(res, err, "", stateExtCatalog)
					return fmt.Errorf("%.0w%w", errAPITestSkip, err)
				}
			}
			if err != nil {
				errs = append(errs, err)
			}
			if page.status != http.StatusOK {
				break
			}
			if listing == nil {
				listing = &extCatalogListing{}
			}
			listing.repos = append(listing.repos, page.repos...)
			listing.complete = page.next == nil
			u = page.next
			if u != nil && visited[u.String()] {
				errs = append(errs, fmt.Errorf("next link returns to a previous page: %s", u.String()))
				break
			}
		}
		if len(errs) > 0 {
			err := errors.Join(errs...)
			r.TestFail(res, err, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestFail, err)
		}
		r.TestPass(res, "", stateExtCatalog)
		return nil
	})
	return listing, err
}

// TestExtCatalogLimit verifies the "n" parameter, and the link to the next page.
func (r *runner) TestExtCatalogLimit(parent *results, listing extCatalogListing) error {
	return r.ChildRun("limit", parent, func(r *runner, res *results) error {
		u, err := r.API.ExtCatalogURL(r.Config.schemeReg, url.Values{"n": {"1"}})
		if err != nil {
			return err
		}
		errs := []error{}
		seen := map[string]bool{}
		for i := 0; u != nil && i < extCatalogLimitPages; i++ {
			page, err := r.API.ExtCatalogGet(u, apiSaveOutput(res.Output))
			if err != nil {
				errs = append(errs, err)
				break
			}
			if i == 0 {
				if len(page.repos) > 1 {
					errs = append(errs, fmt.Errorf("received %d repositories when n is 1", len(page.repos)))
				}
				if page.next == nil && len(listing.repos) > max(1, len(page.repos)) {
					errs = append(errs, fmt.Errorf("missing a Link header with rel=\"next\" when there are more repositories"))
				}
			}
			repeated := false
			for _, name := range page.repos {
				if seen[name] {
					errs = append(errs, fmt.Errorf("repository %q was already listed on a previous page", name))
					repeated = true
				}
				seen[name] = true
			}
			if repeated {
				break
			}
			u = page.next
		}
		if len(errs) > 0 {
			err := errors.Join(errs...)
			r.TestFail(res, err, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestFail, err)
		}
		if len(listing.repos) < 2 {
			err := fmt.Errorf("at least two repositories must be listed to test pagination")
			r.TestSkip(res, err, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestSkip, err)
		}
		r.TestPass(res, "", stateExtCatalog)
		return nil
	})
}

// TestExtCatalogLimitZero verifies that setting "n" to zero returns an empty list.
func (r *runner) TestExtCatalogLimitZero(parent *results) error {
	return r.ChildRun("limit-zero", parent, func(r *runner, res *results) error {
		u, err := r.API.ExtCatalogURL(r.Config.schemeReg, url.Values{"n": {"0"}})
		if err != nil {
			return err
		}
		errs := []error{}
		page, err := r.API.ExtCatalogGet(u, apiSaveOutput(res.Output))
		if err != nil {
			errs = append(errs, err)
		}
		if len(page.repos) > 0 {
			errs = append(errs, fmt.Errorf("received %d repositories when n is 0", len(page.repos)))
		}
		if page.next != nil {
			errs = append(errs, fmt.Errorf("received a Link header with rel=\"next\" when n is 0"))
		}
		if len(errs) > 0 {
			err := errors.Join(errs...)
			r.TestFail(res, err, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestFail, err)
		}
		r.TestPass(res, "", stateExtCatalog)
		return nil
	})
}

// TestExtCatalogLast verifies the "last" parameter, which is only required when repositories are returned in order.
func (r *runner) TestExtCatalogLast(parent *results, listing extCatalogListing) error {
	return r.ChildRun("last", parent, func(r *runner, res *results) error {
		var skip error
		if len(listing.repos) < 2 {
			skip = fmt.Errorf("at least two repositories must be listed to test the last parameter")
		} else if !slices.IsSorted(listing.repos) {
			skip = fmt.Errorf("repositories are not in order, support for the last parameter is not required")
		}
		if skip != nil {
			r.TestSkip(res, skip, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestSkip, skip)
		}
		errs := []error{}
		// test with the first repository, and with a name that follows it and likely does not exist
		for _, last := range []string{listing.repos[0], listing.repos[0] + "0"} {
			i := slices.IndexFunc(listing.repos, func(name string) bool { return name > last })
			if i < 0 && !listing.complete {
				continue // the expected entry was not retrieved
			}
			u, err := r.API.ExtCatalogURL(r.Config.schemeReg, url.Values{"last": {last}})
			if err != nil {
				return err
			}
			page, err := r.API.ExtCatalogGet(u, apiSaveOutput(res.Output))
			if err != nil {
				errs = append(errs, err)
				continue
			}
			switch {
			case i < 0 && len(page.repos) > 0:
				errs = append(errs, fmt.Errorf("expected an empty list when last is %q, received %q", last, page.repos[0]))
			case i >= 0 && len(page.repos) == 0:
				errs = append(errs, fmt.Errorf("expected the list to begin with %q when last is %q, received an empty list", listing.repos[i], last))
			case i >= 0 && page.repos[0] != listing.repos[i]:
				errs = append(errs, fmt.Errorf("expected the list to begin with %q when last is %q, received %q", listing.repos[i], last, page.repos[0]))
			}
		}
		if len(errs) > 0 {
			err := errors.Join(errs...)
			r.TestFail(res, err, "", stateExtCatalog)
			return fmt.Errorf("%.0w%w", errAPITestFail, err)
		}
		r.TestPass(res, "", stateExtCatalog)
		return nil
	})
}
