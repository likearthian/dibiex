# Graph Report - dibiex  (2026-12-24)

## Corpus Check
- 196 files · ~927,210 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1389 nodes · 2841 edges · 36 communities detected
- Extraction: 69% EXTRACTED · 31% INFERRED · 0% AMBIGUOUS · INFERRED: 879 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 25|Community 25]]
- [[_COMMUNITY_Community 26|Community 26]]
- [[_COMMUNITY_Community 27|Community 27]]
- [[_COMMUNITY_Community 28|Community 28]]
- [[_COMMUNITY_Community 30|Community 30]]
- [[_COMMUNITY_Community 31|Community 31]]
- [[_COMMUNITY_Community 32|Community 32]]
- [[_COMMUNITY_Community 36|Community 36]]
- [[_COMMUNITY_Community 38|Community 38]]
- [[_COMMUNITY_Community 41|Community 41]]
- [[_COMMUNITY_Community 42|Community 42]]
- [[_COMMUNITY_Community 43|Community 43]]
- [[_COMMUNITY_Community 45|Community 45]]

## God Nodes (most connected - your core abstractions)
1. `App` - 308 edges
2. `Client` - 69 edges
3. `Column` - 63 edges
4. `Open()` - 41 edges
5. `controlIcon()` - 38 edges
6. `QuoteIdentifier()` - 32 edges
7. `toolbarAction()` - 30 edges
8. `paletteOf()` - 25 edges
9. `sqlHoverAt()` - 20 edges
10. `sqlCompletions()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `TestBigQueryProjectNodesRemainIndependent()` --calls--> `paletteOf()`  [INFERRED]
  C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\bigquery_projects_test.go → internal\app\style.go
- `workspaceClient()` --calls--> `TestSwitchFromConsoleResultsToTableView()`  [INFERRED]
  C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\app\connection_workspace_test.go → internal\app\result_grid_test.go
- `TestAdobeSparkTypeAppearsWhenTableMetadataArrives()` --calls--> `paletteOf()`  [INFERRED]
  internal\app\inspector_columns_test.go → internal\app\style.go
- `formatCell()` --calls--> `TestConnectionValidationAndQuoting()`  [INFERRED]
  internal\database\bigquery.go → internal\database\connection_test.go
- `demo()` --calls--> `TestSQLiteTableProperties()`  [INFERRED]
  internal\database\database_test.go → C:\Users\ziska\Projects\go\likearthian\dbcraft\internal\database\table_properties_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.02
Nodes (23): App, catalogChoice(), catalogBulkChoice(), connectionWorkspace, cursorOpen(), newQueryTab(), schemaSearchLabel(), tableGroup() (+15 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (67): readPostgreSQLColumn(), readPostgreSQLTableProperties(), bigQueryResultFields(), cancelBigQueryOnError(), formatCell(), formatCellText(), bigQueryColumnDDL(), bigQueryColumns() (+59 more)

### Community 2 - "Community 2"
Cohesion: 0.03
Nodes (94): Run(), bigQueryCompletionRequest, completionContext, completionRelation, completionToken, postgresCursorQuery(), TestPostgreSQLCursorEligibility(), bigQueryCompletionItems() (+86 more)

### Community 3 - "Community 3"
Cohesion: 0.03
Nodes (72): TestPostgreSQLColumnEditMenuIntegration(), TestCatalogPickerTogglesSchemaVisibility(), TestConnectionTreeHasOneActiveRoot(), TestDeleteUnsavedConnectionMenuLeavesEmptyWorkspace(), TestDeletingConnectionClosesSession(), TestExplorerDoubleClickOpensTableView(), TestAddConnectionWhileAnotherQueryRuns(), TestMultipleConnectionWorkspaces() (+64 more)

### Community 4 - "Community 4"
Cohesion: 0.03
Nodes (49): editablePostgreSQLTable(), TestEditedColumnSelectionKeepsOwner(), TestNativeColumnEditorDraftAndPreview(), TestNativeTableEditorAndBackPreservesDraft(), catalogInspection, columnInspection, connectionField(), designerField() (+41 more)

### Community 5 - "Community 5"
Cohesion: 0.04
Nodes (59): TestBigQueryProjectDatasetTree(), catalogChoices(), TestCatalogPickerShowsDatasetsUnderExpandedProject(), erdNode, explorerTableRows(), largeExplorerSchema(), TestBigQueryScopedSearchIsolationAndFlatLimit(), TestExplorerLargeBranchScopedSearch() (+51 more)

### Community 6 - "Community 6"
Cohesion: 0.05
Nodes (42): exportPreviewWriter, exportCompressions(), exportFilenameStem(), matchesExportFilter(), projectExportRow(), resultExportPreview(), streamBigQueryParquet(), resultExportForm (+34 more)

### Community 7 - "Community 7"
Cohesion: 0.06
Nodes (23): TestBigQueryMultipleProjectCatalog(), catalogSource, ColumnReference, Definition, TestExplorerCatalogCache(), explorerFixture, cloneSchemaValue(), DefaultSchemaCacheDir() (+15 more)

### Community 8 - "Community 8"
Cohesion: 0.06
Nodes (27): TestTableDesignerLayoutAndDDL(), editDesignerFixture(), TestSharedEditDesignerConfirmsRemovals(), TestSharedEditDesignerTabsAndDraft(), TestReferenceExplorerTree(), TestReferenceWorkspace(), TestExportDialogUsesFilteredSnapshotAndFormatOptions(), TestResultStripOutputFirstAndPinControl() (+19 more)

### Community 9 - "Community 9"
Cohesion: 0.06
Nodes (22): escapeBigQuery(), schemaReference(), QuoteIdentifierFor(), Engine, exportRow(), exportStatement(), lineCommentAt(), TestExportStatementDelimitersAndComments() (+14 more)

### Community 10 - "Community 10"
Cohesion: 0.09
Nodes (21): TestOptionalBigQueryBillingCap(), addBigQueryProjectConfig(), mergeBigQueryCatalog(), removeBigQueryProjectConfig(), removeBigQueryProjectKeys(), TestAdditionalBigQueryProjectsPersistWithoutChangingCredentials(), TestBigQueryProjectNodesRemainIndependent(), TestRemoveBigQueryProjectPersistsAndCanBeReadded() (+13 more)

### Community 11 - "Community 11"
Cohesion: 0.13
Nodes (11): completionReserved(), inferCompletionScope(), inferenceName(), projectionAlias(), queryTokens(), tokenClose(), tokenNames(), tokenPath() (+3 more)

### Community 12 - "Community 12"
Cohesion: 0.11
Nodes (10): findGoogleCloudCLI(), loginGoogleCloudADC(), openGoogleCloudInstaller(), TestGoogleCloudADCLauncher(), addAdobeColumnTypes(), preserveAdobeColumnTypes(), TestAdobeColumnTypesKeepBasicMetadataOnPartialResult(), adcUserEmail() (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.16
Nodes (13): definitionTreeKey(), tableDefinitionItems(), tableDefinitionName(), tableObjectKind(), TestTableObjectsOpenInspector(), columnAnnotation(), definitionAnnotation(), firstSQLGroup() (+5 more)

### Community 14 - "Community 14"
Cohesion: 0.14
Nodes (13): paramOccurrence, extractParameters(), formatParamValue(), isNumberLiteral(), quoteSQLString(), substituteParameters(), TestExtractParameters(), TestFormatParamValue() (+5 more)

### Community 15 - "Community 15"
Cohesion: 0.16
Nodes (7): authRefreshContext(), bigQueryAuthOptions(), authTestFile(), TestBigQueryAuthSelection(), TestBigQueryServiceAccountProjectDetection(), ValidateBigQueryProject(), Config

### Community 16 - "Community 16"
Cohesion: 0.19
Nodes (5): resultSettingsPath(), typefaceOption(), writeResultSettings(), resultPreferences, resultSettings

### Community 17 - "Community 17"
Cohesion: 0.16
Nodes (6): TestClosedQueryAndCatalogConnectionsRecoverIndependently(), TestPostgreSQLReconnectsAfterIdleTermination(), TestSQLSessionClosedDistinguishesAdobeSQLFailures(), connectSQLPools(), reconnectConn, reconnectRows

### Community 18 - "Community 18"
Cohesion: 0.18
Nodes (7): LimitedWriter, PGToolArguments(), RunPostgreSQLTool(), hidePostgreSQLTool(), PGToolOptions, TestPostgreSQLToolArguments(), toolLog

### Community 19 - "Community 19"
Cohesion: 0.24
Nodes (2): passwordRetention(), connectionForm

### Community 20 - "Community 20"
Cohesion: 0.47
Nodes (9): assertCursorClosed(), cursorTestSession(), TestPostgreSQLCursorBatchesAndTypes(), TestPostgreSQLCursorBudgetsExpiryAndRerun(), TestPostgreSQLCursorCancellationAndSessionClose(), TestPostgreSQLCursorConnectionsRemainIndependent(), TestPostgreSQLCursorDoesNotDrainMillionRows(), TestPostgreSQLCursorPreservesEditorTransactionAndRejectsScripts() (+1 more)

### Community 21 - "Community 21"
Cohesion: 0.32
Nodes (2): cloneTableDefinition(), tableDesigner

### Community 22 - "Community 22"
Cohesion: 0.4
Nodes (3): datasetSearch, explorerSchemaSearch, explorerSearchDisclosure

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

### Community 30 - "Community 30"
Cohesion: 0.67
Nodes (1): Schema

### Community 31 - "Community 31"
Cohesion: 0.67
Nodes (2): ExplorerCatalog, ExplorerGroup

### Community 32 - "Community 32"
Cohesion: 1.0
Nodes (1): adcSetupResult

### Community 36 - "Community 36"
Cohesion: 1.0
Nodes (1): queryExecution

### Community 38 - "Community 38"
Cohesion: 1.0
Nodes (1): queryReconnect

### Community 41 - "Community 41"
Cohesion: 1.0
Nodes (1): resultRowInspection

### Community 42 - "Community 42"
Cohesion: 1.0
Nodes (1): tableMenuState

### Community 43 - "Community 43"
Cohesion: 1.0
Nodes (1): updateState

### Community 45 - "Community 45"
Cohesion: 1.0
Nodes (1): workspaceTab

## Knowledge Gaps
- **70 isolated node(s):** `adcSetupResult`, `catalogPicker`, `bigQueryCompletionRequest`, `completionContext`, `completionRelation` (+65 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 19`** (11 nodes): `.connectionDialogParent()`, `.connectionFormView()`, `.newSQLite()`, `.open()`, `.pickSQLite()`, `passwordRetention()`, `connectionForm`, `.applyEngineDefaults()`, `.applyPostgresPreset()`, `connection_login.go`, `connections.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 21`** (8 nodes): `.saveEditedTable()`, `cloneTableDefinition()`, `tableDesigner`, `.addColumn()`, `.originalColumn()`, `.resetEdit()`, `.statements()`, `edit_table_designer.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 25`** (4 nodes): `failure()`, `requestedRows()`, `response()`, `default.js`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 26`** (3 nodes): `sqlAlias`, `.preview()`, `editor_alias.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 27`** (3 nodes): `queryResultTab`, `.flattenedGridResult()`, `result_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 28`** (3 nodes): `resultNumberFormat`, `.format()`, `result_number_format.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 30`** (3 nodes): `Schema`, `.ID()`, `catalog.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 31`** (3 nodes): `ExplorerCatalog`, `ExplorerGroup`, `explorer_catalog.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 32`** (2 nodes): `adcSetupResult`, `bigquery_login.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 36`** (2 nodes): `queryExecution`, `query_execution.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (2 nodes): `queryReconnect`, `query_reconnect.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (2 nodes): `resultRowInspection`, `result_row_inspector.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 42`** (2 nodes): `tableMenuState`, `table_menu_ui.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 43`** (2 nodes): `updateState`, `updates.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 45`** (2 nodes): `workspaceTab`, `workspace_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `Community 0` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 10`, `Community 12`, `Community 13`, `Community 14`, `Community 16`, `Community 19`, `Community 21`?**
  _High betweenness centrality (0.520) - this node is a cross-community bridge._
- **Why does `Client` connect `Community 1` to `Community 9`, `Community 12`?**
  _High betweenness centrality (0.088) - this node is a cross-community bridge._
- **Why does `QuoteIdentifier()` connect `Community 1` to `Community 9`, `Community 3`, `Community 12`, `Community 5`?**
  _High betweenness centrality (0.086) - this node is a cross-community bridge._
- **Are the 62 inferred relationships involving `Column` (e.g. with `.columnEditorFields()` and `TestPostgreSQLColumnEditMenuIntegration()`) actually correct?**
  _`Column` has 62 INFERRED edges - model-reasoned connections that need verification._
- **Are the 39 inferred relationships involving `Open()` (e.g. with `.Open()` and `TestConnectionTreeHasOneActiveRoot()`) actually correct?**
  _`Open()` has 39 INFERRED edges - model-reasoned connections that need verification._
- **Are the 36 inferred relationships involving `controlIcon()` (e.g. with `.objectBreadcrumb()` and `.connectionRoots()`) actually correct?**
  _`controlIcon()` has 36 INFERRED edges - model-reasoned connections that need verification._
- **What connects `adcSetupResult`, `catalogPicker`, `bigQueryCompletionRequest` to the rest of the system?**
  _70 weakly-connected nodes found - possible documentation gaps or missing edges._