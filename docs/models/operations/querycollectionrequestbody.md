# QueryCollectionRequestBody

## Fields

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `Size` | **int64* | :heavy_minus_sign: | Number of documents to return, up to 1000. Zero requires at least one facet. |
| `CandidateSize` | **int64* | :heavy_minus_sign: | Required for Bayesian without rerank: `1 <= size <= candidateSize <= 1000`. With rerank use `rerank.candidateSize` instead. Unsupported for other queries. |
| `IncludeSubqueryScores` | **bool* | :heavy_minus_sign: | True returns `SubqueryScores` with every document. Requires a top-level hybrid query (`rrf`, `bayesian`, `mm` or `l2`); other queries return 400. Nil omits the field, which means false. See [hybrid subquery scores](../../api-contract.md#hybrid-subquery-scores). |
| `Query` | map[string]*any* | :heavy_minus_sign: | Each KNN uses exactly one non-null `queryText`, `queryInputs` or `queryVector`, with `k` from 1 to 1000. Query text and ordered `queryInputs` parts (`text`/`image`) require a native embedding field; query vectors work on any vector field and skip inference. See [native query input](../../api-contract.md#native-query-input). A [`substring` clause](../../api-contract.md#substring-filters) is accepted in any clause position. |
| `ConsistentRead` | **bool* | :heavy_minus_sign: | True overlays eligible inherited and own pending writes on the selected Branch's committed snapshot: a direct Branch, omitted-ref `main`, or an Alias that currently targets a Branch (resolved by the server when the request is admitted). False or omitted reads only the snapshot of a Branch. Tag refs and Aliases targeting Tags always include the writes the Tag captured at creation and reject true with 400. Pending bulk imports are excluded until a background build materializes them. |
| `IncludeVectors` | **bool* | :heavy_minus_sign: | Includes vector values in the response when true. |
| `Sort` | []map[string]*any* | :heavy_minus_sign: | Field name and sort direction pairs. |
| `Fields` | [*components.FieldsSelectorUnion](../../models/components/fieldsselectorunion.md) | :heavy_minus_sign: | Fields to include or exclude. |
| `PartitionFilter` | [*components.PartitionFilter](../../models/components/partitionfilter.md) | :heavy_minus_sign: | Restricts the request to matching partition values. |
| `Ref` | [*components.RefContext](../../models/components/versioning.md#refcontext) | :heavy_minus_sign: | Branch, tag, or alias to read. A missing ref returns 404; a dangling alias returns 400. |
| `Facets` | `map[string]components.FacetRequest` | :heavy_minus_sign: | Up to five keyword field paths; [facet request model](../components/facets.md#facetrequest). |
| `Rerank` | `optionalnullable.OptionalNullable[components.RerankConfig]` | :heavy_minus_sign: | Query-level native reranking. Unset/null preserves legacy search; see [RerankConfig](../components/rerankconfig.md). |

See [native reranking](../../native-reranking.md) for default/custom examples,
candidate limits, score meanings, and failure policies. Reranking requires a
scoring query and positive size, rejects sort, and retains existing facet limits.

See [Bayesian search](../../bayesian-native-embeddings.md#bayesian-hybrid-search) for examples.
