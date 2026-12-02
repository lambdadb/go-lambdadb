package lambdadb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/lambdadb/go-lambdadb/models/components"
	"github.com/lambdadb/go-lambdadb/models/operations"
)

// ProjectCollections provides project-level collection operations.
type ProjectCollections struct {
	client *Client
}

// List returns a page of collections in the project, in name order.
// Pass nil for listOpts to use defaults (no size/page token).
func (p *ProjectCollections) List(ctx context.Context, listOpts *ListCollectionsOpts, opts ...operations.Option) (*ListCollectionsResult, error) {
	res, err := p.client.collections.List(ctx, listOpts, opts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return &ListCollectionsResult{Collections: nil, NextPageToken: nil}, nil
	}
	return &ListCollectionsResult{
		Collections:   res.Object.Collections,
		NextPageToken: res.Object.NextPageToken,
	}, nil
}

// Create creates a new collection and returns the created collection metadata
// in the same shape as Collection.Get, including the normalized IndexConfigs of
// its main branch.
func (p *ProjectCollections) Create(ctx context.Context, request CreateCollectionOptions, callOpts ...operations.Option) (*components.CollectionResponse, error) {
	res, err := p.client.collections.Create(ctx, request, callOpts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return nil, nil
	}
	return &res.Object.Collection, nil
}

// CollectionListIterator iterates over collection list pages without managing page tokens manually.
// Create it with ListIterator; then call Next until it returns (nil, nil).
type CollectionListIterator struct {
	collections *Collections
	size        *int64
	nextToken   *string
	done        bool
	callOpts    []operations.Option
}

// ListIterator returns an iterator that fetches collection list pages. Pass nil for listOpts to use defaults.
// Call Next(ctx) in a loop; when it returns (nil, nil), there are no more pages.
func (p *ProjectCollections) ListIterator(ctx context.Context, listOpts *ListCollectionsOpts, opts ...operations.Option) *CollectionListIterator {
	if opts == nil {
		opts = []operations.Option{}
	}
	it := &CollectionListIterator{collections: p.client.collections, callOpts: opts}
	if listOpts != nil {
		it.size = listOpts.Size
		if listOpts.PageToken != nil {
			tok := *listOpts.PageToken
			it.nextToken = &tok
		}
	}
	return it
}

// Next fetches the next page. It returns (result, nil), (nil, error), or (nil, nil) when there are no more pages.
func (it *CollectionListIterator) Next(ctx context.Context) (*ListCollectionsResult, error) {
	if it.done {
		return nil, nil
	}
	opts := (*ListCollectionsOpts)(nil)
	if it.size != nil || it.nextToken != nil {
		opts = &ListCollectionsOpts{Size: it.size, PageToken: it.nextToken}
	}
	res, err := it.collections.List(ctx, opts, it.callOpts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		it.done = true
		return &ListCollectionsResult{Collections: nil, NextPageToken: nil}, nil
	}
	if res.Object.NextPageToken == nil || *res.Object.NextPageToken == "" {
		it.done = true
	} else {
		it.nextToken = res.Object.NextPageToken
	}
	return &ListCollectionsResult{
		Collections:   res.Object.Collections,
		NextPageToken: res.Object.NextPageToken,
	}, nil
}

// ListAll fetches all collection pages and returns a single slice. Use with care on projects with many collections.
func (p *ProjectCollections) ListAll(ctx context.Context, listOpts *ListCollectionsOpts, opts ...operations.Option) ([]components.CollectionResponse, error) {
	it := p.ListIterator(ctx, listOpts, opts...)
	var out []components.CollectionResponse
	for {
		page, err := it.Next(ctx)
		if err != nil {
			return nil, err
		}
		if page == nil {
			break
		}
		if len(page.Collections) > 0 {
			out = append(out, page.Collections...)
		}
	}
	return out, nil
}

// Collection is a handle for a single collection (by name).
// Use it for collection-level operations and document operations without passing the collection name each time.
type Collection struct {
	client *Client
	name   string
}

// Get returns metadata for the collection.
func (c *Collection) Get(ctx context.Context, opts ...operations.Option) (*components.CollectionResponse, error) {
	res, err := c.client.collections.Get(ctx, c.name, opts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return nil, nil
	}
	return &res.Object.Collection, nil
}

