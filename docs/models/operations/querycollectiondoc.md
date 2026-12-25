# QueryCollectionDoc


## Fields

| Field                      | Type                       | Required                   | Description                |
| -------------------------- | -------------------------- | -------------------------- | -------------------------- |
| `Collection`               | *string*                   | :heavy_check_mark:         | Collection name.           |
| `Score`                    | **float64*                 | :heavy_minus_sign:         | Final sorting score; applied reranking uses a 0–1 evaluation score, not a relevance probability. |
| `Doc`                      | map[string]*any*           | :heavy_check_mark:         | N/A                        |
| `RetrievalScore` | `*float64` | :heavy_minus_sign: | Original search/fusion score in the envelope, outside Doc; present only when reranking is applied. |
| `SubqueryScores` | `[]*float64` | :heavy_minus_sign: | Score of each hybrid subquery before fusion, in request order; present only when `IncludeSubqueryScores` is true. A nil entry means that the document is outside that subquery's candidates. See [hybrid subquery scores](../../api-contract.md#hybrid-subquery-scores). |

Score pointers distinguish numeric zero from absence and preserve double precision.
Without reranking or on fallback, `Score` retains the original search/fusion value
and `RetrievalScore` is absent. The SDK preserves server order.
