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

type FunctionDataSourceModel struct {
	ID                   types.String                                              `tfsdk:"id" path:"functionName,computed"`
	FunctionName         types.String                                              `tfsdk:"function_name" path:"functionName,optional"`
	IncludeExtraSettings types.Bool                                                `tfsdk:"include_extra_settings" query:"includeExtraSettings,optional"`
	Function             customfield.NestedObject[FunctionFunctionDataSourceModel] `tfsdk:"function" json:"function,computed"`
	FindOneBy            *FunctionFindOneByDataSourceModel                         `tfsdk:"find_one_by"`
}

func (m *FunctionDataSourceModel) toReadParams(_ context.Context) (params bem.FunctionGetParams, diags diag.Diagnostics) {
	params = bem.FunctionGetParams{}

	if !m.IncludeExtraSettings.IsNull() {
		params.IncludeExtraSettings = param.NewOpt(m.IncludeExtraSettings.ValueBool())
	}

	return
}

func (m *FunctionDataSourceModel) toListParams(_ context.Context) (params bem.FunctionListParams, diags diag.Diagnostics) {
	mFindOneByFunctionIDs := []string{}
	if m.FindOneBy.FunctionIDs != nil {
		for _, item := range *m.FindOneBy.FunctionIDs {
			mFindOneByFunctionIDs = append(mFindOneByFunctionIDs, item.ValueString())
		}
	}
	mFindOneByFunctionNames := []string{}
	if m.FindOneBy.FunctionNames != nil {
		for _, item := range *m.FindOneBy.FunctionNames {
			mFindOneByFunctionNames = append(mFindOneByFunctionNames, item.ValueString())
		}
	}
	mFindOneByTags := []string{}
	if m.FindOneBy.Tags != nil {
		for _, item := range *m.FindOneBy.Tags {
			mFindOneByTags = append(mFindOneByTags, item.ValueString())
		}
	}
	mFindOneByTypes := []bem.FunctionType{}
	if m.FindOneBy.Types != nil {
		for _, item := range *m.FindOneBy.Types {
			mFindOneByTypes = append(mFindOneByTypes, bem.FunctionType(item.ValueString()))
		}
	}
	mFindOneByWorkflowIDs := []string{}
	if m.FindOneBy.WorkflowIDs != nil {
		for _, item := range *m.FindOneBy.WorkflowIDs {
			mFindOneByWorkflowIDs = append(mFindOneByWorkflowIDs, item.ValueString())
		}
	}
	mFindOneByWorkflowIDVersionNums := []string{}
	if m.FindOneBy.WorkflowIDVersionNums != nil {
		for _, item := range *m.FindOneBy.WorkflowIDVersionNums {
			mFindOneByWorkflowIDVersionNums = append(mFindOneByWorkflowIDVersionNums, item.ValueString())
		}
	}
	mFindOneByWorkflowNames := []string{}
	if m.FindOneBy.WorkflowNames != nil {
		for _, item := range *m.FindOneBy.WorkflowNames {
			mFindOneByWorkflowNames = append(mFindOneByWorkflowNames, item.ValueString())
		}
	}
	mFindOneByWorkflowNameVersionNums := []string{}
	if m.FindOneBy.WorkflowNameVersionNums != nil {
		for _, item := range *m.FindOneBy.WorkflowNameVersionNums {
			mFindOneByWorkflowNameVersionNums = append(mFindOneByWorkflowNameVersionNums, item.ValueString())
		}
	}

	params = bem.FunctionListParams{
		FunctionIDs:             mFindOneByFunctionIDs,
		FunctionNames:           mFindOneByFunctionNames,
		Tags:                    mFindOneByTags,
		Types:                   mFindOneByTypes,
		WorkflowIDs:             mFindOneByWorkflowIDs,
		WorkflowIDVersionNums:   mFindOneByWorkflowIDVersionNums,
		WorkflowNames:           mFindOneByWorkflowNames,
		WorkflowNameVersionNums: mFindOneByWorkflowNameVersionNums,
	}

	if !m.FindOneBy.DisplayName.IsNull() {
		params.DisplayName = param.NewOpt(m.FindOneBy.DisplayName.ValueString())
	}
	if !m.IncludeExtraSettings.IsNull() {
		params.IncludeExtraSettings = param.NewOpt(m.IncludeExtraSettings.ValueBool())
	}
	if !m.FindOneBy.SortOrder.IsNull() {
		params.SortOrder = bem.FunctionListParamsSortOrder(m.FindOneBy.SortOrder.ValueString())
	}

	return
}

