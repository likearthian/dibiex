# Graph Report - dibiex  (2026-11-28)

## Corpus Check
- 175 files · ~903,869 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1207 nodes · 2386 edges · 35 communities detected
- Extraction: 70% EXTRACTED · 30% INFERRED · 0% AMBIGUOUS · INFERRED: 704 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 26|Community 26]]
- [[_COMMUNITY_Community 27|Community 27]]
- [[_COMMUNITY_Community 29|Community 29]]
- [[_COMMUNITY_Community 30|Community 30]]
- [[_COMMUNITY_Community 33|Community 33]]
- [[_COMMUNITY_Community 34|Community 34]]
- [[_COMMUNITY_Community 35|Community 35]]
- [[_COMMUNITY_Community 38|Community 38]]
- [[_COMMUNITY_Community 40|Community 40]]
- [[_COMMUNITY_Community 44|Community 44]]
- [[_COMMUNITY_Community 46|Community 46]]
- [[_COMMUNITY_Community 47|Community 47]]

## God Nodes (most connected - your core abstractions)
1. `App` - 280 edges
2. `Client` - 62 edges
3. `Column` - 62 edges
4. `Open()` - 40 edges
5. `controlIcon()` - 38 edges
6. `QuoteIdentifier()` - 32 edges
7. `toolbarAction()` - 30 edges
8. `paletteOf()` - 21 edges
9. `Introspector` - 16 edges
10. `Connect()` - 14 edges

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
Nodes (19): App, columnInspection, passwordRetention(), connectionForm, cursorOpen(), newQueryTab(), tableGroup(), columnTreeKey() (+11 more)

### Community 1 - "Community 1"
Cohesion: 0.03
Nodes (61): readPostgreSQLColumn(), readPostgreSQLTableProperties(), bigQueryResultFields(), cancelBigQueryOnError(), formatCell(), formatCellText(), bigQueryColumnDDL(), bigQueryColumns() (+53 more)

### Community 2 - "Community 2"
Cohesion: 0.04
Nodes (45): editablePostgreSQLTable(), catalogInspection, connectionField(), designerField(), designerInput(), columnTypeField(), databaseIcon(), schemaSearchLabel() (+37 more)

### Community 3 - "Community 3"
Cohesion: 0.03
Nodes (57): TestCatalogPickerTogglesSchemaVisibility(), TestConnectionTreeHasOneActiveRoot(), TestDeleteUnsavedConnectionMenuLeavesEmptyWorkspace(), TestDeletingConnectionClosesSession(), TestExplorerDoubleClickOpensTableView(), TestAddConnectionWhileAnotherQueryRuns(), TestMultipleConnectionWorkspaces(), workspaceClient() (+49 more)

### Community 4 - "Community 4"
Cohesion: 0.05
Nodes (46): Run(), completionContext, completionRelation, completionToken, postgresCursorQuery(), TestPostgreSQLCursorEligibility(), completionIdentifier(), completionMissingSchema() (+38 more)

### Community 5 - "Community 5"
Cohesion: 0.06
Nodes (26): TestBigQueryMultipleProjectCatalog(), simulationMetadataJobs(), TestBigQuerySimulation(), catalogSource, ColumnReference, Definition, TestExplorerCatalogCache(), explorerFixture (+18 more)

### Community 6 - "Community 6"
Cohesion: 0.06
Nodes (29): exportPreviewWriter, exportCompressions(), exportFilenameStem(), resultExportPreview(), resultExportForm, TestBigQueryFullExportPagesBillingAndCancellation(), brokenWriter, contextWriter (+21 more)

### Community 7 - "Community 7"
Cohesion: 0.07
Nodes (27): TestBigQueryProjectDatasetTree(), catalogChoice(), catalogChoices(), hiddenCatalogChoices(), catalogBulkChoice(), catalogPicker, TestCatalogPickerShowsDatasetsUnderExpandedProject(), erdNode (+19 more)

### Community 8 - "Community 8"
Cohesion: 0.07
Nodes (22): escapeBigQuery(), schemaReference(), QuoteIdentifierFor(), Engine, exportRow(), exportStatement(), lineCommentAt(), TestExportStatementDelimitersAndComments() (+14 more)

### Community 9 - "Community 9"
Cohesion: 0.09
Nodes (22): flattenedField, flattenedResult, flattenedValue, adobeIdentityMapTree(), expandableValueTree(), formattedCellJSON(), formattedPropertyJSON(), jsonCellTree() (+14 more)

