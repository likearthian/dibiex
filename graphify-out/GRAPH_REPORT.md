# Graph Report - dibiex  (2026-12-19)

## Corpus Check
- 195 files · ~923,833 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1361 nodes · 2770 edges · 37 communities detected
- Extraction: 69% EXTRACTED · 31% INFERRED · 0% AMBIGUOUS · INFERRED: 855 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 22|Community 22]]
- [[_COMMUNITY_Community 24|Community 24]]
- [[_COMMUNITY_Community 25|Community 25]]
- [[_COMMUNITY_Community 26|Community 26]]
- [[_COMMUNITY_Community 27|Community 27]]
- [[_COMMUNITY_Community 28|Community 28]]
- [[_COMMUNITY_Community 31|Community 31]]
- [[_COMMUNITY_Community 32|Community 32]]
- [[_COMMUNITY_Community 33|Community 33]]
- [[_COMMUNITY_Community 37|Community 37]]
- [[_COMMUNITY_Community 39|Community 39]]
- [[_COMMUNITY_Community 42|Community 42]]
- [[_COMMUNITY_Community 43|Community 43]]
- [[_COMMUNITY_Community 44|Community 44]]
- [[_COMMUNITY_Community 46|Community 46]]

## God Nodes (most connected - your core abstractions)
1. `App` - 302 edges
2. `Client` - 64 edges
3. `Column` - 63 edges
4. `Open()` - 41 edges
5. `controlIcon()` - 38 edges
6. `QuoteIdentifier()` - 32 edges
7. `toolbarAction()` - 30 edges
8. `paletteOf()` - 24 edges
9. `sqlHoverAt()` - 20 edges
10. `sqlCompletions()` - 17 edges

## Surprising Connections (you probably didn't know these)
- `editablePostgreSQLTable()` --calls--> `TestNativeTableEditorAndBackPreservesDraft()`  [INFERRED]
  internal\app\alter_table.go → C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\alter_table_test.go
- `TestEditedColumnSelectionKeepsOwner()` --calls--> `columnTreeKey()`  [INFERRED]
  C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\alter_table_test.go → internal\app\inspector_columns.go
- `TestBigQueryProjectNodesRemainIndependent()` --calls--> `paletteOf()`  [INFERRED]
  C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\bigquery_projects_test.go → internal\app\style.go
- `workspaceClient()` --calls--> `TestSwitchFromConsoleResultsToTableView()`  [INFERRED]
  C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\connection_workspace_test.go → internal\app\result_grid_test.go
- `TestAdobeSparkTypeAppearsWhenTableMetadataArrives()` --calls--> `paletteOf()`  [INFERRED]
  internal\app\inspector_columns_test.go → internal\app\style.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.02
Nodes (24): App, Run(), passwordRetention(), connectionForm, connectionField(), cursorOpen(), postgresCursorQuery(), newQueryTab() (+16 more)

### Community 1 - "Community 1"
Cohesion: 0.03
Nodes (66): readPostgreSQLColumn(), readPostgreSQLTableProperties(), bigQueryResultFields(), cancelBigQueryOnError(), formatCell(), formatCellText(), bigQueryColumnDDL(), bigQueryColumns() (+58 more)

### Community 2 - "Community 2"
Cohesion: 0.03
Nodes (51): editablePostgreSQLTable(), catalogInspection, columnInspection, designerField(), designerInput(), columnTypeField(), databaseIcon(), tableGroup() (+43 more)

### Community 3 - "Community 3"
Cohesion: 0.04
Nodes (70): TestPostgreSQLColumnEditMenuIntegration(), TestCatalogPickerTogglesSchemaVisibility(), TestConnectionTreeHasOneActiveRoot(), TestDeleteUnsavedConnectionMenuLeavesEmptyWorkspace(), TestDeletingConnectionClosesSession(), TestExplorerDoubleClickOpensTableView(), TestAddConnectionWhileAnotherQueryRuns(), TestMultipleConnectionWorkspaces() (+62 more)

### Community 4 - "Community 4"
Cohesion: 0.04
Nodes (78): completionContext, completionRelation, completionToken, bigQueryTableFunction(), completionIdentifier(), completionMissingSchema(), completionRelations(), completionTokens() (+70 more)

### Community 5 - "Community 5"
Cohesion: 0.05
Nodes (37): exportPreviewWriter, exportCompressions(), exportFilenameStem(), matchesExportFilter(), projectExportRow(), resultExportPreview(), streamBigQueryParquet(), resultExportForm (+29 more)

### Community 6 - "Community 6"
Cohesion: 0.06
Nodes (23): TestBigQueryMultipleProjectCatalog(), catalogSource, ColumnReference, Definition, TestExplorerCatalogCache(), explorerFixture, cloneSchemaValue(), DefaultSchemaCacheDir() (+15 more)

