# _catalog Extension Endpoint

## Summary

This extension lists the repositories on a registry.

It documents an endpoint that predates the extensions API, originally defined by [docker/distribution](https://distribution.github.io/distribution/spec/api/#listing-repositories), and that existing registries and clients already use.
For compatibility with them, the endpoint is `/v2/_catalog`, without the `<component>` and `<module>` path segments described in [Name](./README.md#name).
New extensions MUST NOT use this as precedent for omitting those segments.

## Reference Explanation

This is a [registry-level extension](./README.md#registry-level-extensions).
It has no repository-level endpoint.

### Listing Repositories

To fetch the list of repositories, perform a `GET` request to the following path:

```http
GET /v2/_catalog
```

Upon success, the response MUST have a `200 OK` response code, and a JSON body in the following format:

```http
200 OK
Content-Length: <length>
Content-Type: application/json

{
    "repositories": [
        "<name>",
        "<name>"
    ]
}
```

#### *Catalog* Property Descriptions

- **`repositories`** *array of strings*, REQUIRED

  This property contains the names of repositories on the registry.
  Each entry MUST be a full repository `<name>`, as defined in [Pulling manifests](../spec.md#pulling-manifests), without the registry host.
  A repository MUST NOT be listed more than once in a response.
  If there are no repositories to list, the value MUST be an empty array.

The repositories SHOULD be in "ASCIIbetical" order, comparing names byte by byte, as [Go's `sort.Strings`](https://pkg.go.dev/sort#Strings) does.

### Completeness

Which repositories are listed is up to the registry.
For example, a registry MAY omit repositories that the client is not authorized to access, that have no tags or manifests, or that are only available from an upstream registry.

Clients MUST NOT interpret the absence of a repository from the list as proof that it does not exist.
Clients also cannot assume that a listed repository is accessible, since it may be deleted, or may require further authorization.

### Pagination

Pagination follows the pattern of [Listing Tags](../spec.md#listing-tags), with the differences described here.

```http
GET /v2/_catalog?n=<int>&last=<name>
```

- **`n`** *integer*, OPTIONAL

  The maximum number of repositories to return.
  The response MUST NOT include more than `<int>` repositories.
  When `n` is zero, the response MUST be an empty list, and MUST NOT include a `Link` header.
  When `n` is larger than the registry allows, the registry SHOULD return as many repositories as it allows, and MAY instead return a `400 Bad Request`.
  When `n` is not a non-negative integer, the registry SHOULD return a `400 Bad Request`.

- **`last`** *string*, OPTIONAL

  The name of the last repository in the previous response.
  The list begins with the first repository after `<name>`, which is itself not included.
  `<name>` does not need to be a repository that exists.
  A registry that does not return repositories in order is not required to support `last`.

A registry MAY limit the number of repositories in a response even when `n` is not provided.

Unless `n` is zero, the response MUST include a `Link` header when there are more repositories to list.
The header MUST be set according to [RFC 8288](https://www.rfc-editor.org/rfc/rfc8288) with the Relation Type `rel="next"`:

```http
200 OK
Content-Type: application/json
Link: </v2/_catalog?n=2&last=library%2Fbusybox>; rel="next"

{
    "repositories": [
        "library/alpine",
        "library/busybox"
    ]
}
```

To fetch the whole list, clients SHOULD follow the `Link` header until a response does not include one.
Clients SHOULD treat the URL as opaque, and SHOULD NOT take a response with fewer than `n` repositories as the end of the list.

## Security Considerations

Repository names can be sensitive, such as the names of customers or unreleased projects.
Registries that restrict access to repositories SHOULD either require authorization for this endpoint, or list only the repositories that the client is authorized to access.

## Error Codes

Error responses use the format described in [Error Codes](../spec.md#error-codes).

| Status                  | Code              | Description                                                                |
|-------------------------|-------------------|----------------------------------------------------------------------------|
| `400 Bad Request`       |                   | The `n` parameter is invalid, or larger than the registry allows.          |
| `401 Unauthorized`      | `UNAUTHORIZED`    | The client must authenticate to list repositories.                         |
| `403 Forbidden`         | `DENIED`          | The client is not allowed to list repositories.                            |
| `404 Not Found`         |                   | The registry does not support this extension.                              |
| `429 Too Many Requests` | `TOOMANYREQUESTS` | The client has sent too many requests.                                     |

## Discovery

A registry that supports both this extension and [`_oci`](./_oci.md) SHOULD include this extension in the response to `GET /v2/_oci/ext/discover`:

```json
{
    "extensions": [
        {
            "name": "_catalog",
            "description": "List repositories",
            "url": "https://github.com/opencontainers/distribution-spec/blob/main/extensions/_catalog.md",
            "endpoints": [
                "/v2/_catalog"
            ]
        }
    ]
}
```
