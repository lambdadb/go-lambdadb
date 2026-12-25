package operations

import (
	"github.com/lambdadb/go-lambdadb/internal/utils"
	"github.com/lambdadb/go-lambdadb/models/components"
	"github.com/lambdadb/go-lambdadb/optionalnullable"
)

type QueryCollectionRequestBody struct {
	// Optional query-level reranking. Unset omits rerank; explicit null preserves
	// legacy search. The server calls the provider; no provider API key is supplied by the caller.
	Rerank optionalnullable.OptionalNullable[components.RerankConfig] `json:"rerank,omitempty"`
	Facets map[string]components.FacetRequest                         `json:"facets,omitzero"`
	// Number of documents to return, up to 1000. Zero requires at least one facet.
	Size *int64 `json:"size,omitzero"`
	// Bayesian retrieval without rerank requires 1 <= size <= candidateSize <= 1000.
	// With rerank, omit this field and use rerank.candidateSize. Unsupported for
	// other queries. The server validates budgets; the SDK inserts no default.
	CandidateSize *int64 `json:"candidateSize,omitzero"`
	// True returns SubqueryScores, the retrieval score of each hybrid subquery,
	// with every document. Requires a top-level hybrid query (rrf, bayesian, mm
	// or l2); the server returns 400 for other queries and when a subquery gives
	// a candidate a score that is not a finite number. Nil omits the field, which
	// means false. The returned documents, their order and other scores are unchanged.
	IncludeSubqueryScores *bool `json:"includeSubqueryScores,omitzero"`
	// Query object. Each knn uses exactly one non-null queryText, queryInputs or
	// queryVector, with k from 1 to 1000. queryText and queryInputs (ordered
	// {"type":"text"|"image","value":...} parts) require a native embedding field;
	// queryVector works on any vector field and skips inference. A substring
	// clause, {"substring": {"field": "body", "value": "refund"}}, is accepted
	// in any clause position and never contributes to the score.
	Query map[string]any `json:"query"`
	// True overlays eligible inherited and own pending writes on the selected
	// branch's committed snapshot: a directly selected branch (or main when Ref
	// is omitted) or an alias that currently targets a branch, resolved by the
	// server when the request is admitted. False or nil reads only the snapshot
	// of a branch. Tag refs and aliases targeting tags always include the writes
	// the tag captured at creation and reject true with 400. Pending bulk
	// imports are excluded until a background build materializes them.
	ConsistentRead *bool `default:"false" json:"consistentRead"`
	// If your application need to include vector values in the response, set includeVectors to true.
	IncludeVectors *bool `default:"false" json:"includeVectors"`
	// List of field name, sort direction pairs.
	Sort []map[string]any `json:"sort,omitzero"`
	// An object to specify a list of field names to include and/or exclude in the result.
	Fields          *components.FieldsSelectorUnion `json:"fields,omitzero"`
	PartitionFilter *components.PartitionFilter     `json:"partitionFilter,omitzero"`
	// Collection branch, tag, or alias to read. A missing ref returns
	// ResourceNotFoundError; a dangling alias returns BadRequestError.
	Ref *components.RefContext `json:"ref,omitzero"`
}

func (q QueryCollectionRequestBody) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(q, "", false)
}

func (q *QueryCollectionRequestBody) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &q, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (q *QueryCollectionRequestBody) GetSize() *int64 {
	if q == nil {
		return nil
	}
	return q.Size
}

func (q *QueryCollectionRequestBody) GetCandidateSize() *int64 {
	if q == nil {
		return nil
	}
	return q.CandidateSize
}

func (q *QueryCollectionRequestBody) GetIncludeSubqueryScores() *bool {
	if q == nil {
		return nil
	}
	return q.IncludeSubqueryScores
}

func (q *QueryCollectionRequestBody) GetQuery() map[string]any {
	if q == nil {
		return map[string]any{}
	}
	return q.Query
}

func (q *QueryCollectionRequestBody) GetConsistentRead() *bool {
	if q == nil {
		return nil
	}
	return q.ConsistentRead
}

func (q *QueryCollectionRequestBody) GetIncludeVectors() *bool {
	if q == nil {
		return nil
	}
	return q.IncludeVectors
}

func (q *QueryCollectionRequestBody) GetSort() []map[string]any {
	if q == nil {
		return nil
	}
	return q.Sort
}

func (q *QueryCollectionRequestBody) GetFields() *components.FieldsSelectorUnion {
	if q == nil {
		return nil
	}
	return q.Fields
}

func (q *QueryCollectionRequestBody) GetPartitionFilter() *components.PartitionFilter {
	if q == nil {
		return nil
	}
	return q.PartitionFilter
}

func (q *QueryCollectionRequestBody) GetRef() *components.RefContext {
	if q == nil {
		return nil
	}
	return q.Ref
}

type QueryCollectionRequest struct {
	// Collection name.
	CollectionName string                     `pathParam:"style=simple,explode=false,name=collectionName"`
	Body           QueryCollectionRequestBody `request:"mediaType=application/json"`
}

