# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.13.0] - 2026-12-25

Aligned with the public API contract
[docs@0feec1bab1c86c4a895f08bc92748a3053d91937](https://github.com/lambdadb/docs/blob/0feec1bab1c86c4a895f08bc92748a3053d91937/reference/api/openapi.json)
`reference/api/openapi.json` (SHA-256 `c3eac831b42bd6c82025145322c6cd3d8a3bf203ef5cbd2b5ca5445358fd9790`,
`info.version` `1.3.0`), synced from backend
[lambdadb@328491388618b8635c2abe5f2dadba67ecf45cbe](https://github.com/lambdadb/lambdadb/blob/328491388618b8635c2abe5f2dadba67ecf45cbe/api/openapi.json)
`api/openapi.json`. The contract changes since docs@a94d851c are the
`includeSubqueryScores` query option and the `subqueryScores` field of query
documents; `info.version` and the paths are unchanged. This pins the source
contract and does not establish deployment.
Published directly as a stable release without a release candidate, as
authorized by the maintainer on 2026-12-25; the publish workflow's production
live smoke suite is the release gate.

### Added

- `QueryInput.IncludeSubqueryScores` (`*bool`) and
  `QueryCollectionDoc.SubqueryScores` (`[]*float64`), with getters. Set the
  option to true on a top-level hybrid query (`rrf`, `bayesian`, `mm` or `l2`)
  to get the score that each subquery gave a document before fusion, in request
  order. A nil entry means that the document is outside the candidates retrieved
  for that subquery; zero is a computed score. Scores are kept with reranking
  and in documents downloaded from `docsUrl`. Nil omits
  `includeSubqueryScores`, so existing requests are unchanged. The server
  returns 400 for a query that is not hybrid and for a score that is not finite;
  the SDK adds no local validation.

## [0.12.0] - 2026-12-02

Aligned with the public API contract
[docs@a94d851ce9842551dc82a875ad662137b0069884](https://github.com/lambdadb/docs/blob/a94d851ce9842551dc82a875ad662137b0069884/reference/api/openapi.json)
`reference/api/openapi.json` (SHA-256 `1b7956ef580757a5d1a69e8d8dcd5cbfb756524814449811062c8fa9b714e469`,
`info.version` `1.3.0`), synced from backend
[lambdadb@5a95f52378b18108e81f95829d7d36ec7694af00](https://github.com/lambdadb/lambdadb/blob/5a95f52378b18108e81f95829d7d36ec7694af00/api/openapi.json)
`api/openapi.json`. The contract changes since docs@9a1f563b are the
`substringIndex` text field setting, the `substring` filter clause, document
list pages that can end early under a substring filter, the rule that a new
text field needs at least one index, and nested field settings that vector and
object fields reject; `info.version` and the paths are unchanged. This pins the
source contract and does not establish deployment.
Published directly as a stable release without a release candidate, as
authorized by the maintainer on 2026-12-02; the publish workflow's production
live smoke suite is the release gate.

### Added

- `IndexConfigsText.SubstringIndex` (`*bool`) and `GetSubstringIndex()`. Nil
  omits `substringIndex`; `false` and `true` are sent as given. Collection
  create sends it, and Collection, Branch, Tag and Alias reads decode it, so a
  schema update built from a read keeps it. Previously the SDK dropped the key
  when decoding, so re-sending such a schema changed an existing field and
  returned 400. An empty `Analyzers` slice with `SubstringIndex` set to true
  indexes a text field for substring filters only. The setting can be enabled
  only when a collection is created.

### Changed

- Document the `substring` clause for queries, document list filters and
  filter deletes. Queries and filters remain `map[string]any`, so the clause
  needs no new type, and the SDK adds no local validation. A document list with
  a substring filter can return a short or empty page while `NextPageToken` is
  present; `ListIterator` and `ListAll` keep following the token.
- Document that the server rejects a new text field with an empty `Analyzers`
  slice unless `SubstringIndex` is true (fields stored earlier with `[]` stay
  valid), and that it validates nested `ObjectIndexConfigs` fields by the rules
  of their type, rejecting `analyzers` on vector and object fields and
  `objectIndexConfigs` on vector fields. Nested configurations are still sent
  unchanged.
- The opt-in live smoke `TestIntegrationAnalyzerPresetsSmoke` also creates a
  filter-only substring field, re-sends the returned schema unchanged and lists
  a document with a substring filter.

## [0.11.0] - 2026-11-26

Aligned with the public API contract
[docs@9a1f563b9b53bc29e5278105f8fc8c25a17e0cb8](https://github.com/lambdadb/docs/blob/9a1f563b9b53bc29e5278105f8fc8c25a17e0cb8/reference/api/openapi.json)
`reference/api/openapi.json` (SHA-256 `269590b8addc8e25785c222938b84e737a9f9dee0a5e8b45c0dde4779bde1b6d`,
`info.version` `1.3.0`), synced from backend
[lambdadb@16c6e46854b13cebd20c501e541bb030b33ca805](https://github.com/lambdadb/lambdadb/blob/16c6e46854b13cebd20c501e541bb030b33ca805/api/openapi.json)
`api/openapi.json`. The contract changes since docs@7be299af are Branch
rollback to a Tag, Tags created before the first snapshot, and sorted and
consistent document listing with order-position page tokens; `info.version` is
unchanged. This pins the source contract and does not establish deployment.
Published directly as a stable release without a release candidate, as
authorized by the maintainer on 2026-11-26; the publish workflow's production
live smoke suite is the release gate.

### Added

- `Branches().Rollback(ctx, branchName, RollbackBranchInput{Tag}, opts...)`
  restores a Branch's data and index schema from a Tag and returns
  `*RollbackBranchResponse{BranchID, HeadSnapshot}`. `HeadSnapshot` is nil when
  the Tag had no published snapshot, which leaves the Branch head empty. A
  repeated rollback can undo intervening writes, so `Rollback` sends exactly
  one request and ignores the client retry configuration and `WithRetries`. A
  concurrent rollback of the same write stream returns
  `ResourceAlreadyExistsError` (409).
- `ListDocsOpts.Sort` (`[]map[string]any`, 1 to 4 `{field: "asc"|"desc"}`
  objects) and `ListDocsOpts.ConsistentRead` (`*bool`), with matching
  `Sort` and `ConsistentRead` fields and getters on
  `operations.ListDocsExtendedRequestBody`. Either selects the extended list
  endpoint; nil sends nothing, so existing requests are unchanged.
  `ConsistentRead: true` requires a Branch or an Alias targeting a Branch; the
  server rejects it for a Tag or Tag Alias with 400. `ListIterator` and
  `ListAll` repeat both on every page.

### Changed

- **Breaking:** `TagDetails.SnapshotID` is now `*string`, and
  `TagDetails.SnapshotCommittedAt` and `TagDetails.DataUpdatedAt` are now
  `*types.UnixMilliTime`. They are nil for a Tag created before the first
  snapshot, whose responses carry explicit null (previously decoded as `""`
  and the Unix epoch), and encode back as null. `NumDocs` is then 0. Code that
  reads these fields directly must check for nil; `GetSnapshotID()`,
  `GetSnapshotCommittedAt()` and `GetDataUpdatedAt()` keep their signatures and
  return `""` or the zero time when nil. A Tag's published snapshot can now
  change as its captured writes are published.
- Document listing semantics follow the pinned contract in doc comments and
  guides: ascending document ID order by default, each page reads the current
  data, listing through a Tag or Tag Alias includes the Tag's pending ordinary
  writes, and a page token is a position in the requested order that returns
  400 when the request conditions change. Tag creation captures the published
  snapshot if any, and a source with neither a snapshot nor pending writes
  returns 400. Request bodies of existing calls are unchanged.
- The opt-in live smoke `TestIntegrationDataVersioningSmoke` also rolls a
  Branch back to a Tag with `Branches().Rollback` and lists it with
  `ConsistentRead: true`.
- The opt-in live smoke `TestIntegrationDataVersioningSmoke` now calls the
  contract 1.3.0 ref operations against a deployed server: `Branches().Get`,
  `Tags().Get` and `Aliases().Get` with their `IndexConfigs` and data
  statistics, `Branches().ListPage` and `ListIterator` against the complete
  `List`, `Branches().Update` scoped to one Branch, and a Branch created from
  `TagSource`. Test-only; the SDK API and behavior are unchanged.

## [0.10.0] - 2026-11-18

Aligned with the public API contract
[docs@7be299af9cac4195b75feb6e38b5cd7f8989f5a0](https://github.com/lambdadb/docs/blob/7be299af9cac4195b75feb6e38b5cd7f8989f5a0/reference/api/openapi.json)
`reference/api/openapi.json` (SHA-256 `ec499bb6ad4fd7359c1854359e9ecfd4cd8609420f440f7dcbf75566ccda8f32`,
`info.version` `1.3.0`), synced from backend
[lambdadb@f9aa63c79cbac2ac477a76ec45e5015ce665afd1](https://github.com/lambdadb/lambdadb/blob/f9aa63c79cbac2ac477a76ec45e5015ce665afd1/api/openapi.json)
`api/openapi.json`. The contract changes since `1.1.1` are Branch-scoped index
schemas with individual Branch, Tag and Alias routes, paginated ref listings,
Branches created from Tags, the full Collection shape in the create response,
and the pending-write semantics of Branch and Tag creation. This pins the
source contract and does not establish deployment. Published directly as a
stable release without a release candidate, as authorized by the maintainer on
2026-11-18; the publish workflow's production live smoke suite is the release
gate.

### Added

- `Branches().Get`, `Tags().Get` and `Aliases().Get` read one ref. A name that
  is not a ref of that kind returns `ResourceNotFoundError`; a dangling Alias is
  still returned.
- `Branches().Update` with `UpdateBranchInput{IndexConfigs}` updates the index
  schema of one Branch and returns the updated `*BranchDetails`.
- `BranchDetails` gains `IndexConfigs`, `NumDocs` and nullable
  `DataUpdatedAt *types.UnixMilliTime` (nil for an empty Branch); `TagDetails`
  gains `IndexConfigs`, `NumDocs` and `DataUpdatedAt`; `AliasDetails` gains
  `IndexConfigs` (nil for a dangling Alias). Each has a nil-safe getter. The
  fields are decoded from every Create, Retarget, Get, Update and list
  response.
- `ListPage` and `ListIterator` on `Branches()`, `Tags()` and `Aliases()`, with
  `ListRefsOpts{Size, PageToken}`, `ListBranchesResult`, `ListTagsResult`,
  `ListAliasesResult` and `BranchListIterator`, `TagListIterator`,
  `AliasListIterator`. Unset options send no query parameter.
- `Branches().Create` accepts a Tag source (`TagSource(name)`).

### Changed

- `Branches().List`, `Tags().List` and `Aliases().List` keep their signatures
  and still return every ref. The server now pages these listings (10 entries
  by default), so `List` follows `nextPageToken` and may send several requests.
- `Branches().Create` no longer rejects a Tag source locally. Alias and unknown
  source kinds are still rejected before any request, now with the message
  `branch source must be a branch or tag`. `AsOf` with a Tag source is sent
  unchanged and rejected by the server with HTTP 400.
- `Collections.List` omits an empty `PageToken` instead of sending
  `pageToken=`, which the server now rejects, and returns HTTP 400 as
  `*apierrors.BadRequestError` instead of `*apierrors.APIError`.
- `Collections.Create` returns the full Collection shape, as Get does. The
  return type was already `*components.CollectionResponse`; `ProjectName`,
  `IndexConfigs`, `NumPartitions`, `NumDocs` and `UpdatedAt` are now populated.
- Doc comments and guides describe what Branch and Tag creation capture
  (pending writes without `AsOf`, committed snapshot only with `AsOf`), reads
  through Tags, consistent reads, and snapshot-only document listing as in the
  pinned contract. Request bodies are unchanged.

### Deprecated

- `UpdateCollectionRequestBody.IndexConfigs` (`UpdateCollectionOptions`) and
  its getter. It still updates the index schema of the default `main` Branch;
  use `Branches().Update`. Collection responses keep `IndexConfigs`.

## [0.9.0] - 2026-11-06

Aligned with the public API contract
[docs@1714009a2659a18b26cb68193dd7a071fd6efb42](https://github.com/lambdadb/docs/blob/1714009a2659a18b26cb68193dd7a071fd6efb42/reference/api/openapi.json)
`reference/api/openapi.json` (SHA-256 `604e6fdcf0e0a5af2c9ac8714e60d282d0ebfb9847a49371ff0452fac48be070`).
The contract changes are optional index field descriptions and consistent
reads through an Alias that targets a Branch. This pins the source contract
and does not establish deployment. Published directly as a stable release
without a release candidate, as authorized by the maintainer on 2026-11-06;
the publish workflow's production live smoke suite is the release gate.

### Added

- `Description *string` (`description`, at most 255 characters) with a
  `GetDescription()` getter on every `IndexConfigsUnion` member:
  `IndexConfigsText`, `IndexConfigsVector`, `IndexConfigsNativeEmbeddingVector`,
  `IndexConfigsManagedEmbeddingVector`, `IndexConfigs` and `IndexConfigsObject`.
  Nested fields under `ObjectIndexConfigs` accept the same `description` key.
  Nil omits the key (no description on create, unchanged on update),
  `lambdadb.String("")` sends `""` to clear it on update, and reads decode it
  only when set. The length limit and the server-managed `id` rejection remain
  server checks.

### Changed

- `ConsistentRead: true` is documented as valid for a directly selected Branch
  or an Alias that currently targets a Branch; Tag reads and Aliases targeting
  Tags are rejected by the server with HTTP 400. The SDK had no local ref
  validation, so request bodies are unchanged.
- Contract provenance now cites the public reference copy in `lambdadb/docs`,
  pinned by commit and SHA-256.

## [0.8.0] - 2026-10-30

Stable release of `0.8.0-rc.1` with no SDK changes. The release candidate
passed the deployed live suite against production, which runs backend
`1c3e7d453cca296a7b2af85a375b4c5016504101` including lambdadb/lambdadb#515.

## [0.8.0-rc.1] - 2026-10-30

Aligned with server `main`
[lambdadb@1c3e7d453cca296a7b2af85a375b4c5016504101](https://github.com/lambdadb/lambdadb/blob/1c3e7d453cca296a7b2af85a375b4c5016504101/api/openapi.json)
`api/openapi.json` (SHA-256 `8a78c2abb9f4169abed31176d9ee86deb1f4782bb2134bee513e52899a9c3aea`).
The previous `docs@94a7b71` pin is byte-identical to that spec's first server
revision; the contract changes are Cohere native embeddings and reranking
(backend #483) and the server-managed `id` field in `indexConfigs` (backend #515).
This pins the source contract and does not establish deployment.

### Added

- `EmbeddingConfigProviderCohere`, `EmbeddingConfig.Sources`, and
  `EmbeddingSource`/`EmbeddingSourceType` (`text`, `image`) for ordered
  multi-source and Cohere multimodal native embeddings.

### Changed

- `EmbeddingConfig.SourceField` is omitted when empty, so a `Sources`-only
  configuration does not send `"sourceField":""`. Collections returned with
  `sources` now keep them through decode and re-encode instead of dropping them.
  A configuration with neither field is still rejected by the server with HTTP 400.
- Document that Collection responses include the server-managed top-level `id`
  field as `{"type":"keyword"}` in `IndexConfigs`, and that create/update
  requests may send it back unchanged or omit it (backend #515). An `id`-only
  schema is accepted; other `id` configurations remain server-rejected. The SDK
  already forwards `IndexConfigs` without field-name validation.
- Document Cohere reranking (`rerank-v5.0-pro`, `rerank-v5.0-fast`, null-only
  criteria, `cohere-relevance-v1`), `knn.queryInputs`, direct vectors on native
  fields for writes and queries, and bulk upload for native collections with
  caller-supplied vectors. Queries remain free-form maps; the SDK adds no local
  validation.
- The Bayesian live smoke now expects native-field `queryVector` queries to
  succeed instead of returning HTTP 400.
- Add the opt-in `TestIntegrationCohereNativeSmoke` for Cohere text/image
  sources, re-sending a returned schema including `id`, `queryInputs`, direct
  vectors, Cohere reranking and native bulk upload.

## [0.7.2] - 2026-10-26

### Changed

- Align current contract documentation and SDK wire coverage with
  [docs@94a7b71613a3bf217a370d5117b3ff6ddfbae851](https://github.com/lambdadb/docs/blob/94a7b71613a3bf217a370d5117b3ff6ddfbae851/reference/api/openapi.json)
  and server `0a54b6ecb483ce7df9677ba2071a491f9f9879c9`: query/candidate,
  fetch and document-list limits of 1000; unindexed stored string paths for
  native embeddings and reranking; and request/result resource constraints.
  Existing SDK request types already express these features. No new local
  validation, client defaults, dependencies or public API changes are introduced.
- Clarify the 64–4096 vector dimension range, native model maximum, and current
  `cosine`/`euclidean` contract. Mark the other similarity constants deprecated
  while preserving existing serialization and validation behavior.
- Decode downloaded document arrays one document at a time instead of retaining
  a separate encoded copy of the entire array. Preserve gzip transport behavior,
  document order, metadata and complete-transfer validation. The returned slice
  still contains all decoded documents and is not a streaming public API.
- Update Bayesian live smoke boundaries to accept 101/1000 and reject 1001;
  cover nested unindexed embedding/reranking paths and add an opt-in provider-free
  query/fetch/GET/POST List limit smoke. See the [current contract](docs/api-contract.md).

## [0.7.1] - 2026-10-07

### Changed

- Standardize documentation, comments, examples, and smoke-test names on
  "native embedding" and "native reranking". Rename the reranking guide to
  `docs/native-reranking.md` and update local links and test commands.
- Preserve legacy public types/helpers, `managedEmbedding` JSON fields, error
  strings, and pinned upstream references. SDK behavior and API contracts are
  unchanged from `0.7.0`.

## [0.7.0] - 2026-10-06

Bayesian hybrid search and native embedding-only configuration, pinned to backend
contract [9072a1bc8925954369a887f558f1eaf387b7ea0e](https://github.com/lambdadb/lambdadb/commit/9072a1bc8925954369a887f558f1eaf387b7ea0e).

### Added

- Optional `QueryInput.CandidateSize` for Bayesian retrieval without reranking.
  Queries remain free-form maps; the server validates exactly two signals,
  prohibited boosts and nested fusion, and candidate/output budgets.
- `IndexConfigsNativeEmbeddingVector` and
  `CreateIndexConfigsUnionNativeEmbeddingVector` for collection create/update
  with `embedding` and no `managedEmbedding` flag.
- Serialization and union-reuse regression tests, compiled usage examples, and
  an opt-in live smoke covering actual document/query embeddings, Bayesian
  retrieval, native reranking, ordinary KNN, and server error classification.

### Fixed

- Preserve omitted `embedding.similarity` during JSON decoding so the server
  selects model defaults instead of the SDK inserting `cosine`.
- Clear stale union members after every successful variant decode; failed
  decoding preserves the existing value.

### Compatibility

- Existing legacy managed-embedding types/helpers continue to emit
  `managedEmbedding: true`; normalized server responses remain supported.
  Explicit false with embedding is invalid. Caller-provided vector behavior,
  existing query defaults, and rerank response handling are unchanged.
- Bayesian without rerank requires explicit top-level `candidateSize`, with
  `1 <= size <= candidateSize <= 100`. Earlier Bayesian requests that omit it
  return HTTP 400 on the pinned backend contract. With rerank, omit the top-level
  field and use `rerank.candidateSize` or its existing server default.
  Text/KNN/RRF/Min-Max/L2 queries must omit top-level `candidateSize`.
- Embedding-only requests require a compatible server. This release does not
  establish production deployment or promote Bayesian as a default.
- The maintainer authorized direct stable publication for this release, without
  dev or RC publication. All remaining release validation and branch
  synchronization requirements apply.

## [0.6.0] - 2026-10-03

Native reranking and 49 fixed text analyzer presets.

### Added

- Opt-in live SDK smoke tests for all 49 analyzer presets and native reranking
  default/null/custom criteria, with temporary Collection cleanup.
- Query-level native reranking through optional/nullable `QueryInput.Rerank`
  and `components.RerankConfig`, with default or 2–10 custom criteria.
  Added `RerankResponse` on low-level responses and high-level `QueryResult`,
  plus optional document-envelope `RetrievalScore`. Inline and downloaded
  documents preserve server ordering, zero scores, and double precision.
- Pinned the native reranking contract to backend develop revision
  [55d888299fee44466326a9db8016af9811ade13b](https://github.com/lambdadb/lambdadb/blob/55d888299fee44466326a9db8016af9811ade13b/docs/design/managed-reranking.md)
  (the relevant DTOs, service, contract tests, and design document match the supplied
  local checkout `a5e06d49be06d95dc5f4046aeecaf51f8a7733c0`)
  ([PR #435](https://github.com/lambdadb/lambdadb/pull/435) and
  [PR #442](https://github.com/lambdadb/lambdadb/pull/442)). The upstream
  [OpenAPI at 961561c379acb079aec20191e13b89809ef096e9](https://github.com/lambdadb/docs/blob/961561c379acb079aec20191e13b89809ef096e9/reference/api/openapi.json)
  does not yet define reranking; an upstream update remains necessary.
  See the [native reranking guide](docs/native-reranking.md).
- Reranking runs on the server: no caller Jev key, client re-sorting, `knn.k`
  rewrite, collection setting, or wider facet support. Existing requests omit
  the new property and retain their wire behavior. Unsupported rerank JSON
  options fail decoding rather than being silently dropped. Source changes do
  not establish deployment, public availability, or complete billing validation.

- Expanded `Analyzer` constants and `IsExact()` recognition from 16 to 49 fixed
  text presets with 33 new names; see the [full list](docs/models/components/analyzer.md).
  Pinned the added names to [backend PR #437](https://github.com/lambdadb/lambdadb/pull/437),
  merge [55d888299fee44466326a9db8016af9811ade13b](https://github.com/lambdadb/lambdadb/blob/55d888299fee44466326a9db8016af9811ade13b/core/src/main/java/ai/lambdadb/core/IndexingConstants.java).
  The wire shape and default follow
  [OpenAPI at 961561c379acb079aec20191e13b89809ef096e9](https://github.com/lambdadb/docs/blob/961561c379acb079aec20191e13b89809ef096e9/reference/api/openapi.json),
  which still lists 16 names and needs an upstream enum update. Source revisions
  do not establish development/production deployment or general availability.

### Compatibility

- No intentional Go API breaking changes relative to `0.5.0`. Existing queries
  without reranking retain their request and response behavior. Reranking
  requires server support and a model enabled on the server.
- Existing names, `standard` server default, case-sensitive `IsExact()`, string
  extensibility, and JSON omission, empty arrays, case, order, and duplicates
  are unchanged. No closed-enum validation or analyzer options/custom pipelines
  were added. `keyword` is a text preset, separate from the keyword field type.
  Nepali/Tamil/Telugu are Lucene extensions, not shared ES/OpenSearch support.
- This manually maintained SDK has no checked-in OpenAPI/schema, CLI, or
  Migration/import mapper. No dependency update is needed; the local known-value
  list is updated directly. Existing English/Chinese examples remain valid.

## [0.5.0] - 2026-09-29

Keyword facets and expanded text analyzer support.

### Compatibility

- No intentional Go API breaking changes relative to `0.4.0`.
- Analyzer values retain their existing SDK serialization behavior. Server
  validation may reject duplicate names, including case variants; use unique
  lowercase names for new configurations. This server behavior is covered by
  [PR #422](https://github.com/lambdadb/lambdadb/pull/422), merged as
  `e208b3327a49ade2e429bdcfcd006582a144eee3`.
- Keyword facets require a server build containing the feature and newly built
  keyword indexes. Reinsert existing data into a new Collection; partial
  updates and segment merging do not migrate old indexes or immutable Tags.
- Query-less document reads require the server score-serialization fix in
  [PR #426](https://github.com/lambdadb/lambdadb/pull/426), merged as
  `335cb16fcef5d7b8d60f88c84f2ce2cf87f96939`. Older servers can return string
  `"NaN"` scores that the SDK cannot decode as numbers.

### Added

- Keyword facet requests through `QueryInput.Facets` and results through
  `QueryResult.Facets`, with typed `FacetRequest`, `FacetResult`, and
  `FacetBucket` models. Bucket counts use `int64` and remain available after
  automatic `docsUrl` document downloads.
- Facet-only queries with `Size: Int64(0)`; omit a facet's `Size` to use the
  server default of 10 buckets. Query and partition filters and the selected
  Branch, Tag, or Alias apply to facet counts.
- Pinned the facet contract to
  [lambdadb/docs@899092420ff801cfcb3b693b1ba273be7ac1f1ef](https://github.com/lambdadb/docs/blob/899092420ff801cfcb3b693b1ba273be7ac1f1ef/reference/api/openapi.json)
  and backend
  [lambdadb/lambdadb@8da50bcd0b5a3c781ffccd7f01fb07ed0510dd30](https://github.com/lambdadb/lambdadb/commit/8da50bcd0b5a3c781ffccd7f01fb07ed0510dd30).
- Added `Analyzer` constants and `IsExact()` recognition for `chinese`, `cjk`,
  `arabic`, `french`, `german`, `hindi`, `indonesian`, `italian`, `portuguese`,
  `russian`, `spanish`, and `turkish`, alongside the original four names.
  String extensibility, omission, explicit empty arrays, case, order, and
  duplicates retain their existing JSON behavior.
- Pinned the analyzer contract to
  [lambdadb/docs@3bda642f2e7f4f26432f1dfdcb076f656d50f873](https://github.com/lambdadb/docs/blob/3bda642f2e7f4f26432f1dfdcb076f656d50f873/reference/api/openapi.json)
  ([PR #63](https://github.com/lambdadb/docs/pull/63)) and backend
  [lambdadb/lambdadb@410154abcdf5275add1df47dcf23c170ed0e0efd](https://github.com/lambdadb/lambdadb/commit/410154abcdf5275add1df47dcf23c170ed0e0efd)
  ([PR #417](https://github.com/lambdadb/lambdadb/pull/417), merged as
  `a163d66a54ae68cd0e12a19752beea300a3bc8e1`). These are source revisions,
  not evidence of deployment or general availability.

## [0.4.0] - 2026-09-16

The first stable Data Versioning release, including the RC1–RC3 changes and the
Branch source/parent metadata update from server [PR #405](https://github.com/lambdadb/lambdadb/pull/405)
(merge commit `d1a76659884a9ed09283a0b2e2989897dc799247`). The final source
contract is [lambdadb/docs@c44180406c05b1a9043d8516e7c7f60df91fc9a7](https://github.com/lambdadb/docs/blob/c44180406c05b1a9043d8516e7c7f60df91fc9a7/reference/api/openapi.json).
Source revisions do not establish deployment or general availability of the API.

### Breaking changes

- Removed `CollectionStatus`, `SourceProjectName`, `SourceCollectionName`, and
  `SourceCollectionVersionID` from `CollectionResponse`, along with their
  getters. The current API has no direct replacements for these fields.
- Removed `SourceProjectName`, `SourceCollectionName`, `SourceDatetime`, and
  `SourceProjectAPIKey` from `CreateCollectionOptions`, along with their getters.
  Branches and Tags version data within one Collection and do not replace the
  removed cross-collection source behavior.
- Collection `CreatedAt`, `UpdatedAt`, and `DataUpdatedAt` now use
  `types.UnixMilliTime` instead of `types.UnixTime`. Their getters still return
  `time.Time`. Collection creation expects HTTP 201 and deletion HTTP 200;
  update custom transports or test servers that return the previous HTTP 202.
- For RC1/RC2 consumers, `BranchDetails` and `TagDetails` replace `RefDetails`.
  Branch Create/List return `*BranchDetails`/`[]BranchDetails`; Tag Create/List
  return `*TagDetails`/`[]TagDetails`. Read a Branch snapshot ID through
  `HeadSnapshot.SnapshotID` after a nil check. Tag `SnapshotID` is a non-null
  string. Snapshot commit times are independent of ref creation time.
- Branch creation now rejects non-Branch sources locally before sending an HTTP
  request. Replace `TagSource` with `BranchSource` or `BranchSourceAt` when
  creating a Branch. Omitting `Source` still selects `main`; Branch `AsOf` and
  Tag creation from either a Branch or Tag remain supported. The shared
  `RefSource` model and existing source helpers retain their Go signatures.

### Added

- Collection-scoped Branch, Tag, and Alias lifecycle operations; ref-scoped
  Query, Fetch, and extended List reads; Branch-scoped document mutations.
- Collection descriptions, metadata tags, default Branch, and snapshot
  retention settings.
- Branch Create/List expose nullable `ParentBranch` with `BranchID` and `Name`,
  through `ParentBranchDetails` in the root and components packages. It records
  the direct source even for an empty Branch or an ancestor snapshot selected
  through `AsOf`; it is nil for `main` or when no parent was recorded. Nil
  serializes as explicit JSON null. Parent deletion or name reuse does not
  change this historical identity. `ParentSnapshot` remains the fixed creation
  snapshot, not the previous head, and does not extend snapshot retention.
- Ref/source helpers, signed bulk-upload header forwarding, and
  `WithTransferClient` for presigned uploads and out-of-line result downloads.

### Fixed

- Paginated document reads preserve the selected Ref on every page.
- Bulk completion explicitly sends `type: "application/json"` when `Type` is
  omitted. All signed upload headers remain required independently.

### Changed

- Documented missing-ref 404 and dangling-Alias 400 errors, alias-referenced
  Branch/Tag deletion conflicts (409), Collection metadata updates, and
  committed-read semantics. Only `consistentRead: true` requires a direct Branch.
- Added contract regression tests, runnable examples, and an opt-in live smoke
  covering ref lifecycle, nullable parent/snapshot metadata, Tag-to-Tag creation,
  pagination, committed reads, and both bulk-upload paths.

## [0.4.0-rc.3] - 2026-09-15

Aligned with [lambdadb/docs@c8495bf47cd8918cfd546b4742823fd4cf3d0814](https://github.com/lambdadb/docs/blob/c8495bf47cd8918cfd546b4742823fd4cf3d0814/reference/api/openapi.json),
reviewing `b171ff0..c8495bf`. This pins the source contract; deployment and
live environment behavior require separate validation.

### Breaking changes

- Replaced `RefDetails` with `BranchDetails` and `TagDetails` in both the root
  package and `models/components`. Branch Create/List now return
  `*BranchDetails`/`[]BranchDetails`; Tag Create/List return
  `*TagDetails`/`[]TagDetails`.
- Read Branch snapshot IDs through `HeadSnapshot.SnapshotID` after checking
  `HeadSnapshot != nil`. `ParentSnapshot` is the fixed creation source, not the
  previous head. Both snapshot pointers preserve explicit JSON nulls.
- Tag `SnapshotID` is now a non-null `string`. Tags and nested Branch snapshots
  expose `SnapshotCommittedAt` as `types.UnixMilliTime`, with getters returning
  `time.Time`, independently of ref creation time.

### Changed

- Corrected schema-update guidance: new fields may be added under existing
  objects at any depth while preserving all existing fields and settings.
- Documented alias-referenced Branch/Tag deletion conflicts (409), preserving
  the existing `ResourceAlreadyExistsError` mapping and non-retry behavior.
  Updated the opt-in smoke lifecycle to release aliases before target deletion.
- Clarified that only `consistentRead: true` requires a direct Branch (including
  omitted-ref `main`); false or omitted remains valid for Tag and Alias reads.
- Clarified that bulk completion `type` is optional. The SDK retains its
  `application/json` default; upload `Content-Type: application/json` and all
  signed headers remain required independently of the completion field.

## [0.4.0-rc.2] - 2026-09-09

Aligned with `lambdadb/docs@b171ff0a408bbeb024535941b83b861d205a829f`
(`reference/api/openapi.json`), reviewing `a52ce19..b171ff0`. This pins the
source contract and does not establish deployment or general availability.

### Compatibility

No additional public API breaking changes relative to `0.4.0-rc.1`. The
breaking changes documented under RC1 still apply when upgrading from `0.3.x`.

### Fixed

- Bulk completion now explicitly sends `type: "application/json"` when callers
  omit `Type`, preserving the existing optional Go field without relying on a
  server default.

### Changed

- Clarified Collection PATCH, default-Branch statistics, committed-data reads,
  pagination, bulk upload retries, and Gateway error handling. Corrected empty
  schema and empty deletion examples. Regression tests cover PATCH clearing
  versus omission, Gateway response context, and storage 412 handling.
- Extended the live smoke test to verify metadata clearing and omitted-Type
  bulk completion, wait for committed data, and allow an eight-minute total
  budget for the additional indexing commits.
- Clarified and regression-tested ref read errors against
  `lambdadb/docs@a52ce19f5a1ce5ad3a30a55a5560e4591f0be9fa`: selecting a ref
  that does not exist returns `ResourceNotFoundError`, while reading through an
  Alias whose target is dangling returns `BadRequestError`. The SDK already
  decoded these HTTP statuses into the corresponding error types.

## [0.4.0-rc.1] - 2026-09-03

Implemented against the Data Versioning API contract in
`lambdadb/docs@63e07d6b2e281704aa3367fbeb94f40f519241b8` (OpenAPI `1.1.1`).
This source revision does not by itself indicate that the API is deployed.

### Breaking changes

- `CollectionResponse` no longer exposes `CollectionStatus`,
  `SourceProjectName`, `SourceCollectionName`, or
  `SourceCollectionVersionID`, and their corresponding getters have been
  removed. The current Collection response contract has no direct replacements
  for these fields.
- `CreateCollectionOptions` no longer exposes `SourceProjectName`,
  `SourceCollectionName`, `SourceDatetime`, or `SourceProjectAPIKey`, and their
  corresponding getters have been removed. Create Collections using the
  current metadata and retention options. Data Versioning Branches and Tags
  version data within an existing Collection and are not a direct replacement
  for the removed cross-collection source behavior.
- `CollectionResponse.CreatedAt`, `UpdatedAt`, and `DataUpdatedAt` now use
  `types.UnixMilliTime` instead of `types.UnixTime` because the current API
  returns Unix epoch milliseconds. Code that depends on the concrete field
  type must migrate; the `GetCreatedAt`, `GetUpdatedAt`, and `GetDataUpdatedAt`
  helpers continue to return `time.Time`.
- Collection creation now requires HTTP 201 instead of HTTP 202, and deletion
  requires HTTP 200 instead of HTTP 202, in accordance with the current API
  contract. Update test servers and custom transports that return the previous
  status codes.

### Added

- Collection-scoped Branch, Tag, and Alias lifecycle operations.
- Ref-scoped Query, Fetch, and extended List reads.
- Branch-scoped Upsert, Update, Delete, and Bulk Upsert writes.
- Collection descriptions, metadata tags, default branch, and snapshot
  retention fields.
- Signed bulk-upload header forwarding and Branch-scoped upload URL requests.
- Ref and source constructors for concise, safer Branch, Tag, and Alias usage.
- `WithTransferClient` for configuring presigned uploads and out-of-line result
  downloads independently from authenticated API requests.

### Changed

- Public Data Versioning method signatures use top-level SDK type names, and
  paginated document reads preserve their Ref across every page.

## [0.3.3] - 2026-05-28

### Added

- **List docs filters and vector inclusion**: `ListDocsOpts` now supports `IncludeVectors`, `Filter`, `PartitionFilter`, and `Fields`. The collection-scoped `Docs().List`, `ListIterator`, and `ListAll` helpers use the extended list endpoint automatically when filter, partition filter, or field selector options are set.

## [0.3.0] - 2025-03-01

### Added

- **List docs: `isDocsInline` and `docsUrl`**: When the list-docs API returns `isDocsInline=false` and `docsUrl`, the SDK fetches the document list from the presigned URL automatically (same behavior as Query and Fetch). Response body type [ListDocsResponseBody](docs/models/operations/listdocsresponsebody.md) includes `IsDocsInline` and `DocsURL`.

### Changed

- **Breaking**: `ListDocsResult.Docs` is now `[]operations.ListDocsDoc` instead of `[]map[string]any`. Each `ListDocsDoc` has `Collection` and `Doc` (document content). Use `item.Doc` for the document map. `ListAll` still returns `[]map[string]any` (document content only). This aligns List with Fetch and the API response shape.

## [0.2.1] - 2025-02-26

### Added

- **CollectionResponse timestamps**: `CreatedAt`, `UpdatedAt`, and `DataUpdatedAt` (API sends Unix epoch seconds; SDK exposes as `types.UnixTime` and `GetCreatedAt()` / `GetUpdatedAt()` / `GetDataUpdatedAt()` for `time.Time`). Documented in [CollectionResponse](docs/models/components/collectionresponse.md) and [Collections Get](docs/sdks/collections/README.md#get).

## [0.2.0] - 2025-02-26

### Added

- **Configuration**: `WithBaseURL`, `WithProjectName`, `WithAPIKey` options. Defaults follow OpenAPI spec (`https://api.lambdadb.ai`, `playground`).
- **Collection-scoped API**: `client.Collection(name)` returns a handle for a single collection. Use `coll.Get`, `coll.Update`, `coll.Delete`, `coll.Query` and `coll.Docs().List`, `coll.Docs().Upsert`, etc. without passing the collection name on every call.
- **Project-level collections**: `client.Collections` exposes only `List` and `Create`.
- **ListDocsOpts**: Optional parameters for listing documents are now passed via `*ListDocsOpts` (e.g. `List(ctx, nil)` or `List(ctx, &lambdadb.ListDocsOpts{Size: lambdadb.Int64(20)})`).
- **Public API type aliases**: `CreateCollectionOptions`, `UpdateCollectionOptions`, `QueryInput`, `UpsertDocsInput`, `UpdateDocsInput`, `DeleteDocsInput`, `FetchDocsInput`, `BulkUpsertInput` for a cleaner public API.

### Changed

- **Breaking**: Removed `WithServerURL`, `WithProjectHost`, `ServerList`, `WithServerIndex`. Use `WithBaseURL` and `WithProjectName` instead.
- **Breaking**: Removed top-level `client.Docs`. Use `client.Collection(name).Docs()` for document operations.
- **Breaking**: `Collection.Docs().List` signature is now `List(ctx, listOpts *ListDocsOpts, opts ...operations.Option)` instead of `List(ctx, size, pageToken, opts...)`.

### Removed

- Speakeasy-based code generation; SDK is now maintained manually.

## [0.1.x]

Initial releases (Speakeasy-generated). See git history for details.