// Update updates the collection configuration (description, metadata tags and
// snapshot retention) and returns the updated collection metadata. IndexConfigs
// in the body is deprecated: it updates the default main branch's schema only;
// use Branches().Update instead.
func (c *Collection) Update(ctx context.Context, body UpdateCollectionOptions, opts ...operations.Option) (*components.CollectionResponse, error) {
	res, err := c.client.collections.Update(ctx, c.name, body, opts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return nil, nil
	}
	return &res.Object.Collection, nil
}

// Delete deletes the collection.
func (c *Collection) Delete(ctx context.Context, opts ...operations.Option) (*operations.DeleteCollectionResponse, error) {
	return c.client.collections.Delete(ctx, c.name, opts...)
}

// Query runs a search query on the collection.
// When the API returns isDocsInline=false and docsUrl, the SDK fetches docs from the presigned URL automatically so result.Docs is always populated.
// A missing input Ref returns ResourceNotFoundError; a dangling Alias returns BadRequestError.
func (c *Collection) Query(ctx context.Context, input QueryInput, opts ...operations.Option) (*QueryResult, error) {
	res, err := c.client.collections.Query(ctx, c.name, input, opts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return &QueryResult{Docs: nil, Took: 0, Total: 0, MaxScore: nil}, nil
	}
	obj := res.Object
	if !obj.IsDocsInline && obj.DocsURL != nil && *obj.DocsURL != "" {
		if err := fetchJSONFromURL(ctx, c.client, *obj.DocsURL, &obj.Docs); err != nil {
			return nil, fmt.Errorf("fetch query docs from URL: %w", err)
		}
	}
	return &QueryResult{
		Docs:     obj.Docs,
		Took:     obj.Took,
		Total:    obj.Total,
		MaxScore: obj.MaxScore,
		Facets:   obj.Facets,
		Rerank:   obj.Rerank,
	}, nil
}

// Docs returns a handle for document operations on this collection.
func (c *Collection) Docs() *CollectionDocs {
	return &CollectionDocs{client: c.client, name: c.name}
}

// Branches returns a handle for branch operations on this collection.
func (c *Collection) Branches() *CollectionBranches {
	return &CollectionBranches{collection: c}
}

// Tags returns a handle for tag operations on this collection.
func (c *Collection) Tags() *CollectionTags {
	return &CollectionTags{collection: c}
}

// Aliases returns a handle for alias operations on this collection.
func (c *Collection) Aliases() *CollectionAliases {
	return &CollectionAliases{collection: c}
}

// CollectionDocs provides document operations for a single collection.
type CollectionDocs struct {
	client *Client
	name   string
}

// List lists documents in the collection (one page).
// Pass nil for listOpts to use defaults: no size or page token is sent, and the
// server returns its default page of 100 documents.
// A missing listOpts Ref returns ResourceNotFoundError; a dangling Alias returns BadRequestError.
func (d *CollectionDocs) List(ctx context.Context, listOpts *ListDocsOpts, opts ...operations.Option) (*ListDocsResult, error) {
	var size *int64
	var pageToken *string
	var includeVectors *bool
	var filter map[string]any
	var partitionFilter *components.PartitionFilter
	var fields *components.FieldsSelectorUnion
	var ref *components.RefContext
	var sort []map[string]any
	var consistentRead *bool
	if listOpts != nil {
		size = listOpts.Size
		pageToken = listOpts.PageToken
		includeVectors = listOpts.IncludeVectors
		filter = listOpts.Filter
		partitionFilter = listOpts.PartitionFilter
		fields = listOpts.Fields
		ref = listOpts.Ref
		sort = listOpts.Sort
		consistentRead = listOpts.ConsistentRead
	}
	var res *operations.ListDocsResponse
	var err error
	if filter != nil || partitionFilter != nil || fields != nil || ref != nil || sort != nil || consistentRead != nil {
		res, err = d.client.docs.ListExtended(ctx, d.name, operations.ListDocsExtendedRequestBody{
			Size:            size,
			PageToken:       pageToken,
			Sort:            sort,
			Filter:          filter,
			PartitionFilter: partitionFilter,
			Fields:          fields,
			IncludeVectors:  includeVectors,
			Ref:             ref,
			ConsistentRead:  consistentRead,
		}, opts...)
	} else {
		res, err = d.client.docs.List(ctx, d.name, size, pageToken, includeVectors, opts...)
	}
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return &ListDocsResult{Docs: nil, Total: 0, NextPageToken: nil}, nil
	}
	obj := res.Object
	if !obj.IsDocsInline && obj.DocsURL != nil && *obj.DocsURL != "" {
		if err := fetchJSONFromURL(ctx, d.client, *obj.DocsURL, &obj.Docs); err != nil {
			return nil, fmt.Errorf("fetch list docs from URL: %w", err)
		}
	}
	return &ListDocsResult{
		Docs:          obj.Docs,
		Total:         obj.Total,
		NextPageToken: obj.NextPageToken,
	}, nil
}

