# OCI Distribution Spec Conformance Test

The distribution-spec conformance test is used to verify the various HTTP endpoints on a registry generate the appropriate responses and handle different types of data.

## Configuration

The test is configured by either a yaml configuration file or environment variables.
When a setting is configured by multiple sources, the precedence from highest to lowest is the environment variable, then yaml configuration file, and lastly any legacy environment variables.

Most registries can be tested by setting the registry, repository, and login credentials.
For APIs with a valid unsupported response code, attempts are made to track the missing feature without needing to manually disable the test.

### Environment Variables

Environment variables can be used to set any configuration setting in the conformance test.
The available variables and their default stable values are listed here:

```shell
# several variables are used to configure the overall conformance test process
export OCI_CONFIGURATION="oci-conformance.yaml" # see Yaml Configuration File below
export OCI_RESULTS_DIR="./results" # output of the conformance test will be written here, see Results below
export OCI_VERSION="1.1" # distribution-spec version to test against, this adjusts default values for the API tests, also accepts "stable" and "dev"
export OCI_LOG="warn" # adjust logging threshold: debug, info, warn, error (this does not affect the generated reports)

# the registry settings typically need to be configured
export OCI_REGISTRY="localhost:5000"
export OCI_TLS="enabled" # enabled (https), insecure (self signed), or disabled (http)
export OCI_REPO1="conformance/repo1"
export OCI_REPO2="conformance/repo2"
export OCI_USERNAME=
export OCI_PASSWORD=
export OCI_CACHE_AUTH=true # whether to cache auth headers between compatible requests

# API settings can be used to skip specific API endpoints
export OCI_API_PULL=true
export OCI_API_PUSH=true # to disable push requests, see the OCI_RO_DATA variables below
export OCI_API_BLOBS_ATOMIC=true # whether blob delete operations should be immediate
export OCI_API_BLOBS_DELETE=true
export OCI_API_BLOBS_DIGEST_HEADER=false # whether Docker-Content-Digest header is required
export OCI_API_BLOBS_MOUNT_ANONYMOUS=true # attempt to mount a blob without a source repository
export OCI_API_BLOBS_UPLOAD_CANCEL=false # cancel a running upload
export OCI_API_MANIFESTS_ATOMIC=true # whether manifest delete operations should be immediate
export OCI_API_MANIFESTS_DELETE=true
export OCI_API_MANIFESTS_DIGEST_HEADER=false # whether Docker-Content-Digest header is required
export OCI_API_MANIFESTS_TAG_PARAM=false # push manifest by digest with tags as parameters
export OCI_API_TAGS_ATOMIC=true # whether tag delete operations should be immediate
export OCI_API_TAGS_DELETE=true
export OCI_API_TAGS_LIST=true
export OCI_API_REFERRER=true

# Extensions are optional and are only tested when enabled, see Extensions below
export OCI_EXTENSIONS_CATALOG=false # list repositories with the _catalog extension

# Data settings are used to generate a variety of OCI content
export OCI_DATA_IMAGE=true # note, this must be left enabled for any tests to run
export OCI_DATA_INDEX=true
export OCI_DATA_INDEX_LIST=true # an index containing a nested index
export OCI_DATA_SPARSE=false # manifest where some descriptors have not been pushed
export OCI_DATA_ARTIFACT=true # an OCI artifact packaged as an image with an artifactType
export OCI_DATA_SUBJECT=true # an OCI image with the subject field defined
export OCI_DATA_SUBJECT_MISSING=true # pushes content with a subject referencing a non-existent digest
export OCI_DATA_ARTIFACT_LIST=true # an OCI index with an artifactType
export OCI_DATA_SUBJECT_LIST=true # an OCI index with the subject field defined
export OCI_DATA_DATA_FIELD=true # descriptors with the data field populated
export OCI_DATA_NONDISTRIBUTABLE=true # an OCI image containing nondistributable layer references that have not been pushed
export OCI_DATA_CUSTOM_FIELDS=true # manifests and config json with additional fields
export OCI_DATA_NO_LAYERS=true # image manifest with an empty layer list
export OCI_DATA_EMPTY_BLOB=true # zero byte blob
export OCI_DATA_SHA512=true # content pushed using the sha512 digest algorithm

# For testing read-only registries, images must be preloaded.
# OCI_API_PUSH=false must be set, and disabling DELETE APIs is recommended.
# All requests are performed against the OCI_REPO1 repository.
export OCI_RO_DATA_TAGS= # space separated list of tags
export OCI_RO_DATA_MANIFESTS= # space separated list of manifest digests
export OCI_RO_DATA_BLOBS= # space separated list of blob digests
export OCI_RO_DATA_REFERRERS= # space separated list of subject digests for the referrers API

# other settings
export OCI_FILTER_TEST= # used to filter a specific branch of tests in, e.g. "OCI Conformance Test/sha256 blobs"
```

### Yaml Configuration File

The conformance test will load `oci-conformance.yaml` by default, which can be configured with the `OCI_CONFIGURATION` environment variable.

