# Graph Report - dibiex  (2026-12-11)

## Corpus Check
- 187 files · ~914,340 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1300 nodes · 2643 edges · 33 communities detected
- Extraction: 69% EXTRACTED · 31% INFERRED · 0% AMBIGUOUS · INFERRED: 819 edges (avg confidence: 0.8)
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
- [[_COMMUNITY_Community 22|Community 22]]
- [[_COMMUNITY_Community 23|Community 23]]
- [[_COMMUNITY_Community 24|Community 24]]
- [[_COMMUNITY_Community 27|Community 27]]
- [[_COMMUNITY_Community 28|Community 28]]
- [[_COMMUNITY_Community 29|Community 29]]
- [[_COMMUNITY_Community 32|Community 32]]
- [[_COMMUNITY_Community 34|Community 34]]
- [[_COMMUNITY_Community 37|Community 37]]
- [[_COMMUNITY_Community 38|Community 38]]
- [[_COMMUNITY_Community 39|Community 39]]
- [[_COMMUNITY_Community 41|Community 41]]

## God Nodes (most connected - your core abstractions)
1. `App` - 296 edges
2. `Client` - 64 edges
3. `Column` - 63 edges
4. `Open()` - 41 edges
5. `controlIcon()` - 38 edges
6. `QuoteIdentifier()` - 32 edges
7. `toolbarAction()` - 30 edges
8. `paletteOf()` - 24 edges
9. `Introspector` - 16 edges
10. `sqlCompletions()` - 15 edges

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
Nodes (53): editablePostgreSQLTable(), App, Run(), catalogChoice(), catalogBulkChoice(), catalogInspection, designerField(), designerInput() (+45 more)

### Community 1 - "Community 1"
Cohesion: 0.02
Nodes (83): readPostgreSQLColumn(), readPostgreSQLTableProperties(), bigQueryResultFields(), cancelBigQueryOnError(), formatCell(), formatCellText(), bigQueryColumnDDL(), bigQueryColumns() (+75 more)

### Community 2 - "Community 2"
Cohesion: 0.04
Nodes (65): TestPostgreSQLColumnEditMenuIntegration(), TestCatalogPickerTogglesSchemaVisibility(), TestConnectionTreeHasOneActiveRoot(), TestDeleteUnsavedConnectionMenuLeavesEmptyWorkspace(), TestDeletingConnectionClosesSession(), TestExplorerDoubleClickOpensTableView(), TestAddConnectionWhileAnotherQueryRuns(), TestMultipleConnectionWorkspaces() (+57 more)

### Community 3 - "Community 3"
Cohesion: 0.04
Nodes (62): completionContext, completionRelation, completionToken, completionIdentifier(), completionMissingSchema(), completionRelations(), completionTokens(), completionWords() (+54 more)

### Community 4 - "Community 4"
Cohesion: 0.05
Nodes (28): TestBigQueryMultipleProjectCatalog(), catalogSource, ColumnReference, Definition, TestExplorerCatalogCache(), explorerFixture, cloneSchemaValue(), DefaultSchemaCacheDir() (+20 more)

### Community 5 - "Community 5"
Cohesion: 0.06
Nodes (18): cursorOpen(), postgresCursorQuery(), TestPostgreSQLCursorEligibility(), cursorResultRow, cursorQueryError(), PostgreSQLCursor, TestClosedQueryAndCatalogConnectionsRecoverIndependently(), TestPostgreSQLReconnectsAfterIdleTermination() (+10 more)

### Community 6 - "Community 6"
Cohesion: 0.06
Nodes (29): exportPreviewWriter, exportCompressions(), exportFilenameStem(), resultExportPreview(), resultExportForm, TestBigQueryFullExportPagesBillingAndCancellation(), brokenWriter, contextWriter (+21 more)

### Community 7 - "Community 7"
Cohesion: 0.05
Nodes (25): escapeBigQuery(), schemaReference(), authRefreshContext(), bigQueryAuthOptions(), authTestFile(), TestBigQueryAuthSelection(), TestBigQueryServiceAccountProjectDetection(), ValidateBigQueryProject() (+17 more)

