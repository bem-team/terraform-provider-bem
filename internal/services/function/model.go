// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package function

import (
	"github.com/bem-team/terraform-provider-bem/internal/apijson"
	"github.com/bem-team/terraform-provider-bem/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

type FunctionModel struct {
	ID                      types.String                                    `tfsdk:"id" json:"-,computed"`
	FunctionName            types.String                                    `tfsdk:"function_name" json:"functionName,required,no_refresh"`
	Type                    types.String                                    `tfsdk:"type" json:"type,required,no_refresh"`
	Description             types.String                                    `tfsdk:"description" json:"description,computed_optional,no_refresh"`
	DestinationType         types.String                                    `tfsdk:"destination_type" json:"destinationType,optional,no_refresh,full_replace"`
	DisplayName             types.String                                    `tfsdk:"display_name" json:"displayName,optional,no_refresh"`
	EnableBoundingBoxes     types.Bool                                      `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed_optional,no_refresh"`
	GoogleDriveFolderID     types.String                                    `tfsdk:"google_drive_folder_id" json:"googleDriveFolderId,optional,no_refresh,full_replace"`
	JoinType                types.String                                    `tfsdk:"join_type" json:"joinType,optional,no_refresh"`
	NativeVisualInput       types.Bool                                      `tfsdk:"native_visual_input" json:"nativeVisualInput,optional,no_refresh"`
	OutputSchemaName        types.String                                    `tfsdk:"output_schema_name" json:"outputSchemaName,optional,no_refresh"`
	S3Bucket                types.String                                    `tfsdk:"s3_bucket" json:"s3Bucket,optional,no_refresh,full_replace"`
	S3Prefix                types.String                                    `tfsdk:"s3_prefix" json:"s3Prefix,optional,no_refresh,full_replace"`
	ShapingSchema           types.String                                    `tfsdk:"shaping_schema" json:"shapingSchema,optional,no_refresh,full_replace"`
	SplitType               types.String                                    `tfsdk:"split_type" json:"splitType,optional,no_refresh"`
	SuperExtract            types.Bool                                      `tfsdk:"super_extract" json:"superExtract,computed_optional,no_refresh"`
	TabularChunkingEnabled  types.Bool                                      `tfsdk:"tabular_chunking_enabled" json:"tabularChunkingEnabled,computed_optional,no_refresh"`
	WebhookSigningEnabled   types.Bool                                      `tfsdk:"webhook_signing_enabled" json:"webhookSigningEnabled,optional,no_refresh,full_replace"`
	WebhookURL              types.String                                    `tfsdk:"webhook_url" json:"webhookUrl,optional,no_refresh,full_replace"`
	Tags                    customfield.List[types.String]                  `tfsdk:"tags" json:"tags,computed_optional,no_refresh"`
	Classifications         *[]*FunctionClassificationsModel                `tfsdk:"classifications" json:"classifications,optional,no_refresh"`
	ExtraConfig             *FunctionExtraConfigModel                       `tfsdk:"extra_config" json:"extraConfig,optional,no_refresh"`
	ParseConfig             *FunctionParseConfigModel                       `tfsdk:"parse_config" json:"parseConfig,optional,no_refresh"`
	PrintPageSplitConfig    *FunctionPrintPageSplitConfigModel              `tfsdk:"print_page_split_config" json:"printPageSplitConfig,optional,no_refresh"`
	RenderConfig            *FunctionRenderConfigModel                      `tfsdk:"render_config" json:"renderConfig,optional,no_refresh"`
	SemanticPageSplitConfig *FunctionSemanticPageSplitConfigModel           `tfsdk:"semantic_page_split_config" json:"semanticPageSplitConfig,optional,no_refresh"`
	WriteMemoryConfig       *FunctionWriteMemoryConfigModel                 `tfsdk:"write_memory_config" json:"writeMemoryConfig,optional,no_refresh"`
	OutputSchema            jsontypes.Normalized                            `tfsdk:"output_schema" json:"outputSchema,optional,no_refresh"`
	Config                  customfield.NestedObject[FunctionConfigModel]   `tfsdk:"config" json:"config,computed_optional,no_refresh,full_replace"`
	Function                customfield.NestedObject[FunctionFunctionModel] `tfsdk:"function" json:"function,computed"`
}

func (m FunctionModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m FunctionModel) MarshalJSONForUpdate(state FunctionModel) (data []byte, err error) {
	data, err = apijson.MarshalForPatch(m, state)
	if err != nil {
		return nil, err
	}
	data, err = sjson.SetBytes(data, "functionName", m.FunctionName.ValueString())
	if err != nil {
		return nil, err
	}
	return ensureOutputSchemaAccompaniesName(data, m)
}

// ensureOutputSchemaAccompaniesName adds outputSchema to a patch body that
// carries outputSchemaName without it.
//
// The API's requirement here is one-directional. For analyze/extract/transform/
// join, a body containing outputSchemaName but no outputSchema is rejected with
// "output schema is required"; the reverse is fine, because the server
// back-fills the name from the existing schema. JSON Merge Patch produces the
// rejected shape whenever a practitioner edits only output_schema_name.
//
// Expressing this as an atomic_group was tried and reverted. A group is
// symmetric, so it also forced the *name* whenever the schema changed - and when
// the name was never configured, the encoder had nothing to send and returned a
// hard error, leaving the resource permanently un-updatable. output_schema_name
// is optional, so that is a legitimate configuration.
//
// full_replace on the schema was also rejected: it would re-send the whole
// schema on every unrelated edit (a display_name change, say), creating a new
// output-schema row each time and re-running server-side schema validation on a
// value the practitioner did not touch.
//
// This splice fires only in the one case the API actually rejects.
func ensureOutputSchemaAccompaniesName(data []byte, m FunctionModel) ([]byte, error) {
	if !gjson.GetBytes(data, "outputSchemaName").Exists() {
		return data, nil
	}
	if gjson.GetBytes(data, "outputSchema").Exists() {
		return data, nil
	}
	if m.OutputSchema.IsNull() || m.OutputSchema.IsUnknown() {
		// Nothing to send. The request may still be rejected, but that is the
		// API answering a genuinely incomplete configuration rather than the
		// provider failing to serialize.
		return data, nil
	}
	return sjson.SetRawBytes(data, "outputSchema", []byte(m.OutputSchema.ValueString()))
}

type FunctionClassificationsModel struct {
	Name            types.String                        `tfsdk:"name" json:"name,required"`
	Description     types.String                        `tfsdk:"description" json:"description,optional"`
	FunctionID      types.String                        `tfsdk:"function_id" json:"functionID,optional"`
	FunctionName    types.String                        `tfsdk:"function_name" json:"functionName,optional"`
	IsErrorFallback types.Bool                          `tfsdk:"is_error_fallback" json:"isErrorFallback,optional"`
	Origin          *FunctionClassificationsOriginModel `tfsdk:"origin" json:"origin,optional"`
	Regex           *FunctionClassificationsRegexModel  `tfsdk:"regex" json:"regex,optional"`
}

type FunctionClassificationsOriginModel struct {
	Email *FunctionClassificationsOriginEmailModel `tfsdk:"email" json:"email,optional"`
}

type FunctionClassificationsOriginEmailModel struct {
	Patterns *[]types.String `tfsdk:"patterns" json:"patterns,optional"`
}

type FunctionClassificationsRegexModel struct {
	Patterns *[]types.String `tfsdk:"patterns" json:"patterns,optional"`
}

type FunctionExtraConfigModel struct {
	EnableBoundingBoxes types.Bool `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,optional"`
}

type FunctionParseConfigModel struct {
	DefaultBucket       types.String         `tfsdk:"default_bucket" json:"defaultBucket,optional"`
	ExtractEntities     types.Bool           `tfsdk:"extract_entities" json:"extractEntities,optional"`
	LinkAcrossDocuments types.Bool           `tfsdk:"link_across_documents" json:"linkAcrossDocuments,optional"`
	Schema              jsontypes.Normalized `tfsdk:"schema" json:"schema,optional"`
}

type FunctionPrintPageSplitConfigModel struct {
	NextFunctionID   types.String `tfsdk:"next_function_id" json:"nextFunctionID,optional"`
	NextFunctionName types.String `tfsdk:"next_function_name" json:"nextFunctionName,optional"`
}

type FunctionRenderConfigModel struct {
	Template *FunctionRenderConfigTemplateModel `tfsdk:"template" json:"template,required"`
}

type FunctionRenderConfigTemplateModel struct {
	Base64 types.String `tfsdk:"base64" json:"base64,required"`
	Name   types.String `tfsdk:"name" json:"name,optional"`
}

type FunctionSemanticPageSplitConfigModel struct {
	ItemClasses *[]*FunctionSemanticPageSplitConfigItemClassesModel `tfsdk:"item_classes" json:"itemClasses,optional"`
}

type FunctionSemanticPageSplitConfigItemClassesModel struct {
	Name             types.String `tfsdk:"name" json:"name,required"`
	Description      types.String `tfsdk:"description" json:"description,optional"`
	NextFunctionID   types.String `tfsdk:"next_function_id" json:"nextFunctionID,optional"`
	NextFunctionName types.String `tfsdk:"next_function_name" json:"nextFunctionName,optional"`
}

type FunctionWriteMemoryConfigModel struct {
	KindName       types.String `tfsdk:"kind_name" json:"kindName,required"`
	KindVersionNum types.Int64  `tfsdk:"kind_version_num" json:"kindVersionNum,required"`
}

type FunctionConfigModel struct {
	Steps     *[]*FunctionConfigStepsModel                               `tfsdk:"steps" json:"steps,required"`
	Endpoints customfield.NestedObjectList[FunctionConfigEndpointsModel] `tfsdk:"endpoints" json:"endpoints,computed_optional"`
}

type FunctionConfigStepsModel struct {
	SourceField           types.String  `tfsdk:"source_field" json:"sourceField,required"`
	TargetField           types.String  `tfsdk:"target_field" json:"targetField,required"`
	CollectionName        types.String  `tfsdk:"collection_name" json:"collectionName,optional"`
	EndpointName          types.String  `tfsdk:"endpoint_name" json:"endpointName,optional"`
	IncludeScore          types.Bool    `tfsdk:"include_score" json:"includeScore,optional"`
	IncludeSubcollections types.Bool    `tfsdk:"include_subcollections" json:"includeSubcollections,optional"`
	ScoreThreshold        types.Float64 `tfsdk:"score_threshold" json:"scoreThreshold,computed_optional"`
	SearchMode            types.String  `tfsdk:"search_mode" json:"searchMode,computed_optional"`
	Source                types.String  `tfsdk:"source" json:"source,computed_optional"`
	TopK                  types.Int64   `tfsdk:"top_k" json:"topK,computed_optional"`
}

type FunctionConfigEndpointsModel struct {
	Method            types.String         `tfsdk:"method" json:"method,required"`
	Name              types.String         `tfsdk:"name" json:"name,required"`
	URL               types.String         `tfsdk:"url" json:"url,required"`
	BodyTemplate      types.String         `tfsdk:"body_template" json:"bodyTemplate,optional"`
	Headers           jsontypes.Normalized `tfsdk:"headers" json:"headers,optional"`
	MatchInstructions types.String         `tfsdk:"match_instructions" json:"matchInstructions,optional"`
	MatchTopK         types.Int64          `tfsdk:"match_top_k" json:"matchTopK,computed_optional"`
	MaxCandidates     types.Int64          `tfsdk:"max_candidates" json:"maxCandidates,computed_optional"`
	MaxPages          types.Int64          `tfsdk:"max_pages" json:"maxPages,computed_optional"`
	NextPageParam     types.String         `tfsdk:"next_page_param" json:"nextPageParam,optional"`
	NextPagePath      types.String         `tfsdk:"next_page_path" json:"nextPagePath,optional"`
	QueryParam        types.String         `tfsdk:"query_param" json:"queryParam,optional"`
	ResponsePath      types.String         `tfsdk:"response_path" json:"responsePath,optional"`
}

type FunctionFunctionModel struct {
	EmailAddress            types.String                                                           `tfsdk:"email_address" json:"emailAddress,computed"`
	FunctionID              types.String                                                           `tfsdk:"function_id" json:"functionID,computed"`
	FunctionName            types.String                                                           `tfsdk:"function_name" json:"functionName,computed"`
	OutputSchema            jsontypes.Normalized                                                   `tfsdk:"output_schema" json:"outputSchema,computed"`
	OutputSchemaName        types.String                                                           `tfsdk:"output_schema_name" json:"outputSchemaName,computed"`
	TabularChunkingEnabled  types.Bool                                                             `tfsdk:"tabular_chunking_enabled" json:"tabularChunkingEnabled,computed"`
	Type                    types.String                                                           `tfsdk:"type" json:"type,computed"`
	VersionNum              types.Int64                                                            `tfsdk:"version_num" json:"versionNum,computed"`
	Audit                   customfield.NestedObject[FunctionFunctionAuditModel]                   `tfsdk:"audit" json:"audit,computed"`
	DisplayName             types.String                                                           `tfsdk:"display_name" json:"displayName,computed"`
	Tags                    customfield.List[types.String]                                         `tfsdk:"tags" json:"tags,computed"`
	UsedInWorkflows         customfield.NestedObjectList[FunctionFunctionUsedInWorkflowsModel]     `tfsdk:"used_in_workflows" json:"usedInWorkflows,computed"`
	EnableBoundingBoxes     types.Bool                                                             `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed"`
	SuperExtract            types.Bool                                                             `tfsdk:"super_extract" json:"superExtract,computed"`
	Classifications         customfield.NestedObjectList[FunctionFunctionClassificationsModel]     `tfsdk:"classifications" json:"classifications,computed"`
	Description             types.String                                                           `tfsdk:"description" json:"description,computed"`
	NativeVisualInput       types.Bool                                                             `tfsdk:"native_visual_input" json:"nativeVisualInput,computed"`
	DestinationType         types.String                                                           `tfsdk:"destination_type" json:"destinationType,computed"`
	GoogleDriveFolderID     types.String                                                           `tfsdk:"google_drive_folder_id" json:"googleDriveFolderId,computed"`
	S3Bucket                types.String                                                           `tfsdk:"s3_bucket" json:"s3Bucket,computed"`
	S3Prefix                types.String                                                           `tfsdk:"s3_prefix" json:"s3Prefix,computed"`
	WebhookSigningEnabled   types.Bool                                                             `tfsdk:"webhook_signing_enabled" json:"webhookSigningEnabled,computed"`
	WebhookURL              types.String                                                           `tfsdk:"webhook_url" json:"webhookUrl,computed"`
	SplitType               types.String                                                           `tfsdk:"split_type" json:"splitType,computed"`
	PrintPageSplitConfig    customfield.NestedObject[FunctionFunctionPrintPageSplitConfigModel]    `tfsdk:"print_page_split_config" json:"printPageSplitConfig,computed"`
	SemanticPageSplitConfig customfield.NestedObject[FunctionFunctionSemanticPageSplitConfigModel] `tfsdk:"semantic_page_split_config" json:"semanticPageSplitConfig,computed"`
	JoinType                types.String                                                           `tfsdk:"join_type" json:"joinType,computed"`
	ShapingSchema           types.String                                                           `tfsdk:"shaping_schema" json:"shapingSchema,computed"`
	Config                  customfield.NestedObject[FunctionFunctionConfigModel]                  `tfsdk:"config" json:"config,computed"`
	ExtraConfig             customfield.NestedObject[FunctionFunctionExtraConfigModel]             `tfsdk:"extra_config" json:"extraConfig,computed"`
	ParseConfig             customfield.NestedObject[FunctionFunctionParseConfigModel]             `tfsdk:"parse_config" json:"parseConfig,computed"`
	RenderConfig            customfield.NestedObject[FunctionFunctionRenderConfigModel]            `tfsdk:"render_config" json:"renderConfig,computed"`
	WriteMemoryConfig       customfield.NestedObject[FunctionFunctionWriteMemoryConfigModel]       `tfsdk:"write_memory_config" json:"writeMemoryConfig,computed"`
}

type FunctionFunctionAuditModel struct {
	FunctionCreatedBy     customfield.NestedObject[FunctionFunctionAuditFunctionCreatedByModel]     `tfsdk:"function_created_by" json:"functionCreatedBy,computed"`
	FunctionLastUpdatedBy customfield.NestedObject[FunctionFunctionAuditFunctionLastUpdatedByModel] `tfsdk:"function_last_updated_by" json:"functionLastUpdatedBy,computed"`
	VersionCreatedBy      customfield.NestedObject[FunctionFunctionAuditVersionCreatedByModel]      `tfsdk:"version_created_by" json:"versionCreatedBy,computed"`
}

type FunctionFunctionAuditFunctionCreatedByModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionFunctionAuditFunctionLastUpdatedByModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionFunctionAuditVersionCreatedByModel struct {
	CreatedAt    timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt,computed" format:"date-time"`
	UserActionID types.String      `tfsdk:"user_action_id" json:"userActionID,computed"`
	APIKeyName   types.String      `tfsdk:"api_key_name" json:"apiKeyName,computed"`
	EmailAddress types.String      `tfsdk:"email_address" json:"emailAddress,computed"`
	UserEmail    types.String      `tfsdk:"user_email" json:"userEmail,computed"`
	UserID       types.String      `tfsdk:"user_id" json:"userID,computed"`
}

type FunctionFunctionUsedInWorkflowsModel struct {
	CurrentVersionNum         types.Int64                   `tfsdk:"current_version_num" json:"currentVersionNum,computed"`
	UsedInWorkflowVersionNums customfield.List[types.Int64] `tfsdk:"used_in_workflow_version_nums" json:"usedInWorkflowVersionNums,computed"`
	WorkflowID                types.String                  `tfsdk:"workflow_id" json:"workflowID,computed"`
	WorkflowName              types.String                  `tfsdk:"workflow_name" json:"workflowName,computed"`
}

type FunctionFunctionClassificationsModel struct {
	Name            types.String                                                         `tfsdk:"name" json:"name,computed"`
	Description     types.String                                                         `tfsdk:"description" json:"description,computed"`
	FunctionID      types.String                                                         `tfsdk:"function_id" json:"functionID,computed"`
	FunctionName    types.String                                                         `tfsdk:"function_name" json:"functionName,computed"`
	IsErrorFallback types.Bool                                                           `tfsdk:"is_error_fallback" json:"isErrorFallback,computed"`
	Origin          customfield.NestedObject[FunctionFunctionClassificationsOriginModel] `tfsdk:"origin" json:"origin,computed"`
	Regex           customfield.NestedObject[FunctionFunctionClassificationsRegexModel]  `tfsdk:"regex" json:"regex,computed"`
}

type FunctionFunctionClassificationsOriginModel struct {
	Email customfield.NestedObject[FunctionFunctionClassificationsOriginEmailModel] `tfsdk:"email" json:"email,computed"`
}

type FunctionFunctionClassificationsOriginEmailModel struct {
	Patterns customfield.List[types.String] `tfsdk:"patterns" json:"patterns,computed"`
}

type FunctionFunctionClassificationsRegexModel struct {
	Patterns customfield.List[types.String] `tfsdk:"patterns" json:"patterns,computed"`
}

type FunctionFunctionPrintPageSplitConfigModel struct {
	NextFunctionID types.String `tfsdk:"next_function_id" json:"nextFunctionID,computed"`
}

type FunctionFunctionSemanticPageSplitConfigModel struct {
	ItemClasses customfield.NestedObjectList[FunctionFunctionSemanticPageSplitConfigItemClassesModel] `tfsdk:"item_classes" json:"itemClasses,computed"`
}

type FunctionFunctionSemanticPageSplitConfigItemClassesModel struct {
	Name             types.String `tfsdk:"name" json:"name,computed"`
	Description      types.String `tfsdk:"description" json:"description,computed"`
	NextFunctionID   types.String `tfsdk:"next_function_id" json:"nextFunctionID,computed"`
	NextFunctionName types.String `tfsdk:"next_function_name" json:"nextFunctionName,computed"`
}

type FunctionFunctionConfigModel struct {
	Steps     customfield.NestedObjectList[FunctionFunctionConfigStepsModel]     `tfsdk:"steps" json:"steps,computed"`
	Endpoints customfield.NestedObjectList[FunctionFunctionConfigEndpointsModel] `tfsdk:"endpoints" json:"endpoints,computed"`
}

type FunctionFunctionConfigStepsModel struct {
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

type FunctionFunctionConfigEndpointsModel struct {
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

type FunctionFunctionExtraConfigModel struct {
	EnableBoundingBoxes types.Bool `tfsdk:"enable_bounding_boxes" json:"enableBoundingBoxes,computed"`
}

type FunctionFunctionParseConfigModel struct {
	DefaultBucket       types.String         `tfsdk:"default_bucket" json:"defaultBucket,computed"`
	ExtractEntities     types.Bool           `tfsdk:"extract_entities" json:"extractEntities,computed"`
	LinkAcrossDocuments types.Bool           `tfsdk:"link_across_documents" json:"linkAcrossDocuments,computed"`
	Schema              jsontypes.Normalized `tfsdk:"schema" json:"schema,computed"`
}

type FunctionFunctionRenderConfigModel struct {
	Template customfield.NestedObject[FunctionFunctionRenderConfigTemplateModel] `tfsdk:"template" json:"template,computed"`
}

type FunctionFunctionRenderConfigTemplateModel struct {
	DownloadURL   types.String                                                                    `tfsdk:"download_url" json:"downloadURL,computed"`
	ListKinds     customfield.List[types.String]                                                  `tfsdk:"list_kinds" json:"listKinds,computed"`
	Name          types.String                                                                    `tfsdk:"name" json:"name,computed"`
	Placeholders  customfield.NestedObject[FunctionFunctionRenderConfigTemplatePlaceholdersModel] `tfsdk:"placeholders" json:"placeholders,computed"`
	StyleIDs      customfield.List[types.String]                                                  `tfsdk:"style_ids" json:"styleIds,computed"`
	TableStyleIDs customfield.List[types.String]                                                  `tfsdk:"table_style_ids" json:"tableStyleIds,computed"`
}

type FunctionFunctionRenderConfigTemplatePlaceholdersModel struct {
	BlockKeys  customfield.List[types.String] `tfsdk:"block_keys" json:"blockKeys,computed"`
	StringKeys customfield.List[types.String] `tfsdk:"string_keys" json:"stringKeys,computed"`
}

type FunctionFunctionWriteMemoryConfigModel struct {
	KindName       types.String `tfsdk:"kind_name" json:"kindName,computed"`
	KindVersionNum types.Int64  `tfsdk:"kind_version_num" json:"kindVersionNum,computed"`
}