type FunctionFunctionDataSourceModel struct {
	EmailAddress            types.String                                                                     `tfsdk:"email_address" json:"emailAddress,computed"`
	FunctionID              types.String                                                                     `tfsdk:"function_id" json:"functionID,computed"`
	FunctionName            types.String                                                                     `tfsdk:"function_name" json:"functionName,computed"`
	OutputSchema            jsontypes.Normalized                                                             `tfsdk:"output_schema" json:"outputSchema,computed"`
	OutputSchemaName        types.String                                                                     `tfsdk:"output_schema_name" json:"outputSchemaName,computed"`
	TabularChunkingEnabled  types.Bool                                                                       `tfsdk:"tabular_chunking_enabled" json:"tabularChunkingEnabled,computed"`
	Type                    types.String                                                                     `tfsdk:"type" json:"type,computed"`
	VersionNum              types.Int64                                                                      `tfsdk:"version_num" json:"versionNum,computed"`
	Audit                   customfield.NestedObject[FunctionFunctionAuditDataSourceModel]                   `tfsdk:"audit" json:"audit,computed"`
	DisplayName             types.String                                                                     `tfsdk:"display_name" json:"displayName,computed"`
	Tags                    customfield.List[types.String]                                                   `tfsdk:"tags" json:"tags,computed"`
	UsedInWorkflows         customfield.NestedObjectList[FunctionFunctionUsedInWorkflowsDataSourceModel]     `tfsdk:"used_in_workflows" json:"usedInWorkflows,computed"`
	EnableBoundingBoxes     types.Bool                                                                       `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed"`
	SuperExtract            types.Bool                                                                       `tfsdk:"super_extract" json:"superExtract,computed"`
	Classifications         customfield.NestedObjectList[FunctionFunctionClassificationsDataSourceModel]     `tfsdk:"classifications" json:"classifications,computed"`
	Description             types.String                                                                     `tfsdk:"description" json:"description,computed"`
	NativeVisualInput       types.Bool                                                                       `tfsdk:"native_visual_input" json:"nativeVisualInput,computed"`
	DestinationType         types.String                                                                     `tfsdk:"destination_type" json:"destinationType,computed"`
	GoogleDriveFolderID     types.String                                                                     `tfsdk:"google_drive_folder_id" json:"googleDriveFolderId,computed"`
	S3Bucket                types.String                                                                     `tfsdk:"s3_bucket" json:"s3Bucket,computed"`
	S3Prefix                types.String                                                                     `tfsdk:"s3_prefix" json:"s3Prefix,computed"`
	WebhookSigningEnabled   types.Bool                                                                       `tfsdk:"webhook_signing_enabled" json:"webhookSigningEnabled,computed"`
	WebhookURL              types.String                                                                     `tfsdk:"webhook_url" json:"webhookUrl,computed"`
	SplitType               types.String                                                                     `tfsdk:"split_type" json:"splitType,computed"`
	PrintPageSplitConfig    customfield.NestedObject[FunctionFunctionPrintPageSplitConfigDataSourceModel]    `tfsdk:"print_page_split_config" json:"printPageSplitConfig,computed"`
	SemanticPageSplitConfig customfield.NestedObject[FunctionFunctionSemanticPageSplitConfigDataSourceModel] `tfsdk:"semantic_page_split_config" json:"semanticPageSplitConfig,computed"`
	JoinType                types.String                                                                     `tfsdk:"join_type" json:"joinType,computed"`
	ShapingSchema           types.String                                                                     `tfsdk:"shaping_schema" json:"shapingSchema,computed"`
	Config                  customfield.NestedObject[FunctionFunctionConfigDataSourceModel]                  `tfsdk:"config" json:"config,computed"`
	ExtraConfig             customfield.NestedObject[FunctionFunctionExtraConfigDataSourceModel]             `tfsdk:"extra_config" json:"extraConfig,computed"`
	ParseConfig             customfield.NestedObject[FunctionFunctionParseConfigDataSourceModel]             `tfsdk:"parse_config" json:"parseConfig,computed"`
	RenderConfig            customfield.NestedObject[FunctionFunctionRenderConfigDataSourceModel]            `tfsdk:"render_config" json:"renderConfig,computed"`
	WriteMemoryConfig       customfield.NestedObject[FunctionFunctionWriteMemoryConfigDataSourceModel]       `tfsdk:"write_memory_config" json:"writeMemoryConfig,computed"`
}

type FunctionFunctionAuditDataSourceModel struct {
	FunctionCreatedBy     customfield.NestedObject[FunctionFunctionAuditFunctionCreatedByDataSourceModel]     `tfsdk:"function_created_by" json:"functionCreatedBy,computed"`
	FunctionLastUpdatedBy customfield.NestedObject[FunctionFunctionAuditFunctionLastUpdatedByDataSourceModel] `tfsdk:"function_last_updated_by" json:"functionLastUpdatedBy,computed"`
	VersionCreatedBy      customfield.NestedObject[FunctionFunctionAuditVersionCreatedByDataSourceModel]      `tfsdk:"version_created_by" json:"versionCreatedBy,computed"`
}

type FunctionFunctionAuditFunctionCreatedByDataSourceModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionFunctionAuditFunctionLastUpdatedByDataSourceModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionFunctionAuditVersionCreatedByDataSourceModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionFunctionUsedInWorkflowsDataSourceModel struct {
	CurrentVersionNum         types.Int64                   `tfsdk:"current_version_num" json:"currentVersionNum,computed"`
	UsedInWorkflowVersionNums customfield.List[types.Int64] `tfsdk:"used_in_workflow_version_nums" json:"usedInWorkflowVersionNums,computed"`
	WorkflowID                types.String                  `tfsdk:"workflow_id" json:"workflowID,computed"`
	WorkflowName              types.String                  `tfsdk:"workflow_name" json:"workflowName,computed"`
}

type FunctionFunctionClassificationsDataSourceModel struct {
	Name            types.String                                                                   `tfsdk:"name" json:"name,computed"`
	Description     types.String                                                                   `tfsdk:"description" json:"description,computed"`
	FunctionID      types.String                                                                   `tfsdk:"function_id" json:"functionID,computed"`
	FunctionName    types.String                                                                   `tfsdk:"function_name" json:"functionName,computed"`
	IsErrorFallback types.Bool                                                                     `tfsdk:"is_error_fallback" json:"isErrorFallback,computed"`
	Origin          customfield.NestedObject[FunctionFunctionClassificationsOriginDataSourceModel] `tfsdk:"origin" json:"origin,computed"`
	Regex           customfield.NestedObject[FunctionFunctionClassificationsRegexDataSourceModel]  `tfsdk:"regex" json:"regex,computed"`
}

type FunctionFunctionClassificationsOriginDataSourceModel struct {
	Email customfield.NestedObject[FunctionFunctionClassificationsOriginEmailDataSourceModel] `tfsdk:"email" json:"email,computed"`
}

type FunctionFunctionClassificationsOriginEmailDataSourceModel struct {
	Patterns customfield.List[types.String] `tfsdk:"patterns" json:"patterns,computed"`
}

type FunctionFunctionClassificationsRegexDataSourceModel struct {
	Patterns customfield.List[types.String] `tfsdk:"patterns" json:"patterns,computed"`
}

type FunctionFunctionPrintPageSplitConfigDataSourceModel struct {
	NextFunctionID types.String `tfsdk:"next_function_id" json:"nextFunctionID,computed"`
}

type FunctionFunctionSemanticPageSplitConfigDataSourceModel struct {
	ItemClasses customfield.NestedObjectList[FunctionFunctionSemanticPageSplitConfigItemClassesDataSourceModel] `tfsdk:"item_classes" json:"itemClasses,computed"`
}

type FunctionFunctionSemanticPageSplitConfigItemClassesDataSourceModel struct {
	Name             types.String `tfsdk:"name" json:"name,computed"`
	Description      types.String `tfsdk:"description" json:"description,computed"`
	NextFunctionID   types.String `tfsdk:"next_function_id" json:"nextFunctionID,computed"`
	NextFunctionName types.String `tfsdk:"next_function_name" json:"nextFunctionName,computed"`
}

type FunctionFunctionConfigDataSourceModel struct {
	Steps     customfield.NestedObjectList[FunctionFunctionConfigStepsDataSourceModel]     `tfsdk:"steps" json:"steps,computed"`
	Endpoints customfield.NestedObjectList[FunctionFunctionConfigEndpointsDataSourceModel] `tfsdk:"endpoints" json:"endpoints,computed"`
}

type FunctionFunctionConfigStepsDataSourceModel struct {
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

type FunctionFunctionConfigEndpointsDataSourceModel struct {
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

type FunctionFunctionExtraConfigDataSourceModel struct {
	EnableBoundingBoxes types.Bool `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed"`
}

type FunctionFunctionParseConfigDataSourceModel struct {
	DefaultBucket       types.String         `tfsdk:"default_bucket" json:"defaultBucket,computed"`
	ExtractEntities     types.Bool           `tfsdk:"extract_entities" json:"extractEntities,computed"`
	LinkAcrossDocuments types.Bool           `tfsdk:"link_across_documents" json:"linkAcrossDocuments,computed"`
	Schema              jsontypes.Normalized `tfsdk:"schema" json:"schema,computed"`
}

type FunctionFunctionRenderConfigDataSourceModel struct {
	Template customfield.NestedObject[FunctionFunctionRenderConfigTemplateDataSourceModel] `tfsdk:"template" json:"template,computed"`
}

type FunctionFunctionRenderConfigTemplateDataSourceModel struct {
	DownloadURL   types.String                                                                              `tfsdk:"download_url" json:"downloadURL,computed"`
	ListKinds     customfield.List[types.String]                                                            `tfsdk:"list_kinds" json:"listKinds,computed"`
	Name          types.String                                                                              `tfsdk:"name" json:"name,computed"`
	Placeholders  customfield.NestedObject[FunctionFunctionRenderConfigTemplatePlaceholdersDataSourceModel] `tfsdk:"placeholders" json:"placeholders,computed"`
	StyleIDs      customfield.List[types.String]                                                            `tfsdk:"style_ids" json:"styleIds,computed"`
	TableStyleIDs customfield.List[types.String]                                                            `tfsdk:"table_style_ids" json:"tableStyleIds,computed"`
}

type FunctionFunctionRenderConfigTemplatePlaceholdersDataSourceModel struct {
	BlockKeys  customfield.List[types.String] `tfsdk:"block_keys" json:"blockKeys,computed"`
	StringKeys customfield.List[types.String] `tfsdk:"string_keys" json:"stringKeys,computed"`
}

type FunctionFunctionWriteMemoryConfigDataSourceModel struct {
	KindName       types.String `tfsdk:"kind_name" json:"kindName,computed"`
	KindVersionNum types.Int64  `tfsdk:"kind_version_num" json:"kindVersionNum,computed"`
}

type FunctionFindOneByDataSourceModel struct {
	DisplayName             types.String    `tfsdk:"display_name" query:"displayName,optional"`
	FunctionIDs             *[]types.String `tfsdk:"function_ids" query:"functionIDs,optional"`
	FunctionNames           *[]types.String `tfsdk:"function_names" query:"functionNames,optional"`
	SortOrder               types.String    `tfsdk:"sort_order" query:"sortOrder,computed_optional"`
	Tags                    *[]types.String `tfsdk:"tags" query:"tags,optional"`
	Types                   *[]types.String `tfsdk:"types" query:"types,optional"`
	WorkflowIDs             *[]types.String `tfsdk:"workflow_ids" query:"workflowIDs,optional"`
	WorkflowIDVersionNums   *[]types.String `tfsdk:"workflow_id_version_nums" query:"workflowIDVersionNums,optional"`
	WorkflowNames           *[]types.String `tfsdk:"workflow_names" query:"workflowNames,optional"`
	WorkflowNameVersionNums *[]types.String `tfsdk:"workflow_name_version_nums" query:"workflowNameVersionNums,optional"`
}