### Community 10 - "Community 10"
Cohesion: 0.12
Nodes (18): addBigQueryProjectConfig(), mergeBigQueryCatalog(), removeBigQueryProjectConfig(), removeBigQueryProjectKeys(), TestAdditionalBigQueryProjectsPersistWithoutChangingCredentials(), TestBigQueryProjectNodesRemainIndependent(), TestRemoveBigQueryProjectPersistsAndCanBeReadded(), TestRemoveBigQueryProjectPrunesOnlyItsTreeState() (+10 more)

### Community 11 - "Community 11"
Cohesion: 0.1
Nodes (17): TestAdobeSparkTypeAppearsWhenTableMetadataArrives(), TestColumnSelectionAndBreadcrumb(), definitionTreeKey(), tableDefinitionItems(), tableDefinitionName(), tableObjectKind(), TestTableObjectsOpenInspector(), columnAnnotation() (+9 more)

### Community 12 - "Community 12"
Cohesion: 0.09
Nodes (13): TestEditedColumnSelectionKeepsOwner(), TestNativeTableEditorAndBackPreservesDraft(), TestPostgreSQLColumnEditMenuIntegration(), findGoogleCloudCLI(), loginGoogleCloudADC(), openGoogleCloudInstaller(), TestGoogleCloudADCLauncher(), addAdobeColumnTypes() (+5 more)

### Community 13 - "Community 13"
Cohesion: 0.17
Nodes (10): completionReserved(), inferCompletionScope(), inferenceName(), queryTokens(), tokenClose(), tokenNames(), tokenPath(), inferredScope (+2 more)

### Community 14 - "Community 14"
Cohesion: 0.13
Nodes (7): cursorQueryError(), PostgreSQLCursor, TestClosedQueryAndCatalogConnectionsRecoverIndependently(), TestPostgreSQLReconnectsAfterIdleTermination(), connectSQLPools(), reconnectConn, reconnectRows

### Community 15 - "Community 15"
Cohesion: 0.16
Nodes (8): authRefreshContext(), bigQueryAuthOptions(), readAuthFile(), authTestFile(), TestBigQueryAuthSelection(), TestBigQueryServiceAccountProjectDetection(), ValidateBigQueryProject(), Config

### Community 16 - "Community 16"
Cohesion: 0.15
Nodes (12): paramOccurrence, extractParameters(), formatParamValue(), isNumberLiteral(), quoteSQLString(), substituteParameters(), TestExtractParameters(), TestFormatParamValue() (+4 more)

### Community 17 - "Community 17"
Cohesion: 0.15
Nodes (5): connectionWorkspace, resultSettingsPath(), writeResultSettings(), resultPreferences, resultSettings

### Community 18 - "Community 18"
Cohesion: 0.15
Nodes (11): TestCatalogPreservesKindsAndEmptySchemas(), TestConnectionValidationAndQuoting(), demo(), TestDemoQueryAndWrites(), TestErrorsAndCancellation(), TestQuotedIdentifier(), TestResultLimitsAndConnectionReuse(), TestSQLiteMetadataAndAffectedRows() (+3 more)

### Community 19 - "Community 19"
Cohesion: 0.21
Nodes (10): resultColumnIcon(), resultDelimited(), resultRowOrder(), resultSelectedBlock(), resultVisibleOrder(), TestResultCellBlockUsesVisibleColumnOrder(), TestResultFilteringSortingAndCopy(), TestResultPanelControlsAndRetainedState() (+2 more)

### Community 20 - "Community 20"
Cohesion: 0.18
Nodes (7): LimitedWriter, PGToolArguments(), RunPostgreSQLTool(), hidePostgreSQLTool(), PGToolOptions, TestPostgreSQLToolArguments(), toolLog

### Community 21 - "Community 21"
Cohesion: 0.47
Nodes (9): assertCursorClosed(), cursorTestSession(), TestPostgreSQLCursorBatchesAndTypes(), TestPostgreSQLCursorBudgetsExpiryAndRerun(), TestPostgreSQLCursorCancellationAndSessionClose(), TestPostgreSQLCursorConnectionsRemainIndependent(), TestPostgreSQLCursorDoesNotDrainMillionRows(), TestPostgreSQLCursorPreservesEditorTransactionAndRejectsScripts() (+1 more)

