# Graph Report - dibiex  (2026-12-17)

## Corpus Check
- 189 files · ~919,301 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1317 nodes · 2678 edges · 34 communities detected
- Extraction: 69% EXTRACTED · 31% INFERRED · 0% AMBIGUOUS · INFERRED: 829 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- [[_COMMUNITY_Community 0|Community 0]]
- [[_COMMUNITY_Community 1|Community 1]]
- [[_COMMUNITY_Community 2|Community 2]]
- [[_COMMUNITY_Community 3|Community 3]]
- [[_COMMUNITY_Community 4|Community 4]]
- [[_COMMUNITY_Community 5|Community 5]]
- [[_COMMUNITY_Community 6|Community 6]]
- [[_COMMUNITY_Community 7|Community 7]]
- [[_COMMUNITY_Community 8|Community 8]]
- [[_COMMUNITY_Community 9|Community 9]]
- [[_COMMUNITY_Community 10|Community 10]]
- [[_COMMUNITY_Community 11|Community 11]]
- [[_COMMUNITY_Community 12|Community 12]]
- [[_COMMUNITY_Community 13|Community 13]]
- [[_COMMUNITY_Community 14|Community 14]]
- [[_COMMUNITY_Community 15|Community 15]]
- [[_COMMUNITY_Community 16|Community 16]]
- [[_COMMUNITY_Community 17|Community 17]]
- [[_COMMUNITY_Community 18|Community 18]]
- [[_COMMUNITY_Community 19|Community 19]]
- [[_COMMUNITY_Community 20|Community 20]]
- [[_COMMUNITY_Community 21|Community 21]]
- [[_COMMUNITY_Community 23|Community 23]]
- [[_COMMUNITY_Community 24|Community 24]]
- [[_COMMUNITY_Community 25|Community 25]]
- [[_COMMUNITY_Community 28|Community 28]]
- [[_COMMUNITY_Community 29|Community 29]]
- [[_COMMUNITY_Community 30|Community 30]]
- [[_COMMUNITY_Community 34|Community 34]]
- [[_COMMUNITY_Community 36|Community 36]]
- [[_COMMUNITY_Community 39|Community 39]]
- [[_COMMUNITY_Community 40|Community 40]]
- [[_COMMUNITY_Community 41|Community 41]]
- [[_COMMUNITY_Community 43|Community 43]]

## God Nodes (most connected - your core abstractions)
1. `App` - 297 edges
2. `Client` - 64 edges
3. `Column` - 63 edges
4. `Open()` - 41 edges
5. `controlIcon()` - 38 edges
6. `QuoteIdentifier()` - 32 edges
7. `toolbarAction()` - 30 edges
8. `paletteOf()` - 24 edges
9. `sqlHoverAt()` - 18 edges
10. `sqlCompletions()` - 17 edges

## Surprising Connections (you probably didn't know these)
- `editablePostgreSQLTable()` --calls--> `TestNativeTableEditorAndBackPreservesDraft()`  [INFERRED]
  internal\app\alter_table.go → C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\alter_table_test.go
- `TestBigQueryProjectNodesRemainIndependent()` --calls--> `paletteOf()`  [INFERRED]
  C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\bigquery_projects_test.go → internal\app\style.go
- `TestAdobeSparkTypeAppearsWhenTableMetadataArrives()` --calls--> `paletteOf()`  [INFERRED]
  internal\app\inspector_columns_test.go → internal\app\style.go
- `TestResultDistinguishesSQLNullFromText()` --calls--> `paletteOf()`  [INFERRED]
  internal\app\result_grid_test.go → internal\app\style.go
- `TestResultShowsLoadingWhileQueryRuns()` --calls--> `paletteOf()`  [INFERRED]
  internal\app\result_grid_test.go → internal\app\style.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.02
Nodes (19): App, passwordRetention(), connectionForm, connectionField(), cursorOpen(), newQueryTab(), queryRecoveryPath(), readQueryRecovery() (+11 more)

### Community 1 - "Community 1"
Cohesion: 0.03
Nodes (51): editablePostgreSQLTable(), catalogInspection, designerField(), designerInput(), columnTypeField(), databaseIcon(), schemaSearchLabel(), tableGroup() (+43 more)

### Community 2 - "Community 2"
Cohesion: 0.03
Nodes (50): readPostgreSQLColumn(), readPostgreSQLTableProperties(), bigQueryResultFields(), cancelBigQueryOnError(), formatCell(), formatCellText(), Client, sqliteColumnList() (+42 more)

### Community 3 - "Community 3"
Cohesion: 0.04
Nodes (70): TestPostgreSQLColumnEditMenuIntegration(), TestCatalogPickerTogglesSchemaVisibility(), TestConnectionTreeHasOneActiveRoot(), TestDeleteUnsavedConnectionMenuLeavesEmptyWorkspace(), TestDeletingConnectionClosesSession(), TestExplorerDoubleClickOpensTableView(), TestAddConnectionWhileAnotherQueryRuns(), TestMultipleConnectionWorkspaces() (+62 more)

