# IndexConfigsObject


## Fields

| Field                                                          | Type                                                           | Required                                                       | Description                                                    |
| -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- |
| `Type`                                                         | [components.TypeObject](../../models/components/typeobject.md) | :heavy_check_mark:                                             | N/A                                                            |
| `ObjectIndexConfigs`                                           | map[string]*any*                                               | :heavy_check_mark:                                             | Nested field configurations, keyed by field name; may be empty. Each nested field takes the settings of its own type and accepts the same optional `description` key. |
| `Description` | **string* | :heavy_minus_sign: | Optional explanation of the field, at most 255 characters. Nil omits it; `lambdadb.String("")` clears it on update. Returned only when set. See [field descriptions](indexconfigsunion.md#field-descriptions). |

The SDK sends and returns nested field configurations unchanged, including
`substringIndex` on nested text fields. The server validates each nested field
by the rules of its type at every depth. It returns HTTP 400 for `analyzers` on
a vector or object field and for `objectIndexConfigs` on a vector field.