### Community 7 - "Community 7"
Cohesion: 0.06
Nodes (36): flattenedField, flattenedResult, flattenedValue, adobeIdentityMapTree(), expandableValueTree(), formattedCellJSON(), formattedPropertyJSON(), jsonCellTree() (+28 more)

### Community 8 - "Community 8"
Cohesion: 0.07
Nodes (18): cursorResultRow, cursorQueryError(), PostgreSQLCursor, TestClosedQueryAndCatalogConnectionsRecoverIndependently(), TestPostgreSQLReconnectsAfterIdleTermination(), connectSQLPools(), reconnectConn, reconnectRows (+10 more)

### Community 9 - "Community 9"
Cohesion: 0.07
Nodes (26): TestBigQueryProjectDatasetTree(), catalogChoice(), catalogChoices(), catalogBulkChoice(), catalogPicker, TestCatalogPickerShowsDatasetsUnderExpandedProject(), erdNode, TestReferenceExplorerTree() (+18 more)

### Community 10 - "Community 10"
Cohesion: 0.09
Nodes (23): TestOptionalBigQueryBillingCap(), addBigQueryProjectConfig(), mergeBigQueryCatalog(), removeBigQueryProjectConfig(), removeBigQueryProjectKeys(), TestAdditionalBigQueryProjectsPersistWithoutChangingCredentials(), TestBigQueryProjectNodesRemainIndependent(), TestRemoveBigQueryProjectPersistsAndCanBeReadded() (+15 more)

### Community 11 - "Community 11"
Cohesion: 0.07
Nodes (18): TestEditedColumnSelectionKeepsOwner(), TestNativeColumnEditorDraftAndPreview(), TestNativeTableEditorAndBackPreservesDraft(), TestTableDesignerLayoutAndDDL(), editDesignerFixture(), TestSharedEditDesignerConfirmsRemovals(), TestSharedEditDesignerTabsAndDraft(), TestReferenceWorkspace() (+10 more)

### Community 12 - "Community 12"
Cohesion: 0.14
Nodes (11): completionReserved(), inferCompletionScope(), inferenceName(), projectionAlias(), queryTokens(), tokenClose(), tokenNames(), tokenPath() (+3 more)

### Community 13 - "Community 13"
Cohesion: 0.08
Nodes (18): escapeBigQuery(), schemaReference(), QuoteIdentifierFor(), Engine, driverCellValue(), mysqlBinaryType(), mysqlConstraintSQL(), mysqlIndexSQL() (+10 more)

### Community 14 - "Community 14"
Cohesion: 0.1
Nodes (11): findGoogleCloudCLI(), loginGoogleCloudADC(), openGoogleCloudInstaller(), TestGoogleCloudADCLauncher(), addAdobeColumnTypes(), preserveAdobeColumnTypes(), TestAdobeColumnTypesKeepBasicMetadataOnPartialResult(), adcUserEmail() (+3 more)

### Community 15 - "Community 15"
Cohesion: 0.14
Nodes (6): connectionWorkspace, resultSettingsPath(), typefaceOption(), writeResultSettings(), resultPreferences, resultSettings

### Community 16 - "Community 16"
Cohesion: 0.18
Nodes (12): definitionTreeKey(), tableDefinitionItems(), tableDefinitionName(), TestTableObjectsOpenInspector(), columnAnnotation(), definitionAnnotation(), firstSQLGroup(), isKeyDefinition() (+4 more)

### Community 17 - "Community 17"
Cohesion: 0.13
Nodes (13): paramOccurrence, extractParameters(), formatParamValue(), isNumberLiteral(), quoteSQLString(), substituteParameters(), TestExtractParameters(), TestFormatParamValue() (+5 more)

### Community 18 - "Community 18"
Cohesion: 0.16
Nodes (7): authRefreshContext(), bigQueryAuthOptions(), authTestFile(), TestBigQueryAuthSelection(), TestBigQueryServiceAccountProjectDetection(), ValidateBigQueryProject(), Config

### Community 19 - "Community 19"
Cohesion: 0.18
Nodes (7): LimitedWriter, PGToolArguments(), RunPostgreSQLTool(), hidePostgreSQLTool(), PGToolOptions, TestPostgreSQLToolArguments(), toolLog

### Community 20 - "Community 20"
Cohesion: 0.33
Nodes (9): brokenWriter, fixture(), TestCSVOptionsAndGzip(), TestExportWriteFailuresReturnErrors(), TestJSONPreservesDisplayValuesAndDuplicateColumns(), TestParquetRoundTripEveryCodec(), TestSaveProtectsExistingFileAndCleansTemporaryFiles(), TestXLSXIsWorkbookWithTextCellsAndQuerySheet() (+1 more)

### Community 21 - "Community 21"
Cohesion: 0.47
Nodes (9): assertCursorClosed(), cursorTestSession(), TestPostgreSQLCursorBatchesAndTypes(), TestPostgreSQLCursorBudgetsExpiryAndRerun(), TestPostgreSQLCursorCancellationAndSessionClose(), TestPostgreSQLCursorConnectionsRemainIndependent(), TestPostgreSQLCursorDoesNotDrainMillionRows(), TestPostgreSQLCursorPreservesEditorTransactionAndRejectsScripts() (+1 more)