// DocListIterator iterates over document list pages without managing page tokens manually.
// Create it with ListIterator; then call Next until it returns (nil, nil).
// Whether there are more pages is determined only by the API's nextPageToken—the number of
// documents per page may be less than the requested size (e.g. due to payload size limits),
// and a page with a substring filter can be empty while more pages follow.
type DocListIterator struct {
	client          *Client
	docs            *Docs
	name            string
	size            *int64
	nextToken       *string
	includeVectors  *bool
	filter          map[string]any
	partitionFilter *components.PartitionFilter
	fields          *components.FieldsSelectorUnion
	ref             *components.RefContext
	sort            []map[string]any
	consistentRead  *bool
	done            bool
	callOpts        []operations.Option
}

// ListIterator returns an iterator that fetches document list pages. Pass nil for listOpts to use defaults.
// Call Next(ctx) in a loop; when it returns (nil, nil), there are no more pages.
func (d *CollectionDocs) ListIterator(ctx context.Context, listOpts *ListDocsOpts, opts ...operations.Option) *DocListIterator {
	if opts == nil {
		opts = []operations.Option{}
	}
	it := &DocListIterator{client: d.client, docs: d.client.docs, name: d.name, callOpts: opts}
	if listOpts != nil {
		it.size = listOpts.Size
		if listOpts.PageToken != nil {
			tok := *listOpts.PageToken
			it.nextToken = &tok
		}
		it.includeVectors = listOpts.IncludeVectors
		it.filter = listOpts.Filter
		it.partitionFilter = listOpts.PartitionFilter
		it.fields = listOpts.Fields
		it.ref = listOpts.Ref
		it.sort = listOpts.Sort
		it.consistentRead = listOpts.ConsistentRead
	}
	return it
}

// Next fetches the next page. It returns (result, nil), (nil, error), or (nil, nil) when there are no more pages.
func (it *DocListIterator) Next(ctx context.Context) (*ListDocsResult, error) {
	if it.done {
		return nil, nil
	}
	var res *operations.ListDocsResponse
	var err error
	if it.filter != nil || it.partitionFilter != nil || it.fields != nil || it.ref != nil || it.sort != nil || it.consistentRead != nil {
		res, err = it.docs.ListExtended(ctx, it.name, operations.ListDocsExtendedRequestBody{
			Size:            it.size,
			PageToken:       it.nextToken,
			Sort:            it.sort,
			Filter:          it.filter,
			PartitionFilter: it.partitionFilter,
			Fields:          it.fields,
			IncludeVectors:  it.includeVectors,
			Ref:             it.ref,
			ConsistentRead:  it.consistentRead,
		}, it.callOpts...)
	} else {
		res, err = it.docs.List(ctx, it.name, it.size, it.nextToken, it.includeVectors, it.callOpts...)
	}
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		it.done = true
		return &ListDocsResult{Docs: nil, Total: 0, NextPageToken: nil}, nil
	}
	obj := res.Object
	if !obj.IsDocsInline && obj.DocsURL != nil && *obj.DocsURL != "" {
		if err := fetchJSONFromURL(ctx, it.client, *obj.DocsURL, &obj.Docs); err != nil {
			return nil, fmt.Errorf("fetch list docs from URL: %w", err)
		}
	}
	if obj.NextPageToken == nil || *obj.NextPageToken == "" {
		it.done = true
	} else {
		it.nextToken = obj.NextPageToken
	}
	return &ListDocsResult{
		Docs:          obj.Docs,
		Total:         obj.Total,
		NextPageToken: obj.NextPageToken,
	}, nil
}

// ListAll fetches all document pages and returns a single slice of docs. Use with care on large collections.
// listOpts.Size is recommended (e.g. 100) to control page size; nil listOpts uses API defaults.
// The API may return fewer docs per page than requested (e.g. due to payload limits), or none
// with a substring filter; iteration continues until the API reports no more pages via nextPageToken.
func (d *CollectionDocs) ListAll(ctx context.Context, listOpts *ListDocsOpts, opts ...operations.Option) ([]map[string]any, error) {
	it := d.ListIterator(ctx, listOpts, opts...)
	var out []map[string]any
	for {
		page, err := it.Next(ctx)
		if err != nil {
			return nil, err
		}
		if page == nil {
			break
		}
		if len(page.Docs) > 0 {
			for _, d := range page.Docs {
				out = append(out, d.Doc)
			}
		}
	}
	return out, nil
}

// Upsert upserts documents into the collection.
func (d *CollectionDocs) Upsert(ctx context.Context, body UpsertDocsInput, opts ...operations.Option) (*operations.UpsertDocsResponse, error) {
	return d.client.docs.Upsert(ctx, d.name, body, opts...)
}

// GetBulkUpsertInfo returns info required for bulk upload (presigned URL, object key, and optionally sizeLimitBytes).
// When sizeLimitBytes is present, the upload payload must not exceed it (e.g. LambdaDB uses 200 MiB).
func (d *CollectionDocs) GetBulkUpsertInfo(ctx context.Context, opts ...operations.Option) (*GetBulkUpsertInfoResult, error) {
	return d.getBulkUpsertInfo(ctx, nil, opts...)
}

// GetBulkUpsertInfoForBranch returns upload info scoped to the given write
// branch. The same branch must be used for the completion request.
func (d *CollectionDocs) GetBulkUpsertInfoForBranch(ctx context.Context, branch string, opts ...operations.Option) (*GetBulkUpsertInfoResult, error) {
	return d.getBulkUpsertInfo(ctx, &branch, opts...)
}

func (d *CollectionDocs) getBulkUpsertInfo(ctx context.Context, branch *string, opts ...operations.Option) (*GetBulkUpsertInfoResult, error) {
	res, err := d.client.docs.GetBulkUpsertInfo(ctx, d.name, branch, opts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return nil, nil
	}
	o := res.Object
	return &GetBulkUpsertInfoResult{
		URL:            o.URL,
		ObjectKey:      o.ObjectKey,
		Type:           o.Type,
		HTTPMethod:     o.HTTPMethod,
		SizeLimitBytes: o.SizeLimitBytes,
		Headers:        o.Headers,
	}, nil
}

// MaxBulkUpsertPayloadBytes is the typical LambdaDB bulk upsert payload limit (200 MiB). The actual limit is returned by GetBulkUpsertInfo (sizeLimitBytes); use this constant only for reference or when validating before calling the API.
const MaxBulkUpsertPayloadBytes = 200 * 1024 * 1024

// BulkUpsert bulk upserts documents into the collection.
// The uploaded object (via presigned URL) must not exceed the size limit returned by GetBulkUpsertInfo (e.g. 200 MiB).
func (d *CollectionDocs) BulkUpsert(ctx context.Context, body BulkUpsertInput, opts ...operations.Option) (*operations.BulkUpsertDocsResponse, error) {
	return d.client.docs.BulkUpsert(ctx, d.name, body, opts...)
}