### Community 22 - "Community 22"
Cohesion: 0.32
Nodes (2): cloneTableDefinition(), tableDesigner

### Community 26 - "Community 26"
Cohesion: 0.83
Nodes (3): editDesignerFixture(), TestSharedEditDesignerConfirmsRemovals(), TestSharedEditDesignerTabsAndDraft()

### Community 27 - "Community 27"
Cohesion: 0.67
Nodes (2): failure(), response()

### Community 29 - "Community 29"
Cohesion: 0.67
Nodes (1): queryResultTab

### Community 30 - "Community 30"
Cohesion: 0.67
Nodes (1): resultNumberFormat

### Community 33 - "Community 33"
Cohesion: 0.67
Nodes (1): Schema

### Community 34 - "Community 34"
Cohesion: 0.67
Nodes (2): ExplorerCatalog, ExplorerGroup

### Community 35 - "Community 35"
Cohesion: 1.0
Nodes (1): adcSetupResult

### Community 38 - "Community 38"
Cohesion: 1.0
Nodes (1): queryExecution

### Community 40 - "Community 40"
Cohesion: 1.0
Nodes (1): queryReconnect

### Community 44 - "Community 44"
Cohesion: 1.0
Nodes (1): resultRowInspection

### Community 46 - "Community 46"
Cohesion: 1.0
Nodes (1): tableMenuState

### Community 47 - "Community 47"
Cohesion: 1.0
Nodes (1): workspaceTab

## Knowledge Gaps
- **58 isolated node(s):** `adcSetupResult`, `catalogPicker`, `completionContext`, `completionRelation`, `sqlSignatureHelp` (+53 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 22`** (8 nodes): `.saveEditedTable()`, `cloneTableDefinition()`, `tableDesigner`, `.addColumn()`, `.originalColumn()`, `.resetEdit()`, `.statements()`, `edit_table_designer.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 27`** (4 nodes): `failure()`, `requestedRows()`, `response()`, `default.js`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 29`** (3 nodes): `queryResultTab`, `.flattenedGridResult()`, `result_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 30`** (3 nodes): `resultNumberFormat`, `.format()`, `result_number_format.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 33`** (3 nodes): `catalog.go`, `Schema`, `.ID()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (3 nodes): `ExplorerCatalog`, `ExplorerGroup`, `explorer_catalog.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 35`** (2 nodes): `adcSetupResult`, `bigquery_login.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (2 nodes): `queryExecution`, `query_execution.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 40`** (2 nodes): `queryReconnect`, `query_reconnect.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 44`** (2 nodes): `resultRowInspection`, `result_row_inspector.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 46`** (2 nodes): `tableMenuState`, `table_menu_ui.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 47`** (2 nodes): `workspaceTab`, `workspace_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `Community 0` to `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 14`, `Community 16`, `Community 17`, `Community 19`, `Community 22`?**
  _High betweenness centrality (0.548) - this node is a cross-community bridge._
- **Why does `QuoteIdentifier()` connect `Community 1` to `Community 3`, `Community 7`, `Community 8`, `Community 12`, `Community 18`?**
  _High betweenness centrality (0.103) - this node is a cross-community bridge._
- **Why does `Client` connect `Community 1` to `Community 8`, `Community 12`, `Community 14`?**
  _High betweenness centrality (0.085) - this node is a cross-community bridge._
- **Are the 61 inferred relationships involving `Column` (e.g. with `.columnEditorFields()` and `TestPostgreSQLColumnEditMenuIntegration()`) actually correct?**
  _`Column` has 61 INFERRED edges - model-reasoned connections that need verification._
- **Are the 38 inferred relationships involving `Open()` (e.g. with `.Open()` and `TestConnectionTreeHasOneActiveRoot()`) actually correct?**
  _`Open()` has 38 INFERRED edges - model-reasoned connections that need verification._
- **Are the 36 inferred relationships involving `controlIcon()` (e.g. with `.objectBreadcrumb()` and `.connectionRoots()`) actually correct?**
  _`controlIcon()` has 36 INFERRED edges - model-reasoned connections that need verification._
- **What connects `adcSetupResult`, `catalogPicker`, `completionContext` to the rest of the system?**
  _58 weakly-connected nodes found - possible documentation gaps or missing edges._