The default yaml configuration is shown below and matches the environment variables described above:

```yaml
resultsDir: ./results
version: "1.1"
registry: localhost:5000
tls: enabled
repo1: conformance/repo1
repo2: conformance/repo2
username: ""
password: ""
cacheAuth: true
logging: warn
filterTest: ""
apis:
  pull: true
  push: true
  blobs:
    atomic: true
    delete: true
    digestHeader: false
    mountAnonymous: true
    uploadCancel: false
  manifests:
    atomic: true
    delete: true
    digestHeader: false
    tagParam: false
  tags:
    atomic: true
    delete: true
    list: true
  referrer: true
extensions:
  catalog: false
data:
  image: true
  index: true
  indexList: true
  sparse: false
  artifact: true
  subject: true
  subjectMissing: true
  artifactList: true
  subjectList: true
  dataField: true
  nondistributable: true
  customFields: true
  noLayers: true
  emptyBlob: true
  sha512: true
roData:
  tags: []
  manifests: []
  blobs: []
  referrers: []
```

## Extensions

Tests are available for some of the [extensions](../extensions/README.md) to the distribution-spec.
Since registries are not required to support any extension, these tests are disabled by default for every `OCI_VERSION`.
When an extension is enabled, any failure is included in the overall result.
The test is skipped if the registry does not support the extension.

| Extension                               | Setting                  | Tests                                                               |
|-----------------------------------------|--------------------------|---------------------------------------------------------------------|
| [`_catalog`](../extensions/_catalog.md) | `OCI_EXTENSIONS_CATALOG` | Listing repositories, pagination, and the `n` and `last` parameters |

Only the requirements of an extension are tested.
For example, registries choose which repositories to include in `_catalog`, so a missing repository is not a failure.
The `_catalog` pagination tests need at least two repositories, so an image is pushed to both `OCI_REPO1` and `OCI_REPO2`, unless `OCI_API_PUSH=false` is set.

Results are reported separately from the distribution-spec APIs, under `extensions` in `results.yaml`, and as `extensions/_<extension>` in the test names.

To add tests for another extension:

1. Add a setting, that defaults to `false`, to `configExt` in `config.go`.
1. Add a `stateExt` value after the existing extensions in `state.go`, and the matching check to `APIRequire` in `run.go`.
1. Add the tests to `ext_<extension>.go`, and call them from `TestExtensions` in `ext.go`.
1. Add the extension to this section.

## Running the Test

The test is available to be run with Go, Docker, or GitHub Actions.

### Go

The tests require Go 1.24 or greater.

They can be run directly with:

```shell
go run -buildvcs=true .
```

Or to compile and run separately:

```shell
go build -o conformance .
./conformance
```

### Docker

First configure the test with environment variables or a configuration file as described above.
Then build and run the conformance test using a command similar to below:

```shell
docker build -t conformance .
docker run -it --rm --net=host \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd)/results:/results" \
  -e OCI_REGISTRY -e OCI_TLS -e OCI_REPO1 -e OCI_REPO2 -e OCI_USERNAME -e OCI_PASSWORD -e OCI_VERSION \
  conformance:latest
```

Additional environment variables can be specified as needed, or the `oci-conformance.yaml` file can be passed as a volume, mounted at `/oci-conformance.yaml` inside the container.

### GitHub Actions

A GitHub Action is provided by this repo which you can use as part of a GitHub-based CI pipeline.

The following example will build the binary off of the main branch, run the tests, and upload `results.yaml`, `report.html`, and `junit.xml` as build artifacts.
Configure the environment variables, and add additional settings as needed from the variables defined in [environment variables](#environment-variables) above.

```yaml
# Place in repo at .github/workflows/oci-distribution-conformance.yml
name: oci-distribution-conformance
on: push
jobs:
  run:
    runs-on: ubuntu-latest
    steps:
      - name: Run OCI Distribution Spec conformance tests
        uses: opencontainers/distribution-spec@main
        env:
          OCI_VERSION: "stable"
          OCI_REGISTRY: "myreg.io"
          OCI_TLS: "enabled"
          OCI_REPO1: "conformance/repo1"
          OCI_REPO2: "conformance/repo2"
          OCI_USERNAME: ${{ secrets.MY_REGISTRY_USERNAME }}
          OCI_PASSWORD: ${{ secrets.MY_REGISTRY_PASSWORD }}
```

You can also add a badge pointing to list of runs for this action using the following markdown (replacing `<org>` and `<repo>` with your GitHub repo details):

```markdown
[![](https://github.com/<org>/<repo>/workflows/oci-distribution-conformance/badge.svg)](https://github.com/<org>/<repo>/actions?query=workflow%3Aoci-distribution-conformance)
```

## Results

A summary of the test is output to the screen along with any logging.
The results directory (`results` by default) is populated with the following files:

- `result.yaml`: YAML parsable results of the API, extension, and data tests, including the redacted configuration.
- `report.html`: Full report of the test, including redacted output of each request and response.
- `junit.xml`: JUnit report.
