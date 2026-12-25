package lambdadb_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/apierrors"
	"github.com/lambdadb/go-lambdadb/models/operations"
)

// Contract: lambdadb/docs@0feec1bab1c86c4a895f08bc92748a3053d91937 reference/api/openapi.json
// (SHA-256 c3eac831b42bd6c82025145322c6cd3d8a3bf203ef5cbd2b5ca5445358fd9790, info.version 1.3.0),
// synced from lambdadb/lambdadb@328491388618b8635c2abe5f2dadba67ecf45cbe.
// Nil omits includeSubqueryScores, and false and true are sent as given. The
// SDK does not check the query type: the server's 400 is preserved.
func TestPublicAPI_IncludeSubqueryScoresRequest(t *testing.T) {
	const hybrid = `{"rrf":[{"queryString":{"query":"body:restore"}},{"knn":{"field":"vector","queryVector":[1,0],"k":30}}]}`
	for _, tc := range []struct {
		name, query, extra string
		include            *bool
		status             int
	}{
		{"omitted", hybrid, ``, nil, http.StatusOK},
		{"false", hybrid, `,"includeSubqueryScores":false`, lambdadb.Bool(false), http.StatusOK},
		{"true", hybrid, `,"includeSubqueryScores":true`, lambdadb.Bool(true), http.StatusOK},
		{"not_hybrid", `{"queryString":{"query":"*:*"}}`, `,"includeSubqueryScores":true`, lambdadb.Bool(true), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var query, want map[string]any
			if err := json.Unmarshal([]byte(tc.query), &query); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(`{"query":`+tc.query+`,"consistentRead":false,"includeVectors":false`+tc.extra+`}`), &want); err != nil {
				t.Fatal(err)
			}
			mock := &publicAPIMockClient{t: t, handlers: []func(*http.Request) *http.Response{func(req *http.Request) *http.Response {
				if got := decodeJSONBody(t, req); !reflect.DeepEqual(got, want) {
					t.Fatalf("wire request = %#v, want %#v", got, want)
				}
				if tc.status == http.StatusBadRequest {
					return jsonResponse(tc.status, `{"message":"invalid query"}`)
				}
				return jsonResponse(tc.status, `{"took":1,"total":0,"docs":[],"isDocsInline":true}`)
			}}}
			_, err := lambdadb.New(lambdadb.WithClient(mock)).Collection("articles").Query(context.Background(), lambdadb.QueryInput{
				Query: query, IncludeSubqueryScores: tc.include,
			})
			if tc.status == http.StatusBadRequest {
				var bad *apierrors.BadRequestError
				if !errors.As(err, &bad) {
					t.Fatalf("expected BadRequestError, got %T", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			mock.assertDone()
		})
	}
}

// Null entries, zeros and the subquery order survive inline and downloaded
// documents, with every reranking outcome.
func TestPublicAPI_SubqueryScoresInlineAndDownloaded(t *testing.T) {
	const scores = `,"subqueryScores":[null,0,2.39289]`
	want := []*float64{nil, lambdadb.Float64(0), lambdadb.Float64(2.39289)}
	for _, tc := range []struct {
		name, envelope, rerank string
		want                   []*float64
	}{
		{"no_rerank", scores, ``, want},
		{"applied", `,"retrievalScore":0.4` + scores, `,"rerank":{"status":"applied","provider":"typesafe","model":"jev-1.13.0","candidateCount":1,"scoredCount":1,"took":2,"criteriaVersion":"default-relevance-v1"}`, want},
		{"skipped", scores, `,"rerank":{"status":"skipped","provider":"typesafe","model":"jev-1.13.0","candidateCount":1,"scoredCount":0,"took":0}`, want},
		{"fallback", scores, `,"rerank":{"status":"fallback","provider":"typesafe","model":"jev-1.13.0","candidateCount":1,"scoredCount":0,"took":2,"reason":"timeout"}`, want},
		{"not_requested", ``, ``, nil},
	} {
		for _, download := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/download=%t", tc.name, download), func(t *testing.T) {
				docs := `[{"collection":"articles","score":0.75` + tc.envelope + `,"doc":{"id":"first"}}]`
				inline, docsURL := docs, ``
				if download {
					inline, docsURL = `[]`, `,"docsUrl":"https://files.example/docs"`
				}
				handlers := []func(*http.Request) *http.Response{func(*http.Request) *http.Response {
					return jsonResponse(http.StatusOK, fmt.Sprintf(`{"took":7,"total":1,"maxScore":0.75,"isDocsInline":%t,"docs":%s%s%s}`, !download, inline, docsURL, tc.rerank))
				}}
				if download {
					handlers = append(handlers, func(req *http.Request) *http.Response {
						assertRequest(t, req, http.MethodGet, "https://files.example/docs")
						return jsonResponse(http.StatusOK, docs)
					})
				}
				mock := &publicAPIMockClient{t: t, handlers: handlers}
				result, err := lambdadb.New(lambdadb.WithClient(mock), lambdadb.WithTransferClient(mock)).Collection("articles").Query(context.Background(), lambdadb.QueryInput{})
				if err != nil {
					t.Fatal(err)
				}
				mock.assertDone()
				if len(result.Docs) != 1 {
					t.Fatalf("got %d documents, want 1", len(result.Docs))
				}
				doc := result.Docs[0]
				if got := doc.GetSubqueryScores(); !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("subqueryScores = %#v, want %#v", got, tc.want)
				}
				if _, leaked := doc.Doc["subqueryScores"]; leaked {
					t.Fatal("subqueryScores leaked into the document")
				}
				raw, err := json.Marshal(doc)
				if err != nil {
					t.Fatal(err)
				}
				var roundtrip operations.QueryCollectionDoc
				if err := json.Unmarshal(raw, &roundtrip); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(doc, roundtrip) {
					t.Fatalf("round trip lost scores: %s", raw)
				}
			})
		}
	}
}
