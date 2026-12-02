# Docs

## Overview

### Available Operations

* [List](#list) - List documents in a collection.
* [Upsert](#upsert) - Upsert a nonempty document batch; see [write payload budgets](../../api-contract.md#write-payload-budgets).
* [GetBulkUpsertInfo](#getbulkupsertinfo) - Request required info to upload documents (presigned URL, object key; server-provided upload size limit).
* **GetBulkUpsertInfoForBranch** (on `Collection.Docs()`) - Request upload information for a specific write Branch.
* [BulkUpsert](#bulkupsert) - Bulk upsert documents into a collection. Payload must fit `SizeLimitBytes` from the upload-info response.
* **BulkUpsertDocuments** (on `Collection.Docs()`) - One-step bulk upload: get presigned URL, upload docs, complete. Uses the server-provided upload size limit.
* [Update](#update) - Update a nonempty document batch; see [write payload budgets](../../api-contract.md#write-payload-budgets).
* [Delete](#delete) - Delete documents by document IDs or query filter from a collection.
* [Fetch](#fetch) - Lookup and return documents by document IDs from a collection.

## List

List documents in a collection, up to 1000 per page with a server default of
100. Pages can be shorter due to payload budgets; continue until
`NextPageToken` is absent. Without `Sort`, documents are returned in ascending
document ID order. Each page reads the current published Branch snapshot;
listing through a Tag or an Alias targeting a Tag also includes the Tag's
pending ordinary writes, and unpublished bulk imports are excluded.

### Example Usage

<!-- UsageSnippet language="go" operationID="listDocs" method="get" path="/collections/{collectionName}/docs" example="example" -->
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

    res, err := client.Collection("my-collection").Docs().List(ctx, nil)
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
| `listOpts`                                               | *[ListDocsOpts](../../../options.go)                     | :heavy_minus_sign:                                       | Optional: Size, PageToken, IncludeVectors, Filter, PartitionFilter, Fields, Ref, Sort, ConsistentRead. Pass nil for defaults. isDocsInline and docsUrl are response-only (not request options). |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

Use `client.Collection("name").Docs().List(ctx, nil)` or `List(ctx, &lambdadb.ListDocsOpts{...})`.

When `Filter`, `PartitionFilter`, `Fields`, `Ref`, `Sort`, or `ConsistentRead` is set, the SDK uses the extended list endpoint (`POST /collections/{collectionName}/docs/list`) automatically:

```go
fields := components.CreateFieldsSelectorUnionFieldsSelector1(components.FieldsSelector1{
    Include: []string{"id", "title", "category"},
})

res, err := client.Collection("my-collection").Docs().List(ctx, &lambdadb.ListDocsOpts{
    Size:            lambdadb.Int64(10),
    Filter:          map[string]any{"queryString": map[string]any{"query": "category:docs"}},
    PartitionFilter: &components.PartitionFilter{Field: "tenant", In: []string{"acme"}},
    Fields:          &fields,
    IncludeVectors:  lambdadb.Bool(false),
})
```

`Sort` orders by 1 to 4 keyword, long, double, or datetime fields, each object
mapping one field name to `"asc"` or `"desc"`; ascending document ID breaks
ties. For keyword arrays, `asc` uses the smallest indexed value and `desc` the
largest. Missing keywords sort last for `asc` and first for `desc`; missing
numeric and datetime values sort as zero (the Unix epoch for datetime).
`ConsistentRead: true` also includes pending ordinary writes of the Branch and
its inherited history as of each page request; it requires a Branch (including
the default `main`) or an Alias targeting a Branch, and a Tag or Tag Alias
rejects it with 400. Nil `Sort` and `ConsistentRead` send nothing, so existing
requests are unchanged.

```go
it := client.Collection("my-collection").Docs().ListIterator(ctx, &lambdadb.ListDocsOpts{
    Size:           lambdadb.Int64(10),
    Sort:           []map[string]any{{"category": "asc"}},
    ConsistentRead: lambdadb.Bool(true),
})
```

A page token is a position in the requested order, not a snapshot pin. To
continue, repeat the original options with `NextPageToken` as `PageToken`;
`ListIterator` and `ListAll` do this. Each page reads the latest data visible
to the ref, so documents added after the cursor can appear on later pages,
deleted documents disappear, and a changed sort value can return a document
again or skip it. A malformed token, an incompatible sort value, or a change to
the other options returns 400.

With a [`substring` filter](../../api-contract.md#substring-filters), the
server ends a page early when verifying the filter reaches its limit, so a page
can hold fewer than `Size` documents, or none, while `NextPageToken` is
present. Keep following the token until it is absent; `ListIterator` and
`ListAll` do.

### Response

**[*lambdadb.ListDocsResult](../../results.md#listdocsresult), error** (one page): `Docs` is `[]operations.ListDocsDoc` (each has `Collection` and `Doc`), `Total`, `NextPageToken`. When the API returns `isDocsInline=false` and `docsUrl`, the SDK fetches the document list from the presigned URL automatically so `result.Docs` is always populated. See [ListDocsResponseBody](../../models/operations/listdocsresponsebody.md) for the API response shape.

When `Ref` selects a ref that does not exist, List returns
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

## Upsert

Upsert a nonempty document batch; see [write payload budgets](../../api-contract.md#write-payload-budgets).

These examples assume the text and 128-dimensional caller-provided vector
schema in the [collection guide](../collections/README.md#create). Use the
configured vector dimensions and retain document IDs for later updates.

### Example Usage

<!-- UsageSnippet language="go" operationID="upsertDocs" method="post" path="/collections/{collectionName}/docs/upsert" example="example" -->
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

    vector := make([]float64, 128)
    vector[0] = 1

    res, err := client.Collection("my-collection").Docs().Upsert(ctx, lambdadb.UpsertDocsInput{
        Docs: []map[string]any{
            map[string]any{
                "id": "example-id1",
                "example-field1": "example-value1",
                "example-field2": vector,
            },
            map[string]any{
                "id": "example-id2",
                "example-field1": "example-value2",
                "example-field2": vector,
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `body`                                                                               | [UpsertDocsInput](../../../options.go) (alias of UpsertDocsRequestBody)              | :heavy_check_mark:                                                                   | Documents to upsert.                                                                  |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.UpsertDocsResponse](../../models/operations/upsertdocsresponse.md), error**

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## GetBulkUpsertInfo

Request required info to upload documents. The response includes signed
`Headers`; forward them unchanged on the upload along with `Content-Type` from
`Type`. `BulkUpsertDocuments` handles both automatically.

### Example Usage

<!-- UsageSnippet language="go" operationID="getBulkUpsertDocs" method="get" path="/collections/{collectionName}/docs/bulk-upsert" example="example" -->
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

    res, err := client.Collection("my-collection").Docs().GetBulkUpsertInfo(ctx)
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
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

Collection is specified via `client.Collection("name")`.

Use `GetBulkUpsertInfoForBranch(ctx, "candidate")` when completing the upload
on a non-default Branch. `BulkUpsertDocuments` automatically uses the same
Branch for both control requests.

### Response

**[*lambdadb.GetBulkUpsertInfoResult](../../results.md#getbulkupsertinforesult), error**

Read `URL`, `ObjectKey`, `Type`, `HTTPMethod`, `SizeLimitBytes`, and `Headers`
directly from the result; there is no `Object` wrapper.

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## BulkUpsert

The completion request's `Type` is optional. `BulkUpsert` retains its
`application/json` default when `Type` is nil. The server validates the uploaded
object's Content-Type instead of this field: the upload must still send
`Content-Type: application/json` and every signed header in `info.Headers`.
Use the same Branch for both control calls. An object key is bound to that
Branch's identity and cannot be reused after deleting and recreating it.

Presigned uploads are create-only (`If-None-Match: *`). `BulkUpsertDocuments`
forwards signed headers and stops on a storage 412 without another PUT or a
completion request. Storage errors retain their status and body and are not
LambdaDB JSON errors. Get a new URL for a new upload attempt, after resolving
any uncertain prior outcome. Custom transfer clients must also respect this
create-only behavior. API control calls retain the SDK's configured retries;
see [Errors and retries](../../../README.md#error-handling).

An accepted bulk import becomes visible only after indexing commits it;
`ConsistentRead: true` does not include pending bulk imports.

The uploaded object must fit `SizeLimitBytes` from the upload-info response.
`lambdadb.MaxBulkUpsertPayloadBytes` is a 200 MiB reference value, not a separate
client cap. `BulkUpsertDocuments` checks a positive server-provided limit before
uploading; it does not apply that constant when the response omits a limit.

### Example Usage

<!-- UsageSnippet language="go" operationID="bulkUpsertDocs" method="post" path="/collections/{collectionName}/docs/bulk-upsert" example="example" -->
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

    res, err := client.Collection("my-collection").Docs().BulkUpsert(ctx, lambdadb.BulkUpsertInput{
        ObjectKey: "example-object-key",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `body`                                                                                       | [BulkUpsertInput](../../../options.go) (alias of BulkUpsertDocsRequestBody)                 | :heavy_check_mark:                                                                           | Bulk upsert payload.                                                                         |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.BulkUpsertDocsResponse](../../models/operations/bulkupsertdocsresponse.md), error**

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Update

Update a nonempty document batch; see [write payload budgets](../../api-contract.md#write-payload-budgets).

These examples assume the text and 128-dimensional caller-provided vector
schema in the [collection guide](../collections/README.md#create). Use the
configured vector dimensions and retain document IDs for later updates.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateDocs" method="post" path="/collections/{collectionName}/docs/update" example="example" -->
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

    vector := make([]float64, 128)
    vector[0] = 1

    res, err := client.Collection("my-collection").Docs().Update(ctx, lambdadb.UpdateDocsInput{
        Docs: []map[string]any{
            map[string]any{
                "id": "example-id1",
                "example-field1": "example-value1",
                "example-field2": vector,
            },
            map[string]any{
                "id": "example-id2",
                "example-field1": "example-value2",
                "example-field2": vector,
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `body`                                                                               | [UpdateDocsInput](../../../options.go) (alias of UpdateDocsRequestBody)               | :heavy_check_mark:                                                                   | Documents to update.                                                                  |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.UpdateDocsResponse](../../models/operations/updatedocsresponse.md), error**

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Delete

Delete documents by document IDs or query filter from a collection. Specify
exactly one of `Ids` or `Filter`. An empty body, both selectors together, or
`PartitionFilter` alone returns `BadRequestError`; partition filters only
narrow an IDs or filter selection.

### Example Usage: deleteByIds

<!-- UsageSnippet language="go" operationID="deleteDocs" method="post" path="/collections/{collectionName}/docs/delete" example="deleteByIds" -->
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

    res, err := client.Collection("my-collection").Docs().Delete(ctx, lambdadb.DeleteDocsInput{
        Ids: []string{
            "example-doc-id-1",
            "example-doc-id-2",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```
### Example Usage: deleteByQuery

<!-- UsageSnippet language="go" operationID="deleteDocs" method="post" path="/collections/{collectionName}/docs/delete" example="deleteByQuery" -->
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

    res, err := client.Collection("my-collection").Docs().Delete(ctx, lambdadb.DeleteDocsInput{
        Filter: map[string]any{
            "queryString": map[string]any{
                "query": "example-field1:example-value",
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```
### Example Usage: example

<!-- UsageSnippet language="go" operationID="deleteDocs" method="post" path="/collections/{collectionName}/docs/delete" example="example" -->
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

    res, err := client.Collection("my-collection").Docs().Delete(ctx, lambdadb.DeleteDocsInput{
        Ids: []string{"doc-1"},
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.MessageResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `body`                                                                               | [DeleteDocsInput](../../../options.go) (alias of DeleteDocsRequestBody)               | :heavy_check_mark:                                                                   | IDs or filter for deletion.                                                            |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.DeleteDocsResponse](../../models/operations/deletedocsresponse.md), error**

### Errors

| Error Type                      | Status Code                     | Content Type                    |
| ------------------------------- | ------------------------------- | ------------------------------- |
| apierrors.BadRequestError       | 400                             | application/json                |
| apierrors.UnauthenticatedError  | 401                             | application/json                |
| apierrors.ResourceNotFoundError | 404                             | application/json                |
| apierrors.TooManyRequestsError  | 429                             | application/json                |
| apierrors.InternalServerError   | 500                             | application/json                |
| apierrors.APIError              | 4XX, 5XX                        | \*/\*                           |

## Fetch

Lookup and return documents by document IDs from a collection.

### Example Usage

<!-- UsageSnippet language="go" operationID="fetchDocs" method="post" path="/collections/{collectionName}/docs/fetch" example="example" -->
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

    res, err := client.Collection("my-collection").Docs().Fetch(ctx, lambdadb.FetchDocsInput{
        Ids: []string{
            "example-doc-id-1",
            "example-doc-id-2",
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `body`                                                                             | [FetchDocsInput](../../../options.go) (alias of FetchDocsRequestBody)               | :heavy_check_mark:                                                                 | Document IDs to fetch.                                                               |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*lambdadb.FetchResult](../../results.md#fetchresult), error**

Read `Docs`, `Total`, and `Took` directly. Fetch accepts 1–1000 nonblank IDs;
projected bodies also have a 64 MiB per-node JSON budget. Size errors return
HTTP 400 without partial results. See [result budgets](../../api-contract.md#result-budgets-and-downloads).

When `Ref` selects a ref that does not exist, Fetch returns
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
