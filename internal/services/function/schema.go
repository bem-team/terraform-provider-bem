// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package function

import (
	"context"

	"github.com/bem-team/terraform-provider-bem/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*FunctionResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Name of function. Must be UNIQUE on a per-environment basis.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"function_name": schema.StringAttribute{
				Description: "Name of function. Must be UNIQUE on a per-environment basis.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: `Available values: "extract", "classify", "send", "split", "join", "payload_shaping", "enrich", "parse", "render", "evaluation", "read_memory", "write_memory".`,
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"extract",
						"classify",
						"send",
						"split",
						"join",
						"payload_shaping",
						"enrich",
						"parse",
						"render",
						"evaluation",
						"read_memory",
						"write_memory",
					),
				},
			},
			"description": schema.StringAttribute{
				Description: "Description of classifier. Can be used to provide additional context on classifier's purpose and expected inputs.",
				Optional:    true,
				Computed:    true,
			},
			"destination_type": schema.StringAttribute{
				Description: "Destination type for a Send function.\nAvailable values: \"webhook\", \"s3\", \"google_drive\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"webhook",
						"s3",
						"google_drive",
					),
				},
			},
			"display_name": schema.StringAttribute{
				Description: "Display name of function. Human-readable name to help you identify the function.",
				Optional:    true,
			},
			"enable_bounding_boxes": schema.BoolAttribute{
				Description: "Whether bounding box extraction is enabled. Applies to vision input types\n(pdf, png, jpeg, heic, heif, webp) that dispatch through the analyze path.\nWhen true, the function returns the document regions (page, coordinates) from which each\nfield was extracted. Enabling this automatically configures the function to use the bounding\nbox model. Disabling resets to the default.",
				Optional:    true,
				Computed:    true,
			},
			"google_drive_folder_id": schema.StringAttribute{
				Description: "Google Drive folder ID. Required when destinationType is google_drive. Managed via Paragon OAuth.",
				Optional:    true,
			},
			"join_type": schema.StringAttribute{
				Description: "The type of join to perform.\nAvailable values: \"standard\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("standard"),
				},
			},
			"native_visual_input": schema.BoolAttribute{
				Description: "When true, image and PDF inputs are sent directly to the model for\nrouting instead of being OCR'd to text first. Defaults to true for new\nclassify functions and false for the legacy route type.",
				Optional:    true,
			},
			"output_schema_name": schema.StringAttribute{
				Description: "Name of output schema object.",
				Optional:    true,
			},
			"s3_bucket": schema.StringAttribute{
				Description: "S3 bucket to upload the payload to. Required when destinationType is s3.",
				Optional:    true,
			},
			"s3_prefix": schema.StringAttribute{
				Description: "Optional S3 key prefix (folder path).",
				Optional:    true,
			},
			"shaping_schema": schema.StringAttribute{
				Description: "JMESPath expression that defines how to transform and customize the input payload structure.\nPayload shaping allows you to extract, reshape, and reorganize data from complex input payloads\ninto a simplified, standardized output format. Use JMESPath syntax to select specific fields,\nperform calculations, and create new data structures tailored to your needs.",
				Optional:    true,
			},
			"split_type": schema.StringAttribute{
				Description: `Available values: "print_page", "semantic_page".`,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("print_page", "semantic_page"),
				},
			},
			"super_extract": schema.BoolAttribute{
				Description: "Whether super extract is enabled. When true, a PDF of five or more pages is extracted in\npage chunks, and each chunk runs with context read from the whole document. A PDF too\nshort to split, an output schema with no top-level array field, any other file type, and\na function with `enableBoundingBoxes` set all extract on the standard path instead.",
				Optional:    true,
				Computed:    true,
			},
			"tabular_chunking_enabled": schema.BoolAttribute{
				Description: "Whether tabular chunking is enabled. When true, tables in CSV/Excel files are processed\nin row batches rather than all at once.",
				Optional:    true,
				Computed:    true,
			},
			"webhook_signing_enabled": schema.BoolAttribute{
				Description: "Whether to sign webhook deliveries with an HMAC-SHA256 `bem-signature` header.\nDefaults to `true` when omitted — signing is on by default for new send functions.\nSet explicitly to `false` to disable.",
				Optional:    true,
			},
			"webhook_url": schema.StringAttribute{
				Description: "Webhook URL to POST the payload to. Required when destinationType is webhook.",
				Optional:    true,
			},
			"tags": schema.ListAttribute{
				Description: "Array of tags to categorize and organize functions.",
				Optional:    true,
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"classifications": schema.ListNestedAttribute{
				Description: "List of classifications a classify function can produce. Shares the underlying route list shape.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required: true,
						},
						"description": schema.StringAttribute{
							Optional: true,
						},
						"function_id": schema.StringAttribute{
							Optional: true,
						},
						"function_name": schema.StringAttribute{
							Optional: true,
						},
						"is_error_fallback": schema.BoolAttribute{
							Optional: true,
						},
						"origin": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"email": schema.SingleNestedAttribute{
									Optional: true,
									Attributes: map[string]schema.Attribute{
										"patterns": schema.ListAttribute{
											Optional:    true,
											ElementType: types.StringType,
										},
									},
								},
							},
						},
						"regex": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"patterns": schema.ListAttribute{
									Optional:    true,
									ElementType: types.StringType,
								},
							},
						},
					},
				},
			},
			"extra_config": schema.SingleNestedAttribute{
				Description: "Cross-cutting toggles for Parse functions. Mirrors the `extraConfig`\nsurface on Extract / Join — separated from `parseConfig` so the per-call\nParse output shape stays distinct from operator-level execution flags.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"enable_bounding_boxes": schema.BoolAttribute{
						Description: "When true, return per-section and per-entity-mention coordinates in\nthe parse event's `fieldBoundingBoxes` map (same shape as Extract:\nJSON Pointer key → array of `{page, left, top, width, height}` with\ncoordinates normalized to [0, 1]). Keys are `/sections/{N}` and\n`/entities/{N}/occurrences/{M}` into the parse output. Only applies\nto the open-ended discovery path (no `schema`) and to vision input\ntypes. Bedrock-backed parse functions silently return an empty map\n(no native bbox support). Defaults to false.",
						Optional:    true,
					},
				},
			},
			"parse_config": schema.SingleNestedAttribute{
				Description: "Per-version configuration for a Parse function.\n\nParse renders document pages (PDF, image) via vision LLM and emits\nstructured JSON. The two toggles below independently control entity\nextraction (a per-call output concern) and cross-document memory\nlinking (an environment-wide concern).",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"default_bucket": schema.StringAttribute{
						Description: "Optional bucket NAME that parse-extracted entities land in when no\ncall-level bucket is supplied. Lower precedence than a call-level bucket,\nhigher than the account+environment default.",
						Optional:    true,
					},
					"extract_entities": schema.BoolAttribute{
						Description: "When true, extract named entities (people, organizations, products,\nstudies, identifiers, etc.) and the relationships between them, and\ndedupe by canonical name within the document. When false, only\n`sections[]` is extracted; `entities[]` and `relationships[]` come\nback empty in the parse output. Defaults to true.",
						Optional:    true,
					},
					"link_across_documents": schema.BoolAttribute{
						Description: "When true, link this document's entities to entities seen in earlier\ndocuments in this environment, building one canonical record per\nreal-world thing across the corpus. Visible in the Memory tab and\nqueryable via `POST /v3/fs` (op=find / open / xref). Doesn't change\nthis call's parse output. Requires `extractEntities=true`. Defaults\nto true.",
						Optional:    true,
					},
					"schema": schema.StringAttribute{
						Description: "Optional JSONSchema. When provided, each chunk performs schema-guided\nextraction. When absent, chunks perform open-ended discovery and\nreturn sections, entities, and relationships per the discovery\nschema.",
						Optional:    true,
						CustomType:  jsontypes.NormalizedType{},
					},
				},
			},
			"print_page_split_config": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"next_function_id": schema.StringAttribute{
						Optional: true,
					},
					"next_function_name": schema.StringAttribute{
						Optional: true,
					},
				},
			},
			"render_config": schema.SingleNestedAttribute{
				Description: "Request-side render configuration. Carries the template document as\nbase64-encoded `.docx` bytes: the server validates them, stores the template,\nand derives the placeholder/style-id contract at create/update time, so\nclients never submit `placeholders` or `styleIds`. The response shape\n(`RenderConfig`) returns the derived contract.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"template": schema.SingleNestedAttribute{
						Required: true,
						Attributes: map[string]schema.Attribute{
							"base64": schema.StringAttribute{
								Description: "Base64-encoded `.docx` bytes. In the Bem CLI, use `@path/to/file` to embed it automatically.",
								Required:    true,
							},
							"name": schema.StringAttribute{
								Description: "Original upload filename (e.g. `contract.docx`), stored for display only. Does not affect where the template is stored.",
								Optional:    true,
							},
						},
					},
				},
			},
			"semantic_page_split_config": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"item_classes": schema.ListNestedAttribute{
						Optional: true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Required: true,
								},
								"description": schema.StringAttribute{
									Optional: true,
								},
								"next_function_id": schema.StringAttribute{
									Description: "The unique ID of the function you want to use for this item class.",
									Optional:    true,
								},
								"next_function_name": schema.StringAttribute{
									Description: "The unique name of the function you want to use for this item class.",
									Optional:    true,
								},
							},
						},
					},
				},
			},
			"write_memory_config": schema.SingleNestedAttribute{
				Description: "The kind and kind version the function saves entries under. Required at create time.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"kind_name": schema.StringAttribute{
						Description: "Name of the kind. An unknown kind returns `400` with `MEMORY_KIND_NOT_FOUND`.",
						Required:    true,
					},
					"kind_version_num": schema.Int64Attribute{
						Description: "Number of the kind version, 1 or greater. An unknown version returns `400` with `MEMORY_KIND_VERSION_NOT_FOUND`.",
						Required:    true,
					},
				},
			},
			"output_schema": schema.StringAttribute{
				Description: "Desired output structure defined in standard JSON Schema convention.",
				Optional:    true,
				CustomType:  jsontypes.NormalizedType{},
			},
			"config": schema.SingleNestedAttribute{
				Description: "Configuration for an enrich function.\n\n**How Enrich Functions Work:**\n\nEnrich functions augment JSON input with data from external sources. They take JSON input\n(typically from a previous function), extract specified fields, fetch or search for matching\ndata, and inject the results back into the JSON.\n\n**Data Sources:**\n- **Collections** (`source: \"collection\"`): Vector/keyword search against a BEM collection.\nBest for semantic matching against pre-indexed documents.\n- **Endpoints** (`source: \"endpoint\"`): HTTP call to any user-provided REST API.\nBest for looking up live data from CRMs, ERPs, or other external systems.\nOptionally uses LLM agent reasoning to rank candidates returned by the endpoint.\n\n**Input Requirements:**\n- Must receive JSON input (typically from a previous function's output)\n\n**Example Use Cases:**\n- Match product descriptions to SKU codes from a product catalog collection\n- Enrich customer data with account details from a CRM endpoint\n- Use LLM agent reasoning to fuzzy-match line item descriptions to catalog products\n\n**Configuration:**\n- Define named endpoints (for endpoint-source steps)\n- Define one or more enrichment steps; steps are executed sequentially",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[FunctionConfigModel](ctx),
				Attributes: map[string]schema.Attribute{
					"steps": schema.ListNestedAttribute{
						Description: "Array of enrichment steps to execute sequentially.",
						Required:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"source_field": schema.StringAttribute{
									Description: "JMESPath expression to extract source data.\nCan extract a single value or an array. Each extracted value is looked up independently.",
									Required:    true,
								},
								"target_field": schema.StringAttribute{
									Description: "Field path where enriched results should be placed.\nUse simple field names (e.g., \"enriched_products\").\nResults are always injected as an array (list), regardless of topK value.",
									Required:    true,
								},
								"collection_name": schema.StringAttribute{
									Description: "Name of the collection to search against.\nRequired when `source` is `\"collection\"`. The collection must exist and contain items.\nSupports hierarchical paths when used with `includeSubcollections`.",
									Optional:    true,
								},
								"endpoint_name": schema.StringAttribute{
									Description: "Name of an endpoint defined in `enrichConfig.endpoints`.\nRequired when `source` is `\"endpoint\"`.",
									Optional:    true,
								},
								"include_score": schema.BoolAttribute{
									Description: "Whether to include retrieval scores in results.\n\nWhen enabled, each result includes a `score` field and a `scoreType` identifying the\nmetric:\n- `\"cosineDistance\"` (semantic): 0.0 (perfect match) to 2.0 (completely dissimilar) — lower is better.\n- `\"hybridScore\"` (hybrid): an RRF score mapped onto cosine distance's 0–2 scale — lower is better (0.0 = top of both rankings).",
									Optional:    true,
								},
								"include_subcollections": schema.BoolAttribute{
									Description: "When true, searches all collections under the hierarchical path.\nFor example, \"customers\" will match \"customers\", \"customers.premium\", etc.",
									Optional:    true,
								},
								"score_threshold": schema.Float64Attribute{
									Description: "Maximum cosine distance threshold for filtering results (default: 0.6).\nResults with cosine distance above this threshold are excluded.\n\n**Applies to `semantic` and `hybrid` search modes.** For `hybrid`, the Reciprocal Rank\nFusion score is mapped onto the same 0–2 dissimilarity scale as cosine distance, so a\nsingle threshold works for both. `exact` uses keyword matching and ignores this setting.\nNote the default `0.6` is calibrated for cosine distance and is relatively strict for\nhybrid.\n\nCosine distance ranges from 0.0 (identical) to 2.0 (opposite):\n- 0.0 - 0.3: Very similar (strict threshold, high-quality matches only)\n- 0.3 - 0.6: Reasonably similar (moderate threshold)\n- 0.6 - 1.0: Loosely related (lenient threshold)\n- > 1.0: Rarely useful — allows nearly unrelated results\n\nFor most semantic search use cases, good matches typically fall in the 0.2 - 0.5 range.",
									Computed:    true,
									Optional:    true,
									Validators: []validator.Float64{
										float64validator.Between(0, 2),
									},
									Default: float64default.StaticFloat64(0.6),
								},
								"search_mode": schema.StringAttribute{
									Description: "Search mode to use for enrichment (default: \"semantic\").\n\n**semantic**: Vector similarity search using dense embeddings. Best for finding conceptually similar items.\n- Use for: Product descriptions, natural language content\n- Example: \"red sports car\" matches \"crimson convertible automobile\"\n\n**exact**: Exact keyword matching using PostgreSQL text search. Best for exact identifiers.\n- Use for: SKU numbers, routing numbers, account IDs, exact tags\n- Example: \"SKU-12345\" only matches items containing that exact text\n\n**hybrid**: Fuses the dense (semantic) and sparse (keyword) rankings with weighted\nReciprocal Rank Fusion (k=60, 0.5 dense / 0.5 sparse). Because RRF combines rank\npositions rather than raw scores, semantic meaning and exact-token overlap contribute\non the same scale.\n- Use for: Tags, categories, partial identifiers\n- Example: Balances semantic meaning with exact keyword matching\nAvailable values: \"semantic\", \"exact\", \"hybrid\".",
									Computed:    true,
									Optional:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"semantic",
											"exact",
											"hybrid",
										),
									},
									Default: stringdefault.StaticString("semantic"),
								},
								"source": schema.StringAttribute{
									Description: "Where to fetch enrichment data from (default: `\"collection\"`).\n\n- `\"collection\"`: Vector/keyword search against a BEM collection. Requires `collectionName`.\n- `\"endpoint\"`: HTTP call to a named endpoint defined in `enrichConfig.endpoints`. Requires `endpointName`.\nAvailable values: \"collection\", \"endpoint\".",
									Computed:    true,
									Optional:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("collection", "endpoint"),
									},
									Default: stringdefault.StaticString("collection"),
								},
								"top_k": schema.Int64Attribute{
									Description: "Number of top matching results to return per query (default: 1).\nResults are always returned as an array (list), sorted best match first (by cosine\ndistance for `semantic`/`exact`, or by fused relevance score for `hybrid`). Duplicate\nitems are collapsed, so results are distinct: you get `topK` distinct matches unless the\ncollection contains fewer.\n\n- 1: Returns array with single best match: `[{...}]`\n- >1: Returns array with multiple matches: `[{...}, {...}, ...]`\n\nWhen re-ranking is on (the default for `semantic`/`hybrid`), `topK` is still the\nnumber of results returned — re-ranking changes their order, not the count. The\ncandidate pool the LLM chooses from is widened internally to at least 5, so even\n`topK: 1` re-ranks a real pool and returns the single best match.",
									Computed:    true,
									Optional:    true,
									Validators: []validator.Int64{
										int64validator.Between(1, 100),
									},
									Default: int64default.StaticInt64(1),
								},
							},
						},
					},
					"endpoints": schema.ListNestedAttribute{
						Description: "Named HTTP endpoints available to endpoint-source steps.\nEach endpoint must have a unique `name` referenced by the step's `endpointName`.\nRequired when any step uses `source: \"endpoint\"`.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectListType[FunctionConfigEndpointsModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"method": schema.StringAttribute{
									Description: "HTTP method to use.\nAvailable values: \"GET\", \"POST\".",
									Required:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("GET", "POST"),
									},
								},
								"name": schema.StringAttribute{
									Description: "Unique name for this endpoint, referenced by enrichStep.endpointName.",
									Required:    true,
								},
								"url": schema.StringAttribute{
									Description: "Full URL of the endpoint (must be http:// or https://).",
									Required:    true,
								},
								"body_template": schema.StringAttribute{
									Description: "JSON body template for POST requests.\n**Required for POST endpoints.** Must contain the `{value}` placeholder, which is replaced\nwith the extracted source value at runtime.\n\nExample: `bodyTemplate: \"{\\\"query\\\": \\\"{value}\\\", \\\"limit\\\": 10}\"`",
									Optional:    true,
								},
								"headers": schema.StringAttribute{
									Description: "Additional HTTP headers to include in every request, as a JSON object mapping header name to value. In HCL use `jsonencode({ Authorization = \"Bearer <token>\" })` - a raw header line such as `Authorization: Bearer <token>` is rejected at plan time as invalid JSON.",
									Optional:    true,
									CustomType:  jsontypes.NormalizedType{},
								},
								"match_instructions": schema.StringAttribute{
									Description: "Natural-language instructions for LLM agent reasoning.\n\nWhen set, the candidates fetched from the endpoint are passed to an LLM with these\ninstructions, which selects the best match(es) and returns them ranked best-first.\nEach injected result has the shape `{ data, rank, confidence, reasoning? }` (rank is\n1-based, 1 = best).\n\nWhen omitted, the raw fetched value is injected without any LLM involvement.",
									Optional:    true,
								},
								"match_top_k": schema.Int64Attribute{
									Description: "Maximum number of ranked matches to return per source value when `matchInstructions`\nis set (default: 1). Ignored when `matchInstructions` is empty.",
									Computed:    true,
									Optional:    true,
									Validators: []validator.Int64{
										int64validator.Between(1, 100),
									},
									Default: int64default.StaticInt64(1),
								},
								"max_candidates": schema.Int64Attribute{
									Description: "LLM batch size during agent reasoning (default: 50). All candidates — across all\nfetched pages — are scored in batches of this size. Smaller values reduce per-call\ntoken usage; larger values mean fewer LLM calls. Ignored when `matchInstructions`\nis empty.",
									Computed:    true,
									Optional:    true,
									Validators: []validator.Int64{
										int64validator.AtLeast(1),
									},
									Default: int64default.StaticInt64(50),
								},
								"max_pages": schema.Int64Attribute{
									Description: "Maximum number of pages to fetch (default: 10). Acts as a safety cap against\ninfinite pagination loops when the server never returns an empty cursor.",
									Computed:    true,
									Optional:    true,
									Validators: []validator.Int64{
										int64validator.AtLeast(1),
									},
									Default: int64default.StaticInt64(10),
								},
								"next_page_param": schema.StringAttribute{
									Description: "Query parameter name used to pass the cursor on subsequent GET requests, or the\n`{placeholder}` name used in the POST `bodyTemplate` (e.g. `\"cursor\"`,\n`\"pageToken\"`, `\"offset\"`).\n\nMust be set together with `nextPagePath`.",
									Optional:    true,
								},
								"next_page_path": schema.StringAttribute{
									Description: "JMESPath expression applied to each raw response to extract the cursor or token\nfor the next page (e.g. `\"nextCursor\"`, `\"pagination.nextToken\"`). An absent,\nnull, or empty-string result stops pagination. Both string and numeric values are\nsupported — numbers are converted to their decimal string representation before\nbeing forwarded as a query parameter.\n\nMust be set together with `nextPageParam`.\n\n**Supported pagination styles:**\n- **Cursor/token-based** — server returns an opaque token in the response body\n(e.g. `{\"nextCursor\": \"abc123\"}`). Set `nextPagePath: \"nextCursor\"` and the\nplatform forwards it verbatim on the next request.\n- **Server-computed offset/page** — server echoes back the next offset or page\nnumber in the response body (e.g. `{\"nextOffset\": 50}` or `{\"nextPage\": 2}`).\nSet `nextPagePath: \"nextOffset\"` and the platform forwards the value as-is.\n\n**Not supported:**\n- **Client-computed offset** — APIs where the client must compute `offset += limit`\nitself (e.g. `?offset=0&limit=50` with no next-offset in the response). Workaround:\nask the API provider to return the next offset in the response body, or bake a\nfixed page size into the URL and use a server-side cursor instead.\n- **Client-computed page number** — APIs where the client increments `?page=N`\nitself with no next-page value in the response. Same workaround applies.\n- **Link header** — `Link: <url>; rel=\"next\"` in HTTP response headers. The\nplatform only inspects the response body.",
									Optional:    true,
								},
								"query_param": schema.StringAttribute{
									Description: "Query parameter name used to pass the extracted source value.\n**Required for GET endpoints.** The value is URL-encoded and appended as `?{queryParam}={sourceValue}`.\n\nExample: `queryParam: \"q\"` → `GET /products?q=blue+widget`",
									Optional:    true,
								},
								"response_path": schema.StringAttribute{
									Description: "JMESPath expression applied to the response body to extract the enrichment value.\nOmit to use the entire response body as the result.\n\n**For agent reasoning:** use a wildcard projection (e.g. `items[*]` or `results[*].data`)\nso the endpoint's list of candidates is flattened into an array before being passed to the LLM.\nA non-wildcard path (e.g. `data.product`) extracts a single value treated as one candidate.\n\n**Response size:** the platform reads at most 50 MB of the response body before decoding,\nregardless of the Content-Length header.",
									Optional:    true,
								},
							},
						},
					},
				},
			},
			"function": schema.SingleNestedAttribute{
				Description: "V3 read-side union. Same shape as the shared `Function` union but with\n`classify` in place of `route`. Legacy `transform` and `analyze` functions\nremain readable via V3.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[FunctionFunctionModel](ctx),
				Attributes: map[string]schema.Attribute{
					"email_address": schema.StringAttribute{
						Description: "Email address automatically created by bem. You can forward emails with or without attachments, to be transformed.",
						Computed:    true,
					},
					"function_id": schema.StringAttribute{
						Description: "Unique identifier of function.",
						Computed:    true,
					},
					"function_name": schema.StringAttribute{
						Description: "Name of function. Must be UNIQUE on a per-environment basis.",
						Computed:    true,
					},
					"output_schema": schema.StringAttribute{
						Description: "Desired output structure defined in standard JSON Schema convention.",
						Computed:    true,
						CustomType:  jsontypes.NormalizedType{},
					},
					"output_schema_name": schema.StringAttribute{
						Description: "Name of output schema object.",
						Computed:    true,
					},
					"tabular_chunking_enabled": schema.BoolAttribute{
						Description: "Whether tabular chunking is enabled on the pipeline. This processes tables in CSV/Excel in row batches, rather than all rows at once.",
						Computed:    true,
					},
					"type": schema.StringAttribute{
						Description: `Available values: "transform", "extract", "analyze", "classify", "send", "split", "join", "payload_shaping", "enrich", "parse", "render", "evaluation", "read_memory", "write_memory".`,
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"transform",
								"extract",
								"analyze",
								"classify",
								"send",
								"split",
								"join",
								"payload_shaping",
								"enrich",
								"parse",
								"render",
								"evaluation",
								"read_memory",
								"write_memory",
							),
						},
					},
					"version_num": schema.Int64Attribute{
						Description: "Version number of function.",
						Computed:    true,
					},
					"audit": schema.SingleNestedAttribute{
						Description: "Audit trail information for the function.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionAuditModel](ctx),
						Attributes: map[string]schema.Attribute{
							"function_created_by": schema.SingleNestedAttribute{
								Description: "Information about who created the function.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[FunctionFunctionAuditFunctionCreatedByModel](ctx),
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
							"function_last_updated_by": schema.SingleNestedAttribute{
								Description: "Information about who last updated the function.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[FunctionFunctionAuditFunctionLastUpdatedByModel](ctx),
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
							"version_created_by": schema.SingleNestedAttribute{
								Description: "Information about who created the current version.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[FunctionFunctionAuditVersionCreatedByModel](ctx),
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
						Description: "Display name of function. Human-readable name to help you identify the function.",
						Computed:    true,
					},
					"tags": schema.ListAttribute{
						Description: "Array of tags to categorize and organize functions.",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"used_in_workflows": schema.ListNestedAttribute{
						Description: "List of workflows that use this function.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectListType[FunctionFunctionUsedInWorkflowsModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"current_version_num": schema.Int64Attribute{
									Description: "Current version number of workflow, provided for reference - compare to usedInWorkflowVersionNums to see whether the current version of the workflow uses this function version.",
									Computed:    true,
								},
								"used_in_workflow_version_nums": schema.ListAttribute{
									Description: "Version numbers of workflows that this function version is used in.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.Int64](ctx),
									ElementType: types.Int64Type,
								},
								"workflow_id": schema.StringAttribute{
									Description: "Unique identifier of workflow.",
									Computed:    true,
								},
								"workflow_name": schema.StringAttribute{
									Description: "Name of workflow.",
									Computed:    true,
								},
							},
						},
					},
					"enable_bounding_boxes": schema.BoolAttribute{
						Description: "Whether bounding box extraction is enabled. Applies to vision input types\n(pdf, png, jpeg, heic, heif, webp) that dispatch through the analyze path.\nWhen true, the function returns the document regions (page, coordinates) from which each\nfield was extracted.",
						Computed:    true,
					},
					"super_extract": schema.BoolAttribute{
						Description: "Whether super extract is enabled. When true, a PDF of five or more pages is extracted in\npage chunks, and each chunk runs with context read from the whole document. A PDF too\nshort to split, an output schema with no top-level array field, any other file type, and\na function with `enableBoundingBoxes` set all extract on the standard path instead.",
						Computed:    true,
					},
					"classifications": schema.ListNestedAttribute{
						Description: "List of classifications a classify function can produce. Shares the underlying route list shape.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectListType[FunctionFunctionClassificationsModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									Computed: true,
								},
								"description": schema.StringAttribute{
									Computed: true,
								},
								"function_id": schema.StringAttribute{
									Computed: true,
								},
								"function_name": schema.StringAttribute{
									Computed: true,
								},
								"is_error_fallback": schema.BoolAttribute{
									Computed: true,
								},
								"origin": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[FunctionFunctionClassificationsOriginModel](ctx),
									Attributes: map[string]schema.Attribute{
										"email": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[FunctionFunctionClassificationsOriginEmailModel](ctx),
											Attributes: map[string]schema.Attribute{
												"patterns": schema.ListAttribute{
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
											},
										},
									},
								},
								"regex": schema.SingleNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectType[FunctionFunctionClassificationsRegexModel](ctx),
									Attributes: map[string]schema.Attribute{
										"patterns": schema.ListAttribute{
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
									},
								},
							},
						},
					},
					"description": schema.StringAttribute{
						Description: "Description of classifier. Can be used to provide additional context on classifier's purpose and expected inputs.",
						Computed:    true,
					},
					"native_visual_input": schema.BoolAttribute{
						Description: "When true, image and PDF inputs are sent directly to the model for\nrouting instead of being OCR'd to text first. Defaults to true for new\nclassify functions and false for the legacy route type.",
						Computed:    true,
					},
					"destination_type": schema.StringAttribute{
						Description: "Destination type for a Send function.\nAvailable values: \"webhook\", \"s3\", \"google_drive\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"webhook",
								"s3",
								"google_drive",
							),
						},
					},
					"google_drive_folder_id": schema.StringAttribute{
						Description: "Google Drive folder ID. Present when destinationType is google_drive. Managed via Paragon OAuth.",
						Computed:    true,
					},
					"s3_bucket": schema.StringAttribute{
						Description: "S3 bucket to upload the payload to. Present when destinationType is s3.",
						Computed:    true,
					},
					"s3_prefix": schema.StringAttribute{
						Description: "S3 key prefix (folder path). Optional, present when destinationType is s3.",
						Computed:    true,
					},
					"webhook_signing_enabled": schema.BoolAttribute{
						Description: "Whether webhook payloads are signed with an HMAC-SHA256 `bem-signature` header.",
						Computed:    true,
					},
					"webhook_url": schema.StringAttribute{
						Description: "Webhook URL to POST the payload to. Present when destinationType is webhook.",
						Computed:    true,
					},
					"split_type": schema.StringAttribute{
						Description: "The method used to split pages.\nAvailable values: \"print_page\", \"semantic_page\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("print_page", "semantic_page"),
						},
					},
					"print_page_split_config": schema.SingleNestedAttribute{
						Description: "Configuration for print page splitting.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionPrintPageSplitConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"next_function_id": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"semantic_page_split_config": schema.SingleNestedAttribute{
						Description: "Configuration for semantic page splitting.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionSemanticPageSplitConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"item_classes": schema.ListNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectListType[FunctionFunctionSemanticPageSplitConfigItemClassesModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"name": schema.StringAttribute{
											Computed: true,
										},
										"description": schema.StringAttribute{
											Computed: true,
										},
										"next_function_id": schema.StringAttribute{
											Description: "The unique ID of the function you want to use for this item class.",
											Computed:    true,
										},
										"next_function_name": schema.StringAttribute{
											Description: "The unique name of the function you want to use for this item class.",
											Computed:    true,
										},
									},
								},
							},
						},
					},
					"join_type": schema.StringAttribute{
						Description: "The type of join to perform.\nAvailable values: \"standard\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("standard"),
						},
					},
					"shaping_schema": schema.StringAttribute{
						Description: "JMESPath expression that defines how to transform and customize the input payload structure.\nPayload shaping allows you to extract, reshape, and reorganize data from complex input payloads\ninto a simplified, standardized output format. Use JMESPath syntax to select specific fields,\nperform calculations, and create new data structures tailored to your needs.",
						Computed:    true,
					},
					"config": schema.SingleNestedAttribute{
						Description: "Configuration for an enrich function.\n\n**How Enrich Functions Work:**\n\nEnrich functions augment JSON input with data from external sources. They take JSON input\n(typically from a previous function), extract specified fields, fetch or search for matching\ndata, and inject the results back into the JSON.\n\n**Data Sources:**\n- **Collections** (`source: \"collection\"`): Vector/keyword search against a BEM collection.\nBest for semantic matching against pre-indexed documents.\n- **Endpoints** (`source: \"endpoint\"`): HTTP call to any user-provided REST API.\nBest for looking up live data from CRMs, ERPs, or other external systems.\nOptionally uses LLM agent reasoning to rank candidates returned by the endpoint.\n\n**Input Requirements:**\n- Must receive JSON input (typically from a previous function's output)\n\n**Example Use Cases:**\n- Match product descriptions to SKU codes from a product catalog collection\n- Enrich customer data with account details from a CRM endpoint\n- Use LLM agent reasoning to fuzzy-match line item descriptions to catalog products\n\n**Configuration:**\n- Define named endpoints (for endpoint-source steps)\n- Define one or more enrichment steps; steps are executed sequentially",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"steps": schema.ListNestedAttribute{
								Description: "Array of enrichment steps to execute sequentially.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectListType[FunctionFunctionConfigStepsModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"source_field": schema.StringAttribute{
											Description: "JMESPath expression to extract source data.\nCan extract a single value or an array. Each extracted value is looked up independently.",
											Computed:    true,
										},
										"target_field": schema.StringAttribute{
											Description: "Field path where enriched results should be placed.\nUse simple field names (e.g., \"enriched_products\").\nResults are always injected as an array (list), regardless of topK value.",
											Computed:    true,
										},
										"collection_name": schema.StringAttribute{
											Description: "Name of the collection to search against.\nRequired when `source` is `\"collection\"`. The collection must exist and contain items.\nSupports hierarchical paths when used with `includeSubcollections`.",
											Computed:    true,
										},
										"endpoint_name": schema.StringAttribute{
											Description: "Name of an endpoint defined in `enrichConfig.endpoints`.\nRequired when `source` is `\"endpoint\"`.",
											Computed:    true,
										},
										"include_score": schema.BoolAttribute{
											Description: "Whether to include retrieval scores in results.\n\nWhen enabled, each result includes a `score` field and a `scoreType` identifying the\nmetric:\n- `\"cosineDistance\"` (semantic): 0.0 (perfect match) to 2.0 (completely dissimilar) — lower is better.\n- `\"hybridScore\"` (hybrid): an RRF score mapped onto cosine distance's 0–2 scale — lower is better (0.0 = top of both rankings).",
											Computed:    true,
										},
										"include_subcollections": schema.BoolAttribute{
											Description: "When true, searches all collections under the hierarchical path.\nFor example, \"customers\" will match \"customers\", \"customers.premium\", etc.",
											Computed:    true,
										},
										"score_threshold": schema.Float64Attribute{
											Description: "Maximum cosine distance threshold for filtering results (default: 0.6).\nResults with cosine distance above this threshold are excluded.\n\n**Applies to `semantic` and `hybrid` search modes.** For `hybrid`, the Reciprocal Rank\nFusion score is mapped onto the same 0–2 dissimilarity scale as cosine distance, so a\nsingle threshold works for both. `exact` uses keyword matching and ignores this setting.\nNote the default `0.6` is calibrated for cosine distance and is relatively strict for\nhybrid.\n\nCosine distance ranges from 0.0 (identical) to 2.0 (opposite):\n- 0.0 - 0.3: Very similar (strict threshold, high-quality matches only)\n- 0.3 - 0.6: Reasonably similar (moderate threshold)\n- 0.6 - 1.0: Loosely related (lenient threshold)\n- > 1.0: Rarely useful — allows nearly unrelated results\n\nFor most semantic search use cases, good matches typically fall in the 0.2 - 0.5 range.",
											Computed:    true,
											Validators: []validator.Float64{
												float64validator.Between(0, 2),
											},
											Default: float64default.StaticFloat64(0.6),
										},
										"search_mode": schema.StringAttribute{
											Description: "Search mode to use for enrichment (default: \"semantic\").\n\n**semantic**: Vector similarity search using dense embeddings. Best for finding conceptually similar items.\n- Use for: Product descriptions, natural language content\n- Example: \"red sports car\" matches \"crimson convertible automobile\"\n\n**exact**: Exact keyword matching using PostgreSQL text search. Best for exact identifiers.\n- Use for: SKU numbers, routing numbers, account IDs, exact tags\n- Example: \"SKU-12345\" only matches items containing that exact text\n\n**hybrid**: Fuses the dense (semantic) and sparse (keyword) rankings with weighted\nReciprocal Rank Fusion (k=60, 0.5 dense / 0.5 sparse). Because RRF combines rank\npositions rather than raw scores, semantic meaning and exact-token overlap contribute\non the same scale.\n- Use for: Tags, categories, partial identifiers\n- Example: Balances semantic meaning with exact keyword matching\nAvailable values: \"semantic\", \"exact\", \"hybrid\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"semantic",
													"exact",
													"hybrid",
												),
											},
											Default: stringdefault.StaticString("semantic"),
										},
										"source": schema.StringAttribute{
											Description: "Where to fetch enrichment data from (default: `\"collection\"`).\n\n- `\"collection\"`: Vector/keyword search against a BEM collection. Requires `collectionName`.\n- `\"endpoint\"`: HTTP call to a named endpoint defined in `enrichConfig.endpoints`. Requires `endpointName`.\nAvailable values: \"collection\", \"endpoint\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("collection", "endpoint"),
											},
											Default: stringdefault.StaticString("collection"),
										},
										"top_k": schema.Int64Attribute{
											Description: "Number of top matching results to return per query (default: 1).\nResults are always returned as an array (list), sorted best match first (by cosine\ndistance for `semantic`/`exact`, or by fused relevance score for `hybrid`). Duplicate\nitems are collapsed, so results are distinct: you get `topK` distinct matches unless the\ncollection contains fewer.\n\n- 1: Returns array with single best match: `[{...}]`\n- >1: Returns array with multiple matches: `[{...}, {...}, ...]`\n\nWhen re-ranking is on (the default for `semantic`/`hybrid`), `topK` is still the\nnumber of results returned — re-ranking changes their order, not the count. The\ncandidate pool the LLM chooses from is widened internally to at least 5, so even\n`topK: 1` re-ranks a real pool and returns the single best match.",
											Computed:    true,
											Validators: []validator.Int64{
												int64validator.Between(1, 100),
											},
											Default: int64default.StaticInt64(1),
										},
									},
								},
							},
							"endpoints": schema.ListNestedAttribute{
								Description: "Named HTTP endpoints available to endpoint-source steps.\nEach endpoint must have a unique `name` referenced by the step's `endpointName`.\nRequired when any step uses `source: \"endpoint\"`.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectListType[FunctionFunctionConfigEndpointsModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"method": schema.StringAttribute{
											Description: "HTTP method to use.\nAvailable values: \"GET\", \"POST\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("GET", "POST"),
											},
										},
										"name": schema.StringAttribute{
											Description: "Unique name for this endpoint, referenced by enrichStep.endpointName.",
											Computed:    true,
										},
										"url": schema.StringAttribute{
											Description: "Full URL of the endpoint (must be http:// or https://).",
											Computed:    true,
										},
										"body_template": schema.StringAttribute{
											Description: "JSON body template for POST requests.\n**Required for POST endpoints.** Must contain the `{value}` placeholder, which is replaced\nwith the extracted source value at runtime.\n\nExample: `bodyTemplate: \"{\\\"query\\\": \\\"{value}\\\", \\\"limit\\\": 10}\"`",
											Computed:    true,
										},
										"headers": schema.StringAttribute{
											Description: "Additional HTTP headers to include in every request, as a JSON object mapping header name to value. In HCL use `jsonencode({ Authorization = \"Bearer <token>\" })` - a raw header line such as `Authorization: Bearer <token>` is rejected at plan time as invalid JSON.",
											Computed:    true,
											CustomType:  jsontypes.NormalizedType{},
										},
										"match_instructions": schema.StringAttribute{
											Description: "Natural-language instructions for LLM agent reasoning.\n\nWhen set, the candidates fetched from the endpoint are passed to an LLM with these\ninstructions, which selects the best match(es) and returns them ranked best-first.\nEach injected result has the shape `{ data, rank, confidence, reasoning? }` (rank is\n1-based, 1 = best).\n\nWhen omitted, the raw fetched value is injected without any LLM involvement.",
											Computed:    true,
										},
										"match_top_k": schema.Int64Attribute{
											Description: "Maximum number of ranked matches to return per source value when `matchInstructions`\nis set (default: 1). Ignored when `matchInstructions` is empty.",
											Computed:    true,
											Validators: []validator.Int64{
												int64validator.Between(1, 100),
											},
											Default: int64default.StaticInt64(1),
										},
										"max_candidates": schema.Int64Attribute{
											Description: "LLM batch size during agent reasoning (default: 50). All candidates — across all\nfetched pages — are scored in batches of this size. Smaller values reduce per-call\ntoken usage; larger values mean fewer LLM calls. Ignored when `matchInstructions`\nis empty.",
											Computed:    true,
											Validators: []validator.Int64{
												int64validator.AtLeast(1),
											},
											Default: int64default.StaticInt64(50),
										},
										"max_pages": schema.Int64Attribute{
											Description: "Maximum number of pages to fetch (default: 10). Acts as a safety cap against\ninfinite pagination loops when the server never returns an empty cursor.",
											Computed:    true,
											Validators: []validator.Int64{
												int64validator.AtLeast(1),
											},
											Default: int64default.StaticInt64(10),
										},
										"next_page_param": schema.StringAttribute{
											Description: "Query parameter name used to pass the cursor on subsequent GET requests, or the\n`{placeholder}` name used in the POST `bodyTemplate` (e.g. `\"cursor\"`,\n`\"pageToken\"`, `\"offset\"`).\n\nMust be set together with `nextPagePath`.",
											Computed:    true,
										},
										"next_page_path": schema.StringAttribute{
											Description: "JMESPath expression applied to each raw response to extract the cursor or token\nfor the next page (e.g. `\"nextCursor\"`, `\"pagination.nextToken\"`). An absent,\nnull, or empty-string result stops pagination. Both string and numeric values are\nsupported — numbers are converted to their decimal string representation before\nbeing forwarded as a query parameter.\n\nMust be set together with `nextPageParam`.\n\n**Supported pagination styles:**\n- **Cursor/token-based** — server returns an opaque token in the response body\n(e.g. `{\"nextCursor\": \"abc123\"}`). Set `nextPagePath: \"nextCursor\"` and the\nplatform forwards it verbatim on the next request.\n- **Server-computed offset/page** — server echoes back the next offset or page\nnumber in the response body (e.g. `{\"nextOffset\": 50}` or `{\"nextPage\": 2}`).\nSet `nextPagePath: \"nextOffset\"` and the platform forwards the value as-is.\n\n**Not supported:**\n- **Client-computed offset** — APIs where the client must compute `offset += limit`\nitself (e.g. `?offset=0&limit=50` with no next-offset in the response). Workaround:\nask the API provider to return the next offset in the response body, or bake a\nfixed page size into the URL and use a server-side cursor instead.\n- **Client-computed page number** — APIs where the client increments `?page=N`\nitself with no next-page value in the response. Same workaround applies.\n- **Link header** — `Link: <url>; rel=\"next\"` in HTTP response headers. The\nplatform only inspects the response body.",
											Computed:    true,
										},
										"query_param": schema.StringAttribute{
											Description: "Query parameter name used to pass the extracted source value.\n**Required for GET endpoints.** The value is URL-encoded and appended as `?{queryParam}={sourceValue}`.\n\nExample: `queryParam: \"q\"` → `GET /products?q=blue+widget`",
											Computed:    true,
										},
										"response_path": schema.StringAttribute{
											Description: "JMESPath expression applied to the response body to extract the enrichment value.\nOmit to use the entire response body as the result.\n\n**For agent reasoning:** use a wildcard projection (e.g. `items[*]` or `results[*].data`)\nso the endpoint's list of candidates is flattened into an array before being passed to the LLM.\nA non-wildcard path (e.g. `data.product`) extracts a single value treated as one candidate.\n\n**Response size:** the platform reads at most 50 MB of the response body before decoding,\nregardless of the Content-Length header.",
											Computed:    true,
										},
									},
								},
							},
						},
					},
					"extra_config": schema.SingleNestedAttribute{
						Description: "Cross-cutting toggles for Parse functions. Mirrors the `extraConfig`\nsurface on Extract / Join — separated from `parseConfig` so the per-call\nParse output shape stays distinct from operator-level execution flags.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionExtraConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"enable_bounding_boxes": schema.BoolAttribute{
								Description: "When true, return per-section and per-entity-mention coordinates in\nthe parse event's `fieldBoundingBoxes` map (same shape as Extract:\nJSON Pointer key → array of `{page, left, top, width, height}` with\ncoordinates normalized to [0, 1]). Keys are `/sections/{N}` and\n`/entities/{N}/occurrences/{M}` into the parse output. Only applies\nto the open-ended discovery path (no `schema`) and to vision input\ntypes. Bedrock-backed parse functions silently return an empty map\n(no native bbox support). Defaults to false.",
								Computed:    true,
							},
						},
					},
					"parse_config": schema.SingleNestedAttribute{
						Description: "Per-version configuration for a Parse function.\n\nParse renders document pages (PDF, image) via vision LLM and emits\nstructured JSON. The two toggles below independently control entity\nextraction (a per-call output concern) and cross-document memory\nlinking (an environment-wide concern).",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionParseConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"default_bucket": schema.StringAttribute{
								Description: "Optional bucket NAME that parse-extracted entities land in when no\ncall-level bucket is supplied. Lower precedence than a call-level bucket,\nhigher than the account+environment default.",
								Computed:    true,
							},
							"extract_entities": schema.BoolAttribute{
								Description: "When true, extract named entities (people, organizations, products,\nstudies, identifiers, etc.) and the relationships between them, and\ndedupe by canonical name within the document. When false, only\n`sections[]` is extracted; `entities[]` and `relationships[]` come\nback empty in the parse output. Defaults to true.",
								Computed:    true,
							},
							"link_across_documents": schema.BoolAttribute{
								Description: "When true, link this document's entities to entities seen in earlier\ndocuments in this environment, building one canonical record per\nreal-world thing across the corpus. Visible in the Memory tab and\nqueryable via `POST /v3/fs` (op=find / open / xref). Doesn't change\nthis call's parse output. Requires `extractEntities=true`. Defaults\nto true.",
								Computed:    true,
							},
							"schema": schema.StringAttribute{
								Description: "Optional JSONSchema. When provided, each chunk performs schema-guided\nextraction. When absent, chunks perform open-ended discovery and\nreturn sections, entities, and relationships per the discovery\nschema.",
								Computed:    true,
								CustomType:  jsontypes.NormalizedType{},
							},
						},
					},
					"render_config": schema.SingleNestedAttribute{
						Description: "Per-version configuration for a Render function.\n\nRender emits a `.docx` from schema-typed JSON by composing the JSON into a\n`.docx` template. The template document is stored server-side; this response\nexposes only the contract derived from it. Schema validation runs internally\nin the ML service against the bundled core schema; no customer-supplied\nschema rides this surface.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionRenderConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"template": schema.SingleNestedAttribute{
								Description: "The uploaded template: its filename, a short-lived presigned download URL,\nand the placeholder/style contract derived from it. Absent on configs\ncreated before template capture existed.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[FunctionFunctionRenderConfigTemplateModel](ctx),
								Attributes: map[string]schema.Attribute{
									"download_url": schema.StringAttribute{
										Description: "Short-lived presigned URL to download the stored `.docx`. The private\nstorage location is never exposed.",
										Computed:    true,
									},
									"list_kinds": schema.ListAttribute{
										Description: "Supported list kinds (`decimal`, `bullet`) the template's `numbering.xml`\ndefines an `abstractNum` for. Empty means the template can hold no list, so\nany list primitive will fail at render.",
										Computed:    true,
										Validators: []validator.List{
											listvalidator.ValueStringsAre(
												stringvalidator.OneOfCaseInsensitive("decimal", "bullet"),
											),
										},
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"name": schema.StringAttribute{
										Description: "Original filename of the uploaded template (e.g. `contract.docx`), echoed\nback for display. Absent on templates uploaded before the filename was\ncaptured.",
										Computed:    true,
									},
									"placeholders": schema.SingleNestedAttribute{
										Description: "The placeholder contract a Render template declares, grouped by how each\nplaceholder is filled. Derived from the template at create/update time by\nscanning its `docxtpl` tags; not user-supplied.\n\n- `stringKeys`: bare string placeholders (`{{ key }}`) filled with a single\nvalue.\n- `blockKeys`: wrapped-primitive placeholders (`{{p key }}`) — bind one core\nprimitive (paragraph, table, image, or list). The placeholder's own\nparagraph dissolves and is replaced by the rendered subdocument's blocks,\nrather than substituting text inline.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[FunctionFunctionRenderConfigTemplatePlaceholdersModel](ctx),
										Attributes: map[string]schema.Attribute{
											"block_keys": schema.ListAttribute{
												Computed:    true,
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
											"string_keys": schema.ListAttribute{
												Computed:    true,
												CustomType:  customfield.NewListType[types.String](ctx),
												ElementType: types.StringType,
											},
										},
									},
									"style_ids": schema.ListAttribute{
										Description: "Paragraph/character style IDs the uploaded template defines and the\nrendered output can reference. Derived from the template's `styles.xml` at\ncreate/update time.",
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"table_style_ids": schema.ListAttribute{
										Description: "Style IDs whose type is table — the styles a `table` primitive's required\n`styleId` can name. Empty means the template defines no table style, so any\ntable primitive will fail at render.",
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
								},
							},
						},
					},
					"write_memory_config": schema.SingleNestedAttribute{
						Description: "The kind and kind version the function saves entries under. Omitted when\nbem cannot resolve the stored kind version.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[FunctionFunctionWriteMemoryConfigModel](ctx),
						Attributes: map[string]schema.Attribute{
							"kind_name": schema.StringAttribute{
								Description: "Name of the kind. An unknown kind returns `400` with `MEMORY_KIND_NOT_FOUND`.",
								Computed:    true,
							},
							"kind_version_num": schema.Int64Attribute{
								Description: "Number of the kind version, 1 or greater. An unknown version returns `400` with `MEMORY_KIND_VERSION_NOT_FOUND`.",
								Computed:    true,
							},
						},
					},
				},
			},
		},
	}
}

func (r *FunctionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *FunctionResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
