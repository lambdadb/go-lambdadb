# IndexConfigsText


## Fields

| Field                                                        | Type                                                         | Required                                                     | Description                                                  |
| ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ |
| `Type`                                                       | [components.TypeText](../../models/components/typetext.md)   | :heavy_check_mark:                                           | N/A                                                          |
| `Analyzers`                                                  | [][components.Analyzer](../../models/components/analyzer.md) | :heavy_minus_sign:                                           | Text analyzers applied independently to this field.                                                   |
| `Description` | **string* | :heavy_minus_sign: | Optional explanation of the field, at most 255 characters. Nil omits it; `lambdadb.String("")` clears it on update. Returned only when set. See [field descriptions](indexconfigsunion.md#field-descriptions). |
| `SubstringIndex` | **bool* | :heavy_minus_sign: | Builds an exact substring index for `substring` filter clauses. Set it when the collection is created. Nil omits it. See [Substring index](#substring-index). |

Leave `Analyzers` nil to omit `analyzers` and use the server default
`["standard"]`. An explicit empty slice sends `[]` and does not select the
default; a new field with `[]` also needs `SubstringIndex` set to true (see
[Substring index](#substring-index)). The SDK preserves names, order, and duplicates without local
validation; unknown strings can be represented as `components.Analyzer("name")`.
Use the documented lowercase names without duplicates for new configurations.
The server validation in [PR #422](https://github.com/lambdadb/lambdadb/pull/422)
(`e208b3327a49ade2e429bdcfcd006582a144eee3`) rejects duplicate analyzer names
case-insensitively with HTTP 400. Preserving a value in SDK JSON does not imply
that the server accepts it.

For example, this text field selects Chinese word segmentation:

```go
components.CreateIndexConfigsUnionText(components.IndexConfigsText{
    Type: components.TypeTextText,
    Analyzers: []components.Analyzer{components.AnalyzerChinese},
})
```

`AnalyzerChinese` uses SmartChinese word segmentation; `AnalyzerCjk` uses
character bigrams. To evaluate both, pass
`[]components.Analyzer{components.AnalyzerChinese, components.AnalyzerCjk}`.
Every selected analyzer indexes the field separately; combining them does not
provide fallback or automatic language detection and can increase indexing,
storage, and query work. Existing fields cannot change their analyzer list;
create a new field or collection and reindex the source text.

The added constants require a server environment that supports them. Their
presence in the SDK does not establish service availability.

All [49 analyzer names](analyzer.md) select fixed presets with their default
settings; this SDK does not configure custom pipelines or analyzer options.
For example, select the keyword analyzer on a **text** field:

```go
components.CreateIndexConfigsUnionText(components.IndexConfigsText{
    Type: components.TypeTextText,
    Analyzers: []components.Analyzer{components.AnalyzerKeyword},
})
```

This remains a text field and does not enable keyword-field sorting or facets.
`AnalyzerNepali`, `AnalyzerTamil`, and `AnalyzerTelugu` are Lucene extensions;
they are not documented as shared Elasticsearch/OpenSearch presets.

## Substring index

`SubstringIndex: lambdadb.Bool(true)` lets `substring` filter clauses name the
field; see [substring filters](../../api-contract.md#substring-filters). It is
allowed on text fields only, at the top level or inside an object field. It can
be enabled only when the collection is created: the server returns HTTP 400
when an update adds a new field with it or changes it on an existing field, and
for `substringIndex` on any other field type, even `false`. Nil omits the key;
`false` and `true` are sent as given, and the server treats `false` like an
omitted value. Reads return the setting, so a schema read with `Get` can be
sent back unchanged in an update.

A new text field needs at least one index. An empty `Analyzers` slice with
`SubstringIndex` set to true indexes the field for substring filters only;
an empty slice without it returns HTTP 400 on collection creation and for
fields an update adds. Fields stored earlier with an empty list stay valid.

```go
components.CreateIndexConfigsUnionText(components.IndexConfigsText{
    Type:           components.TypeTextText,
    Analyzers:      []components.Analyzer{},
    SubstringIndex: lambdadb.Bool(true),
})
```
