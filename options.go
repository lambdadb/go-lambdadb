package lambdadb

import (
	"time"

	"github.com/lambdadb/go-lambdadb/models/components"
	"github.com/lambdadb/go-lambdadb/models/operations"
)

// ListDocsOpts holds optional parameters for listing documents (request only).
// Pass nil to use defaults.
// Note: isDocsInline and docsUrl are response-only fields from the API; they are not request options.
// When the API returns isDocsInline=false and docsUrl, the SDK automatically fetches the document list from that URL.
type ListDocsOpts struct {
	// Number of documents per page, from 1 to 1000. The server default is 100.
	Size *int64
	// Opaque position in the requested order, returned as NextPageToken.
	// Repeat the other options unchanged with it; a malformed token or a
	// change to the request conditions returns 400.
	PageToken *string
	// Include vector values in the response.
	IncludeVectors *bool
	// Filter applied before pagination. When set, the SDK uses the extended list endpoint.
	// With a substring clause, a page can hold fewer than Size documents, or
	// none, while NextPageToken is present; follow the token until it is absent.
	Filter map[string]any
	// Partition filter applied before pagination. When set, the SDK uses the extended list endpoint.
	PartitionFilter *components.PartitionFilter
	// Field selector. When set, the SDK uses the extended list endpoint.
	Fields *components.FieldsSelectorUnion
	// Collection branch, tag, or alias to read. When set, the SDK uses the
	// extended list endpoint. A missing ref returns ResourceNotFoundError; a
	// dangling alias returns BadRequestError.
	Ref *RefContext
	// Sort order: 1 to 4 objects, each mapping one keyword, long, double or
	// datetime field name to "asc" or "desc", applied in the given order.
	// Ascending document ID breaks ties and is the order when Sort is nil.
	// When set, the SDK uses the extended list endpoint. Nil sends no sort; a
	// non-nil empty slice is sent as [] and rejected by the server.
	Sort []map[string]any
	// Include pending ordinary writes of the branch and its inherited history
	// as of each page request. Valid for a branch (including the default main)
	// or an alias that targets a branch; tags and aliases targeting tags
	// reject true with 400. When set, the SDK uses the extended list endpoint.
	// Nil sends no consistentRead (server default false).
	ConsistentRead *bool
}

// ListCollectionsOpts holds optional parameters for listing collections.
// Pass nil to use defaults.
type ListCollectionsOpts struct {
	// Max number of collections to return at once.
	Size *int64
	// Next page token for pagination. Nil or empty sends no token, which
	// selects the first page; the server rejects an empty token.
	PageToken *string
}

// Public API type aliases for request/response bodies.
// These map to the underlying operations types for a cleaner public API.

// CreateCollectionOptions configures a new collection (alias of operations.CreateCollectionRequest).
type CreateCollectionOptions = operations.CreateCollectionRequest

// UpdateCollectionOptions configures a collection update (alias of operations.UpdateCollectionRequestBody).
type UpdateCollectionOptions = operations.UpdateCollectionRequestBody

// QueryInput is the query body for collection search (alias of operations.QueryCollectionRequestBody).
type QueryInput = operations.QueryCollectionRequestBody

// UpsertDocsInput is the body for upserting documents (alias of operations.UpsertDocsRequestBody).
type UpsertDocsInput = operations.UpsertDocsRequestBody

// UpdateDocsInput is the body for updating documents (alias of operations.UpdateDocsRequestBody).
type UpdateDocsInput = operations.UpdateDocsRequestBody

// DeleteDocsInput is the body for deleting documents (alias of operations.DeleteDocsRequestBody).
type DeleteDocsInput = operations.DeleteDocsRequestBody

// FetchDocsInput is the body for fetching documents by ID (alias of operations.FetchDocsRequestBody).
type FetchDocsInput = operations.FetchDocsRequestBody

// BulkUpsertInput is the body for bulk upsert (alias of operations.BulkUpsertDocsRequestBody).
type BulkUpsertInput = operations.BulkUpsertDocsRequestBody

// RefContext selects a branch, tag, or alias for a read. A missing ref returns
// ResourceNotFoundError; a dangling alias returns BadRequestError.
type RefContext = components.RefContext

// RefKind identifies the kind of ref selected for a read.
type RefKind = components.RefKind

// RefSource selects a source in the same collection. Branch and tag creation
// both accept a branch or tag; AsOf is valid only for a branch source.
type RefSource = components.RefSource

// RefSourceKind identifies a branch or tag source.
type RefSourceKind = components.RefSourceKind

// AliasTarget selects a branch or tag for an alias.
type AliasTarget = components.AliasTarget

// SnapshotDetails identifies an immutable committed snapshot.
type SnapshotDetails = components.SnapshotDetails

// ParentBranchDetails records the direct source branch at creation time.
type ParentBranchDetails = components.ParentBranchDetails

// BranchDetails describes a branch and its current head and fixed creation source.
type BranchDetails = components.BranchDetails

// TagDetails describes a tag and its current published snapshot, if any.
type TagDetails = components.TagDetails

// RollbackBranchResponse is the committed result of Branches().Rollback.
type RollbackBranchResponse = components.RollbackBranchResponse

// AliasDetails describes an alias returned by the Data Versioning API.
type AliasDetails = components.AliasDetails

// AliasTargetKind is the resolved target kind returned by the API.
type AliasTargetKind = components.AliasTargetKind

// MessageResponse is returned by successful delete operations.
type MessageResponse = components.MessageResponse

const (
	RefKindBranch = components.RefKindBranch
	RefKindTag    = components.RefKindTag
	RefKindAlias  = components.RefKindAlias

	RefSourceKindBranch   = components.RefSourceKindBranch
	RefSourceKindTag      = components.RefSourceKindTag
	AliasTargetKindBranch = components.AliasTargetKindBranch
	AliasTargetKindTag    = components.AliasTargetKindTag
)

// BranchRef selects a branch for a read.
func BranchRef(name string) *RefContext {
	return &RefContext{Kind: RefKindBranch, Name: name}
}

// TagRef selects an immutable tag for a read.
func TagRef(name string) *RefContext {
	return &RefContext{Kind: RefKindTag, Name: name}
}

// AliasRef selects an alias for a read.
func AliasRef(name string) *RefContext {
	return &RefContext{Kind: RefKindAlias, Name: name}
}

// BranchSource selects a branch as the source of a new branch or tag.
func BranchSource(name string) *RefSource {
	return &RefSource{Kind: RefSourceKindBranch, Name: name}
}

// BranchSourceAt selects the latest retained committed snapshot on a branch at
// or before the supplied time as the source of a new branch or tag. Inherited
// and pending writes are excluded.
func BranchSourceAt(name string, asOf time.Time) *RefSource {
	return &RefSource{
		Kind: RefSourceKindBranch,
		Name: name,
		AsOf: Int64(asOf.UnixMilli()),
	}
}

// TagSource selects an immutable tag as the source of a new branch or tag.
// AsOf is not valid with a tag source.
func TagSource(name string) *RefSource {
	return &RefSource{Kind: RefSourceKindTag, Name: name}
}

// BranchTarget selects a branch as an alias target.
func BranchTarget(name string) AliasTarget {
	return AliasTarget{Kind: RefSourceKindBranch, Name: name}
}

// TagTarget selects a tag as an alias target.
func TagTarget(name string) AliasTarget {
	return AliasTarget{Kind: RefSourceKindTag, Name: name}
}