func (q *QueryCollectionRequest) GetCollectionName() string {
	if q == nil {
		return ""
	}
	return q.CollectionName
}

func (q *QueryCollectionRequest) GetBody() QueryCollectionRequestBody {
	if q == nil {
		return QueryCollectionRequestBody{}
	}
	return q.Body
}

type QueryCollectionDoc struct {
	// Collection name.
	Collection string `json:"collection"`
	// Final sorting score. Applied reranking uses a 0-1 evaluation score,
	// not a relevance probability; otherwise the original retrieval/fusion score.
	Score *float64 `json:"score,omitzero"`
	// Original retrieval/fusion score, outside Doc; only present when applied.
	RetrievalScore *float64       `json:"retrievalScore,omitempty"`
	Doc            map[string]any `json:"doc"`
	// Score that each hybrid subquery gave the document before fusion, in request
	// order; only present when IncludeSubqueryScores is true, whether or not
	// reranking is applied. A nil entry means that the document is outside the
	// candidates retrieved for that subquery, not that it does not match; zero is
	// a computed score. Scales differ between subqueries.
	SubqueryScores []*float64 `json:"subqueryScores,omitempty"`
}

func (q *QueryCollectionDoc) GetCollection() string {
	if q == nil {
		return ""
	}
	return q.Collection
}

func (q *QueryCollectionDoc) GetScore() *float64 {
	if q == nil {
		return nil
	}
	return q.Score
}

func (q *QueryCollectionDoc) GetDoc() map[string]any {
	if q == nil {
		return map[string]any{}
	}
	return q.Doc
}

// QueryCollectionResponseBody - Documents selected by query.
type QueryCollectionResponseBody struct {
	Rerank *components.RerankResponse        `json:"rerank,omitempty"`
	Facets map[string]components.FacetResult `json:"facets,omitzero"`
	// Elapsed time in milliseconds.
	Took int64 `json:"took"`
	// Maximum final returned score, including numeric zero; omitted for empty results.
	MaxScore *float64 `json:"maxScore,omitzero"`
	// Total number of documents returned.
	Total int64 `json:"total"`
	// List of documents.
	Docs []QueryCollectionDoc `json:"docs"`
	// Whether the list of documents is included.
	IsDocsInline bool `json:"isDocsInline"`
	// Optional download URL for the list of documents.
	DocsURL *string `json:"docsUrl,omitzero"`
}

func (q *QueryCollectionResponseBody) GetTook() int64 {
	if q == nil {
		return 0
	}
	return q.Took
}

func (q *QueryCollectionResponseBody) GetMaxScore() *float64 {
	if q == nil {
		return nil
	}
	return q.MaxScore
}

func (q *QueryCollectionResponseBody) GetTotal() int64 {
	if q == nil {
		return 0
	}
	return q.Total
}

func (q *QueryCollectionResponseBody) GetDocs() []QueryCollectionDoc {
	if q == nil {
		return []QueryCollectionDoc{}
	}
	return q.Docs
}

func (q *QueryCollectionResponseBody) GetIsDocsInline() bool {
	if q == nil {
		return false
	}
	return q.IsDocsInline
}

func (q *QueryCollectionResponseBody) GetDocsURL() *string {
	if q == nil {
		return nil
	}
	return q.DocsURL
}

type QueryCollectionResponse struct {
	HTTPMeta components.HTTPMetadata `json:"-"`
	// Documents selected by query.
	Object *QueryCollectionResponseBody
}

func (q QueryCollectionResponse) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(q, "", false)
}

func (q *QueryCollectionResponse) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &q, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (q *QueryCollectionResponse) GetHTTPMeta() components.HTTPMetadata {
	if q == nil {
		return components.HTTPMetadata{}
	}
	return q.HTTPMeta
}

func (q *QueryCollectionResponse) GetObject() *QueryCollectionResponseBody {
	if q == nil {
		return nil
	}
	return q.Object
}

func (q *QueryCollectionRequestBody) GetFacets() map[string]components.FacetRequest {
	if q == nil {
		return nil
	}
	return q.Facets
}
func (q *QueryCollectionResponseBody) GetFacets() map[string]components.FacetResult {
	if q == nil {
		return nil
	}
	return q.Facets
}

func (q *QueryCollectionRequestBody) GetRerank() optionalnullable.OptionalNullable[components.RerankConfig] {
	if q == nil {
		return nil
	}
	return q.Rerank
}

func (q *QueryCollectionResponseBody) GetRerank() *components.RerankResponse {
	if q == nil {
		return nil
	}
	return q.Rerank
}

func (q *QueryCollectionDoc) GetRetrievalScore() *float64 {
	if q == nil {
		return nil
	}
	return q.RetrievalScore
}

func (q *QueryCollectionDoc) GetSubqueryScores() []*float64 {
	if q == nil {
		return nil
	}
	return q.SubqueryScores
}
