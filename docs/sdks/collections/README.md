# Collections

## Overview

### Available Operations

* [List](#list) - List one page of collections in an existing project.
* [Create](#create) - Create a collection.
* [Delete](#delete) - Delete an existing collection.
* [Get](#get) - Get metadata of an existing collection.
* [Update](#update) - Configure a collection.
* [Query](#query) - Search a collection with a query and return the most similar documents.

## List

List one page of collections in an existing project.

### Example Usage

<!-- UsageSnippet language="go" operationID="listCollections" method="get" path="/collections" example="normalCollection" -->
```go
package main

import(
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
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `listOpts` | [*lambdadb.ListCollectionsOpts](../../../options.go) | :heavy_minus_sign: | Page size and continuation token; nil uses server defaults. |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*lambdadb.ListCollectionsResult](../../results.md#listcollectionsresult), error**

Use `result.Collections` and `result.NextPageToken` directly. Pass
`ListCollectionsOpts` for a page size from 1 to 100 or a continuation token.
Pages are in name order. The server returns 400 for an out-of-range size or an
empty or malformed page token; the SDK sends no `pageToken` when the option is
nil or empty, which selects the first page.

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Create

Use a nonempty `IndexConfigs`. Each field accepts an optional `Description`
(at most 255 characters) that reads return only when set; see
[field descriptions](../../models/components/indexconfigsunion.md#field-descriptions).
Nil retention selects the server default of 30
days; valid explicit values are 1–31. The 201 response returns the created
Collection in the same shape as Get, including the normalized `IndexConfigs` of
its `main` Branch. Use actual reads to verify indexed data; there is no
Collection readiness status to poll.

Create a collection.

### Example Usage: minimal text schema

<!-- UsageSnippet language="go" operationID="createCollection" method="post" path="/collections" example="example" -->
```go
package main

import(
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    client := lambdadb.New(
        lambdadb.WithBaseURL("https://api.lambdadb.ai"),
        lambdadb.WithProjectName("playground"),
        lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
    )

    res, err := client.Collections.Create(ctx, lambdadb.CreateCollectionOptions{
        CollectionName: "articles",
        IndexConfigs: map[string]components.IndexConfigsUnion{
            "title": components.CreateIndexConfigsUnionText(components.IndexConfigsText{
                Type: components.TypeTextText,
            }),
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```
### Example Usage: text and caller-provided vectors

<!-- UsageSnippet language="go" operationID="createCollection" method="post" path="/collections" example="normalCollection" -->
```go
package main

import(
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    client := lambdadb.New(
        lambdadb.WithBaseURL("https://api.lambdadb.ai"),
        lambdadb.WithProjectName("playground"),
        lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
    )

    res, err := client.Collections.Create(ctx, lambdadb.CreateCollectionOptions{
        CollectionName: "my-collection",
        IndexConfigs: map[string]components.IndexConfigsUnion{
            "example-field1": components.CreateIndexConfigsUnionText(
                components.IndexConfigsText{
                    Type: components.TypeTextText,
                    Analyzers: []components.Analyzer{
                        components.AnalyzerEnglish,
                    },
                },
            ),
            "example-field2": components.CreateIndexConfigsUnionVector(
                components.IndexConfigsVector{
                    Type: components.TypeVectorVector,
                    Dimensions: 128,
                },
            ),
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [CreateCollectionOptions](../../../options.go) (alias of CreateCollectionRequest)         | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*components.CollectionResponse](../../models/components/collectionresponse.md), error**

The high-level method unwraps the create response, which has the same shape as
Get. [CreateCollectionResponse](../../models/operations/createcollectionresponse.md)
is the internal operation envelope.

### Errors

| Error Type                           | Status Code                          | Content Type                         |
| ------------------------------------ | ------------------------------------ | ------------------------------------ |
| apierrors.BadRequestError            | 400                                  | application/json                     |
| apierrors.UnauthenticatedError       | 401                                  | application/json                     |
| apierrors.ResourceAlreadyExistsError | 409                                  | application/json                     |
| apierrors.TooManyRequestsError       | 429                                  | application/json                     |
| apierrors.InternalServerError        | 500                                  | application/json                     |
| apierrors.APIError                   | 4XX, 5XX                             | \*/\*                                |

## Delete

Delete an existing collection. HTTP 200 confirms logical deletion; physical
cleanup may continue. Recreating the name gives a new identity. Discard cached
state, and expect 404 when deleting an already absent Collection.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteCollection" method="delete" path="/collections/{collectionName}" example="example" -->
```go
package main

import(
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

    res, err := client.Collection("my-collection").Delete(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

Collection is specified via `client.Collection("name")`.

### Response

**[*operations.DeleteCollectionResponse](../../models/operations/deletecollectionresponse.md), error**

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Get

Get metadata of an existing collection.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCollection" method="get" path="/collections/{collectionName}" example="normalCollection" -->
```go
package main

import(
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

    res, err := client.Collection("my-collection").Get(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // res is *components.CollectionResponse; timestamps are time values (CreatedAt, UpdatedAt, DataUpdatedAt)
        // Use res.GetCreatedAt(), res.GetUpdatedAt(), res.GetDataUpdatedAt() for time.Time, or res.CreatedAt.Time
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

Collection is specified via `client.Collection("name")`. The returned [CollectionResponse](../../models/components/collectionresponse.md) includes collection metadata and `CreatedAt`, `UpdatedAt`, and `DataUpdatedAt` timestamps. The API sends Unix epoch milliseconds; the SDK exposes them as [types.UnixMilliTime](https://pkg.go.dev/github.com/lambdadb/go-lambdadb/types#UnixMilliTime) and as `time.Time` through getters.

### Response

**[*components.CollectionResponse](../../models/components/collectionresponse.md), error** — the public API returns the collection object directly; see [GetCollectionResponse](../../models/operations/getcollectionresponse.md) for the raw operation type.

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Update

Configure a collection. Nil fields remain unchanged. An empty description
clears it; a supplied metadata map replaces all tags, and `map[string]string{}`
clears them. Send at least one non-nil field. Retention is 1–31 days. See the
[PATCH field rules](../../models/operations/updatecollectionrequestbody.md).

`IndexConfigs` on this method is deprecated: it updates the index schema of
the default `main` Branch only and keeps working. Update a Branch's schema with
[`collection.Branches().Update`](../versioning/README.md#branch-index-schemas)
instead; the same rules apply there. The response keeps returning `main`'s
`IndexConfigs`.

Schema updates require the nonempty full schema, preserving every existing
field and its settings. New top-level fields and children under existing objects
at any depth are supported. For example, adding `profile.city` requires retaining
`profile.name` and its settings. Get returns the server-managed top-level `id`
field as `{"type":"keyword"}`; send it back unchanged or omit it, so a
returned `IndexConfigs` map can be the base of an update. Other `id`
configurations are rejected by the server; see the
[API contract](../../api-contract.md#server-managed-id-field). Field
descriptions are the one setting that may change on an existing field: a nil
`Description` keeps the stored one, `lambdadb.String("")` clears it, and a new
value replaces it without reindexing. The schema
example below assumes the Collection has the two fields shown in the create
example, unchanged.

### Example Usage: example

<!-- UsageSnippet language="go" operationID="updateCollection" method="patch" path="/collections/{collectionName}" example="example" -->
```go
package main

import(
	"context"
	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    client := lambdadb.New(
        lambdadb.WithBaseURL("https://api.lambdadb.ai"),
        lambdadb.WithProjectName("playground"),
        lambdadb.WithAPIKey("<YOUR_PROJECT_API_KEY>"),
    )

    res, err := client.Collection("my-collection").Update(ctx, lambdadb.UpdateCollectionOptions{
        IndexConfigs: map[string]components.IndexConfigsUnion{
            "example-field1": components.CreateIndexConfigsUnionText(
                components.IndexConfigsText{
                    Type: components.TypeTextText,
                    Analyzers: []components.Analyzer{
                        components.AnalyzerEnglish,
                    },
                },
            ),
            "example-field2": components.CreateIndexConfigsUnionVector(
                components.IndexConfigsVector{
                    Type: components.TypeVectorVector,
                    Dimensions: 128,
                },
            ),
            "example-field3": components.CreateIndexConfigsUnionKeyword(
                components.IndexConfigs{
                    Type: components.TypeKeyword,
                },
            ),
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```
### Example Usage: clear metadata

```go
updated, err := client.Collection("my-collection").Update(ctx, lambdadb.UpdateCollectionOptions{
    Description: lambdadb.String(""),
    Tags:        map[string]string{},
})
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `body`                                                                                           | [UpdateCollectionOptions](../../../options.go) (alias of UpdateCollectionRequestBody)           | :heavy_check_mark:                                                                               | Configuration to update.                                                                        |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*components.CollectionResponse](../../models/components/collectionresponse.md), error**

The high-level method returns metadata directly. See
[UpdateCollectionResponse](../../models/operations/updatecollectionresponse.md)
for the internal operation envelope.

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Query

Search a collection with a query and return the most similar documents.

### Example Usage

<!-- UsageSnippet language="go" operationID="queryCollection" method="post" path="/collections/{collectionName}/query" example="example" -->
```go
package main

import(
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

    res, err := client.Collection("my-collection").Query(ctx, lambdadb.QueryInput{
        Size: lambdadb.Pointer[int64](2),
        Query: map[string]any{
            "queryString": map[string]any{
                "query": "example-field1:example-value",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `input`                                                                                         | [QueryInput](../../../options.go) (alias of QueryCollectionRequestBody)                         | :heavy_check_mark:                                                                             | Query body.                                                                                     |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*lambdadb.QueryResult](../../results.md#queryresult), error**

Optional `QueryInput.Rerank` selects [native reranking](../../native-reranking.md)
for a single scoring query. `QueryResult.Rerank` preserves stage metadata, and
applied document envelopes expose final `Score` plus original `RetrievalScore`,
including after automatic downloads. The SDK preserves server ordering.

Optional `QueryInput.IncludeSubqueryScores` returns the score of each
[hybrid subquery](../../api-contract.md#hybrid-subquery-scores) in
`SubqueryScores` on every document envelope.

When `Ref` selects a ref that does not exist, Query returns
`apierrors.ResourceNotFoundError`. A dangling Alias returns
`apierrors.BadRequestError` until it is retargeted.

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |
