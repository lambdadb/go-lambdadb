package operations

import (
	"github.com/lambdadb/go-lambdadb/internal/utils"
	"github.com/lambdadb/go-lambdadb/models/components"
)

type ListDocsRequest struct {
	// Collection name.
	CollectionName string `pathParam:"style=simple,explode=false,name=collectionName"`
	// Number of documents per page, from 1 to 1000. The server default is 100.
	Size *int64 `queryParam:"style=form,explode=true,name=size"`
	// Opaque position returned as nextPageToken. Repeat the other parameters
	// to continue in the current data; a malformed token or a change to the
	// request conditions returns 400.
	PageToken *string `queryParam:"style=form,explode=true,name=pageToken"`
	// Set to true to include vector values in the response. Defaults to false.
	IncludeVectors *bool `default:"false" queryParam:"style=form,explode=true,name=includeVectors"`
}

func (l *ListDocsRequest) GetCollectionName() string {
	if l == nil {
		return ""
	}
	return l.CollectionName
}

func (l *ListDocsRequest) GetSize() *int64 {
	if l == nil {
		return nil
	}
	return l.Size
}

func (l *ListDocsRequest) GetPageToken() *string {
	if l == nil {
		return nil
	}
	return l.PageToken
}

func (l *ListDocsRequest) GetIncludeVectors() *bool {
	if l == nil {
		return nil
	}
	return l.IncludeVectors
}

type ListDocsExtendedRequestBody struct {
	// Number of documents per page, from 1 to 1000. The server default is 100.
	Size *int64 `json:"size,omitzero"`
	// Opaque position in the requested order. Repeat the original request body
	// with nextPageToken as pageToken; a malformed token, incompatible sort
	// value or change to the request conditions returns 400.
	PageToken *string `json:"pageToken,omitzero"`
	// Order by up to four keyword, long, double or datetime fields: each object
	// maps one field name to "asc" or "desc". Ascending document ID breaks ties
	// and is the default order when sort is omitted.
	Sort []map[string]any `json:"sort,omitzero"`
	// Filter applied before pagination: queryString, substring, or a bool of
	// them. With a substring clause, a page can end early (see
	// ListDocsResponseBody.NextPageToken).
	Filter map[string]any `json:"filter,omitzero"`
	// Restricts the request to matching partition values.
	PartitionFilter *components.PartitionFilter `json:"partitionFilter,omitzero"`
	// An object to specify a list of field names to include and/or exclude in the result.
	Fields *components.FieldsSelectorUnion `json:"fields,omitzero"`
	// Set to true to include vector values in the response. Defaults to false.
	IncludeVectors *bool `default:"false" json:"includeVectors"`
	// Collection branch, tag, or alias to read. A missing ref returns
	// ResourceNotFoundError; a dangling alias returns BadRequestError.
	Ref *components.RefContext `json:"ref,omitzero"`
	// Include pending ordinary writes from the branch and its inherited history
	// as of this page request. Requires a branch or an alias that targets a
	// branch; tags and aliases targeting tags reject true with 400. Nil omits
	// the field (server default false).
	ConsistentRead *bool `json:"consistentRead,omitzero"`
}

func (l ListDocsExtendedRequestBody) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(l, "", false)
}

func (l *ListDocsExtendedRequestBody) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &l, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (l *ListDocsExtendedRequestBody) GetSize() *int64 {
	if l == nil {
		return nil
	}
	return l.Size
}

func (l *ListDocsExtendedRequestBody) GetPageToken() *string {
	if l == nil {
		return nil
	}
	return l.PageToken
}

func (l *ListDocsExtendedRequestBody) GetSort() []map[string]any {
	if l == nil {
		return nil
	}
	return l.Sort
}

func (l *ListDocsExtendedRequestBody) GetFilter() map[string]any {
	if l == nil {
		return nil
	}
	return l.Filter
}

func (l *ListDocsExtendedRequestBody) GetPartitionFilter() *components.PartitionFilter {
	if l == nil {
		return nil
	}
	return l.PartitionFilter
}

func (l *ListDocsExtendedRequestBody) GetFields() *components.FieldsSelectorUnion {
	if l == nil {
		return nil
	}
	return l.Fields
}

func (l *ListDocsExtendedRequestBody) GetIncludeVectors() *bool {
	if l == nil {
		return nil
	}
	return l.IncludeVectors
}

func (l *ListDocsExtendedRequestBody) GetRef() *components.RefContext {
	if l == nil {
		return nil
	}
	return l.Ref
}

func (l *ListDocsExtendedRequestBody) GetConsistentRead() *bool {
	if l == nil {
		return nil
	}
	return l.ConsistentRead
}

type ListDocsExtendedRequest struct {
	// Collection name.
	CollectionName string                      `pathParam:"style=simple,explode=false,name=collectionName"`
	Body           ListDocsExtendedRequestBody `request:"mediaType=application/json"`
}

func (l *ListDocsExtendedRequest) GetCollectionName() string {
	if l == nil {
		return ""
	}
	return l.CollectionName
}

func (l *ListDocsExtendedRequest) GetBody() ListDocsExtendedRequestBody {
	if l == nil {
		return ListDocsExtendedRequestBody{}
	}
	return l.Body
}

// ListDocsDoc - A single document in a list response.
type ListDocsDoc struct {
	Collection string         `json:"collection"`
	Doc        map[string]any `json:"doc"`
}

func (l *ListDocsDoc) GetCollection() string {
	if l == nil {
		return ""
	}
	return l.Collection
}

func (l *ListDocsDoc) GetDoc() map[string]any {
	if l == nil {
		return map[string]any{}
	}
	return l.Doc
}

// ListDocsResponseBody - Documents list.
type ListDocsResponseBody struct {
	Total int64 `json:"total"`
	// A list of documents.
	Docs []ListDocsDoc `json:"docs"`
	// Present while more documents may follow. With a substring filter, a page
	// can hold fewer than size documents, or none, while the token is present:
	// the server ends the page early when verifying the filter reaches its
	// limit. Follow the token until it is absent.
	NextPageToken *string `json:"nextPageToken,omitzero"`
	// Whether the list of documents is included in the response.
	IsDocsInline bool `json:"isDocsInline"`
	// Download URL for the list of documents when not inline.
	DocsURL *string `json:"docsUrl,omitzero"`
}

func (l *ListDocsResponseBody) GetTotal() int64 {
	if l == nil {
		return 0
	}
	return l.Total
}

func (l *ListDocsResponseBody) GetDocs() []ListDocsDoc {
	if l == nil {
		return []ListDocsDoc{}
	}
	return l.Docs
}

func (l *ListDocsResponseBody) GetNextPageToken() *string {
	if l == nil {
		return nil
	}
	return l.NextPageToken
}

func (l *ListDocsResponseBody) GetIsDocsInline() bool {
	if l == nil {
		return false
	}
	return l.IsDocsInline
}

func (l *ListDocsResponseBody) GetDocsURL() *string {
	if l == nil {
		return nil
	}
	return l.DocsURL
}

type ListDocsResponse struct {
	HTTPMeta components.HTTPMetadata `json:"-"`
	// Documents list.
	Object *ListDocsResponseBody
}

func (l ListDocsResponse) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(l, "", false)
}

func (l *ListDocsResponse) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &l, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (l *ListDocsResponse) GetHTTPMeta() components.HTTPMetadata {
	if l == nil {
		return components.HTTPMetadata{}
	}
	return l.HTTPMeta
}

func (l *ListDocsResponse) GetObject() *ListDocsResponseBody {
	if l == nil {
		return nil
	}
	return l.Object
}
