package lambdadb_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	lambdadb "github.com/lambdadb/go-lambdadb"
	"github.com/lambdadb/go-lambdadb/models/components"
)

// Contract: lambdadb/docs@a94d851ce9842551dc82a875ad662137b0069884 reference/api/openapi.json
// (SHA-256 1b7956ef580757a5d1a69e8d8dcd5cbfb756524814449811062c8fa9b714e469, info.version 1.3.0),
// synced from lambdadb/lambdadb@5a95f52378b18108e81f95829d7d36ec7694af00.
// A text field's substringIndex is sent as given: nil omits the key, and false
// and true are sent explicitly. Reads decode it, with null meaning nil.
func TestSubstringIndexTextFieldJSON(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field components.IndexConfigsText
		wire  string
	}{
		{"absent", components.IndexConfigsText{}, `{"type":"text"}`},
		{"false", components.IndexConfigsText{SubstringIndex: lambdadb.Bool(false)}, `{"type":"text","substringIndex":false}`},
		{"true", components.IndexConfigsText{Analyzers: []components.Analyzer{components.AnalyzerEnglish}, SubstringIndex: lambdadb.Bool(true)},
			`{"type":"text","analyzers":["english"],"substringIndex":true}`},
		{"filter_only", components.IndexConfigsText{Analyzers: []components.Analyzer{}, SubstringIndex: lambdadb.Bool(true)},
			`{"type":"text","analyzers":[],"substringIndex":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(components.CreateIndexConfigsUnionText(tc.field))
			if err != nil {
				t.Fatal(err)
			}
			assertJSONEqual(t, raw, tc.wire)
			var decoded components.IndexConfigsUnion
			if err := json.Unmarshal([]byte(tc.wire), &decoded); err != nil {
				t.Fatal(err)
			}
			if got, want := decoded.IndexConfigsText.GetSubstringIndex(), tc.field.SubstringIndex; !reflect.DeepEqual(got, want) {
				t.Fatalf("decoded substringIndex = %v, want %v", got, want)
			}
		})
	}
	var decoded components.IndexConfigsUnion
	if err := json.Unmarshal([]byte(`{"type":"text","substringIndex":null}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if got := decoded.IndexConfigsText.GetSubstringIndex(); got != nil {
		t.Fatalf("null substringIndex decoded to %v, want nil", *got)
	}
}

// The server compares substringIndex when an update re-sends an existing field,
// so a schema read with Get must keep it, at the top level and inside object
// fields, to be accepted as the base of a full-schema update.
func TestPublicAPI_SubstringIndexSchemaRoundTrip(t *testing.T) {
	const schema = `{
		"id":{"type":"keyword"},
		"body":{"type":"text","analyzers":["english"],"substringIndex":true},
		"sku":{"type":"text","analyzers":[],"substringIndex":true},
		"meta":{"type":"object","objectIndexConfigs":{"note":{"type":"text","analyzers":[],"substringIndex":true}}}
	}`
	var want map[string]any
	if err := json.Unmarshal([]byte(schema), &want); err != nil {
		t.Fatal(err)
	}
	collection := `{"collection":{"collectionName":"tickets","indexConfigs":` + schema + `}}`
	mock := &publicAPIMockClient{t: t, handlers: []func(*http.Request) *http.Response{
		func(req *http.Request) *http.Response {
			if got := decodeJSONBody(t, req)["indexConfigs"]; req.Method != http.MethodPost || !reflect.DeepEqual(got, want) {
				t.Fatalf("create %s indexConfigs = %#v, want %#v", req.Method, got, want)
			}
			return jsonResponse(http.StatusCreated, collection)
		},
		func(req *http.Request) *http.Response { return jsonResponse(http.StatusOK, collection) },
		func(req *http.Request) *http.Response {
			if got := decodeJSONBody(t, req)["indexConfigs"]; req.Method != http.MethodPatch || !reflect.DeepEqual(got, want) {
				t.Fatalf("update %s indexConfigs = %#v, want %#v", req.Method, got, want)
			}
			return jsonResponse(http.StatusOK, collection)
		},
	}}
	client := lambdadb.New(lambdadb.WithClient(mock))
	ctx := context.Background()

	_, err := client.Collections.Create(ctx, lambdadb.CreateCollectionOptions{CollectionName: "tickets", IndexConfigs: map[string]components.IndexConfigsUnion{
		"id": components.CreateIndexConfigsUnionKeyword(components.IndexConfigs{}),
		"body": components.CreateIndexConfigsUnionText(components.IndexConfigsText{
			Analyzers: []components.Analyzer{components.AnalyzerEnglish}, SubstringIndex: lambdadb.Bool(true),
		}),
		"sku": components.CreateIndexConfigsUnionText(components.IndexConfigsText{
			Analyzers: []components.Analyzer{}, SubstringIndex: lambdadb.Bool(true),
		}),
		"meta": components.CreateIndexConfigsUnionObject(components.IndexConfigsObject{ObjectIndexConfigs: map[string]any{
			"note": map[string]any{"type": "text", "analyzers": []any{}, "substringIndex": true},
		}}),
	}})
	if err != nil {
		t.Fatal(err)
	}
	stored, err := client.Collection("tickets").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.IndexConfigs["sku"].IndexConfigsText.GetSubstringIndex(); got == nil || !*got {
		t.Fatalf("sku substringIndex = %v, want true", got)
	}
	if _, err := client.Collection("tickets").Update(ctx, lambdadb.UpdateCollectionOptions{IndexConfigs: stored.IndexConfigs}); err != nil {
		t.Fatal(err)
	}
	mock.assertDone()
}

// A substring clause is a free-form query object: it reaches query, list and
// delete bodies unchanged, and the server's 400 is preserved.
func TestPublicAPI_SubstringFilterClausePassThrough(t *testing.T) {
	clause := map[string]any{"substring": map[string]any{"field": "body", "value": "refund", "ignoreCase": true}}
	const rejected = "'substring' value matches too many index terms; use a longer value"
	mock := &publicAPIMockClient{t: t, handlers: []func(*http.Request) *http.Response{
		func(req *http.Request) *http.Response {
			assertRequest(t, req, http.MethodPost, "https://api.lambdadb.ai/projects/playground/collections/tickets/query")
			want := map[string]any{"bool": []any{
				map[string]any{"queryString": map[string]any{"query": "status:open"}, "occur": "must"},
				map[string]any{"substring": clause["substring"], "occur": "filter"},
			}}
			if got := decodeJSONBody(t, req)["query"]; !reflect.DeepEqual(got, want) {
				t.Fatalf("query = %#v, want %#v", got, want)
			}
			return jsonResponse(http.StatusOK, `{"took":1,"total":0,"docs":[],"isDocsInline":true}`)
		},
		func(req *http.Request) *http.Response {
			assertRequest(t, req, http.MethodPost, "https://api.lambdadb.ai/projects/playground/collections/tickets/docs/list")
			if got := decodeJSONBody(t, req)["filter"]; !reflect.DeepEqual(got, clause) {
				t.Fatalf("list filter = %#v, want %#v", got, clause)
			}
			return jsonResponse(http.StatusBadRequest, `{"message":"`+rejected+`"}`)
		},
		func(req *http.Request) *http.Response {
			assertRequest(t, req, http.MethodPost, "https://api.lambdadb.ai/projects/playground/collections/tickets/docs/delete")
			if got := decodeJSONBody(t, req)["filter"]; !reflect.DeepEqual(got, clause) {
				t.Fatalf("delete filter = %#v, want %#v", got, clause)
			}
			return jsonResponse(http.StatusAccepted, `{"message":"accepted"}`)
		},
	}}
	collection := lambdadb.New(lambdadb.WithClient(mock)).Collection("tickets")
	ctx := context.Background()

	if _, err := collection.Query(ctx, lambdadb.QueryInput{Query: map[string]any{"bool": []any{
		map[string]any{"queryString": map[string]any{"query": "status:open"}, "occur": "must"},
		map[string]any{"substring": clause["substring"], "occur": "filter"},
	}}}); err != nil {
		t.Fatal(err)
	}
	_, err := collection.Docs().List(ctx, &lambdadb.ListDocsOpts{Filter: clause})
	assertRefReadError(t, err, http.StatusBadRequest, rejected)
	if _, err := collection.Docs().Delete(ctx, lambdadb.DeleteDocsInput{Filter: clause}); err != nil {
		t.Fatal(err)
	}
	mock.assertDone()
}

// With a substring filter the server can end a list page early, even with no
// documents, while nextPageToken is present; ListAll keeps following the token.
func TestPublicAPI_SubstringFilterListFollowsTokenPastEmptyPages(t *testing.T) {
	filter := map[string]any{"substring": map[string]any{"field": "body", "value": "refund"}}
	pages := []struct {
		wantToken any
		response  string
	}{
		{nil, `{"total":0,"docs":[],"isDocsInline":true,"nextPageToken":"page-2"}`},
		{"page-2", `{"total":1,"docs":[{"collection":"tickets","doc":{"id":"t-1"}}],"isDocsInline":true,"nextPageToken":"page-3"}`},
		{"page-3", `{"total":0,"docs":[],"isDocsInline":true}`},
	}
	var handlers []func(*http.Request) *http.Response
	for i, page := range pages {
		handlers = append(handlers, func(req *http.Request) *http.Response {
			body := decodeJSONBody(t, req)
			if body["pageToken"] != page.wantToken || !reflect.DeepEqual(body["filter"], filter) {
				t.Fatalf("page %d body = %#v", i+1, body)
			}
			return jsonResponse(http.StatusOK, page.response)
		})
	}
	mock := &publicAPIMockClient{t: t, handlers: handlers}
	docs, err := lambdadb.New(lambdadb.WithClient(mock)).Collection("tickets").Docs().ListAll(context.Background(), &lambdadb.ListDocsOpts{Filter: filter})
	if err != nil || len(docs) != 1 || docs[0]["id"] != "t-1" {
		t.Fatalf("ListAll() = %#v, %v", docs, err)
	}
	mock.assertDone()
}
