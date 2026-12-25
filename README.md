# lambdadb

Developer-friendly & type-safe Go SDK specifically catered to leverage *lambdadb* API.

<!-- Start Summary [summary] -->
## Summary

LambdaDB API: LambdaDB Open API Spec
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [LambdaDB](#lambdadb)
  * [SDK Installation](#sdk-installation)
  * [SDK Example Usage](#sdk-example-usage)
  * [Authentication](#authentication)
  * [Configuration](#configuration)
  * [API contract](#api-contract)
  * [Available Resources and Operations](#available-resources-and-operations)
  * [Data Versioning](#data-versioning)
  * [Substring filters](#substring-filters)
  * [Pagination](#pagination)
  * [Retries](#retries)
  * [Error Handling](#error-handling)
  * [Custom HTTP Client](#custom-http-client)
* [Development](#development)
  * [Maturity](#maturity)
  * [Contributions](#contributions)

<!-- End Table of Contents [toc] -->

<!-- Start SDK Installation [installation] -->
## SDK Installation

To add the SDK as a dependency to your project:
```bash
go get github.com/lambdadb/go-lambdadb
```
<!-- End SDK Installation [installation] -->

<!-- Start SDK Example Usage [usage] -->
## SDK Example Usage

### Example

```go
package main

import (
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"log"
)

func main() {
	ctx := context.Background()

	client := lambdadb.New(
		lambdadb.WithBaseURL("https://api.lambdadb.ai"),
		lambdadb.WithProjectName("playground"),
		lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
	)

	res, err := client.Collections.List(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	if res != nil {
		// handle response (e.g. res.Collections)
	}
}

```

### Collection-scoped usage

Use `client.Collection(name)` to work with a single collection without passing the collection name on every call:

```go
	coll := client.Collection("my-collection")
	meta, err := coll.Get(ctx)
	docs, err := coll.Docs().List(ctx, nil)
	_, err = coll.Docs().Upsert(ctx, lambdadb.UpsertDocsInput{Docs: myDocs})
```

<!-- End SDK Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

### Per-Client Security Schemes

This SDK supports the following security scheme globally:

| Name            | Type   | Scheme  | Environment Variable       |
| --------------- | ------ | ------- | -------------------------- |
| `ProjectAPIKey` | apiKey | API key | `LAMBDADB_PROJECT_API_KEY` |

You can configure it using the `WithAPIKey` option when initializing the SDK client instance. For example:
```go
package main

import (
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"log"
)

func main() {
	ctx := context.Background()

	client := lambdadb.New(
		lambdadb.WithBaseURL("https://api.lambdadb.ai"),
		lambdadb.WithProjectName("playground"),
		lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
	)

	res, err := client.Collections.List(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	if res != nil {
		// handle response (e.g. res.Collections)
	}
}

```
<!-- End Authentication [security] -->

<!-- Start Available Resources and Operations [operations] -->
## Available Resources and Operations

<details open>
<summary>Available methods</summary>

### Project-level: `client.Collections`

* [List](docs/sdks/collections/README.md#list) - List one page of collections in the project.
* [Create](docs/sdks/collections/README.md#create) - Create a collection.

### Collection-scoped: `client.Collection(name)`

Use `client.Collection("name")` for operations on a single collection (no need to pass the collection name on every call):

* **Collection**: Get, Update, Delete, **Query** (metadata and search). When the API returns `isDocsInline=false` and `docsUrl`, Query automatically fetches docs from the presigned URL so `result.Docs` is always populated.
* **Collection.Docs()**: List, Upsert, **Fetch**, Update, Delete, GetBulkUpsertInfo, GetBulkUpsertInfoForBranch, BulkUpsert, **BulkUpsertDocuments** (document operations). List supports `includeVectors` and uses the extended list endpoint automatically when `Filter`, `PartitionFilter`, `Fields`, `Ref`, `Sort`, or `ConsistentRead` is set. List and Fetch do the same presigned-URL resolution for docs when the API returns `isDocsInline=false` and `docsUrl`. Use `BulkUpsertDocuments` for a one-step bulk upload (presigned URL + upload + complete); it applies the same Branch to both bulk control calls. Bulk upload size is governed by `SizeLimitBytes` from the server; `lambdadb.MaxBulkUpsertPayloadBytes` is a 200 MiB reference value. See the [document API guide](docs/sdks/docs/README.md) for details.
* **Collection.Branches()**: Create, Get, Update (index schema), Rollback (to a tag), List, ListPage, ListIterator, and Delete writable branches.
* **Collection.Tags()**: Create, Get, List, ListPage, ListIterator, and Delete immutable tags.
* **Collection.Aliases()**: Create, Get, List, ListPage, ListIterator, Retarget, and Delete aliases. See the [Data Versioning API guide](docs/sdks/versioning/README.md).

</details>
<!-- End Available Resources and Operations [operations] -->

## API contract

See the [pinned API contract](docs/api-contract.md) for current read limits,
native embedding sources and query inputs, Cohere options, result budgets and validation.

## Data Versioning

Every collection has a default writable `main` branch. Create branches for
isolated writes, tags for immutable snapshots, and aliases for movable read
references.

```go
collection := client.Collection("my-collection")

branch, err := collection.Branches().Create(ctx, lambdadb.CreateBranchInput{
	BranchName: "candidate",
	Source:     lambdadb.BranchSource("main"),
})

// The tag captures the published snapshot and the writes still pending on the branch.
tag, err := collection.Tags().Create(ctx, lambdadb.CreateTagInput{
	TagName: "validated-2026-09",
	Source:  lambdadb.BranchSource(branch.Name),
})

_, err = collection.Aliases().Create(ctx, lambdadb.CreateAliasInput{
	AliasName: "production",
	Target:    lambdadb.TagTarget(tag.Name),
})
```

Branch and Tag creation accept Branch or Tag sources; omit `Source` for `main`,
or use `BranchSourceAt` for a point-in-time cutoff on a Branch source. Branch
responses return nullable `ParentBranch` metadata (`BranchID`, `Name`),
including for empty Branches; `main`, Branches created from a Tag, and Branches
without recorded parents return nil.

Every Branch, Tag, and Alias response carries `IndexConfigs`; Branches and Tags
also carry `NumDocs` and `DataUpdatedAt`. A Branch owns its index schema: read
one ref with `Get` and add fields to one Branch with `Branches().Update`.
`List` returns every ref; `ListPage` and `ListIterator` page through them with
`ListRefsOpts`. `Branches().Rollback` restores a Branch's data and index
schema from a Tag; it is never retried automatically, because a repeat can
undo intervening writes. A Tag created before the first snapshot has nil
`SnapshotID`, `SnapshotCommittedAt` and `DataUpdatedAt` and `NumDocs` 0. See
the [versioning guide](docs/sdks/versioning/README.md) for examples and
snapshot semantics.

Select a branch, tag, or alias for reads with `Ref`. Simple document lists
automatically use the extended list endpoint when a ref is supplied.

```go
result, err := collection.Query(ctx, lambdadb.QueryInput{
	Query: map[string]any{"queryString": map[string]any{"query": "*:*"}},
	Ref:   lambdadb.AliasRef("production"),
})
```

A ref that does not exist returns `apierrors.ResourceNotFoundError`. An Alias
whose target has been deleted returns `apierrors.BadRequestError` until it is
retargeted to an existing Branch or Tag.

For [Bayesian hybrid search and native embeddings](docs/bayesian-native-embeddings.md),
use an explicit Bayesian candidate budget and the embedding-only vector helper.
Set `IncludeSubqueryScores` on a hybrid query to see
[the score of each subquery](docs/api-contract.md#hybrid-subquery-scores).

For optional query-level reranking, see [native reranking](docs/native-reranking.md)
for default/custom criteria, separate candidate limits, and score/fallback semantics.
LambdaDB manages provider credentials; no provider API key is required.

Select a writable branch for document mutations with `Branch`:

```go
_, err := collection.Docs().Upsert(ctx, lambdadb.UpsertDocsInput{
	Docs:   myDocs,
	Branch: lambdadb.String("candidate"),
})
```

`ConsistentRead: true` requires a Branch: a directly selected Branch, `main`
when `Ref` is omitted, or an Alias that currently targets a Branch, which the
server resolves when the request is admitted. Tag reads and Aliases targeting
Tags reject it with 400. False or omitted is valid for Branch, Tag, and Alias
reads. Document List accepts the same `ConsistentRead` option in
`ListDocsOpts`; listing through a Tag or an Alias targeting a Tag always
includes the Tag's pending ordinary writes. Tags are fixed; Aliases resolve at
request time and can be retargeted.

## Substring filters

A `substring` clause matches documents whose text field contains a literal
value exactly, including spaces, punctuation and line breaks. The field needs
`SubstringIndex`, which can be set only when the collection is created; an
empty `Analyzers` slice with it indexes the field for substring filters only.

```go
_, err := client.Collections.Create(ctx, lambdadb.CreateCollectionOptions{
	CollectionName: "tickets",
	IndexConfigs: map[string]components.IndexConfigsUnion{
		"body": components.CreateIndexConfigsUnionText(components.IndexConfigsText{
			Analyzers: []components.Analyzer{components.AnalyzerEnglish}, SubstringIndex: lambdadb.Bool(true),
		}),
		"sku": components.CreateIndexConfigsUnionText(components.IndexConfigsText{
			Analyzers: []components.Analyzer{}, SubstringIndex: lambdadb.Bool(true),
		}),
	},
})

refund := map[string]any{"substring": map[string]any{"field": "body", "value": "refund", "ignoreCase": true}}
docs, err := client.Collection("tickets").Docs().ListAll(ctx, &lambdadb.ListDocsOpts{Filter: refund})
```

Queries and filters stay free-form maps, so the clause has no dedicated type.
A document list with a substring filter can return a short or empty page while
`NextPageToken` is present; `ListIterator` and `ListAll` keep following the
token. See [substring filters](docs/api-contract.md#substring-filters) for
clause positions, value rules and the server's limits.

<!-- Start Pagination [pagination] -->
## Pagination

List endpoints return one page at a time. Use **iterators** to walk all pages without managing tokens, or **ListAll** to load every page into a single slice.

### Iterator (page-by-page)

```go
	// Documents
	iter := client.Collection("my-collection").Docs().ListIterator(ctx, &lambdadb.ListDocsOpts{Size: lambdadb.Int64(100)})
	for {
		page, err := iter.Next(ctx)
		if err != nil {
			return err
		}
		if page == nil {
			break
		}
		for _, d := range page.Docs {
			_ = d // ListDocsDoc: use d.Collection and d.Doc.
		}
	}

	// Collections
	collectionIter := client.Collections.ListIterator(ctx, &lambdadb.ListCollectionsOpts{Size: lambdadb.Int64(20)})
	for {
		page, err := collectionIter.Next(ctx)
		if err != nil {
			return err
		}
		if page == nil {
			break
		}
		for _, c := range page.Collections {
			_ = c // Use collection metadata such as c.CollectionName.
		}
	}

	// Branches (Tags and Aliases page the same way)
	branchIter := client.Collection("my-collection").Branches().ListIterator(ctx, &lambdadb.ListRefsOpts{Size: lambdadb.Int64(100)})
	for {
		page, err := branchIter.Next(ctx)
		if err != nil {
			return err
		}
		if page == nil {
			break
		}
		for _, b := range page.Branches {
			_ = b // Use branch metadata such as b.Name and b.IndexConfigs.
		}
	}
```

### ListAll (fetch all pages)

Use when you need the full list in memory; avoid on very large datasets.

```go
	docs, err := client.Collection("my-collection").Docs().ListAll(ctx, &lambdadb.ListDocsOpts{Size: lambdadb.Int64(100)})
	// ...
	colls, err := client.Collections.ListAll(ctx, &lambdadb.ListCollectionsOpts{Size: lambdadb.Int64(20)})
	// ...
	branches, err := client.Collection("my-collection").Branches().List(ctx) // every page
```

For filtered or sorted scans, consistent reads, or field selection, pass the extended list options through `ListDocsOpts`; the SDK will use the extended list endpoint automatically. A page token is a position in the requested order: the iterators repeat the other options unchanged on every page, and each page reads the current data. A page can hold fewer documents than `Size`, or none with a substring filter, while more pages follow; the iterators stop only when `NextPageToken` is absent.

<!-- End Pagination [pagination] -->

<!-- Start Retries [retries] -->
## Retries

API operations use the SDK's default retry policy for HTTP 429 and 5xx,
with eligible connection errors also retried. Its backoff configuration uses a
500 ms initial interval, a 60-second maximum interval, jitter, and
`MaxElapsedTime: 3600000` milliseconds. Override it per operation or per client,
or use `retry.Config{Strategy: "none"}` to disable retries. Presigned uploads
and document downloads use a separate transfer client and are not retried by
this SDK policy. Use a context deadline to bound the entire operation.

To change the default retry strategy for a single API call, simply provide a `retry.Config` object to the call by using the `WithRetries` option:
```go
package main

import (
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/operations"
	"github.com/lambdadb/go-lambdadb/retry"
	"log"
)

func main() {
	ctx := context.Background()

	client := lambdadb.New(
		lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
	)

	res, err := client.Collections.List(ctx, nil, operations.WithRetries(
		retry.Config{
			Strategy: "backoff",
			Backoff: &retry.BackoffStrategy{
				InitialInterval: 1,
				MaxInterval:     50,
				Exponent:        1.1,
				MaxElapsedTime:  100,
			},
			RetryConnectionErrors: false,
		}))
	if err != nil {
		log.Fatal(err)
	}
	if res != nil {
		// handle response (e.g. res.Collections)
	}
}

```

If you'd like to override the default retry strategy for all operations that support retries, you can use the `WithRetryConfig` option at SDK initialization:
```go
package main

import (
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/retry"
	"log"
)

func main() {
	ctx := context.Background()

	client := lambdadb.New(
		lambdadb.WithRetryConfig(
			retry.Config{
				Strategy: "backoff",
				Backoff: &retry.BackoffStrategy{
					InitialInterval: 1,
					MaxInterval:     50,
					Exponent:        1.1,
					MaxElapsedTime:  100,
				},
				RetryConnectionErrors: false,
			}),
		lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
	)

	res, err := client.Collections.List(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	if res != nil {
		// handle response (e.g. res.Collections)
	}
}

```
<!-- End Retries [retries] -->

<!-- Start Error Handling [errors] -->
## Error Handling

Gateway errors preserve the server message and HTTP response metadata. New
contract statuses 413, 502, 503, and 504 remain available through the existing
error types: Collection/document operations use `APIError` for
these statuses; Ref operations use `InternalServerError` for 5xx and `APIError`
for 413. Inspect `APIError.StatusCode` / `RawResponse`, or a typed error's
`HTTPMeta.Response`. A 409 can mean a conditional catalog conflict as well as
a name collision. A 429 can also mean too much pending data for a consistent
read; `Retry-After` is honored when present and is not guaranteed.

The existing retry policy retries 429 and 5xx responses. `Branches().Rollback`
is the exception: a repeated rollback can undo intervening writes, so it sends
one request and ignores every retry configuration. A failed or timed-out
write may already have been applied. To check the outcome before repeating a
mutation, disable automatic retries for that call with
`operations.WithRetries(retry.Config{Strategy: "none"})`, then verify its
resulting state. This also applies to bulk completion API calls; the presigned
storage upload is a separate request. Reduce request size or use supported
bulk upsert for 413; refresh state before retrying a 409.

Handling errors in this SDK should largely match your expectations. All operations return a response object or an error, they will never return both.

Documented JSON error statuses use the typed errors listed for each operation.
Other error statuses use `apierrors.APIError`, which preserves the status, body,
and raw response. Transport and transfer errors can be ordinary wrapped Go
errors; they are not always LambdaDB API errors.

For example, the `List` function may return the following errors:

| Error Type                      | Status Code | Content Type     |
| ------------------------------- | ----------- | ---------------- |
| apierrors.BadRequestError       | 400         | application/json |
| apierrors.UnauthenticatedError  | 401         | application/json |
| apierrors.ResourceNotFoundError | 404         | application/json |
| apierrors.TooManyRequestsError  | 429         | application/json |
| apierrors.InternalServerError   | 500         | application/json |
| apierrors.APIError              | 4XX, 5XX    | \*/\*            |

### Example

```go
package main

import (
	"context"
	"errors"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/apierrors"
	"log"
)

func main() {
	ctx := context.Background()

	client := lambdadb.New(
		lambdadb.WithBaseURL("https://api.lambdadb.ai"),
		lambdadb.WithProjectName("playground"),
		lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
	)

	res, err := client.Collections.List(ctx, nil)
	if err != nil {
		var authErr *apierrors.UnauthenticatedError
		if errors.As(err, &authErr) {
			log.Fatal(authErr.Error())
		}
		var notFoundErr *apierrors.ResourceNotFoundError
		if errors.As(err, &notFoundErr) {
			log.Fatal(notFoundErr.Error())
		}
		var rateLimitErr *apierrors.TooManyRequestsError
		if errors.As(err, &rateLimitErr) {
			log.Fatal(rateLimitErr.Error())
		}
		var serverErr *apierrors.InternalServerError
		if errors.As(err, &serverErr) {
			log.Fatal(serverErr.Error())
		}
		var apiErr *apierrors.APIError
		if errors.As(err, &apiErr) {
			log.Fatal(apiErr.Error())
		}
	}
	if res != nil {
		// handle response (e.g. res.Collections)
	}
}

```
<!-- End Error Handling [errors] -->

<!-- Start Configuration [config] -->
## Configuration

Configuration follows the REST API path structure. The table lists SDK defaults;
set the base URL and project explicitly for your target environment.

| Option | Default | Description |
| ------ | ------- | ----------- |
| `WithBaseURL(baseURL string)` | `https://api.lambdadb.ai` | API base URL (scheme + host). |
| `WithProjectName(projectName string)` | `playground` | Project name (path segment). |
| `WithAPIKey(apiKey string)` | (none) | Project API key. Can also use `LAMBDADB_PROJECT_API_KEY` env. |
| `WithClient(client HTTPClient)` | 60-second `http.Client` | LambdaDB API request client. |
| `WithTransferClient(client HTTPClient)` | 10-minute `http.Client` | Presigned upload and out-of-line result download client. |
| `WithRetryConfig(config retry.Config)` | SDK backoff policy | Default retry policy; see [Retries](#retries). |
| `WithSecuritySource(source)` | API key option or environment | Resolve security dynamically with a `func(context.Context) (components.Security, error)`. |
| `WithTimeout(timeout time.Duration)` | No additional SDK deadline | Deadline for an API operation, including retries; transfers use their own client and caller context. |

The effective request base is `BaseURL + "/projects/" + ProjectName`. The SDK
reads `LAMBDADB_PROJECT_API_KEY` from the process environment when no security
option is supplied. It does not load `.env` files automatically or read
`LAMBDADB_BASE_URL` / `LAMBDADB_PROJECT_NAME` as client defaults; those variables
are used by the opt-in smoke tests. Pass `WithBaseURL` and `WithProjectName`
explicitly in application code. Example:

```go
	client := lambdadb.New(
		lambdadb.WithBaseURL("https://api.lambdadb.ai"),
		lambdadb.WithProjectName("my-project"),
		lambdadb.WithAPIKey("your-api-key"),
	)
```
<!-- End Configuration [config] -->

<!-- Start Custom HTTP Client [http-client] -->
## Custom HTTP Client

The Go SDK makes API calls that wrap an internal HTTP client. The requirements for the HTTP client are very simple. It must match this interface:

```go
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}
```

The built-in `net/http` client satisfies this interface and a default client based on the built-in is provided by default. To replace this default with a client of your own, you can implement this interface yourself or provide your own client configured as desired. Here's a simple example, which adds a client with a 30 second timeout.

```go
import (
	"net/http"
	"time"

	"github.com/lambdadb/go-lambdadb"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	sdkClient  = lambdadb.New(lambdadb.WithClient(httpClient))
)
```

This can be a convenient way to configure timeouts, cookies, proxies, custom headers, and other low-level configuration for LambdaDB API requests.

Presigned object-storage transfers intentionally use a separate client so that
LambdaDB API authentication and hooks are not sent to third-party URLs. Supply
`WithTransferClient` when those uploads or downloads need custom proxy, TLS,
timeout, or instrumentation settings:

```go
apiClient := &http.Client{Timeout: 30 * time.Second}
transferClient := &http.Client{Timeout: 15 * time.Minute}
sdkClient := lambdadb.New(
	lambdadb.WithClient(apiClient),
	lambdadb.WithTransferClient(transferClient),
)
```
<!-- End Custom HTTP Client [http-client] -->

# Development

## Maturity

This SDK is in beta, and there may be breaking changes between versions without a major version update. Therefore, we recommend pinning usage
to a specific package version. This way, you can install the same version each time without breaking changes unless you are intentionally
looking for the latest version.

## Contributions

We look forward to hearing your feedback. Feel free to open a PR or an issue with a proof of concept and we'll do our best to include it in a future release.
Open pull requests against `main`; maintainers squash-merge them. See [CONTRIBUTING.md](CONTRIBUTING.md) for details.