### Community 4 - "Community 4"
Cohesion: 0.04
Nodes (74): Run(), completionContext, completionRelation, completionToken, bigQueryTableFunction(), completionIdentifier(), completionMissingSchema(), completionRelations() (+66 more)

### Community 5 - "Community 5"
Cohesion: 0.05
Nodes (29): TestOptionalBigQueryBillingCap(), addBigQueryProjectConfig(), mergeBigQueryCatalog(), removeBigQueryProjectConfig(), removeBigQueryProjectKeys(), TestAdditionalBigQueryProjectsPersistWithoutChangingCredentials(), TestBigQueryProjectNodesRemainIndependent(), TestRemoveBigQueryProjectPersistsAndCanBeReadded() (+21 more)

### Community 6 - "Community 6"
Cohesion: 0.04
Nodes (33): TestEditedColumnSelectionKeepsOwner(), TestNativeColumnEditorDraftAndPreview(), TestNativeTableEditorAndBackPreservesDraft(), columnInspection, TestTableDesignerLayoutAndDDL(), editDesignerFixture(), TestSharedEditDesignerConfirmsRemovals(), TestSharedEditDesignerTabsAndDraft() (+25 more)

### Community 7 - "Community 7"
Cohesion: 0.06
Nodes (23): TestBigQueryMultipleProjectCatalog(), catalogSource, ColumnReference, Definition, TestExplorerCatalogCache(), explorerFixture, cloneSchemaValue(), DefaultSchemaCacheDir() (+15 more)

### Community 8 - "Community 8"
Cohesion: 0.07
Nodes (35): flattenedField, flattenedResult, flattenedValue, adobeIdentityMapTree(), expandableValueTree(), formattedCellJSON(), formattedPropertyJSON(), jsonCellTree() (+27 more)

### Community 9 - "Community 9"
Cohesion: 0.07
Nodes (26): TestBigQueryProjectDatasetTree(), catalogChoice(), catalogChoices(), catalogBulkChoice(), catalogPicker, TestCatalogPickerShowsDatasetsUnderExpandedProject(), erdNode, TestReferenceExplorerTree() (+18 more)

### Community 10 - "Community 10"
Cohesion: 0.09
Nodes (25): exportPreviewWriter, TestBigQueryFullExportPagesBillingAndCancellation(), brokenWriter, contextWriter, Data, Save(), SaveGenerated(), fixture() (+17 more)

### Community 11 - "Community 11"
Cohesion: 0.1
Nodes (9): cursorResultRow, cursorQueryError(), PostgreSQLCursor, TestClosedQueryAndCatalogConnectionsRecoverIndependently(), TestPostgreSQLReconnectsAfterIdleTermination(), TestSQLSessionClosedDistinguishesAdobeSQLFailures(), connectSQLPools(), reconnectConn (+1 more)