### Community 22 - "Community 22"
Cohesion: 0.32
Nodes (2): cloneTableDefinition(), tableDesigner

### Community 24 - "Community 24"
Cohesion: 0.5
Nodes (1): TestPostgreSQLCursorEligibility()

### Community 25 - "Community 25"
Cohesion: 0.67
Nodes (2): failure(), response()

### Community 26 - "Community 26"
Cohesion: 0.67
Nodes (1): sqlAlias

### Community 27 - "Community 27"
Cohesion: 0.67
Nodes (1): queryResultTab

### Community 28 - "Community 28"
Cohesion: 0.67
Nodes (1): resultNumberFormat

### Community 31 - "Community 31"
Cohesion: 0.67
Nodes (1): Schema

### Community 32 - "Community 32"
Cohesion: 0.67
Nodes (2): ExplorerCatalog, ExplorerGroup

### Community 33 - "Community 33"
Cohesion: 1.0
Nodes (1): adcSetupResult

### Community 37 - "Community 37"
Cohesion: 1.0
Nodes (1): queryExecution

### Community 39 - "Community 39"
Cohesion: 1.0
Nodes (1): queryReconnect

### Community 42 - "Community 42"
Cohesion: 1.0
Nodes (1): resultRowInspection

### Community 43 - "Community 43"
Cohesion: 1.0
Nodes (1): tableMenuState

### Community 44 - "Community 44"
Cohesion: 1.0
Nodes (1): updateState

### Community 46 - "Community 46"
Cohesion: 1.0
Nodes (1): workspaceTab

## Knowledge Gaps
- **69 isolated node(s):** `adcSetupResult`, `catalogPicker`, `completionContext`, `completionRelation`, `pendingSQLDefinition` (+64 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 22`** (8 nodes): `.saveEditedTable()`, `cloneTableDefinition()`, `tableDesigner`, `.addColumn()`, `.originalColumn()`, `.resetEdit()`, `.statements()`, `edit_table_designer.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 24`** (4 nodes): `TestCursorFetchFinishesInOwningTab()`, `TestCursorFetchKeepsSelectedPinnedResultAndGrid()`, `TestPostgreSQLCursorEligibility()`, `cursor_results_test.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 25`** (4 nodes): `failure()`, `requestedRows()`, `response()`, `default.js`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 26`** (3 nodes): `sqlAlias`, `.preview()`, `editor_alias.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 27`** (3 nodes): `queryResultTab`, `.flattenedGridResult()`, `result_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 28`** (3 nodes): `resultNumberFormat`, `.format()`, `result_number_format.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 31`** (3 nodes): `catalog.go`, `Schema`, `.ID()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 32`** (3 nodes): `ExplorerCatalog`, `ExplorerGroup`, `explorer_catalog.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 33`** (2 nodes): `adcSetupResult`, `bigquery_login.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (2 nodes): `queryExecution`, `query_execution.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (2 nodes): `queryReconnect`, `query_reconnect.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 42`** (2 nodes): `resultRowInspection`, `result_row_inspector.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (2 nodes): `tableMenuState`, `table_menu_ui.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 44`** (2 nodes): `updateState`, `updates.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 46`** (2 nodes): `workspaceTab`, `workspace_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `Community 0` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 17`, `Community 22`?**
  _High betweenness centrality (0.517) - this node is a cross-community bridge._
- **Why does `Client` connect `Community 1` to `Community 8`, `Community 13`, `Community 5`, `Community 14`?**
  _High betweenness centrality (0.094) - this node is a cross-community bridge._
- **Why does `QuoteIdentifier()` connect `Community 1` to `Community 9`, `Community 3`, `Community 13`, `Community 14`?**
  _High betweenness centrality (0.092) - this node is a cross-community bridge._
- **Are the 62 inferred relationships involving `Column` (e.g. with `.columnEditorFields()` and `TestPostgreSQLColumnEditMenuIntegration()`) actually correct?**
  _`Column` has 62 INFERRED edges - model-reasoned connections that need verification._
- **Are the 39 inferred relationships involving `Open()` (e.g. with `.Open()` and `TestConnectionTreeHasOneActiveRoot()`) actually correct?**
  _`Open()` has 39 INFERRED edges - model-reasoned connections that need verification._
- **Are the 36 inferred relationships involving `controlIcon()` (e.g. with `.objectBreadcrumb()` and `.connectionRoots()`) actually correct?**
  _`controlIcon()` has 36 INFERRED edges - model-reasoned connections that need verification._
- **What connects `adcSetupResult`, `catalogPicker`, `completionContext` to the rest of the system?**
  _69 weakly-connected nodes found - possible documentation gaps or missing edges._