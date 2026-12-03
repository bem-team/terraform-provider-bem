// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package function

import (
	"context"

	"github.com/bem-team/bem-go-sdk"
	"github.com/bem-team/bem-go-sdk/packages/param"
	"github.com/bem-team/terraform-provider-bem/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type FunctionsFunctionsListDataSourceEnvelope struct {
	Functions customfield.NestedObjectList[FunctionsItemsDataSourceModel] `json:"functions,computed"`
}

type FunctionsDataSourceModel struct {
	DisplayName             types.String                                                `tfsdk:"display_name" query:"displayName,optional"`
	IncludeExtraSettings    types.Bool                                                  `tfsdk:"include_extra_settings" query:"includeExtraSettings,optional"`
	FunctionIDs             *[]types.String                                             `tfsdk:"function_ids" query:"functionIDs,optional"`
	FunctionNames           *[]types.String                                             `tfsdk:"function_names" query:"functionNames,optional"`
	Tags                    *[]types.String                                             `tfsdk:"tags" query:"tags,optional"`
	Types                   *[]types.String                                             `tfsdk:"types" query:"types,optional"`
	WorkflowIDVersionNums   *[]types.String                                             `tfsdk:"workflow_id_version_nums" query:"workflowIDVersionNums,optional"`
	WorkflowIDs             *[]types.String                                             `tfsdk:"workflow_ids" query:"workflowIDs,optional"`
	WorkflowNameVersionNums *[]types.String                                             `tfsdk:"workflow_name_version_nums" query:"workflowNameVersionNums,optional"`
	WorkflowNames           *[]types.String                                             `tfsdk:"workflow_names" query:"workflowNames,optional"`
	SortOrder               types.String                                                `tfsdk:"sort_order" query:"sortOrder,computed_optional"`
	MaxItems                types.Int64                                                 `tfsdk:"max_items"`
	Items                   customfield.NestedObjectList[FunctionsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *FunctionsDataSourceModel) toListParams(_ context.Context) (params bem.FunctionListParams, diags diag.Diagnostics) {
	mFunctionIDs := []string{}
	if m.FunctionIDs != nil {
		for _, item := range *m.FunctionIDs {
			mFunctionIDs = append(mFunctionIDs, item.ValueString())
		}
	}
	mFunctionNames := []string{}
	if m.FunctionNames != nil {
		for _, item := range *m.FunctionNames {
			mFunctionNames = append(mFunctionNames, item.ValueString())
		}
	}
	mTags := []string{}
	if m.Tags != nil {
		for _, item := range *m.Tags {
			mTags = append(mTags, item.ValueString())
		}
	}
	mTypes := []bem.FunctionType{}
	if m.Types != nil {
		for _, item := range *m.Types {
			mTypes = append(mTypes, bem.FunctionType(item.ValueString()))
		}
	}
	mWorkflowIDs := []string{}
	if m.WorkflowIDs != nil {
		for _, item := range *m.WorkflowIDs {
			mWorkflowIDs = append(mWorkflowIDs, item.ValueString())
		}
	}
	mWorkflowIDVersionNums := []string{}
	if m.WorkflowIDVersionNums != nil {
		for _, item := range *m.WorkflowIDVersionNums {
			mWorkflowIDVersionNums = append(mWorkflowIDVersionNums, item.ValueString())
		}
	}
	mWorkflowNames := []string{}
	if m.WorkflowNames != nil {
		for _, item := range *m.WorkflowNames {
			mWorkflowNames = append(mWorkflowNames, item.ValueString())
		}
	}
	mWorkflowNameVersionNums := []string{}
	if m.WorkflowNameVersionNums != nil {
		for _, item := range *m.WorkflowNameVersionNums {
			mWorkflowNameVersionNums = append(mWorkflowNameVersionNums, item.ValueString())
		}
	}

	params = bem.FunctionListParams{
		FunctionIDs:             mFunctionIDs,
		FunctionNames:           mFunctionNames,
		Tags:                    mTags,
		Types:                   mTypes,
		WorkflowIDs:             mWorkflowIDs,
		WorkflowIDVersionNums:   mWorkflowIDVersionNums,
		WorkflowNames:           mWorkflowNames,
		WorkflowNameVersionNums: mWorkflowNameVersionNums,
	}

	if !m.DisplayName.IsNull() {
		params.DisplayName = param.NewOpt(m.DisplayName.ValueString())
	}
	if !m.IncludeExtraSettings.IsNull() {
		params.IncludeExtraSettings = param.NewOpt(m.IncludeExtraSettings.ValueBool())
	}
	if !m.SortOrder.IsNull() {
		params.SortOrder = bem.FunctionListParamsSortOrder(m.SortOrder.ValueString())
	}

	return
}

type FunctionsItemsDataSourceModel struct {
	EmailAddress            types.String                                                              `tfsdk:"email_address" json:"emailAddress,computed"`
	FunctionID              types.String                                                              `tfsdk:"function_id" json:"functionID,computed"`
	FunctionName            types.String                                                              `tfsdk:"function_name" json:"functionName,computed"`
	OutputSchema            jsontypes.Normalized                                                      `tfsdk:"output_schema" json:"outputSchema,computed"`
	OutputSchemaName        types.String                                                              `tfsdk:"output_schema_name" json:"outputSchemaName,computed"`
	TabularChunkingEnabled  types.Bool                                                                `tfsdk:"tabular_chunking_enabled" json:"tabularChunkingEnabled,computed"`
	Type                    types.String                                                              `tfsdk:"type" json:"type,computed"`
	VersionNum              types.Int64                                                               `tfsdk:"version_num" json:"versionNum,computed"`
	Audit                   customfield.NestedObject[FunctionsAuditDataSourceModel]                   `tfsdk:"audit" json:"audit,computed"`
	DisplayName             types.String                                                              `tfsdk:"display_name" json:"displayName,computed"`
	Tags                    customfield.List[types.String]                                            `tfsdk:"tags" json:"tags,computed"`
	UsedInWorkflows         customfield.NestedObjectList[FunctionsUsedInWorkflowsDataSourceModel]     `tfsdk:"used_in_workflows" json:"usedInWorkflows,computed"`
	EnableBoundingBoxes     types.Bool                                                                `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed"`
	SuperExtract            types.Bool                                                                `tfsdk:"super_extract" json:"superExtract,computed"`
	Classifications         customfield.NestedObjectList[FunctionsClassificationsDataSourceModel]     `tfsdk:"classifications" json:"classifications,computed"`
	Description             types.String                                                              `tfsdk:"description" json:"description,computed"`
	NativeVisualInput       types.Bool                                                                `tfsdk:"native_visual_input" json:"nativeVisualInput,computed"`
	DestinationType         types.String                                                              `tfsdk:"destination_type" json:"destinationType,computed"`
	GoogleDriveFolderID     types.String                                                              `tfsdk:"google_drive_folder_id" json:"googleDriveFolderId,computed"`
	S3Bucket                types.String                                                              `tfsdk:"s3_bucket" json:"s3Bucket,computed"`
	S3Prefix                types.String                                                              `tfsdk:"s3_prefix" json:"s3Prefix,computed"`
	WebhookSigningEnabled   types.Bool                                                                `tfsdk:"webhook_signing_enabled" json:"webhookSigningEnabled,computed"`
	WebhookURL              types.String                                                              `tfsdk:"webhook_url" json:"webhookUrl,computed"`
	SplitType               types.String                                                              `tfsdk:"split_type" json:"splitType,computed"`
	PrintPageSplitConfig    customfield.NestedObject[FunctionsPrintPageSplitConfigDataSourceModel]    `tfsdk:"print_page_split_config" json:"printPageSplitConfig,computed"`
	SemanticPageSplitConfig customfield.NestedObject[FunctionsSemanticPageSplitConfigDataSourceModel] `tfsdk:"semantic_page_split_config" json:"semanticPageSplitConfig,computed"`
	JoinType                types.String                                                              `tfsdk:"join_type" json:"joinType,computed"`
	ShapingSchema           types.String                                                              `tfsdk:"shaping_schema" json:"shapingSchema,computed"`
	Config                  customfield.NestedObject[FunctionsConfigDataSourceModel]                  `tfsdk:"config" json:"config,computed"`
	ExtraConfig             customfield.NestedObject[FunctionsExtraConfigDataSourceModel]             `tfsdk:"extra_config" json:"extraConfig,computed"`
	ParseConfig             customfield.NestedObject[FunctionsParseConfigDataSourceModel]             `tfsdk:"parse_config" json:"parseConfig,computed"`
	RenderConfig            customfield.NestedObject[FunctionsRenderConfigDataSourceModel]            `tfsdk:"render_config" json:"renderConfig,computed"`
	WriteMemoryConfig       customfield.NestedObject[FunctionsWriteMemoryConfigDataSourceModel]       `tfsdk:"write_memory_config" json:"writeMemoryConfig,computed"`
}

type FunctionsAuditDataSourceModel struct {
	FunctionCreatedBy     customfield.NestedObject[FunctionsAuditFunctionCreatedByDataSourceModel]     `tfsdk:"function_created_by" json:"functionCreatedBy,computed"`
	FunctionLastUpdatedBy customfield.NestedObject[FunctionsAuditFunctionLastUpdatedByDataSourceModel] `tfsdk:"function_last_updated_by" json:"functionLastUpdatedBy,computed"`
	VersionCreatedBy      customfield.NestedObject[FunctionsAuditVersionCreatedByDataSourceModel]      `tfsdk:"version_created_by" json:"versionCreatedBy,computed"`
}

type FunctionsAuditFunctionCreatedByDataSourceModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionsAuditFunctionLastUpdatedByDataSourceModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionsAuditVersionCreatedByDataSourceModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionsUsedInWorkflowsDataSourceModel struct {
	CurrentVersionNum         types.Int64                   `tfsdk:"current_version_num" json:"currentVersionNum,computed"`
	UsedInWorkflowVersionNums customfield.List[types.Int64] `tfsdk:"used_in_workflow_version_nums" json:"usedInWorkflowVersionNums,computed"`
	WorkflowID                types.String                  `tfsdk:"workflow_id" json:"workflowID,computed"`
	WorkflowName              types.String                  `tfsdk:"workflow_name" json:"workflowName,computed"`
}

type FunctionsClassificationsDataSourceModel struct {
	Name            types.String                                                            `tfsdk:"name" json:"name,computed"`
	Description     types.String                                                            `tfsdk:"description" json:"description,computed"`
	FunctionID      types.String                                                            `tfsdk:"function_id" json:"functionID,computed"`
	FunctionName    types.String                                                            `tfsdk:"function_name" json:"functionName,computed"`
	IsErrorFallback types.Bool                                                              `tfsdk:"is_error_fallback" json:"isErrorFallback,computed"`
	Origin          customfield.NestedObject[FunctionsClassificationsOriginDataSourceModel] `tfsdk:"origin" json:"origin,computed"`
	Regex           customfield.NestedObject[FunctionsClassificationsRegexDataSourceModel]  `tfsdk:"regex" json:"regex,computed"`
}

type FunctionsClassificationsOriginDataSourceModel struct {
	Email customfield.NestedObject[FunctionsClassificationsOriginEmailDataSourceModel] `tfsdk:"email" json:"email,computed"`
}

type FunctionsClassificationsOriginEmailDataSourceModel struct {
	Patterns customfield.List[types.String] `tfsdk:"patterns" json:"patterns,computed"`
}

type FunctionsClassificationsRegexDataSourceModel struct {
	Patterns customfield.List[types.String] `tfsdk:"patterns" json:"patterns,computed"`
}

type FunctionsPrintPageSplitConfigDataSourceModel struct {
	NextFunctionID types.String `tfsdk:"next_function_id" json:"nextFunctionID,computed"`
}

type FunctionsSemanticPageSplitConfigDataSourceModel struct {
	ItemClasses customfield.NestedObjectList[FunctionsSemanticPageSplitConfigItemClassesDataSourceModel] `tfsdk:"item_classes" json:"itemClasses,computed"`
}

type FunctionsSemanticPageSplitConfigItemClassesDataSourceModel struct {
	Name             types.String `tfsdk:"name" json:"name,computed"`
	Description      types.String `tfsdk:"description" json:"description,computed"`
	NextFunctionID   types.String `tfsdk:"next_function_id" json:"nextFunctionID,computed"`
	NextFunctionName types.String `tfsdk:"next_function_name" json:"nextFunctionName,computed"`
}

type FunctionsConfigDataSourceModel struct {
	Steps     customfield.NestedObjectList[FunctionsConfigStepsDataSourceModel]     `tfsdk:"steps" json:"steps,computed"`
	Endpoints customfield.NestedObjectList[FunctionsConfigEndpointsDataSourceModel] `tfsdk:"endpoints" json:"endpoints,computed"`
}

type FunctionsConfigStepsDataSourceModel struct {
	SourceField           types.String  `tfsdk:"source_field" json:"sourceField,computed"`
	TargetField           types.String  `tfsdk:"target_field" json:"targetField,computed"`
	CollectionName        types.String  `tfsdk:"collection_name" json:"collectionName,computed"`
	EndpointName          types.String  `tfsdk:"endpoint_name" json:"endpointName,computed"`
	IncludeScore          types.Bool    `tfsdk:"include_score" json:"includeScore,computed"`
	IncludeSubcollections types.Bool    `tfsdk:"include_subcollections" json:"includeSubcollections,computed"`
	ScoreThreshold        types.Float64 `tfsdk:"score_threshold" json:"scoreThreshold,computed"`
	SearchMode            types.String  `tfsdk:"search_mode" json:"searchMode,computed"`
	Source                types.String  `tfsdk:"source" json:"source,computed"`
	TopK                  types.Int64   `tfsdk:"top_k" json:"topK,computed"`
}

type FunctionsConfigEndpointsDataSourceModel struct {
	Method            types.String         `tfsdk:"method" json:"method,computed"`
	Name              types.String         `tfsdk:"name" json:"name,computed"`
	URL               types.String         `tfsdk:"url" json:"url,computed"`
	BodyTemplate      types.String         `tfsdk:"body_template" json:"bodyTemplate,computed"`
	Headers           jsontypes.Normalized `tfsdk:"headers" json:"headers,computed"`
	MatchInstructions types.String         `tfsdk:"match_instructions" json:"matchInstructions,computed"`
	MatchTopK         types.Int64          `tfsdk:"match_top_k" json:"matchTopK,computed"`
	MaxCandidates     types.Int64          `tfsdk:"max_candidates" json:"maxCandidates,computed"`
	MaxPages          types.Int64          `tfsdk:"max_pages" json:"maxPages,computed"`
	NextPageParam     types.String         `tfsdk:"next_page_param" json:"nextPageParam,computed"`
	NextPagePath      types.String         `tfsdk:"next_page_path" json:"nextPagePath,computed"`
	QueryParam        types.String         `tfsdk:"query_param" json:"queryParam,computed"`
	ResponsePath      types.String         `tfsdk:"response_path" json:"responsePath,computed"`
}

type FunctionsExtraConfigDataSourceModel struct {
	EnableBoundingBoxes types.Bool `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed"`
}

type FunctionsParseConfigDataSourceModel struct {
	DefaultBucket       types.String         `tfsdk:"default_bucket" json:"defaultBucket,computed"`
	ExtractEntities     types.Bool           `tfsdk:"extract_entities" json:"extractEntities,computed"`
	LinkAcrossDocuments types.Bool           `tfsdk:"link_across_documents" json:"linkAcrossDocuments,computed"`
	Schema              jsontypes.Normalized `tfsdk:"schema" json:"schema,computed"`
}

type FunctionsRenderConfigDataSourceModel struct {
	Template customfield.NestedObject[FunctionsRenderConfigTemplateDataSourceModel] `tfsdk:"template" json:"template,computed"`
}

type FunctionsRenderConfigTemplateDataSourceModel struct {
	DownloadURL   types.String                                                                       `tfsdk:"download_url" json:"downloadURL,computed"`
	ListKinds     customfield.List[types.String]                                                     `tfsdk:"list_kinds" json:"listKinds,computed"`
	Name          types.String                                                                       `tfsdk:"name" json:"name,computed"`
	Placeholders  customfield.NestedObject[FunctionsRenderConfigTemplatePlaceholdersDataSourceModel] `tfsdk:"placeholders" json:"placeholders,computed"`
	StyleIDs      customfield.List[types.String]                                                     `tfsdk:"style_ids" json:"styleIds,computed"`
	TableStyleIDs customfield.List[types.String]                                                     `tfsdk:"table_style_ids" json:"tableStyleIds,computed"`
}

type FunctionsRenderConfigTemplatePlaceholdersDataSourceModel struct {
	BlockKeys  customfield.List[types.String] `tfsdk:"block_keys" json:"blockKeys,computed"`
	StringKeys customfield.List[types.String] `tfsdk:"string_keys" json:"stringKeys,computed"`
}

type FunctionsWriteMemoryConfigDataSourceModel struct {
	KindName       types.String `tfsdk:"kind_name" json:"kindName,computed"`
	KindVersionNum types.Int64  `tfsdk:"kind_version_num" json:"kindVersionNum,computed"`
}