// BulkUpsertDocuments runs the full bulk upsert flow: obtains a presigned URL, uploads the documents as JSON, and completes the bulk upsert.
// It is a convenience over calling GetBulkUpsertInfo, uploading to the presigned URL, and BulkUpsert separately.
// The body format is the same as Upsert (docs array). When the API returns sizeLimitBytes in GetBulkUpsertInfo, payload size is validated against it before uploading.
func (d *CollectionDocs) BulkUpsertDocuments(ctx context.Context, body UpsertDocsInput, opts ...operations.Option) (*operations.BulkUpsertDocsResponse, error) {
	info, err := d.getBulkUpsertInfo(ctx, body.Branch, opts...)
	if err != nil {
		return nil, fmt.Errorf("get bulk upsert info: %w", err)
	}
	if info == nil {
		return nil, fmt.Errorf("get bulk upsert info: empty response")
	}

	payload := operations.UpsertDocsRequestBody{Docs: body.Docs}
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal documents: %w", err)
	}

	if info.SizeLimitBytes != nil && *info.SizeLimitBytes > 0 && int64(len(jsonBody)) > *info.SizeLimitBytes {
		return nil, fmt.Errorf("upload size %d bytes exceeds limit %d bytes (from API)", len(jsonBody), *info.SizeLimitBytes)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", info.URL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create upload request: %w", err)
	}
	for key, value := range info.Headers {
		req.Header.Set(key, value)
	}
	contentType := "application/json"
	if info.Type != nil && string(*info.Type) != "" {
		contentType = string(*info.Type)
	}
	req.Header.Set("Content-Type", contentType)
	if info.HTTPMethod != nil && string(*info.HTTPMethod) != "" {
		req.Method = string(*info.HTTPMethod)
	}

	resp, err := d.client.transferClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload to presigned URL: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upload failed: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	return d.client.docs.BulkUpsert(ctx, d.name, operations.BulkUpsertDocsRequestBody{
		ObjectKey: info.ObjectKey,
		Type:      info.Type,
		Branch:    body.Branch,
	}, opts...)
}

// Update updates documents in the collection.
func (d *CollectionDocs) Update(ctx context.Context, body UpdateDocsInput, opts ...operations.Option) (*operations.UpdateDocsResponse, error) {
	return d.client.docs.Update(ctx, d.name, body, opts...)
}

// Delete deletes documents from the collection.
func (d *CollectionDocs) Delete(ctx context.Context, body DeleteDocsInput, opts ...operations.Option) (*operations.DeleteDocsResponse, error) {
	return d.client.docs.Delete(ctx, d.name, body, opts...)
}

// Fetch fetches documents by IDs from the collection.
// When the API returns isDocsInline=false and docsUrl, the SDK fetches docs from the presigned URL automatically so result.Docs is always populated.
// A missing body Ref returns ResourceNotFoundError; a dangling Alias returns BadRequestError.
func (d *CollectionDocs) Fetch(ctx context.Context, body FetchDocsInput, opts ...operations.Option) (*FetchResult, error) {
	res, err := d.client.docs.Fetch(ctx, d.name, body, opts...)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Object == nil {
		return &FetchResult{Docs: nil, Total: 0, Took: 0}, nil
	}
	obj := res.Object
	if !obj.IsDocsInline && obj.DocsURL != nil && *obj.DocsURL != "" {
		if err := fetchJSONFromURL(ctx, d.client, *obj.DocsURL, &obj.Docs); err != nil {
			return nil, fmt.Errorf("fetch docs from URL: %w", err)
		}
	}
	return &FetchResult{
		Docs:  obj.Docs,
		Total: obj.Total,
		Took:  obj.Took,
	}, nil
}

// fetchJSONFromURL decodes one document at a time, without retaining a second
// encoded copy of the entire array. The returned slice still holds all documents.
func fetchJSONFromURL[T any](ctx context.Context, c *Client, url string, v *[]T) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	resp, err := c.transferClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("download failed: status %d, body: %s", resp.StatusCode, string(body))
	}
	decoder := json.NewDecoder(resp.Body)
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	var docs []T
	if token != nil { // Preserve JSON null as a nil slice.
		if token != json.Delim('[') {
			return fmt.Errorf("expected document array")
		}
		docs = make([]T, 0)
		for decoder.More() {
			var doc T
			if err := decoder.Decode(&doc); err != nil {
				return err
			}
			docs = append(docs, doc)
		}
		if _, err := decoder.Token(); err != nil { // Closing bracket, including truncation errors.
			return err
		}
	}
	// Require EOF so trailing JSON, transfer failures, and gzip checksum failures
	// cannot turn a truncated or corrupted download into a partial success.
	if _, err := decoder.Token(); err != io.EOF {
		if err != nil {
			return err
		}
		return fmt.Errorf("unexpected data after document array")
	}
	*v = docs
	return nil
}
