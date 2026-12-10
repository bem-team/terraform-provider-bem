// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package workflow

import (
	"context"

	"github.com/bem-team/terraform-provider-bem/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*WorkflowsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Workflows orchestrate one or more functions into a directed acyclic graph (DAG) for document processing.\n\nUse these endpoints to create, update, list, and manage workflows, and to invoke them\nwith file input via `POST /v3/workflows/{workflowName}/call`.\n\nThe call endpoint accepts files as either multipart form data or JSON with base64-encoded\ncontent. In the Bem CLI, use `@path/to/file` inside JSON values to automatically read and\nencode files:\n\n```\nbem workflows call --workflow-name my-workflow \\\n  --input.single-file '{\"inputContent\": \"@file.pdf\", \"inputType\": \"pdf\"}' \\\n  --wait\n```",
		Attributes: map[string]schema.Attribute{
			"display_name": schema.StringAttribute{
				Optional: true,
			},
			"function_id_version_nums": schema.ListAttribute{
				Description: "Return only workflows with a node pinned to a specific function\nversion. Each entry is `<functionID>.<versionNum>` — for example\n`fn_2c9AXIj48cUYJtCuv1gsQtHGDzK.4`.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"function_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"function_name_version_nums": schema.ListAttribute{
				Description: "Return only workflows with a node pinned to a specific function\nversion, keyed by function name. Each entry is\n`<functionName>.<versionNum>` — for example `invoice-extract.4`.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"function_names": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"tags": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"workflow_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"workflow_names": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"sort_order": schema.StringAttribute{
				Description: `Available values: "asc", "desc".`,
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("asc", "desc"),
				},
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[WorkflowsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Unique identifier of the workflow.",
							Computed:    true,
						},
						"connectors": schema.ListNestedAttribute{
							Description: "Connectors currently attached to this workflow. For version-scoped reads\n(`/versions/{n}`) this is always empty — connectors are current-state and\nnot part of version history.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[WorkflowsConnectorsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"connector_id": schema.StringAttribute{
										Description: "Unique connector API ID.",
										Computed:    true,
									},
									"name": schema.StringAttribute{
										Description: "Human-friendly connector name.",
										Computed:    true,
									},
									"type": schema.StringAttribute{
										Description: "Discriminator for a workflow connector. V3 supports `paragon` only.\nAvailable values: \"paragon\".",
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive("paragon"),
										},
									},
									"paragon": schema.SingleNestedAttribute{
										Description: "Paragon-integration configuration on a workflow connector.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[WorkflowsConnectorsParagonDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"configuration": schema.StringAttribute{
												Description: "Opaque per-integration configuration (e.g. `{\"folderId\": \"...\"}`).",
												Computed:    true,
												CustomType:  jsontypes.NormalizedType{},
											},
											"integration": schema.StringAttribute{
												Description: `Paragon integration key (e.g. "googledrive").`,
												Computed:    true,
											},
											"sync_id": schema.StringAttribute{
												Description: "Paragon sync ID managed by the server. Read-only.",
												Computed:    true,
											},
										},
									},
								},
							},
						},
						"created_at": schema.StringAttribute{
							Description: "The date and time the workflow was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"edges": schema.ListNestedAttribute{
							Description: "All directed edges in this workflow version's DAG.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[WorkflowsEdgesDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"destination_node_name": schema.StringAttribute{
										Description: "Name of the destination node.",
										Computed:    true,
									},
									"source_node_name": schema.StringAttribute{
										Description: "Name of the source node.",
										Computed:    true,
									},
									"destination_name": schema.StringAttribute{
										Description: "Labelled outlet on the source node, if any.",
										Computed:    true,
									},
									"metadata": schema.StringAttribute{
										Description: "Opaque free-form JSON object attached to this edge on create/update.\nReturned verbatim; never interpreted by the server.",
										Computed:    true,
										CustomType:  jsontypes.NormalizedType{},
									},
								},
							},
						},
						"main_node_name": schema.StringAttribute{
							Description: "Name of the entry-point call-site node.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Unique name of the workflow within the environment.",
							Computed:    true,
						},
						"nodes": schema.ListNestedAttribute{
							Description: "All call-site nodes in this workflow version's DAG.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[WorkflowsNodesDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"function": schema.SingleNestedAttribute{
										Description: "Function (and version) executing at this call site.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[WorkflowsNodesFunctionDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Description: "Unique identifier of function. Provide either id or name, not both.",
												Computed:    true,
											},
											"name": schema.StringAttribute{
												Description: "Name of function. Must be UNIQUE on a per-environment basis. Provide either id or name, not both.",
												Computed:    true,
											},
											"version_num": schema.Int64Attribute{
												Description: "Version number of function.",
												Computed:    true,
											},
										},
									},
									"name": schema.StringAttribute{
										Description: "Name of this call site, unique within the workflow version.",
										Computed:    true,
									},
									"metadata": schema.StringAttribute{
										Description: "Opaque free-form JSON object attached to this node on create/update.\nReturned verbatim; never interpreted by the server.",
										Computed:    true,
										CustomType:  jsontypes.NormalizedType{},
									},
								},
							},
						},
						"restricted": schema.BoolAttribute{
							Description: "Whether this workflow is hidden from other members of the account in the bem\nweb app. When true, only account owners and admins and explicitly granted\nusers see the workflow and its calls, outputs, and errors in the app. On the\nAPI, an API key with the `admin` role still reads a restricted workflow and\nits data. For a key with any other role, lists of workflows, calls, outputs\nand errors leave it out, and requests for it by ID return `404`.",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "The date and time the workflow was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"version_num": schema.Int64Attribute{
							Description: "Version number of this workflow version.",
							Computed:    true,
						},
						"audit": schema.SingleNestedAttribute{
							Description: "Audit trail information.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WorkflowsAuditDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"version_created_by": schema.SingleNestedAttribute{
									Description: "Information about who created the current version.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkflowsAuditVersionCreatedByDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"created_at": schema.StringAttribute{
											Description: "The date and time the action was created.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"user_action_id": schema.StringAttribute{
											Description: "Unique identifier of the user action.",
											Computed:    true,
										},
										"api_key_name": schema.StringAttribute{
											Description: "API key name. Present for API key-initiated actions.",
											Computed:    true,
										},
										"email_address": schema.StringAttribute{
											Description: "Email address. Present for email-initiated actions.",
											Computed:    true,
										},
										"user_email": schema.StringAttribute{
											Description: "User's email address. Present for user-initiated actions.",
											Computed:    true,
										},
										"user_id": schema.StringAttribute{
											Description: "User's ID. Present for user-initiated actions.",
											Computed:    true,
										},
									},
								},
								"workflow_created_by": schema.SingleNestedAttribute{
									Description: "Information about who created the workflow.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkflowsAuditWorkflowCreatedByDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"created_at": schema.StringAttribute{
											Description: "The date and time the action was created.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"user_action_id": schema.StringAttribute{
											Description: "Unique identifier of the user action.",
											Computed:    true,
										},
										"api_key_name": schema.StringAttribute{
											Description: "API key name. Present for API key-initiated actions.",
											Computed:    true,
										},
										"email_address": schema.StringAttribute{
											Description: "Email address. Present for email-initiated actions.",
											Computed:    true,
										},
										"user_email": schema.StringAttribute{
											Description: "User's email address. Present for user-initiated actions.",
											Computed:    true,
										},
										"user_id": schema.StringAttribute{
											Description: "User's ID. Present for user-initiated actions.",
											Computed:    true,
										},
									},
								},
								"workflow_last_updated_by": schema.SingleNestedAttribute{
									Description: "Information about who last updated the workflow.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[WorkflowsAuditWorkflowLastUpdatedByDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"created_at": schema.StringAttribute{
											Description: "The date and time the action was created.",
											Computed:    true,
											CustomType:  timetypes.RFC3339Type{},
										},
										"user_action_id": schema.StringAttribute{
											Description: "Unique identifier of the user action.",
											Computed:    true,
										},
										"api_key_name": schema.StringAttribute{
											Description: "API key name. Present for API key-initiated actions.",
											Computed:    true,
										},
										"email_address": schema.StringAttribute{
											Description: "Email address. Present for email-initiated actions.",
											Computed:    true,
										},
										"user_email": schema.StringAttribute{
											Description: "User's email address. Present for user-initiated actions.",
											Computed:    true,
										},
										"user_id": schema.StringAttribute{
											Description: "User's ID. Present for user-initiated actions.",
											Computed:    true,
										},
									},
								},
							},
						},
						"display_name": schema.StringAttribute{
							Description: "Human-readable display name.",
							Computed:    true,
						},
						"email_address": schema.StringAttribute{
							Description: "Inbound email address associated with the workflow, if any.",
							Computed:    true,
						},
						"tags": schema.ListAttribute{
							Description: "Tags associated with the workflow.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
					},
				},
			},
		},
	}
}

func (d *WorkflowsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *WorkflowsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