### Community 8 - "Community 8"
Cohesion: 0.06
Nodes (34): flattenedField, flattenedResult, flattenedValue, adobeIdentityMapTree(), formattedCellJSON(), formattedPropertyJSON(), jsonCellTree(), nameResultRecord() (+26 more)

### Community 9 - "Community 9"
Cohesion: 0.05
Nodes (23): TestEditedColumnSelectionKeepsOwner(), TestNativeColumnEditorDraftAndPreview(), TestNativeTableEditorAndBackPreservesDraft(), columnInspection, TestTableDesignerLayoutAndDDL(), editDesignerFixture(), TestSharedEditDesignerConfirmsRemovals(), TestSharedEditDesignerTabsAndDraft() (+15 more)

### Community 10 - "Community 10"
Cohesion: 0.07
Nodes (21): TestOptionalBigQueryBillingCap(), addBigQueryProjectConfig(), mergeBigQueryCatalog(), removeBigQueryProjectConfig(), removeBigQueryProjectKeys(), TestAdditionalBigQueryProjectsPersistWithoutChangingCredentials(), TestBigQueryProjectNodesRemainIndependent(), TestRemoveBigQueryProjectPersistsAndCanBeReadded() (+13 more)

### Community 11 - "Community 11"
Cohesion: 0.1
Nodes (21): TestBigQueryProjectDatasetTree(), erdNode, TestReferenceExplorerTree(), explorerTableRows(), largeExplorerSchema(), TestBigQueryScopedSearchIsolationAndFlatLimit(), TestExplorerLargeBranchScopedSearch(), TestExplorerObjectLimitBoundary() (+13 more)