### Community 12 - "Community 12"
Cohesion: 0.17
Nodes (10): completionReserved(), inferCompletionScope(), inferenceName(), queryTokens(), tokenClose(), tokenNames(), tokenPath(), inferredScope (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.12
Nodes (15): definitionTreeKey(), tableDefinitionItems(), tableDefinitionName(), tableObjectKind(), TestTableObjectsOpenInspector(), columnAnnotation(), definitionAnnotation(), firstSQLGroup() (+7 more)

### Community 14 - "Community 14"
Cohesion: 0.1
Nodes (16): QuoteIdentifierFor(), Engine, driverCellValue(), mysqlBinaryType(), mysqlConstraintSQL(), mysqlIndexSQL(), mysqlLiteral(), mysqlPartitionSQL() (+8 more)

### Community 15 - "Community 15"
Cohesion: 0.11
Nodes (19): bigQueryColumnDDL(), bigQueryColumns(), bigQueryKind(), bigQueryPartition(), bqIdentifier(), propertiesJSON(), propertiesOf(), propertyValue() (+11 more)

### Community 16 - "Community 16"
Cohesion: 0.11
Nodes (10): findGoogleCloudCLI(), loginGoogleCloudADC(), openGoogleCloudInstaller(), TestGoogleCloudADCLauncher(), addAdobeColumnTypes(), preserveAdobeColumnTypes(), TestAdobeColumnTypesKeepBasicMetadataOnPartialResult(), adcUserEmail() (+2 more)

### Community 17 - "Community 17"
Cohesion: 0.16
Nodes (7): authRefreshContext(), bigQueryAuthOptions(), authTestFile(), TestBigQueryAuthSelection(), TestBigQueryServiceAccountProjectDetection(), ValidateBigQueryProject(), Config

### Community 18 - "Community 18"
Cohesion: 0.15
Nodes (13): paramOccurrence, extractParameters(), formatParamValue(), isNumberLiteral(), quoteSQLString(), substituteParameters(), TestExtractParameters(), TestFormatParamValue() (+5 more)

### Community 19 - "Community 19"
Cohesion: 0.18
Nodes (7): LimitedWriter, PGToolArguments(), RunPostgreSQLTool(), hidePostgreSQLTool(), PGToolOptions, TestPostgreSQLToolArguments(), toolLog

### Community 20 - "Community 20"
Cohesion: 0.47
Nodes (9): assertCursorClosed(), cursorTestSession(), TestPostgreSQLCursorBatchesAndTypes(), TestPostgreSQLCursorBudgetsExpiryAndRerun(), TestPostgreSQLCursorCancellationAndSessionClose(), TestPostgreSQLCursorConnectionsRemainIndependent(), TestPostgreSQLCursorDoesNotDrainMillionRows(), TestPostgreSQLCursorPreservesEditorTransactionAndRejectsScripts() (+1 more)

### Community 21 - "Community 21"
Cohesion: 0.32
Nodes (2): cloneTableDefinition(), tableDesigner

### Community 23 - "Community 23"
Cohesion: 0.67
Nodes (2): failure(), response()

### Community 24 - "Community 24"
Cohesion: 0.67
Nodes (1): queryResultTab

### Community 25 - "Community 25"
Cohesion: 0.67
Nodes (1): resultNumberFormat

### Community 28 - "Community 28"
Cohesion: 0.67
Nodes (1): Schema

### Community 29 - "Community 29"
Cohesion: 0.67
Nodes (2): ExplorerCatalog, ExplorerGroup

### Community 30 - "Community 30"
Cohesion: 1.0
Nodes (1): adcSetupResult

### Community 34 - "Community 34"
Cohesion: 1.0
Nodes (1): queryExecution

### Community 36 - "Community 36"
Cohesion: 1.0
Nodes (1): queryReconnect

### Community 39 - "Community 39"
Cohesion: 1.0
Nodes (1): resultRowInspection

### Community 40 - "Community 40"
Cohesion: 1.0
Nodes (1): tableMenuState

### Community 41 - "Community 41"
Cohesion: 1.0
Nodes (1): updateState

### Community 43 - "Community 43"
Cohesion: 1.0
Nodes (1): workspaceTab

## Knowledge Gaps
- **67 isolated node(s):** `adcSetupResult`, `catalogPicker`, `completionContext`, `completionRelation`, `sqlHoverSpanKind` (+62 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 21`** (8 nodes): `.saveEditedTable()`, `cloneTableDefinition()`, `tableDesigner`, `.addColumn()`, `.originalColumn()`, `.resetEdit()`, `.statements()`, `edit_table_designer.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 23`** (4 nodes): `failure()`, `requestedRows()`, `response()`, `default.js`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 24`** (3 nodes): `queryResultTab`, `.flattenedGridResult()`, `result_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 25`** (3 nodes): `resultNumberFormat`, `.format()`, `result_number_format.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 28`** (3 nodes): `catalog.go`, `Schema`, `.ID()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 29`** (3 nodes): `ExplorerCatalog`, `ExplorerGroup`, `explorer_catalog.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 30`** (2 nodes): `adcSetupResult`, `bigquery_login.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (2 nodes): `queryExecution`, `query_execution.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (2 nodes): `queryReconnect`, `query_reconnect.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (2 nodes): `resultRowInspection`, `result_row_inspector.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (2 nodes): `tableMenuState`, `table_menu_ui.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (2 nodes): `updateState`, `updates.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (2 nodes): `workspaceTab`, `workspace_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `Community 0` to `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 13`, `Community 14`, `Community 16`, `Community 18`, `Community 21`?**
  _High betweenness centrality (0.523) - this node is a cross-community bridge._
- **Why does `QuoteIdentifier()` connect `Community 2` to `Community 0`, `Community 3`, `Community 9`, `Community 14`, `Community 16`?**
  _High betweenness centrality (0.101) - this node is a cross-community bridge._
- **Why does `Column` connect `Community 1` to `Community 0`, `Community 3`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 13`?**
  _High betweenness centrality (0.067) - this node is a cross-community bridge._
- **Are the 62 inferred relationships involving `Column` (e.g. with `.columnEditorFields()` and `TestPostgreSQLColumnEditMenuIntegration()`) actually correct?**
  _`Column` has 62 INFERRED edges - model-reasoned connections that need verification._
- **Are the 39 inferred relationships involving `Open()` (e.g. with `.Open()` and `TestConnectionTreeHasOneActiveRoot()`) actually correct?**
  _`Open()` has 39 INFERRED edges - model-reasoned connections that need verification._
- **Are the 36 inferred relationships involving `controlIcon()` (e.g. with `.objectBreadcrumb()` and `.connectionRoots()`) actually correct?**
  _`controlIcon()` has 36 INFERRED edges - model-reasoned connections that need verification._
- **What connects `adcSetupResult`, `catalogPicker`, `completionContext` to the rest of the system?**
  _67 weakly-connected nodes found - possible documentation gaps or missing edges._