### Community 12 - "Community 12"
Cohesion: 0.17
Nodes (10): completionReserved(), inferCompletionScope(), inferenceName(), queryTokens(), tokenClose(), tokenNames(), tokenPath(), inferredScope (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.12
Nodes (15): definitionTreeKey(), tableDefinitionItems(), tableDefinitionName(), tableObjectKind(), TestTableObjectsOpenInspector(), columnAnnotation(), definitionAnnotation(), firstSQLGroup() (+7 more)

### Community 14 - "Community 14"
Cohesion: 0.1
Nodes (11): findGoogleCloudCLI(), loginGoogleCloudADC(), openGoogleCloudInstaller(), TestGoogleCloudADCLauncher(), addAdobeColumnTypes(), preserveAdobeColumnTypes(), TestAdobeColumnTypesKeepBasicMetadataOnPartialResult(), adcUserEmail() (+3 more)

### Community 15 - "Community 15"
Cohesion: 0.12
Nodes (10): newQueryTab(), queryRecoveryPath(), readQueryRecovery(), replaceQueryFile(), TestOpenedSQLFileOnlyChangesOnExplicitSave(), TestQueryRecoveryRestoresDraftsInWorkspaceOrder(), TestUnsavedQueryClosePrompt(), writeQueryRecovery() (+2 more)

### Community 16 - "Community 16"
Cohesion: 0.15
Nodes (6): connectionWorkspace, resultSettingsPath(), typefaceOption(), writeResultSettings(), resultPreferences, resultSettings

### Community 17 - "Community 17"
Cohesion: 0.14
Nodes (13): paramOccurrence, extractParameters(), formatParamValue(), isNumberLiteral(), quoteSQLString(), substituteParameters(), TestExtractParameters(), TestFormatParamValue() (+5 more)

### Community 18 - "Community 18"
Cohesion: 0.16
Nodes (3): passwordRetention(), connectionForm, connectionField()

### Community 19 - "Community 19"
Cohesion: 0.47
Nodes (9): assertCursorClosed(), cursorTestSession(), TestPostgreSQLCursorBatchesAndTypes(), TestPostgreSQLCursorBudgetsExpiryAndRerun(), TestPostgreSQLCursorCancellationAndSessionClose(), TestPostgreSQLCursorConnectionsRemainIndependent(), TestPostgreSQLCursorDoesNotDrainMillionRows(), TestPostgreSQLCursorPreservesEditorTransactionAndRejectsScripts() (+1 more)

### Community 20 - "Community 20"
Cohesion: 0.32
Nodes (2): cloneTableDefinition(), tableDesigner

### Community 22 - "Community 22"
Cohesion: 0.67
Nodes (2): failure(), response()

### Community 23 - "Community 23"
Cohesion: 0.67
Nodes (1): queryResultTab

### Community 24 - "Community 24"
Cohesion: 0.67
Nodes (1): resultNumberFormat

### Community 27 - "Community 27"
Cohesion: 0.67
Nodes (1): Schema

### Community 28 - "Community 28"
Cohesion: 0.67
Nodes (2): ExplorerCatalog, ExplorerGroup

### Community 29 - "Community 29"
Cohesion: 1.0
Nodes (1): adcSetupResult

### Community 32 - "Community 32"
Cohesion: 1.0
Nodes (1): queryExecution

### Community 34 - "Community 34"
Cohesion: 1.0
Nodes (1): queryReconnect

### Community 37 - "Community 37"
Cohesion: 1.0
Nodes (1): resultRowInspection

### Community 38 - "Community 38"
Cohesion: 1.0
Nodes (1): tableMenuState

### Community 39 - "Community 39"
Cohesion: 1.0
Nodes (1): updateState

### Community 41 - "Community 41"
Cohesion: 1.0
Nodes (1): workspaceTab

## Knowledge Gaps
- **67 isolated node(s):** `adcSetupResult`, `catalogPicker`, `completionContext`, `completionRelation`, `sqlHoverSpanKind` (+62 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 20`** (8 nodes): `.saveEditedTable()`, `cloneTableDefinition()`, `tableDesigner`, `.addColumn()`, `.originalColumn()`, `.resetEdit()`, `.statements()`, `edit_table_designer.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 22`** (4 nodes): `failure()`, `requestedRows()`, `response()`, `default.js`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 23`** (3 nodes): `queryResultTab`, `.flattenedGridResult()`, `result_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 24`** (3 nodes): `resultNumberFormat`, `.format()`, `result_number_format.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 27`** (3 nodes): `catalog.go`, `Schema`, `.ID()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 28`** (3 nodes): `ExplorerCatalog`, `ExplorerGroup`, `explorer_catalog.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 29`** (2 nodes): `adcSetupResult`, `bigquery_login.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 32`** (2 nodes): `queryExecution`, `query_execution.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 34`** (2 nodes): `queryReconnect`, `query_reconnect.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 37`** (2 nodes): `resultRowInspection`, `result_row_inspector.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 38`** (2 nodes): `tableMenuState`, `table_menu_ui.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 39`** (2 nodes): `updateState`, `updates.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 41`** (2 nodes): `workspaceTab`, `workspace_tabs.go`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `Community 0` to `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 13`, `Community 14`, `Community 15`, `Community 16`, `Community 17`, `Community 18`, `Community 20`?**
  _High betweenness centrality (0.552) - this node is a cross-community bridge._
- **Why does `QuoteIdentifier()` connect `Community 1` to `Community 2`, `Community 11`, `Community 14`, `Community 7`?**
  _High betweenness centrality (0.097) - this node is a cross-community bridge._
- **Why does `Client` connect `Community 1` to `Community 5`, `Community 14`, `Community 7`?**
  _High betweenness centrality (0.080) - this node is a cross-community bridge._
- **Are the 62 inferred relationships involving `Column` (e.g. with `.columnEditorFields()` and `TestPostgreSQLColumnEditMenuIntegration()`) actually correct?**
  _`Column` has 62 INFERRED edges - model-reasoned connections that need verification._
- **Are the 39 inferred relationships involving `Open()` (e.g. with `.Open()` and `TestConnectionTreeHasOneActiveRoot()`) actually correct?**
  _`Open()` has 39 INFERRED edges - model-reasoned connections that need verification._
- **Are the 36 inferred relationships involving `controlIcon()` (e.g. with `.objectBreadcrumb()` and `.connectionRoots()`) actually correct?**
  _`controlIcon()` has 36 INFERRED edges - model-reasoned connections that need verification._
- **What connects `adcSetupResult`, `catalogPicker`, `completionContext` to the rest of the system?**
  _67 weakly-connected nodes found - possible documentation gaps or missing edges._