// Code generated from the Davix H2I API contract 3.0.0. DO NOT EDIT.

package h2i

import "context"

// AccountAPI holds the account calls.
type AccountAPI struct{ client *Client }

// Account returns the account calls.
func (c *Client) Account() *AccountAPI {
	return &AccountAPI{c}
}

// Activity calls GET /v1/account/activity: Everything that happened on the customer account, newest first: sign-ins (device, app, address), sign-outs, API key changes, profile changes, privacy requests.
//
//	type: string [all|signin|keys|plan|profile|privacy]
//	limit: integer
//	before: integer
func (a *AccountAPI) Activity(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "account.activity", params, options...)
}

// Billing calls GET /v1/account/billing: The customer's billing history and the plans they can move to, read from the membership site with the exact pages to land on.
func (a *AccountAPI) Billing(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "account.billing", params, options...)
}

// Get calls GET /v1/account: The authenticated customer's own real profile: name, email, status and creation date.
func (a *AccountAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "account", params, options...)
}

// Privacy calls GET /v1/account/privacy: The customer's open and past privacy requests (download my data, delete my account).
func (a *AccountAPI) Privacy(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "account.privacy", params, options...)
}

// RequestPrivacy calls POST /v1/account/privacy: Open a privacy request: download my data, or delete my account. You get an email with a confirmation link.
//
//	type (required): string [export|erase]
func (a *AccountAPI) RequestPrivacy(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "account.privacy.request", params, options...)
}

// AiAPI holds the ai calls.
type AiAPI struct{ client *Client }

// Ai returns the ai calls.
func (c *Client) Ai() *AiAPI {
	return &AiAPI{c}
}

// Capabilities returns the ai.capabilities calls.
func (a *AiAPI) Capabilities() *AiCapabilitiesAPI {
	return &AiCapabilitiesAPI{a.client}
}

// Content returns the ai.content calls.
func (a *AiAPI) Content() *AiContentAPI {
	return &AiContentAPI{a.client}
}

// Documents returns the ai.documents calls.
func (a *AiAPI) Documents() *AiDocumentsAPI {
	return &AiDocumentsAPI{a.client}
}

// Enhancement returns the ai.enhancement calls.
func (a *AiAPI) Enhancement() *AiEnhancementAPI {
	return &AiEnhancementAPI{a.client}
}

// Extraction returns the ai.extraction calls.
func (a *AiAPI) Extraction() *AiExtractionAPI {
	return &AiExtractionAPI{a.client}
}

// Generation returns the ai.generation calls.
func (a *AiAPI) Generation() *AiGenerationAPI {
	return &AiGenerationAPI{a.client}
}

// Images returns the ai.images calls.
func (a *AiAPI) Images() *AiImagesAPI {
	return &AiImagesAPI{a.client}
}

// Models returns the ai.models calls.
func (a *AiAPI) Models() *AiModelsAPI {
	return &AiModelsAPI{a.client}
}

// Ocr returns the ai.ocr calls.
func (a *AiAPI) Ocr() *AiOcrAPI {
	return &AiOcrAPI{a.client}
}

// Analyze calls POST /v1/ai/analyze: Analyze (generic task runner)
//
//	task (required): string
//	files: file
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiAPI) Analyze(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.analyze", params, options...)
}

// Chat calls POST /v1/ai/chat: Chat
//
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	messages (required): array
//	generation: object
//	presetId: string
//	validate_only: boolean
//	app: string
func (a *AiAPI) Chat(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.chat", params, options...)
}

// Generate calls POST /v1/ai/generate: Generate (image)
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions (required): string
//	n: integer
//	aspect_ratio: string [1:1|16:9|9:16|4:3|3:4|3:2|2:3|21:9]
//	size: string [512|1K|2K]
//	output_format: string [png|jpeg|webp]
//	negative_prompt: string
//	style: string
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiAPI) Generate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generate", params, options...)
}

// AiCapabilitiesAPI holds the ai.capabilities calls.
type AiCapabilitiesAPI struct{ client *Client }

// Get calls GET /v1/ai/capabilities/{feature}: Feature capability
//
//	feature (required): string
func (a *AiCapabilitiesAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.capabilities.{feature}", params, options...)
}

// List calls GET /v1/ai/capabilities: AI capabilities
func (a *AiCapabilitiesAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.capabilities", params, options...)
}

// AiContentAPI holds the ai.content calls.
type AiContentAPI struct{ client *Client }

// AltText calls POST /v1/ai/content/alt-text: Image alt text
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	max_length: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiContentAPI) AltText(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.alt-text", params, options...)
}

// Caption calls POST /v1/ai/content/caption: Captions
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	max_length: integer
//	hashtags: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Caption(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.caption", params, options...)
}

// CoverLetter calls POST /v1/ai/content/cover-letter: Cover letter writer
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [professional|friendly|enthusiastic|confident|formal]
//	words: integer
//	job_title: string
//	company: string
//	applicant_name: string
//	recipient: string
//	emphasize: array
//	format: string [plain|html]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) CoverLetter(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.cover-letter", params, options...)
}

// Document calls POST /v1/ai/content/document: Document writer
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	kind: string [letter|report|article|proposal|memo|essay|press-release|policy|other]
//	tone: string [neutral|friendly|professional|persuasive|playful]
//	words: integer
//	headings: boolean
//	audience: string
//	title: string
//	include_summary: boolean
//	format: string [markdown|plain|html]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Document(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.document", params, options...)
}

// DocumentDescription calls POST /v1/ai/content/document-description: Document description
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	max_length: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	output: string [separate|combined]
//	async: boolean
func (a *AiContentAPI) DocumentDescription(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.document-description", params, options...)
}

// EmailReply calls POST /v1/ai/content/email-reply: Reply to an email
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|apologetic|firm|enthusiastic]
//	length: string [short|medium|long]
//	points: array
//	sender_name: string
//	recipient_name: string
//	sign_off: string
//	include_subject: boolean
//	variants: integer
//	format: string [plain|html]
//	max_length: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) EmailReply(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.email-reply", params, options...)
}

// HtmlDesign calls POST /v1/ai/content/html-design: Design to HTML
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	style: string [stylesheet|inline]
//	responsive: boolean
//	lang: string
//	page_title: string
//	semantic: boolean
//	placeholder_images: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiContentAPI) HtmlDesign(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.html-design", params, options...)
}

// Listing calls POST /v1/ai/content/listing: Marketplace listing
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	platform: string [generic|ebay|etsy|amazon|facebook|olx|vinted]
//	condition: string [new|like-new|good|fair|for-parts]
//	tone: string [neutral|friendly|professional|persuasive|playful]
//	price: string
//	currency: string
//	tags: integer
//	bullets: integer
//	location: string
//	keywords: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Listing(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.listing", params, options...)
}

// ProductDescription calls POST /v1/ai/content/product-description: Product description from images
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	max_length: integer
//	product_name: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) ProductDescription(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.product-description", params, options...)
}

// Quiz calls POST /v1/ai/content/quiz: Quiz and flashcards
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	type: string [multiple_choice|true_false|short_answer|flashcards|mixed]
//	count: integer
//	difficulty: string [easy|medium|hard|mixed]
//	choices: integer
//	shuffle: boolean
//	export: string [none|csv|json|anki]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Quiz(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.quiz", params, options...)
}

// Seo calls POST /v1/ai/content/seo: SEO metadata
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	target_keyword: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Seo(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.seo", params, options...)
}

// Slides calls POST /v1/ai/content/slides: Slides from a document
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	slides: integer
//	bullets: integer
//	notes: boolean
//	audience: string
//	title_slide: boolean
//	tone: string [neutral|friendly|professional|persuasive|playful]
//	max_words_per_bullet: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Slides(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.slides", params, options...)
}

// SocialPost calls POST /v1/ai/content/social-post: Social post from media
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	platform: string [twitter|linkedin|facebook|instagram|threads|generic]
//	hashtags: integer
//	call_to_action: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) SocialPost(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.social-post", params, options...)
}

// Tags calls POST /v1/ai/content/tags: Tags
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	max: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Tags(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.tags", params, options...)
}

// Title calls POST /v1/ai/content/title: Titles
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [neutral|friendly|professional|playful|persuasive]
//	max_length: integer
//	alternatives: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Title(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.title", params, options...)
}

// Translate calls POST /v1/ai/content/translate: Translate text
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	target_language (required): string
//	source_language: string
//	formality: string [formal|informal|neutral]
//	glossary: array
//	preserve_placeholders: boolean
//	keep_line_breaks: boolean
//	alternatives: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiContentAPI) Translate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.content.translate", params, options...)
}

// AiDocumentsAPI holds the ai.documents calls.
type AiDocumentsAPI struct{ client *Client }

// ActionItems calls POST /v1/ai/documents/action-items: Extract action items
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	output: string [separate|combined]
//	async: boolean
func (a *AiDocumentsAPI) ActionItems(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.action-items", params, options...)
}

// AnalyzeContract calls POST /v1/ai/documents/analyze-contract: Analyze a contract
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	perspective: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) AnalyzeContract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.analyze-contract", params, options...)
}

// AnalyzeForm calls POST /v1/ai/documents/analyze-form: Analyze forms
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) AnalyzeForm(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.analyze-form", params, options...)
}

// AnalyzeRisks calls POST /v1/ai/documents/analyze-risks: Detect risks and issues
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	domain: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	output: string [separate|combined]
//	async: boolean
func (a *AiDocumentsAPI) AnalyzeRisks(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.analyze-risks", params, options...)
}

// AnalyzeTable calls POST /v1/ai/documents/analyze-table: Analyze tables
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	table_hint: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) AnalyzeTable(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.analyze-table", params, options...)
}

// Chart calls POST /v1/ai/documents/chart: Chart from a request
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	type: string [bar|line|area|scatter|pie|donut|stacked-bar|grouped-bar|histogram]
//	output: string [png|svg]
//	theme: string [light|dark]
//	width: integer
//	height: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Chart(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.chart", params, options...)
}

// Checklist calls POST /v1/ai/documents/checklist: Review documents against a checklist
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	checklist (required): array
//	strictness: string [lenient|normal|strict]
//	pass_threshold: number
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Checklist(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.checklist", params, options...)
}

// Classify calls POST /v1/ai/documents/classify: Classify documents
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	labels: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Classify(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.classify", params, options...)
}

// Column calls POST /v1/ai/documents/column: AI column
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	column_name: string
//	type: string [text|number|category|boolean]
//	categories: array
//	max_rows: integer
//	sheet: string
//	allow_other: boolean
//	reasons: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Column(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.column", params, options...)
}

// Compare calls POST /v1/ai/documents/compare: Compare versions of a document
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	focus: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Compare(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.compare", params, options...)
}

// CompareOffers calls POST /v1/ai/documents/compare-offers: Compare offers
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	criteria: array
//	priorities: string
//	currency: string
//	recommend: boolean
//	period_months: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) CompareOffers(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.compare-offers", params, options...)
}

// Correct calls POST /v1/ai/documents/correct: Correct grammar and spelling
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	mode: string [grammar|spelling|both]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Correct(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.correct", params, options...)
}

// DetectPii calls POST /v1/ai/documents/detect-pii: Detect personal data
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	types: array
//	mask: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) DetectPii(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.detect-pii", params, options...)
}

// DetectType calls POST /v1/ai/documents/detect-type: Detect document type
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) DetectType(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.detect-type", params, options...)
}

// Entities calls POST /v1/ai/documents/entities: Entities and timeline
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	types: array
//	max_entities: integer
//	timeline: boolean
//	min_mentions: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Entities(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.entities", params, options...)
}

// Extract calls POST /v1/ai/documents/extract: Extract key information
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	fields: array
//	include: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Extract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.extract", params, options...)
}

// FillForm calls POST /v1/ai/documents/fill-form: Fill a PDF form
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	flatten: boolean
//	overwrite: boolean
//	only_fields: array
//	skip_fields: array
//	only_verified: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) FillForm(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.fill-form", params, options...)
}

// Formula calls POST /v1/ai/documents/formula: Formula helper
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	dialect: string [excel|sheets|libreoffice]
//	mode: string [write|explain|fix]
//	alternatives: integer
//	locale: string [comma|semicolon]
//	cell_layout: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) Formula(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.formula", params, options...)
}

// Humanize calls POST /v1/ai/documents/humanize: Humanize / change tone
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	tone: string [casual|friendly|professional|formal|confident|simple|warm]
//	strength: string [light|medium|strong]
//	keep_length: boolean
//	audience: string
//	variants: integer
//	avoid: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Humanize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.humanize", params, options...)
}

// Insights calls POST /v1/ai/documents/insights: Data insights
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	max_insights: integer
//	focus: string
//	audience: string
//	charts: boolean
//	sheet: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Insights(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.insights", params, options...)
}

// Keywords calls POST /v1/ai/documents/keywords: Generate keywords
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	max: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Keywords(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.keywords", params, options...)
}

// Localize calls POST /v1/ai/documents/localize: Translate a localization file
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	target_language (required): string
//	source_language: string
//	formality: string [formal|informal|neutral]
//	glossary: array
//	max_entries: integer
//	context: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) Localize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.localize", params, options...)
}

// Metadata calls POST /v1/ai/documents/metadata: Generate metadata
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) Metadata(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.metadata", params, options...)
}

// MindMap calls POST /v1/ai/documents/mind-map: Mind map from a document
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	max_depth: integer
//	max_nodes: integer
//	root: string
//	branches: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) MindMap(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.mind-map", params, options...)
}

// Qa calls POST /v1/ai/documents/qa: Document question answering
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	question (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	answer_style: string [concise|detailed]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	output: string [separate|combined]
//	async: boolean
func (a *AiDocumentsAPI) Qa(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.qa", params, options...)
}

// Rename calls POST /v1/ai/documents/rename: Rename files from their content
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	pattern: string
//	separator: string [_|-| |.]
//	lowercase: boolean
//	max_length: integer
//	keep_extension: boolean
//	rename_files: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Rename(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.rename", params, options...)
}

// ResumeMatch calls POST /v1/ai/documents/resume-match: Match a resume to a job
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text (required): string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	focus: string [all|skills|experience]
//	must_have_weight: number
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) ResumeMatch(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.resume-match", params, options...)
}

// Rewrite calls POST /v1/ai/documents/rewrite: Rewrite documents
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	style: string [formal|casual|concise|friendly|academic|marketing|simplified]
//	target_length: string [shorter|same|longer]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Rewrite(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.rewrite", params, options...)
}

// Split calls POST /v1/ai/documents/split: Split a mixed scan
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	max_documents: integer
//	hints: string
//	names: string [title|type|numbered]
//	gaps: string [keep|drop]
//	number_files: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) Split(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.split", params, options...)
}

// Summarize calls POST /v1/ai/documents/summarize: Summarize documents
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	length: string [short|medium|long]
//	style: string [paragraph|bullets]
//	focus: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	output: string [separate|combined]
//	async: boolean
func (a *AiDocumentsAPI) Summarize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.summarize", params, options...)
}

// Title calls POST /v1/ai/documents/title: Generate a title
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	max_length: integer
//	alternatives: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	output: string [separate|combined]
//	async: boolean
func (a *AiDocumentsAPI) Title(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.title", params, options...)
}

// Transform calls POST /v1/ai/documents/transform: Data from a request
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	to: string [csv|tsv|json|xlsx]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Transform(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.transform", params, options...)
}

// Translate calls POST /v1/ai/documents/translate: Translate documents
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	target_language (required): string
//	source_language: string
//	glossary: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiDocumentsAPI) Translate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.translate", params, options...)
}

// TranslateLayout calls POST /v1/ai/documents/translate-layout: Translate a PDF and keep its layout
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	target_language (required): string
//	source_language: string
//	glossary: array
//	skip_numbers: boolean
//	min_font_size: number
//	dpi: integer
//	remove_original: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiDocumentsAPI) TranslateLayout(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.documents.translate-layout", params, options...)
}

// AiEnhancementAPI holds the ai.enhancement calls.
type AiEnhancementAPI struct{ client *Client }

// Colorize calls POST /v1/ai/enhancement/colorize: AI colorization
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	strength: string [low|medium|high]
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiEnhancementAPI) Colorize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.enhancement.colorize", params, options...)
}

// Deblur calls POST /v1/ai/enhancement/deblur: AI deblurring
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	strength: string [low|medium|high]
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiEnhancementAPI) Deblur(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.enhancement.deblur", params, options...)
}

// Denoise calls POST /v1/ai/enhancement/denoise: AI denoising
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	strength: string [low|medium|high]
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiEnhancementAPI) Denoise(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.enhancement.denoise", params, options...)
}

// Face calls POST /v1/ai/enhancement/face: Face restoration
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	strength: string [low|medium|high]
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiEnhancementAPI) Face(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.enhancement.face", params, options...)
}

// Restore calls POST /v1/ai/enhancement/restore: AI restoration
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	strength: string [low|medium|high]
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiEnhancementAPI) Restore(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.enhancement.restore", params, options...)
}

// Upscale calls POST /v1/ai/enhancement/upscale: AI upscaling
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	scale: number [2|4]
//	strength: string [low|medium|high]
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiEnhancementAPI) Upscale(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.enhancement.upscale", params, options...)
}

// AiExtractionAPI holds the ai.extraction calls.
type AiExtractionAPI struct{ client *Client }

// BankStatement calls POST /v1/ai/extraction/bank-statement: Extract a bank statement
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) BankStatement(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.bank-statement", params, options...)
}

// BusinessCard calls POST /v1/ai/extraction/business-card: Extract a business card
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) BusinessCard(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.business-card", params, options...)
}

// Custom calls POST /v1/ai/extraction/custom: Extract with your own JSON Schema
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	json_schema (required): string
//	strict: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) Custom(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.custom", params, options...)
}

// ExpenseReport calls POST /v1/ai/extraction/expense-report: Expense report
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	currency: string
//	categories: array
//	purpose: string
//	group_by: string [category|date|merchant|none]
//	include_tax: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiExtractionAPI) ExpenseReport(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.expense-report", params, options...)
}

// IdDocument calls POST /v1/ai/extraction/id-document: Extract an ID document
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) IdDocument(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.id-document", params, options...)
}

// Invoice calls POST /v1/ai/extraction/invoice: Extract an invoice
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) Invoice(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.invoice", params, options...)
}

// Payslip calls POST /v1/ai/extraction/payslip: Extract a payslip
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) Payslip(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.payslip", params, options...)
}

// PurchaseOrder calls POST /v1/ai/extraction/purchase-order: Extract a purchase order
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) PurchaseOrder(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.purchase-order", params, options...)
}

// Receipt calls POST /v1/ai/extraction/receipt: Extract a receipt
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) Receipt(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.receipt", params, options...)
}

// Resume calls POST /v1/ai/extraction/resume: Extract a resume/CV
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) Resume(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.resume", params, options...)
}

// ShippingLabel calls POST /v1/ai/extraction/shipping-label: Extract a shipping label
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) ShippingLabel(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.shipping-label", params, options...)
}

// TaxForm calls POST /v1/ai/extraction/tax-form: Extract a tax form
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	mask_ids: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) TaxForm(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.tax-form", params, options...)
}

// UtilityBill calls POST /v1/ai/extraction/utility-bill: Extract a utility bill
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiExtractionAPI) UtilityBill(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.extraction.utility-bill", params, options...)
}

// AiGenerationAPI holds the ai.generation calls.
type AiGenerationAPI struct{ client *Client }

// Background calls POST /v1/ai/generation/background: Background generation
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions (required): string
//	n: integer
//	aspect_ratio: string [1:1|16:9|9:16|4:3|3:4|3:2|2:3|21:9]
//	size: string [512|1K|2K]
//	output_format: string [png|jpeg|webp]
//	keep_subject: boolean
//	style: string
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Background(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.background", params, options...)
}

// Edit calls POST /v1/ai/generation/edit: AI image editing
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions (required): string
//	mode: string [edit|replace-background|remove-object|replace-object|generative-fill]
//	target: string
//	region: object
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Edit(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.edit", params, options...)
}

// Erase calls POST /v1/ai/generation/erase: AI object eraser
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	target: string
//	region: object
//	fill: string [natural|plain]
//	remove_shadows: boolean
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Erase(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.erase", params, options...)
}

// Expand calls POST /v1/ai/generation/expand: Outpainting / image expansion
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	top: integer
//	right: integer
//	bottom: integer
//	left: integer
//	target_aspect_ratio: string [1:1|16:9|9:16|4:3|3:4|3:2|2:3|21:9]
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Expand(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.expand", params, options...)
}

// Generate calls POST /v1/ai/generation/generate: Text to image
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions (required): string
//	n: integer
//	aspect_ratio: string [1:1|16:9|9:16|4:3|3:4|3:2|2:3|21:9]
//	size: string [512|1K|2K]
//	output_format: string [png|jpeg|webp]
//	negative_prompt: string
//	style: string
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Generate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.generate", params, options...)
}

// Logo calls POST /v1/ai/generation/logo: AI logo maker
//
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	name (required): string
//	tagline: string
//	style: string [minimal|modern|playful|elegant|bold|vintage|tech|organic]
//	colors: array
//	symbol: string
//	layout: string [stacked|horizontal|mark-only]
//	background: string [transparent|white|black|color]
//	background_color: string
//	text_color: string
//	font: string [sans|serif|mono|rounded]
//	width: integer
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	async: boolean
func (a *AiGenerationAPI) Logo(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.logo", params, options...)
}

// Portrait calls POST /v1/ai/generation/portrait: Portrait styles
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	n: integer
//	output_format: string [png|jpeg|webp]
//	style: string [professional-headshot|linkedin|passport-style|studio|cinematic|oil-painting|watercolor|anime|cartoon|pencil-sketch|vintage|custom]
//	custom_style: string
//	background: string [keep|neutral|office|outdoor|studio-gray|white|custom]
//	background_note: string
//	outfit: string
//	likeness: string [high|medium]
//	crop: string [head-shoulders|bust|full]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Portrait(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.portrait", params, options...)
}

// Poster calls POST /v1/ai/generation/poster: Poster / banner generation
//
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	title (required): string
//	subtitle: string
//	details: array
//	size: string [a4|a3|letter|tabloid|custom]
//	width: integer
//	height: integer
//	orientation: string [portrait|landscape]
//	text_color: string
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	async: boolean
func (a *AiGenerationAPI) Poster(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.poster", params, options...)
}

// Product calls POST /v1/ai/generation/product: AI product photography
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	n: integer
//	aspect_ratio: string [1:1|16:9|9:16|4:3|3:4|3:2|2:3|21:9]
//	size: string [512|1K|2K]
//	output_format: string [png|jpeg|webp]
//	scene: string
//	background: string [studio-white|gradient|lifestyle|custom]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Product(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.product", params, options...)
}

// RemoveBackground calls POST /v1/ai/generation/remove-background: AI background removal
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	output: string [cutout|mask]
//	tolerance: number
//	feather: number
//	shrink: integer
//	background_color: string
//	trim: boolean
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) RemoveBackground(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.remove-background", params, options...)
}

// Sketch calls POST /v1/ai/generation/sketch: Sketch to image / room redesign / try-on
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	n: integer
//	output_format: string [png|jpeg|webp]
//	mode: string [sketch|room|try-on]
//	style: string
//	keep_layout: boolean
//	strength: string [low|medium|high]
//	room_type: string
//	palette: array
//	garment_note: string
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiGenerationAPI) Sketch(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.sketch", params, options...)
}

// Social calls POST /v1/ai/generation/social: Social media image
//
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	platform: string [instagram-square|instagram-story|twitter|facebook|linkedin|pinterest]
//	headline: string
//	subheadline: string
//	text_position: string [top|center|bottom]
//	text_color: string
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	async: boolean
func (a *AiGenerationAPI) Social(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.social", params, options...)
}

// Style calls POST /v1/ai/generation/style: AI style transfer
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	style: string
//	strength: string [low|medium|high]
//	preserve: string [structure|colors|subject|none]
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *AiGenerationAPI) Style(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.style", params, options...)
}

// Thumbnail calls POST /v1/ai/generation/thumbnail: Thumbnail generation
//
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	title (required): string
//	subtitle: string
//	platform: string [youtube|blog|generic]
//	text_position: string [top|center|bottom]
//	text_color: string
//	n: integer
//	output_format: string [png|jpeg|webp]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	async: boolean
func (a *AiGenerationAPI) Thumbnail(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.thumbnail", params, options...)
}

// Variations calls POST /v1/ai/generation/variations: Image variations
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	instructions: string
//	n: integer
//	aspect_ratio: string [1:1|16:9|9:16|4:3|3:4|3:2|2:3|21:9]
//	size: string [512|1K|2K]
//	output_format: string [png|jpeg|webp]
//	strength: string [low|medium|high]
//	presetId: string
//	validate_only: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	seed: integer
//	app: string
//	source_url: string
//	async: boolean
func (a *AiGenerationAPI) Variations(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.generation.variations", params, options...)
}

// AiImagesAPI holds the ai.images calls.
type AiImagesAPI struct{ client *Client }

// Caption calls POST /v1/ai/images/caption: Caption an image
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	max_length: integer
//	tone: string [neutral|friendly|professional|playful]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Caption(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.caption", params, options...)
}

// Classify calls POST /v1/ai/images/classify: Classify an image
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	labels: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Classify(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.classify", params, options...)
}

// Describe calls POST /v1/ai/images/describe: Describe an image
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	detail: string [brief|standard|detailed]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Describe(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.describe", params, options...)
}

// Extract calls POST /v1/ai/images/extract: Image to JSON
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	fields: array
//	include: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Extract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.extract", params, options...)
}

// Font calls POST /v1/ai/images/font: Identify a font
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	max_candidates: integer
//	prefer: string [any|free|system]
//	category: string [any|serif|sans-serif|monospace|display|handwriting]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Font(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.font", params, options...)
}

// Moderate calls POST /v1/ai/images/moderate: Moderate an image
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	categories: array
//	strictness: string [low|medium|high]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Moderate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.moderate", params, options...)
}

// Objects calls POST /v1/ai/images/objects: Identify objects
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	max: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Objects(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.objects", params, options...)
}

// Prompt calls POST /v1/ai/images/prompt: Image to prompt
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	target: string [generic|midjourney|stable-diffusion|dall-e|flux]
//	detail: string [short|medium|long]
//	variants: integer
//	negative: boolean
//	include_style: boolean
//	max_words: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Prompt(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.prompt", params, options...)
}

// Qa calls POST /v1/ai/images/qa: Visual question answering
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	question (required): string
//	language: string
//	quality: string [standard|high]
//	answer_style: string [concise|detailed]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Qa(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.qa", params, options...)
}

// Scene calls POST /v1/ai/images/scene: Understand a scene
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Scene(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.scene", params, options...)
}

// Tags calls POST /v1/ai/images/tags: Tag an image
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	max: integer
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Tags(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.tags", params, options...)
}

// Translate calls POST /v1/ai/images/translate: Translate text in an image
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	target_language (required): string
//	source_language: string
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiImagesAPI) Translate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.images.translate", params, options...)
}

// AiModelsAPI holds the ai.models calls.
type AiModelsAPI struct{ client *Client }

// Get calls GET /v1/ai/models/{model}: Model detail
//
//	model (required): string
//	include: string [endpoints]
func (a *AiModelsAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.models.{model}", params, options...)
}

// List calls GET /v1/ai/models: List models
//
//	input_modality: string
//	output_modality: string [text|image|audio]
//	supports: string
//	structured_output: boolean
//	task: string
//	q: string
//	limit: integer
//	offset: integer
func (a *AiModelsAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.models", params, options...)
}

// AiOcrAPI holds the ai.ocr calls.
type AiOcrAPI struct{ client *Client }

// Chart calls POST /v1/ai/ocr/chart: Chart understanding
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Chart(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.chart", params, options...)
}

// Correct calls POST /v1/ai/ocr/correct: OCR correction
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	mode: string [grammar|spelling|both]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Correct(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.correct", params, options...)
}

// DetectLanguage calls POST /v1/ai/ocr/detect-language: Detect the language of an image or scan
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) DetectLanguage(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.detect-language", params, options...)
}

// Extract calls POST /v1/ai/ocr/extract: Image to structured JSON
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	fields: array
//	include: array
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Extract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.extract", params, options...)
}

// FormulaTable calls POST /v1/ai/ocr/formula-table: Formula or table picture to file
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	target: string [auto|latex|markdown|csv|html]
//	header: boolean
//	keep_empty: boolean
//	display: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) FormulaTable(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.formula-table", params, options...)
}

// Handwriting calls POST /v1/ai/ocr/handwriting: Handwriting interpretation
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Handwriting(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.handwriting", params, options...)
}

// Layout calls POST /v1/ai/ocr/layout: Document layout understanding
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Layout(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.layout", params, options...)
}

// Math calls POST /v1/ai/ocr/math: Math solver
//
//	files: file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	text: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	steps: boolean
//	level: string [school|high-school|university]
//	format: string [plain|latex]
//	verify: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Math(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.math", params, options...)
}

// Qa calls POST /v1/ai/ocr/qa: Visual question answering (documents)
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	question (required): string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	answer_style: string [concise|detailed]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Qa(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.qa", params, options...)
}

// Screenshot calls POST /v1/ai/ocr/screenshot: Screenshot understanding
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Screenshot(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.screenshot", params, options...)
}

// Text calls POST /v1/ai/ocr/text: Image to text (OCR)
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	min_confidence: number
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Text(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.text", params, options...)
}

// Understand calls POST /v1/ai/ocr/understand: Document text understanding
//
//	files (required): file
//	model: string
//	on_unsupported: string [error|ignore]
//	fallback: boolean
//	generation: string
//	instructions: string
//	language: string
//	quality: string [standard|high]
//	strategy: string [auto|local|vision]
//	pages: string
//	grounding: string [strict|flag|off]
//	deskew: boolean
//	denoise: boolean
//	presetId: string
//	validate_only: boolean
//	app: string
//	source_url: string
//	async: boolean
func (a *AiOcrAPI) Understand(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "ai.ocr.understand", params, options...)
}

// CertificatesAPI holds the certificates calls.
type CertificatesAPI struct{ client *Client }

// Certificates returns the certificates calls.
func (c *Client) Certificates() *CertificatesAPI {
	return &CertificatesAPI{c}
}

// Create calls POST /v1/certificates: Store a signing certificate
//
//	name (required): string
//	certPem (required): string
//	keyPem (required): string
func (a *CertificatesAPI) Create(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "certificates.post", params, options...)
}

// Delete calls DELETE /v1/certificates/{id}: Delete a stored certificate
//
//	id (required): integer
func (a *CertificatesAPI) Delete(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "certificates.{id}.delete", params, options...)
}

// Get calls GET /v1/certificates/{id}: One stored certificate
//
//	id (required): integer
func (a *CertificatesAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "certificates.{id}", params, options...)
}

// List calls GET /v1/certificates: List stored certificates
func (a *CertificatesAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "certificates", params, options...)
}

// DataAPI holds the data calls.
type DataAPI struct{ client *Client }

// Data returns the data calls.
func (c *Client) Data() *DataAPI {
	return &DataAPI{c}
}

// Aggregate calls POST /v1/data/aggregate: Group and pivot data
//
//	file (required): file
//	group_by: string
//	aggregations: string
//	pivot: string
//	sort: string
//	limit: integer
//	totals: boolean
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Aggregate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.aggregate", params, options...)
}

// Anonymize calls POST /v1/data/anonymize: Anonymize data
//
//	file (required): file
//	rules: string
//	detect: boolean
//	salt: string
//	seed: integer
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Anonymize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.anonymize", params, options...)
}

// Bank calls POST /v1/data/bank: Bank file convert
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	from: string [auto|ofx|qif|mt940|camt053|table]
//	to: string [table|qif|ofx|camt053]
//	table_format: string [csv|tsv|xlsx|json|ndjson|md|html]
//	date_order: string [auto|dmy|mdy|ymd]
//	decimal: string [auto|dot|comma]
//	date_column: string
//	amount_column: string
//	debit_column: string
//	credit_column: string
//	description_column: string
//	payee_column: string
//	reference_column: string
//	balance_column: string
//	type_column: string
//	currency_column: string
//	currency: string
//	account: string
//	bank_id: string
//	negate: boolean
//	direction: string [all|credit|debit]
//	since: string
//	until: string
//	sort: string [file|date|date_desc]
//	include_balance: boolean
//	include_account: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Bank(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.bank", params, options...)
}

// Calendar calls POST /v1/data/calendar: Calendar file
//
//	file: file
//	action: string [auto|read|create]
//	events: array
//	mapping: object
//	timezone: string
//	from_date: string
//	to_date: string
//	expand: boolean
//	max_events: integer
//	sort: string [start|none]
//	calendar_name: string
//	default_duration_minutes: integer
//	reminder_minutes: integer
//	all_day: boolean
//	all_day_end_inclusive: boolean
//	method: string [PUBLISH|REQUEST|CANCEL]
//	uid_domain: string
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Calendar(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.calendar", params, options...)
}

// Clean calls POST /v1/data/clean: Clean a data file
//
//	file (required): file
//	trim: boolean
//	collapse_spaces: boolean
//	blank_markers: boolean
//	blank_values: string
//	remove_empty_rows: boolean
//	remove_empty_columns: boolean
//	dedupe: boolean
//	dedupe_on: string
//	headers: string [keep|trim|snake|lower|upper|title]
//	text_case: string [keep|lower|upper|title]
//	case_columns: string
//	fix_numbers: boolean
//	fix_dates: boolean
//	day_first: boolean
//	fill_empty: string
//	fill_columns: string
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Clean(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.clean", params, options...)
}

// Config calls POST /v1/data/config: Config convert
//
//	file (required): file
//	other: file
//	from: string [auto|json|yaml|toml|ini|env|properties]
//	to (required): string [json|yaml|toml|ini|env|properties]
//	section: string
//	flatten: boolean
//	expand_keys: boolean
//	separator: string
//	sort_keys: boolean
//	drop_null: boolean
//	infer_types: boolean
//	interpolate: boolean
//	redact_secrets: boolean
//	redact_with: string
//	secret_pattern: string
//	uppercase_keys: boolean
//	env_prefix: string
//	export: boolean
//	quote_style: string [quoted|plain|auto]
//	array_style: string [index|comma|json]
//	indent: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Config(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.config", params, options...)
}

// Contacts calls POST /v1/data/contacts: Contact cards
//
//	file: file
//	action: string [auto|read|create]
//	contacts: array
//	mapping: object
//	version: string [3.0|4.0]
//	name_order: string [first_last|last_first]
//	sort: string [name|none]
//	dedupe: boolean
//	phone_type: string [cell|work|home|voice|fax]
//	email_type: string [internet|work|home]
//	address_type: string [home|work]
//	default_country_code: string
//	max_contacts: integer
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Contacts(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.contacts", params, options...)
}

// Convert calls POST /v1/data/convert: Convert between structured-data formats
//
//	file (required): file
//	to (required): string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	pretty: boolean
//	dateFormat: string
//	infer_types: boolean
//	columns: string
//	filter: string
//	sort: string
//	limit: integer
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Convert(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.convert", params, options...)
}

// Diff calls POST /v1/data/diff: Compare two data files
//
//	file (required): file
//	other (required): file
//	key: string
//	sheet: string
//	flatten: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	file_url: string
//	other_url: string
//	async: boolean
func (a *DataAPI) Diff(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.diff", params, options...)
}

// FuzzyMatch calls POST /v1/data/fuzzy-match: Fuzzy match
//
//	file (required): file
//	other: file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	other_sheet: string
//	left_columns (required): array
//	right_columns: array
//	weights: array
//	algorithm: string [levenshtein|jaro-winkler|trigram|token-sort|token-set|phonetic]
//	threshold: number
//	column_threshold: number
//	ignore_case: boolean
//	strip_accents: boolean
//	strip_punctuation: boolean
//	remove_words: array
//	block: string [none|first-letter|prefix-3|soundex|token]
//	best_only: boolean
//	max_matches: integer
//	one_to_one: boolean
//	output: string [matches|all-left|unmatched-left|unmatched-right]
//	dedupe_output: string [all|unique|duplicates]
//	score_column: string
//	right_prefix: string
//	group_column: string
//	to: string [csv|tsv|xlsx|json]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) FuzzyMatch(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.fuzzy-match", params, options...)
}

// Generate calls POST /v1/data/generate: Generate sample data
//
//	template: string [customers|orders|products|employees|transactions]
//	rows: integer
//	columns: string
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	seed: integer
//	delimiter: string
//	encoding: string
//	header: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DataAPI) Generate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.generate", params, options...)
}

// Geo calls POST /v1/data/geo: Map data convert
//
//	file (required): file
//	to: string [geojson|kml|gpx|csv|wkt]
//	lat_column: string
//	lon_column: string
//	geometry_column: string
//	from_crs: string [4326|3857]
//	to_crs: string [4326|3857]
//	bbox: string
//	simplify: number
//	precision: integer
//	elevation: boolean
//	keep_properties: array
//	drop_properties: array
//	name_property: string
//	title: string
//	pretty: boolean
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	formula_safe: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Geo(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.geo", params, options...)
}

// Localization calls POST /v1/data/localization: Localization file convert
//
//	files (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	from: string [auto|table|json|arb|po|xliff|android|strings|properties|yaml]
//	to: string [table|json|arb|po|xliff|android|strings|properties|yaml]
//	table_format: string [csv|tsv|xlsx|json|ndjson|md|html]
//	languages: array
//	source_language: string
//	language: string
//	key_column: string
//	separator: string
//	flat: boolean
//	indent: integer
//	sort_keys: boolean
//	empty_values: string [keep|drop|fill]
//	check: boolean
//	keep_comments: boolean
//	key_prefix: string
//	strip_prefix: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Localization(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.localization", params, options...)
}

// Logs calls POST /v1/data/logs: Parse logs
//
//	file (required): file
//	format: string [auto|access|syslog|json|logfmt|custom]
//	pattern: string
//	year: integer
//	max_lines: integer
//	since: string
//	until: string
//	status: array
//	level: array
//	contains: string
//	exclude: string
//	exclude_bots: boolean
//	fields: array
//	split_request: boolean
//	parse_dates: boolean
//	line_numbers: boolean
//	keep_unparsed: boolean
//	sort: string [file|time|time_desc]
//	summary: boolean
//	top: integer
//	to: string [csv|tsv|xlsx|json|ndjson|md|html]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Logs(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.logs", params, options...)
}

// Merge calls POST /v1/data/merge: Merge several data files into one
//
//	files (required): file
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	mode: string [append|join]
//	on: string
//	join_type: string [inner|left|right|outer]
//	source_column: string
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	pretty: boolean
//	dateFormat: string
//	infer_types: boolean
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Merge(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.merge", params, options...)
}

// Outliers calls POST /v1/data/outliers: Find outliers and trend
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	columns: array
//	method: string [zscore|mad|iqr]
//	threshold: number
//	side: string [both|high|low]
//	group_by: array
//	min_values: integer
//	ignore_zeros: boolean
//	trend: string [none|linear|moving_average|exponential]
//	x_column: string
//	window: integer
//	alpha: number
//	forecast: integer
//	output: string [annotate|outliers|summary]
//	add_scores: boolean
//	flag_column: string
//	to: string [csv|tsv|xlsx|json|ndjson|md|html]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Outliers(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.outliers", params, options...)
}

// PathQuery calls POST /v1/data/path-query: JSON / XML query
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	query: string
//	queries: array
//	mode: string [all|first|last|count|exists]
//	max_results: integer
//	default: string
//	include_paths: boolean
//	include_types: boolean
//	flatten_results: boolean
//	unique: boolean
//	sort: string [asc|desc]
//	strict: boolean
//	to: string [csv|tsv|xlsx|json|ndjson|md|html]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) PathQuery(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.path-query", params, options...)
}

// Profile calls POST /v1/data/profile: Profile a data file
//
//	file (required): file
//	columns: string
//	top: integer
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Profile(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.profile", params, options...)
}

// Query calls POST /v1/data/query: Query data files with SQL
//
//	files (required): file
//	query (required): string
//	tables: string
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	pretty: boolean
//	dateFormat: string
//	infer_types: boolean
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Query(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.query", params, options...)
}

// RepairJson calls POST /v1/data/repair-json: Repair JSON
//
//	file: file
//	text: string
//	output: string [json|ndjson|compact]
//	indent: integer
//	pick: integer
//	sort_keys: boolean
//	ascii: boolean
//	extract: boolean
//	comments: boolean
//	quotes: boolean
//	keys: boolean
//	words: boolean
//	commas: boolean
//	close: boolean
//	many: boolean
//	strict_numbers: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) RepairJson(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.repair-json", params, options...)
}

// Reshape calls POST /v1/data/reshape: Reshape
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	operation: string [unpivot|pivot|transpose]
//	id_columns: array
//	value_columns: array
//	variable_name: string
//	value_name: string
//	skip_empty: boolean
//	index: array
//	pivot_column: string
//	values: array
//	aggregate: string [first|last|sum|mean|count|min|max|median|concat|count_distinct]
//	fill: string
//	sort_columns: boolean
//	column_prefix: string
//	separator: string
//	totals: boolean
//	total_label: string
//	header_column: boolean
//	first_column_name: string
//	to: string [csv|tsv|xlsx|json|ndjson|md|html]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Reshape(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.reshape", params, options...)
}

// Split calls POST /v1/data/split: Split a data file
//
//	file (required): file
//	rows: integer
//	parts: integer
//	by: string
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	pretty: boolean
//	dateFormat: string
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Split(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.split", params, options...)
}

// StyledExcel calls POST /v1/data/styled-excel: Styled Excel report
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	sheet_name: string
//	title: string
//	subtitle: string
//	theme: string [blue|green|red|purple|orange|teal|dark|mono]
//	header_color: string
//	header_text_color: string
//	zebra: boolean
//	zebra_color: string
//	borders: string [none|header|all]
//	freeze_header: boolean
//	freeze_columns: integer
//	autofilter: boolean
//	column_width: string
//	max_column_width: integer
//	number_formats: object
//	date_format: string
//	totals: array
//	totals_label: string
//	color_scale: array
//	data_bars: array
//	highlight_rules: array
//	wrap_text: boolean
//	font: string
//	font_size: integer
//	header_height: number
//	as_table: boolean
//	table_style: string
//	orientation: string [auto|portrait|landscape]
//	repeat_header: boolean
//	author: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) StyledExcel(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.styled-excel", params, options...)
}

// Transform calls POST /v1/data/transform: Transform a data file with a list of operations
//
//	file (required): file
//	to: string [xlsx|ods|md|html|xls|csv|json|xml|tsv|ndjson|yaml|toml|…]
//	operations: array
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	pretty: boolean
//	dateFormat: string
//	infer_types: boolean
//	columns: string
//	filter: string
//	sort: string
//	limit: integer
//	formula_safe: boolean
//	rootName: string
//	rowName: string
//	table: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Transform(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.transform", params, options...)
}

// Validate calls POST /v1/data/validate: Validate a data file against a JSON Schema
//
//	file (required): file
//	schema (required): string
//	target: string [auto|rows|document]
//	sheet: string
//	dateFormat: string
//	header: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Validate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.validate", params, options...)
}

// ValidateFields calls POST /v1/data/validate-fields: Validate contact fields
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	fields (required): object
//	country: string
//	filter: string [all|valid|invalid]
//	require: string [all|any]
//	normalize: boolean
//	add_flags: boolean
//	add_reasons: boolean
//	valid_suffix: string
//	reason_suffix: string
//	row_column: string
//	empty_is_valid: boolean
//	trim: boolean
//	assume_https: boolean
//	allow_local_email: boolean
//	dedupe: boolean
//	to: string [csv|tsv|xlsx|json|ndjson|md|html]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) ValidateFields(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.validate-fields", params, options...)
}

// Workbooks calls POST /v1/data/workbooks: Split / combine workbooks
//
//	files (required): file
//	operation: string [split|combine]
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	sheets: array
//	format: string [xlsx|csv|tsv|json|ndjson|md|html]
//	name_by: string [sheet|file-sheet|index]
//	prefix: string
//	skip_empty: boolean
//	mode: string [sheets|append]
//	sheet_names: string [auto|sheet|file|file-sheet]
//	columns: string [all|common]
//	source_column: string
//	sheet_name: string
//	to: string [xlsx|csv|json]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DataAPI) Workbooks(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "data.workbooks", params, options...)
}

// DocumentsAPI holds the documents calls.
type DocumentsAPI struct{ client *Client }

// Documents returns the documents calls.
func (c *Client) Documents() *DocumentsAPI {
	return &DocumentsAPI{c}
}

// Accessibility calls POST /v1/documents/accessibility: Accessibility audit
//
//	file: file
//	html: string
//	level: string [A|AA|AAA]
//	min_impact: string [minor|moderate|serious|critical]
//	only: array
//	skip: array
//	fragment: boolean
//	include_passed: boolean
//	include_snippet: boolean
//	include_selector: boolean
//	max_issues: integer
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Accessibility(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.accessibility", params, options...)
}

// ArchiveCreate calls POST /v1/documents/archive-create: Create a ZIP
//
//	files (required): file
//	names: array
//	folder: string
//	level: integer
//	comment: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) ArchiveCreate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.archive-create", params, options...)
}

// ArchiveExtract calls POST /v1/documents/archive-extract: Extract an archive
//
//	file (required): file
//	include: array
//	exclude: array
//	max_files: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) ArchiveExtract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.archive-extract", params, options...)
}

// ArchiveInspect calls POST /v1/documents/archive-inspect: Inspect an archive
//
//	file (required): file
//	limit: integer
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) ArchiveInspect(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.archive-inspect", params, options...)
}

// ArchiveProtect calls POST /v1/documents/archive-protect: Password ZIP
//
//	files (required): file
//	password (required): string
//	encryption: string [aes256|aes192|aes128|zipcrypto]
//	compression: string [deflate|store]
//	level: integer
//	names: array
//	folder: string
//	sort: boolean
//	comment: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) ArchiveProtect(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.archive-protect", params, options...)
}

// Checksum calls POST /v1/documents/checksum: Checksum
//
//	files (required): file
//	algorithms: array
//	encoding: string [hex|base64|base64url]
//	uppercase: boolean
//	expected: string
//	expected_algorithm: string
//	include_size: boolean
//	manifest: string [none|gnu|bsd|json]
//	manifest_algorithm: string
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Checksum(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.checksum", params, options...)
}

// Citations calls POST /v1/documents/citations: Citation generator
//
//	file: file
//	sources: array
//	style: string [apa|mla|chicago|harvard|ieee|vancouver]
//	output: string [text|html|markdown|bibtex|ris|csl-json]
//	sort: string [alphabetical|given]
//	import_format: string [auto|json|bibtex|ris|csl-json]
//	in_text: boolean
//	numbered: boolean
//	max_authors: integer
//	doi_as_url: boolean
//	include_access_date: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Citations(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.citations", params, options...)
}

// CleanHtml calls POST /v1/documents/clean-html: Clean HTML
//
//	file: file
//	html: string
//	mode: string [sanitize|article|text|markdown]
//	allow_tags: array
//	remove_tags: array
//	unwrap_tags: array
//	allow_attributes: array
//	strip_styles: boolean
//	strip_classes: boolean
//	strip_ids: boolean
//	strip_empty: boolean
//	links: string [keep|nofollow|text|remove]
//	target_blank: boolean
//	images: string [keep|alt|remove]
//	base_address: string
//	collapse_whitespace: boolean
//	minify: boolean
//	max_length: integer
//	text_links: boolean
//	width: integer
//	heading_style: string [atx|setext]
//	bullet: string [-|*|+]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) CleanHtml(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.clean-html", params, options...)
}

// CleanReview calls POST /v1/documents/clean-review: Accept changes / remove comments
//
//	file (required): file
//	changes: string [accept|reject|keep]
//	remove_comments: boolean
//	remove_hidden_text: boolean
//	remove_metadata: boolean
//	anonymize_authors: boolean
//	remove_rsids: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) CleanReview(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.clean-review", params, options...)
}

// Comic calls POST /v1/documents/comic: Comic / photo book
//
//	files (required): file
//	layout: string [grid|comic|single]
//	columns: integer
//	rows: integer
//	panels_per_page: integer
//	page_size: string [a4|a5|letter|square]
//	orientation: string [portrait|landscape]
//	margin: number
//	gap: number
//	border_width: number
//	border_color: string
//	corner_radius: number
//	background: string
//	fit: string [cover|contain]
//	captions: array
//	caption_position: string [below|overlay]
//	caption_size: number
//	caption_color: string
//	caption_background: string
//	bubbles: array
//	bubble_size: number
//	title: string
//	subtitle: string
//	page_numbers: boolean
//	dpi: integer
//	font: string [sans|serif|mono]
//	output: string [pdf|zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Comic(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.comic", params, options...)
}

// Compare calls POST /v1/documents/compare: Compare documents
//
//	file (required): file
//	other (required): file
//	level: string [word|paragraph]
//	ignore_case: boolean
//	ignore_whitespace: boolean
//	report: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	file_url: string
//	other_url: string
//	async: boolean
func (a *DocumentsAPI) Compare(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.compare", params, options...)
}

// Compress calls POST /v1/documents/compress: Compress Office file
//
//	file (required): file
//	image_quality: integer
//	max_dimension: integer
//	png_palette: boolean
//	min_image_bytes: integer
//	remove_thumbnails: boolean
//	remove_printer_settings: boolean
//	remove_metadata: boolean
//	zip_level: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Compress(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.compress", params, options...)
}

// Convert calls POST /v1/documents/convert: Convert between PDF and Office/ODF/RTF/EPUB/HTML/TXT/Markdown
//
//	file (required): file
//	to (required): string [jpeg|png|svg|pdf|pdfa|docx|xlsx|pptx|odt|ods|odp|rtf|…]
//	pdfaLevel: string [1b|2b|3b]
//	optimize: boolean
//	password: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Convert(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.convert", params, options...)
}

// Ebook calls POST /v1/documents/ebook: Make an e-book
//
//	files: file
//	cover: file
//	content: string
//	title: string
//	author: string
//	language: string
//	identifier: string
//	publisher: string
//	description: string
//	date: string
//	rights: string
//	subjects: array
//	series: string
//	series_index: number
//	format: string [auto|markdown|html|text]
//	split_on: string [h1|h2|h3|file|none]
//	toc_depth: integer
//	toc_page: boolean
//	title_page: boolean
//	cover_title: boolean
//	numbering: boolean
//	font: string [serif|sans|mono]
//	font_size: number
//	line_height: number
//	justify: boolean
//	page_progression: string [auto|ltr|rtl]
//	css: string
//	smart_quotes: boolean
//	breaks: boolean
//	drop_images: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Ebook(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.ebook", params, options...)
}

// EinvoiceCreate calls POST /v1/documents/einvoice-create: Create e-invoice
//
//	invoice (required): object
//	syntax: string [ubl|cii]
//	profile: string [en16931|peppol|xrechnung|facturx-minimum|facturx-basicwl|facturx-basic|facturx-en16931]
//	type: string [invoice|credit_note|corrected|prepayment|debit_note|self_billed]
//	output: string [xml|pdf]
//	pretty: boolean
//	validate: boolean
//	template: string [classic|modern|minimal|bold]
//	direction: string [ltr|rtl]
//	paper: string [a4|letter]
//	locale: string
//	accent: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) EinvoiceCreate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.einvoice-create", params, options...)
}

// EinvoiceRead calls POST /v1/documents/einvoice-read: Read e-invoice
//
//	file (required): file
//	attachment: string
//	lines: boolean
//	extract_xml: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) EinvoiceRead(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.einvoice-read", params, options...)
}

// EinvoiceValidate calls POST /v1/documents/einvoice-validate: Validate e-invoice
//
//	file (required): file
//	attachment: string
//	rules: string [en16931|peppol|xrechnung|basic]
//	strict: boolean
//	tolerance: number
//	check_iban: boolean
//	check_vat: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) EinvoiceValidate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.einvoice-validate", params, options...)
}

// Email calls POST /v1/documents/email: E-mail to JSON
//
//	file (required): file
//	include_text: boolean
//	include_html: boolean
//	links: boolean
//	headers: boolean
//	max_text_chars: integer
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Email(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.email", params, options...)
}

// EmailHtml calls POST /v1/documents/email-html: E-mail HTML builder
//
//	blocks (required): array
//	title: string
//	preheader: string
//	width: integer
//	background: string
//	content_background: string
//	text_color: string
//	link_color: string
//	accent: string
//	font: string [sans|serif|system|mono]
//	font_size: integer
//	line_height: number
//	padding: integer
//	radius: integer
//	border: boolean
//	language: string
//	dir: string [auto|ltr|rtl]
//	dark_mode: boolean
//	outlook: boolean
//	logo_url: string
//	logo_width: integer
//	logo_alt: string
//	unsubscribe_url: string
//	unsubscribe_text: string
//	address: string
//	view_in_browser_url: string
//	view_in_browser_text: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) EmailHtml(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.email-html", params, options...)
}

// Encode calls POST /v1/documents/encode: Encode / decode
//
//	file: file
//	text: string
//	scheme: string [base64|base64url|hex|url|html|punycode|quoted-printable|binary|ascii85|rot13|unicode|morse|…]
//	action: string [encode|decode]
//	charset: string [utf-8|utf-16le|utf-16be|latin1|ascii|windows-1252|windows-1251|iso-8859-2|iso-8859-15|shift_jis|gbk|big5|…]
//	url_mode: string [component|uri|form]
//	line_length: integer
//	separator: string
//	uppercase: boolean
//	padding: boolean
//	all_characters: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Encode(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.encode", params, options...)
}

// Encoding calls POST /v1/documents/encoding: Fix text encoding
//
//	file (required): file
//	from: string
//	to: string
//	bom: boolean
//	strip_bom: boolean
//	newline: string [keep|lf|crlf|cr]
//	normalize: string [none|NFC|NFD|NFKC|NFKD]
//	fix_mojibake: boolean
//	strip_control: boolean
//	on_invalid: string [replace|skip|error]
//	extension: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Encoding(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.encoding", params, options...)
}

// Feed calls POST /v1/documents/feed: Read a feed or sitemap
//
//	url: string
//	xml: string
//	kind: string [auto|rss|atom|json|sitemap]
//	base_url: string
//	since: string
//	before: string
//	contains: string
//	sort: string [source|newest|oldest]
//	limit: integer
//	unique: boolean
//	summary_length: integer
//	strip_html: boolean
//	include_content: boolean
//	output: string [json|csv]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) Feed(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.feed", params, options...)
}

// FileType calls POST /v1/documents/file-type: Detect file type
//
//	files (required): file
//	expect: array
//	deep: boolean
//	max_entries: integer
//	hash: boolean
//	signature: boolean
//	text_sample: boolean
//	strict: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) FileType(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.file-type", params, options...)
}

// Font calls POST /v1/documents/font: Font convert
//
//	file (required): file
//	to: string [woff2|woff|sfnt|info]
//	info: boolean
//	compression_level: integer
//	index: integer
//	metadata: string
//	drop_tables: string
//	strip_names: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Font(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.font", params, options...)
}

// FormatCode calls POST /v1/documents/format-code: Format and minify code
//
//	file: file
//	text: string
//	action: string [beautify|minify]
//	language: string [json|css|html|xml|sql|javascript]
//	indent: integer
//	use_tabs: boolean
//	keep_comments: boolean
//	sort_keys: boolean
//	restructure: boolean
//	format_inline: boolean
//	keyword_case: string [upper|lower|keep]
//	final_newline: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) FormatCode(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.format-code", params, options...)
}

// FromScan calls POST /v1/documents/from-scan: Scan to Word
//
//	files (required): file
//	to: string [docx|odt|pdf|html|md|txt]
//	languages: string
//	title: string
//	join_lines: boolean
//	dehyphenate: boolean
//	page_breaks: boolean
//	font: string [serif|sans|mono]
//	font_size: number
//	min_confidence: number
//	deskew: boolean
//	denoise: boolean
//	clean: boolean
//	psm: integer
//	dpi: integer
//	pages: string
//	force: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) FromScan(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.from-scan", params, options...)
}

// Invoice calls POST /v1/documents/invoice: Invoice and receipt maker
//
//	invoice (required): object
//	type: string [invoice|receipt|credit_note|quote]
//	format: string [pdf|html]
//	template: string [classic|modern|minimal]
//	accent: string
//	locale: string
//	direction: string [ltr|rtl]
//	paper: string [a4|letter]
//	labels: object
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) Invoice(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.invoice", params, options...)
}

// LinkPreview calls POST /v1/documents/link-preview: Link preview
//
//	url: string
//	html: string
//	base_url: string
//	validate_only: boolean
//	presetId: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) LinkPreview(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.link-preview", params, options...)
}

// MailMerge calls POST /v1/documents/mail-merge: Fill a DOCX / ODT template with data (mail merge)
//
//	file: file
//	templateId: string
//	data_file: file
//	records: array
//	data: object
//	to: string [docx|odt|pdf]
//	strict: boolean
//	password: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) MailMerge(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.mail-merge", params, options...)
}

// Media calls POST /v1/documents/media: Extract media
//
//	file (required): file
//	operation: string [list|extract]
//	kind: string [all|image|audio|video]
//	formats: array
//	min_bytes: integer
//	unique: boolean
//	names: string [original|numbered|by-part]
//	details: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Media(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.media", params, options...)
}

// Merge calls POST /v1/documents/merge: Merge documents
//
//	files (required): file
//	bookmarks: boolean
//	titles: array
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Merge(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.merge", params, options...)
}

// Metadata calls POST /v1/documents/metadata: Read, edit or remove the metadata of Word, Excel, PowerPoint and OpenDocument files
//
//	file (required): file
//	mode: string [read|merge|replace|strip|keep]
//	clean: string [all|location|personal]
//	remove: array
//	remove_groups: array
//	set: object
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Metadata(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.metadata", params, options...)
}

// Outline calls POST /v1/documents/outline: Speaker notes and outline
//
//	file (required): file
//	output: string [json|markdown|text]
//	max_level: integer
//	numbering: boolean
//	word_counts: boolean
//	notes: boolean
//	slide_text: boolean
//	include_hidden: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Outline(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.outline", params, options...)
}

// Preview calls POST /v1/documents/preview: Page thumbnails of a document
//
//	file (required): file
//	password: string
//	pages: string
//	width: integer
//	format: string [png|jpeg|webp]
//	dpi: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Preview(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.preview", params, options...)
}

// Protect calls POST /v1/documents/protect: Protect / unprotect Office file
//
//	file (required): file
//	operation: string [status|encrypt|decrypt|restrict|unrestrict]
//	password: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Protect(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.protect", params, options...)
}

// ReplaceText calls POST /v1/documents/replace-text: Find and replace in Office file
//
//	file (required): file
//	find: string
//	replace: string
//	rules: array
//	case_sensitive: boolean
//	whole_word: boolean
//	headers_footers: boolean
//	footnotes: boolean
//	notes: boolean
//	max_replacements: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) ReplaceText(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.replace-text", params, options...)
}

// Scrape calls POST /v1/documents/scrape: Scrape with selectors
//
//	url: string
//	html: string
//	base_url: string
//	selector: string
//	extract: string [text|html|outer_html|attribute]
//	attribute: string
//	fields: object
//	item_selector: string
//	remove: array
//	absolute_urls: boolean
//	collapse_whitespace: boolean
//	unique: boolean
//	skip_empty: boolean
//	limit: integer
//	output: string [json|csv|text]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) Scrape(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.scrape", params, options...)
}

// Slides calls POST /v1/documents/slides: Markdown to slides
//
//	markdown (required): string
//	format: string [pdf|html]
//	theme: string [light|dark|ocean|sunset|paper]
//	size: string [16:9|4:3]
//	split: string [auto|rule|headings]
//	title: string
//	slide_numbers: boolean
//	font_size: number
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) Slides(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.slides", params, options...)
}

// Subtitles calls POST /v1/documents/subtitles: Subtitle convert
//
//	file (required): file
//	to: string [srt|vtt|ass|sbv|lrc|txt|json]
//	from: string [auto|srt|vtt|ass|sbv|lrc]
//	encoding: string
//	shift_ms: integer
//	speed: number
//	from_fps: number
//	to_fps: number
//	strip_formatting: boolean
//	drop_empty: boolean
//	min_gap_ms: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Subtitles(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.subtitles", params, options...)
}

// Template calls POST /v1/documents/template: Fill an Excel or PowerPoint template
//
//	file (required): file
//	data (required): object
//	missing: string [keep|blank|error]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Template(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.template", params, options...)
}

// Text calls POST /v1/documents/text: Extract the text of a document
//
//	file (required): file
//	password: string
//	format: string [txt|md|json]
//	output: string [inline|url]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) Text(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.text", params, options...)
}

// TextDiff calls POST /v1/documents/text-diff: Compare text
//
//	file: file
//	other: file
//	a: string
//	b: string
//	mode: string [line|word|char|sentence]
//	ignore_case: boolean
//	ignore_whitespace: boolean
//	ignore_blank_lines: boolean
//	trim_trailing: boolean
//	context: integer
//	unified: boolean
//	label_a: string
//	label_b: string
//	max_changes: integer
//	report: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) TextDiff(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.text-diff", params, options...)
}

// WebToMarkdown calls POST /v1/documents/web-to-markdown: Web page to Markdown
//
//	url: string
//	html: string
//	main_only: boolean
//	selector: string
//	include_links: boolean
//	include_images: boolean
//	front_matter: boolean
//	base_url: string
//	max_chars: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *DocumentsAPI) WebToMarkdown(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.web-to-markdown", params, options...)
}

// WordCount calls POST /v1/documents/word-count: Word counter and readability
//
//	file: file
//	text: string
//	language: string [en|de|es|fr]
//	reading_wpm: integer
//	speaking_wpm: integer
//	readability: boolean
//	top: integer
//	min_word_length: integer
//	phrase_length: integer
//	ignore_common_words: boolean
//	case_sensitive: boolean
//	include_numbers: boolean
//	strip_markup: boolean
//	longest_sentences: integer
//	long_sentence_words: integer
//	min_words: integer
//	max_words: integer
//	max_characters: integer
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *DocumentsAPI) WordCount(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "documents.word-count", params, options...)
}

// EmailAPI holds the email calls.
type EmailAPI struct{ client *Client }

// Email returns the email calls.
func (c *Client) Email() *EmailAPI {
	return &EmailAPI{c}
}

// GetPreferences calls GET /v1/email/preferences: Which emails you receive
func (a *EmailAPI) GetPreferences(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "email.preferences", params, options...)
}

// UpdatePreferences calls PUT /v1/email/preferences: Switch your emails on or off
//
//	news: boolean
//	items: object
func (a *EmailAPI) UpdatePreferences(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "email.preferences.put", params, options...)
}

// FilesAPI holds the files calls.
type FilesAPI struct{ client *Client }

// Files returns the files calls.
func (c *Client) Files() *FilesAPI {
	return &FilesAPI{c}
}

// Delete calls DELETE /v1/files/{id}: Delete one of the customer's processed files
//
//	id (required): integer
func (a *FilesAPI) Delete(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "files.{id}.delete", params, options...)
}

// FetchUrl calls POST /v1/files/fetch-url: Fetch a public web address and return the file
//
//	url (required): string
//	operation (required): string
func (a *FilesAPI) FetchUrl(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "files.fetch-url", params, options...)
}

// Get calls GET /v1/files/{id}: One of the customer's processed files
//
//	id (required): integer
func (a *FilesAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "files.{id}", params, options...)
}

// List calls GET /v1/files: The authenticated customer's processed-file history. Advanced server-side filtering + pagination added in the Dashboard History pass (2026-09-28).
//
//	page: integer
//	limit: integer
//	status: string [available|expired|all]
//	category: string [image|pdf|render|other]
//	operation: string
//	app: string
//	from: string
//	to: string
//	search: string
//	sort: string [created_at_desc|created_at_asc|size_desc|size_asc]
//	job_id: integer
func (a *FilesAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "files", params, options...)
}

// FormatsAPI holds the formats calls.
type FormatsAPI struct{ client *Client }

// Formats returns the formats calls.
func (c *Client) Formats() *FormatsAPI {
	return &FormatsAPI{c}
}

// List calls GET /v1/formats: The file formats the API reads and writes, and which endpoint takes each
//
//	family: string [image|document|data]
//	direction: string [input|output]
//	endpoint: string
//	status: string [supported|planned|all]
func (a *FormatsAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "formats", params, options...)
}

// ImagesAPI holds the images calls.
type ImagesAPI struct{ client *Client }

// Images returns the images calls.
func (c *Client) Images() *ImagesAPI {
	return &ImagesAPI{c}
}

// Animate calls POST /v1/images/animate: Build an animated GIF from still frames
//
//	images (required): file
//	delayMs: integer
//	loopCount: integer
//	format: string [gif]
//	colorDepth: integer
//	frameOrder: array
//	keepEveryNthFrame: integer
//	reverse: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Animate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.animate", params, options...)
}

// AutoOptimize calls POST /v1/images/auto-optimize: Automatically select the best format/quality
//
//	images (required): file
//	maxSizeKB: integer
//	colorSpace: string [srgb|grayscale|cmyk]
//	keepMetadata: boolean
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) AutoOptimize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.auto-optimize", params, options...)
}

// Avatar calls POST /v1/images/avatar: Avatar maker
//
//	name: string
//	seed: string
//	style: string [initials|identicon|gradient|pixel]
//	shape: string [square|rounded|circle]
//	size: integer
//	file_type: string [png|jpeg|webp|avif|svg]
//	background: string
//	background2: string
//	color: string
//	initials: integer
//	uppercase: boolean
//	bold: boolean
//	grid: integer
//	border: number
//	border_color: string
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *ImagesAPI) Avatar(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.avatar", params, options...)
}

// Barcode calls POST /v1/images/barcode: Generate a barcode
//
//	symbology (required): string [code128|code39|ean13|ean8|upca|itf|codabar|datamatrix|pdf417|aztec|qrcode]
//	text (required): string
//	file_type: string [png|svg|pdf]
//	color: string
//	background: string
//	scale: integer
//	height: integer
//	include_text: boolean
//	padding: integer
//	rotate: string [N|R|L|I]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *ImagesAPI) Barcode(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.barcode", params, options...)
}

// Beautify calls POST /v1/images/beautify: Screenshot beautifier
//
//	images (required): file
//	canvas: string
//	gradient_angle: number
//	padding: integer
//	radius: integer
//	shadow: number
//	frame: string [none|macos|windows|browser]
//	theme: string [light|dark]
//	title: string
//	aspect: string
//	max_width: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Beautify(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.beautify", params, options...)
}

// BlurBackground calls POST /v1/images/blur-background: Blur background
//
//	images (required): file
//	focus: string [auto|ellipse|rectangle|band-horizontal|band-vertical]
//	strength: number
//	center_x: number
//	center_y: number
//	focus_width: number
//	focus_height: number
//	feather: number
//	tolerance: number
//	invert: boolean
//	darken: number
//	desaturate: number
//	vignette: number
//	show_mask: boolean
//	max_width: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) BlurBackground(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.blur-background", params, options...)
}

// BlurRegions calls POST /v1/images/blur-regions: Blur regions
//
//	images (required): file
//	regions (required): array
//	unit: string [px|percent]
//	mode: string [blur|pixelate|cover]
//	strength: number
//	fill: string
//	padding: number
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) BlurRegions(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.blur-regions", params, options...)
}

// Checkboxes calls POST /v1/images/checkboxes: Read checkboxes
//
//	images (required): file
//	min_size: integer
//	max_size: integer
//	threshold: integer
//	fill_threshold: number
//	aspect_tolerance: number
//	inset: number
//	annotate: boolean
//	include_unchecked: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Checkboxes(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.checkboxes", params, options...)
}

// CodesBulk calls POST /v1/images/codes-bulk: Bulk codes from a sheet
//
//	data_file (required): file
//	column: string
//	name_column: string
//	prefix: string
//	text_prefix: string
//	symbology: string
//	file_type: string [png|svg|pdf]
//	size: integer
//	margin: integer
//	error_correction: string [L|M|Q|H]
//	color: string
//	background: string
//	include_text: boolean
//	height: number
//	scale: integer
//	skip_empty: boolean
//	dedupe: boolean
//	manifest: boolean
//	max: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) CodesBulk(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.codes-bulk", params, options...)
}

// Collage calls POST /v1/images/collage: Collage maker
//
//	images (required): file
//	layout: string [grid|row|column|masonry|mosaic|polaroid]
//	columns: integer
//	width: integer
//	height: integer
//	cell_ratio: number
//	row_height: integer
//	spacing: number
//	margin: number
//	fit: string [cover|contain]
//	border: number
//	border_color: string
//	radius: number
//	canvas_color: string
//	shadow: boolean
//	shuffle: boolean
//	seed: integer
//	tilt: number
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Collage(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.collage", params, options...)
}

// ColorBlindness calls POST /v1/images/color-blindness: Color blindness preview
//
//	images (required): file
//	type: string [protanopia|deuteranopia|tritanopia|achromatopsia]
//	severity: number
//	layout: string [single|side-by-side|all]
//	labels: boolean
//	max_width: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ColorBlindness(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.color-blindness", params, options...)
}

// Compare calls POST /v1/images/compare: Compare two images
//
//	imageA (required): file
//	imageB (required): file
//	metrics: string
//	threshold: number
//	include_aa: boolean
//	alpha: number
//	diff_color: string
//	max_diff_ratio: number
//	resize_to: string [a|b|none]
//	region: object
//	grid: string
//	diff_image: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	imageA_url: string
//	imageB_url: string
//	async: boolean
func (a *ImagesAPI) Compare(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.compare", params, options...)
}

// Composite calls POST /v1/images/composite: Composite multiple image/text/color layers onto a base image
//
//	images (required): file
//	layers (required): array
//	validate_only: boolean
//	presetId: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Composite(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.composite", params, options...)
}

// ContactSheet calls POST /v1/images/contact-sheet: Build a photography-style contact sheet of thumbnails
//
//	images (required): file
//	cols: integer
//	thumbSize: integer
//	spacing: integer
//	background: string
//	validate_only: boolean
//	presetId: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	labels: string [none|filename|index]
//	labelFontFamily: string
//	labelFontSize: integer
//	labelColor: string
//	padding: integer
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ContactSheet(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.contact-sheet", params, options...)
}

// Convert calls POST /v1/images/convert: Convert an image to another format
//
//	images (required): file
//	output_format (required): string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	page: integer
//	pages: string
//	animated: boolean
//	ico_sizes: string
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Convert(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.convert", params, options...)
}

// Credentials calls POST /v1/images/credentials: Content Credentials
//
//	images (required): file
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Credentials(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.credentials", params, options...)
}

// CropPhotos calls POST /v1/images/crop-photos: Crop photos from a scan
//
//	images (required): file
//	min_area: number
//	tolerance: number
//	background: string
//	deskew: boolean
//	max_photos: integer
//	edge_trim: integer
//	close: integer
//	order: string [reading|size]
//	padding: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) CropPhotos(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.crop-photos", params, options...)
}

// DecodeCodes calls POST /v1/images/decode-codes: Read QR codes and barcodes from images
//
//	images (required): file
//	formats: array
//	try_harder: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) DecodeCodes(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.decode-codes", params, options...)
}

// EditAnimation calls POST /v1/images/edit-animation: Edit animation
//
//	images (required): file
//	trim_from: integer
//	trim_to: integer
//	every: integer
//	reverse: boolean
//	boomerang: boolean
//	speed: number
//	delay: integer
//	loop: integer
//	width: integer
//	height: integer
//	flip: string [none|horizontal|vertical|both]
//	rotate: integer
//	format: string [gif|webp|apng]
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) EditAnimation(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.edit-animation", params, options...)
}

// Favicon calls POST /v1/images/favicon: Generate a favicon and app-icon pack
//
//	images (required): file
//	include: string
//	sizes: string
//	background: string
//	padding: integer
//	app_name: string
//	short_name: string
//	theme_color: string
//	background_color: string
//	start_url: string
//	display: string [standalone|minimal-ui|fullscreen|browser]
//	path_prefix: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Favicon(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.favicon", params, options...)
}

// Filters calls POST /v1/images/filters: Artistic filters
//
//	images (required): file
//	filter (required): string [sepia|vintage|duotone|posterize|pixelate|halftone|sketch|vignette|grain]
//	intensity: number
//	fade: number
//	shadow_color: string
//	highlight_color: string
//	levels: integer
//	size: integer
//	dot_color: string
//	paper: string
//	detail: number
//	radius: number
//	darkness: number
//	amount: number
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Filters(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.filters", params, options...)
}

// FindDuplicates calls POST /v1/images/find-duplicates: Find duplicates
//
//	images (required): file
//	threshold: integer
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) FindDuplicates(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.find-duplicates", params, options...)
}

// Frames calls POST /v1/images/frames: Extract individual frames/pages from an animated GIF/WebP or multi-page TIFF
//
//	images (required): file
//	frames: string
//	format: string [png|jpeg|webp]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Frames(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.frames", params, options...)
}

// Grid calls POST /v1/images/grid: Arrange multiple images into a grid layout
//
//	images (required): file
//	cols: integer
//	cellWidth: integer
//	cellHeight: integer
//	spacing: integer
//	background: string
//	validate_only: boolean
//	presetId: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	labels: string [none|filename|index]
//	labelFontFamily: string
//	labelFontSize: integer
//	labelColor: string
//	padding: integer
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Grid(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.grid", params, options...)
}

// Inspect calls POST /v1/images/inspect: Heavier, multi-check image analysis
//
//	images (required): file
//	checks (required): array
//	options: object
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Inspect(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.inspect", params, options...)
}

// InvisibleWatermark calls POST /v1/images/invisible-watermark: Invisible watermark
//
//	images (required): file
//	operation: string [embed|extract]
//	message: string
//	key: string
//	strength: integer
//	format: string [png|jpeg]
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) InvisibleWatermark(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.invisible-watermark", params, options...)
}

// Meme calls POST /v1/images/meme: Meme maker
//
//	images (required): file
//	top_text: string
//	bottom_text: string
//	style: string [overlay|bar-top|bar-bottom|bar-both]
//	font: string [impact|sans|serif|mono|comic]
//	uppercase: boolean
//	text_color: string
//	stroke_color: string
//	stroke_width: number
//	font_size: number
//	align: string [center|left|right]
//	padding: number
//	line_height: number
//	max_lines: integer
//	shadow: boolean
//	bar_color: string
//	bar_text_color: string
//	max_width: integer
//	letter_spacing: number
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Meme(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.meme", params, options...)
}

// Metadata calls POST /v1/images/metadata: Read, edit or remove the metadata of images (EXIF, GPS, IPTC, XMP, maker notes ...)
//
//	images (required): file
//	mode: string [read|merge|replace|strip|keep]
//	clean: string [all|location|personal]
//	remove: array
//	remove_groups: array
//	set: object
//	includeRawExif: boolean
//	normalizeOrientation: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Metadata(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.metadata", params, options...)
}

// Mockup calls POST /v1/images/mockup: Device mockup
//
//	images (required): file
//	device: string [phone|tablet|laptop|browser|monitor]
//	frame: string
//	background: string
//	width: integer
//	padding: number
//	shadow: boolean
//	fit: string [cover|contain]
//	landscape: boolean
//	address: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Mockup(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.mockup", params, options...)
}

// Mrz calls POST /v1/images/mrz: Read passport or ID line (MRZ)
//
//	images: file
//	text: string
//	type: string [auto|td1|td2|td3]
//	region: number
//	scale: number
//	verify: boolean
//	dates: string [iso|raw]
//	strict: boolean
//	expiry_pivot: integer
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Mrz(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.mrz", params, options...)
}

// Ocr calls POST /v1/images/ocr: OCR an image to text
//
//	images (required): file
//	languages: string
//	deskew: boolean
//	denoise: boolean
//	clean: boolean
//	output: string [text|pdf|json|tsv|hocr|alto|csv|xlsx]
//	psm: integer
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	tables: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Ocr(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.ocr", params, options...)
}

// Optimize calls POST /v1/images/optimize: Re-encode an image for size/format
//
//	images (required): file
//	format: string [jpeg|png|webp|avif|gif|tiff]
//	quality: integer
//	targetSizeKB: integer
//	colorSpace: string [srgb|grayscale|cmyk]
//	keepMetadata: boolean
//	progressive: boolean
//	effort: integer
//	chromaSubsampling: string [4:4:4|4:2:0]
//	lossless: boolean
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	maxWidth: integer
//	maxHeight: integer
//	palette: boolean
//	paletteColours: integer
//	bitdepth: integer
//	animated: boolean
//	mozjpeg: boolean
//	smartSubsample: boolean
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Optimize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.optimize", params, options...)
}

// Palette calls POST /v1/images/palette: Color palette
//
//	images (required): file
//	colors: integer
//	swatch: boolean
//	ignore_white: boolean
//	ignore_black: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Palette(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.palette", params, options...)
}

// ParseCode calls POST /v1/images/parse-code: Parse code content
//
//	images: file
//	content: string
//	formats: array
//	include_raw: boolean
//	validate: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ParseCode(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.parse-code", params, options...)
}

// PassportPhoto calls POST /v1/images/passport-photo: Passport photo
//
//	images (required): file
//	country: string
//	width_mm: number
//	height_mm: number
//	dpi: number
//	background: string
//	replace_background: boolean
//	tolerance: number
//	zoom: number
//	offset_x: number
//	offset_y: number
//	rotate: number
//	guides: boolean
//	sheet: string [none|4x6|5x7|a4|letter|a6]
//	copies: integer
//	gap_mm: number
//	cut_lines: boolean
//	sheet_background: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) PassportPhoto(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.passport-photo", params, options...)
}

// Pdf calls POST /v1/images/pdf: Convert image(s) to a PDF
//
//	images (required): file
//	mode: string [perImage|combined]
//	pageSize: string [a4|letter|auto]
//	orientation: string [portrait|landscape]
//	margin: number
//	embedFormat: string [jpeg|jpg|png]
//	embedQuality: integer
//	imageOptions: array
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Pdf(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.pdf", params, options...)
}

// Pipeline calls POST /v1/images/pipeline: Run an ordered chain of image operations
//
//	images (required): file
//	operations: array
//	watermarkImage: file
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Pipeline(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.pipeline", params, options...)
}

// Placeholder calls POST /v1/images/placeholder: Placeholder
//
//	width (required): integer
//	height (required): integer
//	background: string
//	color: string
//	text: string
//	pattern: string [none|grid|diagonal|cross]
//	file_type: string [png|jpeg|webp|avif|svg]
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *ImagesAPI) Placeholder(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.placeholder", params, options...)
}

// PosterTiles calls POST /v1/images/poster-tiles: Poster tiling
//
//	images (required): file
//	page: string [a4|a3|a5|letter|legal|tabloid]
//	orientation: string [auto|portrait|landscape]
//	columns: integer
//	rows: integer
//	poster_width_cm: number
//	overlap_mm: number
//	margin_mm: number
//	fit: string [cover|stretch|contain]
//	dpi: integer
//	marks: boolean
//	labels: boolean
//	output: string [pdf|zip]
//	background: string
//	title: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) PosterTiles(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.poster-tiles", params, options...)
}

// ProfilePicture calls POST /v1/images/profile-picture: Profile picture maker
//
//	images (required): file
//	shape: string [circle|rounded|squircle|square|hexagon]
//	size: integer
//	corner_radius: number
//	zoom: number
//	offset_x: number
//	offset_y: number
//	mirror: boolean
//	ring_width: number
//	ring_color: string
//	ring_color2: string
//	backdrop: string
//	shadow: boolean
//	grayscale: boolean
//	brightness: number
//	contrast: number
//	saturation: number
//	sharpen: boolean
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ProfilePicture(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.profile-picture", params, options...)
}

// Qr calls POST /v1/images/qr: Generate a QR code
//
//	logo: file
//	text (required): string
//	file_type: string [png|svg|pdf]
//	color: string
//	background: string
//	size: integer
//	margin: integer
//	error_correction: string [L|M|Q|H]
//	transparent: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Qr(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.qr", params, options...)
}

// QrStyled calls POST /v1/images/qr-styled: Styled QR code
//
//	text (required): string
//	logo: file
//	file_type: string [png|jpeg|webp|svg]
//	size: number
//	margin: integer
//	error_correction: string [L|M|Q|H]
//	body: string [square|rounded|dots|diamond|star]
//	module_scale: number
//	eye_frame: string [square|rounded|circle|leaf]
//	eye_ball: string [square|rounded|circle|diamond]
//	color: string
//	color2: string
//	gradient: string [none|linear|radial]
//	gradient_angle: number
//	eye_color: string
//	eye_ball_color: string
//	background: string
//	logo_size: number
//	logo_background: string
//	logo_shape: string [square|circle|rounded]
//	logo_padding: number
//	knockout: boolean
//	frame: string [none|box|banner]
//	label: string
//	frame_color: string
//	label_color: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) QrStyled(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.qr-styled", params, options...)
}

// RedactText calls POST /v1/images/redact-text: Redact text in image
//
//	images (required): file
//	terms: array
//	kinds: array
//	whole_word: boolean
//	case_sensitive: boolean
//	mode: string [box|blur|pixelate]
//	fill: string
//	strength: number
//	padding: integer
//	languages: string
//	min_confidence: number
//	report_only: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) RedactText(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.redact-text", params, options...)
}

// RemoveBackground calls POST /v1/images/remove-background: Remove a plain background
//
//	images (required): file
//	background_color: string
//	tolerance: integer
//	mode: string [edges|all]
//	feather: number
//	shrink: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) RemoveBackground(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.remove-background", params, options...)
}

// ReplaceColor calls POST /v1/images/replace-color: Replace color
//
//	images (required): file
//	from: string
//	sample: string
//	to: string
//	tolerance: number
//	softness: number
//	keep_shading: boolean
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ReplaceColor(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.replace-color", params, options...)
}

// Resize calls POST /v1/images/resize: Resize an image
//
//	images (required): file
//	width: integer
//	height: integer
//	resizeMode: string [fit|cover|pad|force]
//	gravity: string [center|north|northeast|east|southeast|south|southwest|west|northwest|entropy|attention]
//	enlarge: boolean
//	trim: boolean
//	trimThreshold: integer
//	aspectRatio: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	kernel: string [nearest|linear|cubic|mitchell|lanczos2|lanczos3|mks2013|mks2021]
//	focalX: number
//	focalY: number
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Resize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.resize", params, options...)
}

// ResizePhysical calls POST /v1/images/resize-physical: Resize in cm / inches
//
//	images (required): file
//	width: number
//	height: number
//	unit: string [mm|cm|in|pt|px]
//	preset: string [a0|a1|a2|a3|a4|a5|a6|a7|b4|b5|letter|legal|…]
//	orientation: string [auto|portrait|landscape]
//	fit: string [cover|contain|fill|inside|outside]
//	position: string [centre|top|bottom|left|right|top-left|top-right|bottom-left|bottom-right|entropy|attention]
//	fill_color: string
//	upscale: boolean
//	resample: string [lanczos3|lanczos2|cubic|mitchell|nearest]
//	sharpen: boolean
//	bleed: number
//	min_dpi: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ResizePhysical(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.resize-physical", params, options...)
}

// ScanCleanup calls POST /v1/images/scan-cleanup: Scan cleanup
//
//	images (required): file
//	mode: string [color|gray|bw]
//	deskew: boolean
//	crop: boolean
//	whiten: boolean
//	margin: integer
//	max_angle: number
//	threshold: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) ScanCleanup(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.scan-cleanup", params, options...)
}

// Signature calls POST /v1/images/signature: Signature from a photo
//
//	images (required): file
//	threshold: integer
//	color: string
//	mode: string [soft|hard]
//	background: string
//	padding: integer
//	width: integer
//	trim: boolean
//	flatten: boolean
//	smooth: number
//	strength: number
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Signature(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.signature", params, options...)
}

// Slice calls POST /v1/images/slice: Cut one image into a cols x rows grid of separate output images
//
//	images (required): file
//	cols (required): integer
//	rows (required): integer
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Slice(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.slice", params, options...)
}

// SocialPack calls POST /v1/images/social-pack: Social size pack
//
//	images (required): file
//	platforms: array
//	fit: string [cover|contain|fill]
//	position: string
//	background: string
//	scale: number
//	zip: boolean
//	no_upscale: boolean
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) SocialPack(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.social-pack", params, options...)
}

// SpriteSheet calls POST /v1/images/sprite-sheet: Pack multiple images edge-to-edge into one sprite sheet, with a per-image coordinate manifest
//
//	images (required): file
//	cols: integer
//	cellWidth: integer
//	cellHeight: integer
//	background: string
//	validate_only: boolean
//	presetId: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	labels: string [none|filename|index]
//	labelFontFamily: string
//	labelFontSize: integer
//	labelColor: string
//	padding: integer
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) SpriteSheet(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.sprite-sheet", params, options...)
}

// Stamp calls POST /v1/images/stamp: Company stamp
//
//	text (required): string
//	shape: string [round|oval|rectangle|rounded-rectangle]
//	top_text: string
//	bottom_text: string
//	color: string
//	border: number
//	double_border: boolean
//	size: integer
//	rotation: number
//	distress: number
//	font: string [sans|serif|mono]
//	stars: boolean
//	background: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *ImagesAPI) Stamp(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.stamp", params, options...)
}

// Sticker calls POST /v1/images/sticker: Sticker outline
//
//	images (required): file
//	width: integer
//	color: string
//	outer_width: integer
//	outer_color: string
//	smooth: number
//	shadow: number
//	cut_background: string [auto|none]
//	tolerance: number
//	padding: integer
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Sticker(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.sticker", params, options...)
}

// SvgEdit calls POST /v1/images/svg-edit: SVG edit
//
//	images (required): file
//	replace_colors: object
//	remove: array
//	set_attributes: object
//	viewbox: string
//	padding: number
//	background: string
//	rotate: integer
//	flip: string [none|horizontal|vertical|both]
//	width: number
//	height: number
//	remove_metadata: boolean
//	output: string [svg|png]
//	png_width: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) SvgEdit(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.svg-edit", params, options...)
}

// SvgOptimize calls POST /v1/images/svg-optimize: Optimize SVG
//
//	images (required): file
//	precision: integer
//	multipass: boolean
//	pretty: boolean
//	keep_viewbox: boolean
//	remove_dimensions: boolean
//	remove_title: boolean
//	keep_ids: boolean
//	remove_scripts: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) SvgOptimize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.svg-optimize", params, options...)
}

// Transform calls POST /v1/images/transform: Crop/resize/rotate/flip/enhance in one call
//
//	images (required): file
//	crop.x: integer
//	crop.y: integer
//	crop.width: integer
//	crop.height: integer
//	resize.width: integer
//	resize.height: integer
//	resize.fit: string [fit|cover|pad|force]
//	resize.enlarge: boolean
//	resize.gravity: string [center|north|northeast|east|southeast|south|southwest|west|northwest|entropy|attention]
//	rotate.angle: integer
//	flip.axis: string [horizontal|vertical]
//	enhance.blur: number
//	enhance.sharpen: number
//	enhance.grayscale: boolean
//	enhance.sepia: boolean
//	enhance.brightness: number
//	enhance.saturation: number
//	enhance.contrast: number
//	enhance.gamma: number
//	enhance.threshold: integer
//	enhance.tint: string
//	enhance.negate: boolean
//	enhance.median: integer
//	enhance.clahe: object
//	enhance.hue: number
//	enhance.exposure: number
//	enhance.emboss: boolean
//	enhance.edgeDetect: boolean
//	enhance.noise: number
//	enhance.vignette: number
//	enhance.vignetteColor: string
//	enhance.pixelate: integer
//	enhance.posterize: integer
//	enhance.duotoneShadow: string
//	enhance.duotoneHighlight: string
//	colorSpace: string [srgb|grayscale|cmyk]
//	convolve: object
//	affine: object
//	channelExtract: string [red|green|blue|alpha]
//	background.color: string
//	background.blur: number
//	padding.top: integer
//	padding.right: integer
//	padding.bottom: integer
//	padding.left: integer
//	padding.all: integer
//	padding.color: string
//	border.width: integer
//	border.color: string
//	border.radius: integer
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	resize.kernel: string [nearest|linear|cubic|mitchell|lanczos2|lanczos3|mks2013|mks2021]
//	resize.focalX: number
//	resize.focalY: number
//	levels.inputBlack: integer
//	levels.inputWhite: integer
//	levels.gamma: number
//	levels.outputBlack: integer
//	levels.outputWhite: integer
//	curves: object
//	lut: object
//	autoLevel: boolean
//	autoLevelClip: number
//	denoise: integer
//	maskImage: file
//	mask.invert: boolean
//	blendImage: file
//	blend.mode: string [over|multiply|screen|overlay|darken|lighten|color-dodge|color-burn|hard-light|soft-light|difference|exclusion|…]
//	blend.opacity: number
//	blend.fit: string [cover|contain|fill]
//	blend.gravity: string [center|north|northeast|east|southeast|south|southwest|west|northwest]
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Transform(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.transform", params, options...)
}

// Variants calls POST /v1/images/variants: Generate N named variants from one input image
//
//	images (required): file
//	variants (required): array
//	sharedPreprocessing: object
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Variants(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.variants", params, options...)
}

// Vectorize calls POST /v1/images/vectorize: Trace an image into a vector
//
//	images (required): file
//	file_type: string [svg|pdf]
//	threshold: number
//	despeckle: integer
//	smoothing: number
//	tolerance: number
//	invert: boolean
//	color: string
//	background: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Vectorize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.vectorize", params, options...)
}

// Watermark calls POST /v1/images/watermark: Watermark an image with text and/or an image overlay
//
//	images (required): file
//	watermark: object
//	watermarkImage: file
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	output_format: string [jpeg|png|webp|gif|avif|tiff|bmp|ico|apng|jxl|jp2]
//	quality: integer
//	lossless: boolean
//	dpi: integer
//	colorspace: string [srgb|grayscale|cmyk]
//	icc_profile: string [srgb|p3|cmyk]
//	metadata: string [strip|keep|set]
//	background: string
//	author: string
//	copyright: string
//	description: string
//	gps_latitude: number
//	gps_longitude: number
//	gps_altitude: number
//	exif: object
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *ImagesAPI) Watermark(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "images.watermark", params, options...)
}

// JobsAPI holds the jobs calls.
type JobsAPI struct{ client *Client }

// Jobs returns the jobs calls.
func (c *Client) Jobs() *JobsAPI {
	return &JobsAPI{c}
}

// Cancel calls POST /v1/jobs/{id}/cancel: Cancel a still-queued job. A job already running/completed cannot be cancelled.
//
//	id (required): integer
func (a *JobsAPI) Cancel(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "jobs.{id}.cancel", params, options...)
}

// Get calls GET /v1/jobs/{id}: Poll a job's status/progress/result
//
//	id (required): integer
func (a *JobsAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "jobs.{id}", params, options...)
}

// List calls GET /v1/jobs: List the authenticated customer's async jobs
//
//	limit: integer
//	page: integer
func (a *JobsAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "jobs", params, options...)
}

// KeysAPI holds the keys calls.
type KeysAPI struct{ client *Client }

// Keys returns the keys calls.
func (c *Client) Keys() *KeysAPI {
	return &KeysAPI{c}
}

// Create calls POST /v1/keys: Create an additional self-service API key for the authenticated customer. Inherits the plan of the key used to authenticate. The new plaintext secret is returned exactly once, in this response.
//
//	label: string
//	expires_at: string
//	expires_in_days: integer
//	quota_limit: integer
//	ai_limit: number
func (a *KeysAPI) Create(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "keys.post", params, options...)
}

// Delete calls DELETE /v1/keys/{id}: Delete one of the customer's own API keys, at any time (expired or not)
//
//	id (required): integer
func (a *KeysAPI) Delete(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "keys.{id}.delete", params, options...)
}

// List calls GET /v1/keys: List the authenticated customer's own API key(s). Metadata only -- prefix/last4/label/status/plan/dates, never the stored secret.
func (a *KeysAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "keys", params, options...)
}

// Revoke calls POST /v1/keys/{id}/revoke: Revoke (disable) the authenticated customer's own API key. Irreversible from the customer's side; if this is their only key they will not be able to authenticate again afterwards.
//
//	id (required): integer
func (a *KeysAPI) Revoke(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "keys.{id}.revoke", params, options...)
}

// Rotate calls POST /v1/keys/{id}/rotate: Rotate the authenticated customer's own API key. Generates a fresh secret for the same key row; the old secret stops working immediately. The new plaintext is returned exactly once, in this response.
//
//	id (required): integer
func (a *KeysAPI) Rotate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "keys.{id}.rotate", params, options...)
}

// Verify calls GET /v1/key/verify: Verify the caller's own API key and return its plan/entitlement state
func (a *KeysAPI) Verify(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "key.verify", params, options...)
}

// LimitsAPI holds the limits calls.
type LimitsAPI struct{ client *Client }

// Limits returns the limits calls.
func (c *Client) Limits() *LimitsAPI {
	return &LimitsAPI{c}
}

// Get calls GET /v1/limits: The limits that apply to the calling key right now, per endpoint
//
//	endpoint: string
func (a *LimitsAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "limits", params, options...)
}

// MetaAPI holds the meta calls.
type MetaAPI struct{ client *Client }

// Meta returns the meta calls.
func (c *Client) Meta() *MetaAPI {
	return &MetaAPI{c}
}

// CapabilitiesFeature calls GET /v1/capabilities/{section}/{feature}: Runtime capabilities: one feature
//
//	section (required): string
//	feature (required): string
func (a *MetaAPI) CapabilitiesFeature(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "capabilities.{section}.{feature}", params, options...)
}

// CapabilitiesSection calls GET /v1/capabilities/{section}: Runtime capabilities: one section
//
//	section (required): string
func (a *MetaAPI) CapabilitiesSection(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "capabilities.{section}", params, options...)
}

// Contract calls GET /v1/contract: The canonical Davix H2I API contract (machine-readable)
func (a *MetaAPI) Contract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract", params, options...)
}

// ContractAuth calls GET /v1/contract/auth: Contract: authentication, headers, retry and request policy
func (a *MetaAPI) ContractAuth(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.auth", params, options...)
}

// ContractCategories calls GET /v1/contract/categories: Contract: categories
func (a *MetaAPI) ContractCategories(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.categories", params, options...)
}

// ContractCategory calls GET /v1/contract/categories/{name}: Contract: one category
//
//	name (required): string
func (a *MetaAPI) ContractCategory(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.categories.{name}", params, options...)
}

// ContractEndpoint calls GET /v1/contract/endpoints/{id}: Contract: one endpoint
//
//	id (required): string
func (a *MetaAPI) ContractEndpoint(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}", params, options...)
}

// ContractEndpointActions calls GET /v1/contract/endpoints/{id}/actions: Contract: the actions of one endpoint
//
//	id (required): string
func (a *MetaAPI) ContractEndpointActions(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}.actions", params, options...)
}

// ContractEndpointErrors calls GET /v1/contract/endpoints/{id}/errors: Contract: the errors of one endpoint
//
//	id (required): string
func (a *MetaAPI) ContractEndpointErrors(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}.errors", params, options...)
}

// ContractEndpointExamples calls GET /v1/contract/endpoints/{id}/examples: Contract: examples for one endpoint
//
//	id (required): string
func (a *MetaAPI) ContractEndpointExamples(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}.examples", params, options...)
}

// ContractEndpointField calls GET /v1/contract/endpoints/{id}/fields/{name}: Contract: one parameter of one endpoint
//
//	id (required): string
//	name (required): string
func (a *MetaAPI) ContractEndpointField(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}.fields.{name}", params, options...)
}

// ContractEndpointFields calls GET /v1/contract/endpoints/{id}/fields: Contract: the parameters of one endpoint
//
//	id (required): string
func (a *MetaAPI) ContractEndpointFields(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}.fields", params, options...)
}

// ContractEndpointResponse calls GET /v1/contract/endpoints/{id}/response: Contract: the response of one endpoint
//
//	id (required): string
func (a *MetaAPI) ContractEndpointResponse(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints.{id}.response", params, options...)
}

// ContractEndpoints calls GET /v1/contract/endpoints: Contract: endpoint index
func (a *MetaAPI) ContractEndpoints(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.endpoints", params, options...)
}

// ContractEnum calls GET /v1/contract/enums/{name}: Contract: one enum
//
//	name (required): string
func (a *MetaAPI) ContractEnum(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.enums.{name}", params, options...)
}

// ContractEnums calls GET /v1/contract/enums: Contract: enums
func (a *MetaAPI) ContractEnums(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.enums", params, options...)
}

// ContractError calls GET /v1/contract/errors/{code}: Contract: one error code
//
//	code (required): string
func (a *MetaAPI) ContractError(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.errors.{code}", params, options...)
}

// ContractErrors calls GET /v1/contract/errors: Contract: error codes
func (a *MetaAPI) ContractErrors(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.errors", params, options...)
}

// ContractSchema calls GET /v1/contract/schemas/{name}: Contract: one shared response schema
//
//	name (required): string
func (a *MetaAPI) ContractSchema(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.schemas.{name}", params, options...)
}

// ContractSchemas calls GET /v1/contract/schemas: Contract: shared response schemas
func (a *MetaAPI) ContractSchemas(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "contract.schemas", params, options...)
}

// Openapi calls GET /openapi.json: This OpenAPI specification
func (a *MetaAPI) Openapi(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "openapi.json", params, options...)
}

// OpenapiCategory calls GET /openapi/categories/{name}.json: OpenAPI: one category
//
//	name (required): string
func (a *MetaAPI) OpenapiCategory(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "openapi.categories.{name}", params, options...)
}

// OpenapiEndpoint calls GET /openapi/endpoints/{id}.json: OpenAPI: one endpoint
//
//	id (required): string
func (a *MetaAPI) OpenapiEndpoint(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "openapi.endpoints.{id}", params, options...)
}

// RegistryEndpoint calls GET /v1/registry/endpoints/{id}: Registry: one entry
//
//	id (required): string
func (a *MetaAPI) RegistryEndpoint(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "registry.endpoints.{id}", params, options...)
}

// NotificationsAPI holds the notifications calls.
type NotificationsAPI struct{ client *Client }

// Notifications returns the notifications calls.
func (c *Client) Notifications() *NotificationsAPI {
	return &NotificationsAPI{c}
}

// Delete calls DELETE /v1/notifications/{id}: Delete one of the customer's notifications
//
//	id (required): integer
func (a *NotificationsAPI) Delete(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "notifications.{id}.delete", params, options...)
}

// GetPreferences calls GET /v1/notifications/preferences: Which notifications you receive
func (a *NotificationsAPI) GetPreferences(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "notifications.preferences", params, options...)
}

// List calls GET /v1/notifications: List the authenticated customer's notifications
//
//	limit: integer
//	unread: boolean
//	page: integer
func (a *NotificationsAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "notifications", params, options...)
}

// Read calls POST /v1/notifications/{id}/read: Mark one notification as read
//
//	id (required): integer
func (a *NotificationsAPI) Read(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "notifications.{id}.read", params, options...)
}

// ReadAll calls POST /v1/notifications/read-all: Mark every unread notification as read
func (a *NotificationsAPI) ReadAll(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "notifications.read-all", params, options...)
}

// UpdatePreferences calls PUT /v1/notifications/preferences: Switch notification types on or off
//
//	quota.warning: boolean
//	job.completed: boolean
//	job.failed: boolean
func (a *NotificationsAPI) UpdatePreferences(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "notifications.preferences.put", params, options...)
}

// PdfsAPI holds the pdfs calls.
type PdfsAPI struct{ client *Client }

// Pdfs returns the pdfs calls.
func (c *Client) Pdfs() *PdfsAPI {
	return &PdfsAPI{c}
}

// Annotations calls POST /v1/pdfs/annotations: PDF annotations
//
//	file (required): file
//	operation (required): string [list|remove|flatten]
//	pages: string
//	types: array
//	ids: array
//	author: string
//	include_links: boolean
//	limit: integer
//	level: string [all|print|screen]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Annotations(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.annotations", params, options...)
}

// Attachments calls POST /v1/pdfs/attachments: List, add, extract, or remove PDF embedded-file attachments
//
//	file (required): file
//	operation (required): string [list|add|extract|remove]
//	key: string
//	attachment: file
//	filename: string
//	mimetype: string
//	description: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Attachments(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.attachments", params, options...)
}

// AutoRotate calls POST /v1/pdfs/auto-rotate: Auto-rotate pages
//
//	file (required): file
//	pages: string
//	mode: string [osd|portrait|landscape]
//	min_confidence: number
//	direction: string [clockwise|counterclockwise]
//	dpi: integer
//	dry_run: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) AutoRotate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.auto-rotate", params, options...)
}

// Bates calls POST /v1/pdfs/bates: Bates numbering
//
//	prefix: string
//	suffix: string
//	start: integer
//	step: integer
//	digits: integer
//	position: string [bottom-right|bottom-left|bottom-center|top-right|top-left|top-center]
//	font_size: number
//	margin: number
//	color: string
//	background: string
//	pages: string
//	file (required): file
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Bates(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.bates", params, options...)
}

// Bookmarks calls POST /v1/pdfs/bookmarks: Bookmarks, table of contents and page labels
//
//	file (required): file
//	operation (required): string [list|set|clear|toc|labels]
//	bookmarks: array
//	labels: array
//	toc_title: string
//	toc_depth: integer
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Bookmarks(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.bookmarks", params, options...)
}

// Compare calls POST /v1/pdfs/compare: Compare two PDFs: line-level text diff or per-page visual diff
//
//	fileA (required): file
//	fileB (required): file
//	mode: string [text|visual|pages]
//	pages: string
//	dpi: integer
//	threshold: number
//	region: object
//	sideBySide: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	fileA_url: string
//	fileB_url: string
//	async: boolean
func (a *PdfsAPI) Compare(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.compare", params, options...)
}

// Cover calls POST /v1/pdfs/cover: Add a cover page
//
//	file (required): file
//	image: file
//	title: string
//	subtitle: string
//	author: string
//	date: string
//	lines: array
//	background: string
//	align: string [left|center|right]
//	size: string
//	fontFamily: string
//	color: string
//	lang: string
//	direction: string [auto|ltr|rtl]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Cover(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.cover", params, options...)
}

// DarkMode calls POST /v1/pdfs/dark-mode: Dark mode PDF
//
//	file (required): file
//	pages: string
//	mode: string [invert|night|sepia]
//	strength: number
//	tint: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) DarkMode(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.dark-mode", params, options...)
}

// DecodeCodes calls POST /v1/pdfs/decode-codes: Read codes in a PDF
//
//	file (required): file
//	pages: string
//	dpi: integer
//	formats: array
//	try_harder: boolean
//	unique: boolean
//	include_position: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) DecodeCodes(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.decode-codes", params, options...)
}

// DedupePages calls POST /v1/pdfs/dedupe-pages: Remove duplicate pages
//
//	file (required): file
//	pages: string
//	similarity: number
//	keep: string [first|last]
//	consecutive_only: boolean
//	text_check: boolean
//	dpi: integer
//	dark_level: integer
//	report_only: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) DedupePages(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.dedupe-pages", params, options...)
}

// DeleteByContent calls POST /v1/pdfs/delete-by-content: Delete pages by content
//
//	file (required): file
//	terms (required): array
//	match: string [any|all]
//	action: string [delete|keep]
//	case_sensitive: boolean
//	whole_word: boolean
//	pages: string
//	report_only: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) DeleteByContent(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.delete-by-content", params, options...)
}

// Extract calls POST /v1/pdfs/extract: Extract a page range or per-page/per-range documents
//
//	file (required): file
//	pages: string
//	output: string [single|perPage|perRange]
//	prefix: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Extract(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.extract", params, options...)
}

// Forms calls POST /v1/pdfs/forms: Fill/flatten/list/create AcroForm fields
//
//	file (required): file
//	data: file
//	operation: string [flatten|fill|fillAndFlatten|listFields|createField|editField|exportData|importData]
//	format: string [json|fdf|xfdf]
//	fields: object
//	editFields: array
//	newFields: array
//	flattenForms: boolean
//	generateAppearances: boolean
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Forms(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.forms", params, options...)
}

// FormsBulk calls POST /v1/pdfs/forms-bulk: Bulk fill forms
//
//	file (required): file
//	data_file (required): file
//	mapping: object
//	flatten: boolean
//	output: string [zip|merged]
//	name_column: string
//	prefix: string
//	max: integer
//	skip_empty: boolean
//	ignore_unknown: boolean
//	true_values: string
//	strict_values: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) FormsBulk(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.forms-bulk", params, options...)
}

// HeadersFooters calls POST /v1/pdfs/headers-footers: Add headers, footers and page numbers
//
//	file (required): file
//	header: string
//	footer: string
//	page_numbers: string
//	numbering: string [arabic|roman|ROMAN|alpha|ALPHA]
//	start_at: integer
//	skip_first: boolean
//	pages: string
//	margin: number
//	fontFamily: string
//	fontSize: integer
//	fontWeight: string
//	italic: boolean
//	color: string
//	lang: string
//	direction: string [auto|ltr|rtl]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) HeadersFooters(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.headers-footers", params, options...)
}

// Images calls POST /v1/pdfs/images: Extract embedded raster images
//
//	file (required): file
//	pages: string
//	format: string [png|jpeg|webp]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Images(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.images", params, options...)
}

// InkCoverage calls POST /v1/pdfs/ink-coverage: Ink coverage
//
//	file (required): file
//	pages: string
//	color_threshold: number
//	limit: number
//	price_color: number
//	price_black_white: number
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) InkCoverage(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.ink-coverage", params, options...)
}

// Inspect calls POST /v1/pdfs/inspect: Structure/fonts/signatures/security analysis
//
//	file (required): file
//	checks: array
//	pdfaFlavour: string [auto|1a|1b|2a|2b|2u|3a|3b|3u]
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Inspect(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.inspect", params, options...)
}

// Interleave calls POST /v1/pdfs/interleave: Interleave scans
//
//	file (required): file
//	other (required): file
//	reverse_second: boolean
//	reverse_first: boolean
//	step: integer
//	start_with: string [first|second]
//	leftover: string [keep|drop|error]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Interleave(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.interleave", params, options...)
}

// Layers calls POST /v1/pdfs/layers: PDF layers
//
//	file (required): file
//	operation: string [list|set]
//	show: array
//	hide: array
//	show_all: boolean
//	hide_all: boolean
//	case_sensitive: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Layers(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.layers", params, options...)
}

// Layout calls POST /v1/pdfs/layout: Crop, resize or impose a PDF as a booklet
//
//	file (required): file
//	operation (required): string [crop|resize|booklet]
//	pages: string
//	margin: number
//	margins: object
//	box: object
//	permanent: boolean
//	size: string
//	fit: string [contain|cover|stretch|none]
//	orientation: string [auto|portrait|landscape|keep]
//	background: string
//	sheet: string
//	binding: string [left|right]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Layout(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.layout", params, options...)
}

// Links calls POST /v1/pdfs/links: Links in a PDF
//
//	file (required): file
//	operation: string [list|check|remove|auto-link]
//	pages: string
//	kind: string [all|external|internal|email]
//	pattern: string
//	email: boolean
//	www: boolean
//	max_checks: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Links(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.links", params, options...)
}

// Manipulate calls POST /v1/pdfs/manipulate: Rotate/delete/reorder/resize/annotate/bookmark/link/stamp pages
//
//	file (required): file
//	stampImages: file
//	operations (required): array
//	flattenAnnotations: string [all|print|screen]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Manipulate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.manipulate", params, options...)
}

// Merge calls POST /v1/pdfs/merge: Merge 2+ PDFs into one
//
//	files (required): file
//	sortByName: boolean
//	mode: string [concatenate|collate]
//	collateSize: integer
//	blankSeparator: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Merge(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.merge", params, options...)
}

// Metadata calls POST /v1/pdfs/metadata: Read, edit or remove PDF metadata (document information, XMP ...)
//
//	file (required): file
//	mode: string [read|merge|replace|strip|keep]
//	clean: string [all|location|personal]
//	remove: array
//	remove_groups: array
//	set: object
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Metadata(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.metadata", params, options...)
}

// Ocr calls POST /v1/pdfs/ocr: OCR scanned PDFs to text and/or a searchable PDF
//
//	file (required): file
//	languages: string
//	deskew: boolean
//	denoise: boolean
//	clean: boolean
//	output: string [text|pdf|pdfa|docx|json|tsv|hocr|alto]
//	mode: string [auto|table]
//	tables: boolean
//	force: boolean
//	pages: string
//	dpi: integer
//	psm: integer
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Ocr(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.ocr", params, options...)
}

// Optimize calls POST /v1/pdfs/optimize: Reduce PDF size / repair structure
//
//	file (required): file
//	recompressImages: boolean
//	imageQuality: integer
//	imageColorSpace: string [srgb|grayscale]
//	repair: boolean
//	profile: string [screen|ebook|printer|prepress]
//	downsample_dpi: integer
//	grayscale: boolean
//	target_size_kb: number
//	linearize: boolean
//	engine: string [sharp|qpdf|gs]
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Optimize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.optimize", params, options...)
}

// OutlineText calls POST /v1/pdfs/outline-text: Text to outlines
//
//	file (required): file
//	compatibility: string [1.4|1.5|1.6|1.7]
//	quality: string [keep|screen|ebook|printer|prepress]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) OutlineText(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.outline-text", params, options...)
}

// PlaceSignature calls POST /v1/pdfs/place-signature: Place signature on a PDF
//
//	file (required): file
//	signature (required): file
//	pages: string
//	position: string [bottom-right|bottom-left|bottom-center|top-right|top-left|top-center|center]
//	x: number
//	y: number
//	unit: string [pt|percent]
//	width: number
//	margin: number
//	opacity: number
//	rotation: number
//	anchor_text: string
//	anchor_position: string [right|left|below|above|over]
//	anchor_offset_x: number
//	anchor_offset_y: number
//	anchor_occurrence: string [first|last|all]
//	trim: boolean
//	remove_background: boolean
//	background_level: integer
//	date: boolean
//	date_text: string
//	label: string
//	text_size: number
//	text_color: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) PlaceSignature(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.place-signature", params, options...)
}

// Preflight calls POST /v1/pdfs/preflight: Print preflight
//
//	file (required): file
//	profile: string [web|print|prepress]
//	pages: string
//	min_ppi: integer
//	bleed: number
//	check_fonts: boolean
//	check_images: boolean
//	check_boxes: boolean
//	check_sizes: boolean
//	flag_transparency: boolean
//	strict: boolean
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Preflight(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.preflight", params, options...)
}

// PrintMarks calls POST /v1/pdfs/print-marks: Print marks
//
//	file (required): file
//	pages: string
//	marks: array
//	bleed: number
//	offset: number
//	length: number
//	weight: number
//	slug: number
//	color: string [registration|black]
//	info: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) PrintMarks(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.print-marks", params, options...)
}

// Redact calls POST /v1/pdfs/redact: Secure burn-in redaction: affected pages are rasterized with opaque black boxes and rebuilt in a new PDF -- no text/objects survive underneath
//
//	file (required): file
//	permanent (required): boolean
//	targets: array
//	searchText: array
//	patterns: array
//	caseSensitive: boolean
//	applyRedactAnnotations: boolean
//	dpi: integer
//	padding: number
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Redact(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.redact", params, options...)
}

// RemoveBlank calls POST /v1/pdfs/remove-blank: Remove blank pages
//
//	file (required): file
//	pages: string
//	threshold: number
//	margin: number
//	white_level: integer
//	ignore_specks: number
//	dpi: integer
//	keep_first: boolean
//	text_check: boolean
//	report_only: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) RemoveBlank(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.remove-blank", params, options...)
}

// ReplaceText calls POST /v1/pdfs/replace-text: Find and replace text in a PDF
//
//	file (required): file
//	find: string
//	replace: string
//	rules: array
//	pages: string
//	case_sensitive: boolean
//	whole_word: boolean
//	font: string [helvetica|helvetica-bold|times|courier]
//	color: string
//	background: string
//	shrink_to_fit: boolean
//	remove_original: boolean
//	dpi: integer
//	max_replacements: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) ReplaceText(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.replace-text", params, options...)
}

// Sanitize calls POST /v1/pdfs/sanitize: Sanitize a PDF
//
//	file (required): file
//	remove: array
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Sanitize(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.sanitize", params, options...)
}

// Search calls POST /v1/pdfs/search: Search in a PDF
//
//	file (required): file
//	query (required): string
//	pages: string
//	case_sensitive: boolean
//	whole_word: boolean
//	max_results: integer
//	context: integer
//	highlight: boolean
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Search(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.search", params, options...)
}

// Security calls POST /v1/pdfs/security: Encrypt or decrypt a PDF
//
//	file (required): file
//	operation (required): string [encrypt|decrypt]
//	userPassword: string
//	ownerPassword: string
//	password: string
//	keyLength: integer [40|128|256]
//	permissions: object
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Security(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.security", params, options...)
}

// Sign calls POST /v1/pdfs/sign: Add a genuine PKCS#7 digital signature to a PDF, using a caller-supplied certificate/key
//
//	file (required): file
//	certificateId: integer
//	certPem: string
//	keyPem: string
//	reason: string
//	signerName: string
//	contactInfo: string
//	location: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Sign(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.sign", params, options...)
}

// Split calls POST /v1/pdfs/split: Split a PDF
//
//	file (required): file
//	mode (required): string [every|bookmarks|blank|size]
//	every: integer
//	level: integer
//	max_size_mb: number
//	keep_blank: boolean
//	prefix: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Split(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.split", params, options...)
}

// SplitByCode calls POST /v1/pdfs/split-by-code: Split scan by barcode
//
//	file (required): file
//	mode: string [separator|value]
//	pattern: string
//	remove_separators: boolean
//	unmatched: string [previous|own]
//	name_from_code: boolean
//	prefix: string
//	pages: string
//	dpi: integer
//	formats: array
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) SplitByCode(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.split-by-code", params, options...)
}

// Tables calls POST /v1/pdfs/tables: Extract tables from a PDF
//
//	file (required): file
//	pages: string
//	format: string [json|csv|xlsx]
//	table: integer
//	min_confidence: number
//	min_rows: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	output_bundle: string [zip]
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Tables(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.tables", params, options...)
}

// Text calls POST /v1/pdfs/text: Extract the PDF text layer (not OCR), optionally as heuristic Markdown or HTML
//
//	file (required): file
//	pages: string
//	layout: boolean
//	format: string [text|markdown|html]
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Text(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.text", params, options...)
}

// ToImages calls POST /v1/pdfs/to-images: Rasterize PDF pages to images
//
//	file (required): file
//	pages: string
//	format: string [jpeg|jpg|png|webp]
//	width: integer
//	height: integer
//	dpi: integer
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) ToImages(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.to-images", params, options...)
}

// ToLongImage calls POST /v1/pdfs/to-long-image: PDF to one long image
//
//	file (required): file
//	pages: string
//	dpi: integer
//	width: integer
//	gap: integer
//	gap_color: string
//	background: string
//	format: string [png|jpeg|webp]
//	quality: integer
//	max_height: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) ToLongImage(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.to-long-image", params, options...)
}

// Validate calls POST /v1/pdfs/validate: Validate PDF/A and accessibility
//
//	file (required): file
//	standards: array
//	pdfa_flavour: string [auto|1a|1b|2a|2b|2u|3a|3b|3u]
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Validate(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.validate", params, options...)
}

// VerifySignature calls POST /v1/pdfs/verify-signature: Verify the digital signatures of a PDF
//
//	file (required): file
//	validate_only: boolean
//	presetId: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) VerifySignature(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.verify-signature", params, options...)
}

// Watermark calls POST /v1/pdfs/watermark: Watermark every page of a PDF, or overlay/underlay another PDF onto it
//
//	file (required): file
//	watermarkText: string
//	watermarkImage: file
//	pages: string
//	opacity: number
//	margin: integer
//	position: string [center|top-left|top-right|bottom-left|bottom-right|top|bottom|left|right]
//	fontSize: integer
//	color: string
//	watermarkScale: number
//	pageNumberTemplate: string
//	mode: string [stamp|overlay|underlay]
//	overlayFile: file
//	to: string
//	from: string
//	repeat: string
//	output_bundle: string [zip]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *PdfsAPI) Watermark(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "pdfs.watermark", params, options...)
}

// PresetsAPI holds the presets calls.
type PresetsAPI struct{ client *Client }

// Presets returns the presets calls.
func (c *Client) Presets() *PresetsAPI {
	return &PresetsAPI{c}
}

// Create calls POST /v1/presets: Create a preset
//
//	name (required): string
//	endpoint (required): string
//	parameters (required): object
func (a *PresetsAPI) Create(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "presets.post", params, options...)
}

// Delete calls DELETE /v1/presets/{id}: Delete a preset
//
//	id (required): string
func (a *PresetsAPI) Delete(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "presets.{id}.delete", params, options...)
}

// Get calls GET /v1/presets/{id}: Read a preset
//
//	id (required): string
func (a *PresetsAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "presets.{id}", params, options...)
}

// List calls GET /v1/presets: List presets
//
//	endpoint: string
func (a *PresetsAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "presets", params, options...)
}

// Update calls PUT /v1/presets/{id}: Update a preset
//
//	id (required): string
//	name: string
//	parameters: object
func (a *PresetsAPI) Update(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "presets.{id}.put", params, options...)
}

// RegistryAPI holds the registry calls.
type RegistryAPI struct{ client *Client }

// Registry returns the registry calls.
func (c *Client) Registry() *RegistryAPI {
	return &RegistryAPI{c}
}

// Get calls GET /v1/registry: The one authoritative endpoint registry: every public endpoint with its full parameter schema, quota bucket and job-eligibility flag. Studio builds its operation sidebar and parameter forms from it.
func (a *RegistryAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "registry", params, options...)
}

// RenderAPI holds the render calls.
type RenderAPI struct{ client *Client }

// Render returns the render calls.
func (c *Client) Render() *RenderAPI {
	return &RenderAPI{c}
}

// Calendar calls POST /v1/render/calendar: Calendar page
//
//	view: string [month|year|week]
//	year: integer
//	month: integer
//	date: string
//	locale: string
//	week_start: string [monday|sunday|saturday]
//	week_numbers: boolean
//	mark_weekends: boolean
//	weekend_days: array
//	adjacent_days: boolean
//	events: array
//	holidays: array
//	today: string
//	ruled_lines: boolean
//	notes: string
//	accent: string
//	paper: string [a4|letter|a3]
//	orientation: string [landscape|portrait]
//	output: string [png|pdf]
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) Calendar(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.calendar", params, options...)
}

// Chart calls POST /v1/render/chart: Render a chart from data
//
//	type: string [bar|line|area|scatter|pie|donut|stacked-bar|grouped-bar|histogram]
//	data: array
//	data_file: file
//	x: string
//	y: string
//	color: string
//	title: string
//	spec: object
//	output: string [svg|png|jpeg|webp|avif|pdf]
//	width: integer
//	height: integer
//	theme: string [light|dark]
//	scale: number
//	quality: integer
//	lang: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Chart(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.chart", params, options...)
}

// Code calls POST /v1/render/code: Code to image
//
//	code (required): string
//	language: string
//	output: string [png|jpeg|webp|avif]
//	theme: string [github-dark|github|one-dark|one-light|monokai|nord|dracula|night-owl|tokyo-night|solarized-dark|solarized-light|vs-dark|…]
//	title: string
//	line_numbers: boolean
//	highlight_lines: string
//	window: boolean
//	font_size: number
//	padding: number
//	background: string
//	width: number
//	scale: number
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) Code(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.code", params, options...)
}

// DataReport calls POST /v1/render/data-report: Data report
//
//	file (required): file
//	sheet: string
//	delimiter: string
//	encoding: string
//	header: boolean
//	flatten: boolean
//	infer_types: boolean
//	sections: array
//	columns: array
//	top_values: integer
//	bins: integer
//	preview_rows: integer
//	max_charts: integer
//	decimals: integer
//	notes: string
//	source: string
//	show_date: boolean
//	paper: string [a4|letter|a3]
//	landscape: boolean
//	accent: string
//	output: string [pdf|png]
//	width: integer
//	height: integer
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) DataReport(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.data-report", params, options...)
}

// Designs calls POST /v1/render/designs: Certificate / business card / flyer
//
//	design (required): string [certificate|business-card|flyer]
//	fields (required): object
//	image: file
//	template: string [classic|modern|bold]
//	paper: string
//	orientation: string [auto|landscape|portrait]
//	side: string [front|back|both]
//	accent: string
//	text_color: string
//	align: string [left|center|right]
//	border: boolean
//	seal: boolean
//	image_position: string [top|left|right|background]
//	direction: string [ltr|rtl]
//	output: string [png|pdf]
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Designs(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.designs", params, options...)
}

// Diagram calls POST /v1/render/diagram: Diagram to image
//
//	source (required): string
//	syntax: string [auto|mermaid|dot]
//	output: string [svg|png|jpeg|webp|avif]
//	theme: string [default|neutral|dark|forest|base]
//	engine: string [dot|neato|fdp|circo|twopi|osage]
//	background: string
//	padding: integer
//	width: integer
//	scale: number
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) Diagram(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.diagram", params, options...)
}

// Handwriting calls POST /v1/render/handwriting: Text to handwriting
//
//	file: file
//	text: string
//	paper: string [lined|squared|dotted|blank|legal]
//	ink: string
//	pen: string [fine|medium|thick]
//	font_size: number
//	line_height: number
//	messiness: number
//	slant: number
//	seed: integer
//	margin: number
//	margin_line: boolean
//	paper_color: string
//	line_color: string
//	shrink_to_fit: boolean
//	word_spacing: number
//	paragraph_indent: number
//	output: string [png|pdf|svg]
//	width: integer
//	height: integer
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Handwriting(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.handwriting", params, options...)
}

// HtmlToImage calls POST /v1/render/html-to-image: Render HTML to a PNG/JPEG screenshot
//
//	html: string
//	css: string
//	width: integer
//	height: integer
//	format: string [png|jpeg|webp|avif]
//	deviceScaleFactor: number
//	clip: object
//	waitForSelector: string
//	waitForMilliseconds: integer
//	waitUntil: string [load|domcontentloaded|networkidle0|networkidle2]
//	mediaType: string [screen|print]
//	colorScheme: string [light|dark|no-preference]
//	timezone: string
//	locale: string
//	headers: object
//	cookies: array
//	jpegQuality: integer
//	url: string
//	device: string [iphone-se|iphone-14|iphone-14-pro-max|pixel-7|galaxy-s20|ipad|ipad-pro|android-tablet|laptop|desktop|desktop-4k]
//	userAgent: string
//	blockResources: array
//	waitForFunction: string
//	lang: string
//	fonts: array
//	variables: object
//	templateId: string
//	records: array
//	transparent: boolean
//	fullPage: boolean
//	selector: string
//	scrollTo: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) HtmlToImage(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.html-to-image", params, options...)
}

// HtmlToPdf calls POST /v1/render/html-to-pdf: Render HTML to a PDF
//
//	html: string
//	markdown: string
//	text: string
//	css: string
//	width: integer
//	height: integer
//	format: string [A0|A1|A2|A3|A4|A5|A6|Letter|Legal|Tabloid|Ledger]
//	landscape: boolean
//	margin: integer
//	preferCSSPageSize: boolean
//	scale: number
//	printMode: boolean
//	printBackground: boolean
//	deviceScaleFactor: number
//	waitForSelector: string
//	waitForMilliseconds: integer
//	waitUntil: string [load|domcontentloaded|networkidle0|networkidle2]
//	mediaType: string [screen|print]
//	colorScheme: string [light|dark|no-preference]
//	timezone: string
//	locale: string
//	headers: object
//	cookies: array
//	headerTemplate: string
//	footerTemplate: string
//	url: string
//	device: string [iphone-se|iphone-14|iphone-14-pro-max|pixel-7|galaxy-s20|ipad|ipad-pro|android-tablet|laptop|desktop|desktop-4k]
//	userAgent: string
//	blockResources: array
//	waitForFunction: string
//	lang: string
//	fonts: array
//	variables: object
//	templateId: string
//	records: array
//	pageRanges: string
//	outline: boolean
//	tagged: boolean
//	metadata: object
//	pdfa: string [1b|2b|3b]
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) HtmlToPdf(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.html-to-pdf", params, options...)
}

// Labels calls POST /v1/render/labels: Label sheet
//
//	data: string
//	data_file: file
//	template: string
//	layout: string [avery-5160|avery-5161|avery-5163|avery-5167|avery-5262|avery-5160-name|avery-l7160|avery-l7161|avery-l7163|avery-l7651|avery-l7165|a4-2x7|…]
//	paper: string [a4|letter|legal|a5]
//	landscape: boolean
//	columns: integer
//	rows: integer
//	label_width_mm: number
//	label_height_mm: number
//	margin_top_mm: number
//	margin_left_mm: number
//	gap_x_mm: number
//	gap_y_mm: number
//	skip: integer
//	copies: integer
//	max_labels: integer
//	font: string [sans|serif|mono]
//	font_size: number
//	auto_fit: boolean
//	bold_first_line: boolean
//	line_height: number
//	align: string [left|center|right]
//	valign: string [top|middle|bottom]
//	padding_mm: number
//	direction: string [ltr|rtl]
//	color: string
//	background: string
//	border: boolean
//	radius_mm: number
//	qr_field: string
//	barcode_field: string
//	barcode_type: string [code128|code39|ean13|ean8|upca|itf14|datamatrix|pdf417]
//	code_size_mm: number
//	code_position: string [right|left|bottom|top]
//	barcode_text: boolean
//	sheet_title: string
//	page_numbers: boolean
//	output: string [pdf|png]
//	scale: number
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Labels(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.labels", params, options...)
}

// Map calls POST /v1/render/map: Map chart
//
//	points (required): array
//	projection: string [equirectangular|mercator|equal-earth]
//	view: string [world|fit]
//	bounds: array
//	land_color: string
//	ocean_color: string
//	graticule: boolean
//	labels: boolean
//	connect: boolean
//	legend: boolean
//	radius: number
//	max_radius: number
//	size_by: string [fixed|value]
//	color_by: string [single|group|value]
//	opacity: number
//	dot_color: string
//	padding: number
//	output: string [png|pdf|svg]
//	width: integer
//	height: integer
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) Map(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.map", params, options...)
}

// Math calls POST /v1/render/math: Math to image
//
//	formula (required): string
//	output: string [png|jpeg|webp|avif]
//	display: string [block|inline]
//	font_size: number
//	color: string
//	background: string
//	padding: number
//	scale: number
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) Math(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.math", params, options...)
}

// Model3d calls POST /v1/render/model-3d: 3D model preview
//
//	file (required): file
//	view: string [isometric|front|back|left|right|top|bottom|perspective]
//	up: string [z|y]
//	azimuth: number
//	elevation: number
//	projection: string [orthographic|perspective]
//	color: string
//	edges: boolean
//	edge_color: string
//	wireframe: boolean
//	ground_shadow: boolean
//	axes: boolean
//	grid: boolean
//	light_azimuth: number
//	light_elevation: number
//	ambient: number
//	padding: number
//	turntable: integer
//	max_faces: integer
//	dimensions: boolean
//	unit: string
//	output: string [png|pdf|svg]
//	width: integer
//	height: integer
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Model3d(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.model-3d", params, options...)
}

// Resume calls POST /v1/render/resume: Resume builder
//
//	resume (required): object
//	photo: file
//	template: string [classic|modern|minimal|sidebar|compact]
//	accent: string
//	font: string [sans|serif|mono]
//	font_size: number
//	paper: string [a4|letter]
//	margin: number
//	direction: string [ltr|rtl]
//	locale: string
//	date_format: string [short|long|year|numeric]
//	sections: array
//	section_titles: object
//	bullet_style: string [disc|dash|arrow|none]
//	links: boolean
//	one_page: boolean
//	photo_shape: string [circle|rounded|square]
//	output: string [pdf|png]
//	scale: number
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Resume(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.resume", params, options...)
}

// SiteCapture calls POST /v1/render/site-capture: Capture a whole site
//
//	url (required): string
//	urls: array
//	max_pages: integer
//	depth: integer
//	scope: string [host|domain|path]
//	include: array
//	exclude: array
//	ignore_query: boolean
//	width: integer
//	height: integer
//	device: string
//	full_page: boolean
//	max_height: integer
//	scale: number
//	format: string [png|jpeg|webp]
//	quality: integer
//	wait_until: string [load|domcontentloaded|networkidle0|networkidle2]
//	delay_ms: integer
//	scroll: boolean
//	color_scheme: string [light|dark]
//	hide_selectors: array
//	block_resources: array
//	user_agent: string
//	bundle: string [none|zip]
//	time_limit_seconds: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) SiteCapture(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.site-capture", params, options...)
}

// Table calls POST /v1/render/table: Table to image
//
//	data: string
//	data_file: file
//	title: string
//	output: string [png|jpeg|webp|avif]
//	theme: string [light|dark|blue|green|minimal]
//	striped: boolean
//	borders: string [rows|all|none]
//	font_size: number
//	padding: number
//	width: number
//	max_rows: integer
//	background: string
//	lang: string
//	scale: number
//	quality: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) Table(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.table", params, options...)
}

// Timeline calls POST /v1/render/timeline: Timeline / Gantt
//
//	items (required): array
//	style: string [gantt|timeline]
//	axis: string [auto|day|week|month|quarter|year]
//	show_today: boolean
//	today: string
//	group_rows: boolean
//	show_dates: boolean
//	dependencies: boolean
//	grid: boolean
//	sort: string [input|start|end]
//	padding_days: integer
//	row_height: integer
//	label_width: integer
//	output: string [png|pdf|svg]
//	width: integer
//	height: integer
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	async: boolean
func (a *RenderAPI) Timeline(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.timeline", params, options...)
}

// VisualCheck calls POST /v1/render/visual-check: Visual change check
//
//	file (required): file
//	other (required): file
//	mode: string [overlay|side-by-side|mask|blend]
//	threshold: number
//	ignore_antialiasing: boolean
//	fit: string [strict|cover|contain|stretch]
//	ignore_regions: array
//	max_change_percent: number
//	highlight_color: string
//	fade: number
//	draw_boxes: boolean
//	box_grid: integer
//	min_box_pixels: integer
//	gap: integer
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) VisualCheck(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.visual-check", params, options...)
}

// WordCloud calls POST /v1/render/word-cloud: Word cloud
//
//	file: file
//	text: string
//	words: array
//	language: string [en|de|es|fr|pt|it|none]
//	stopwords: array
//	keep_words: array
//	max_words: integer
//	min_length: integer
//	min_count: integer
//	numbers: boolean
//	case: string [lower|keep|title]
//	weight: string [count|log|rank]
//	shape: string [rectangle|ellipse|heart]
//	rotation: string [none|quarter|mixed]
//	seed: integer
//	font_min: number
//	font_max: number
//	spacing: number
//	bold: boolean
//	color: string
//	uniform_color: boolean
//	output: string [png|pdf|svg]
//	width: integer
//	height: integer
//	scale: number
//	theme: string [light|dark|warm|mono]
//	palette: string [default|pastel|vivid|mono|ocean|sunset]
//	font: string [sans|serif|mono|rounded|hand]
//	background: string
//	title: string
//	subtitle: string
//	validate_only: boolean
//	presetId: string
//	response: string [url|binary|base64]
//	filename: string
//	filename_template: string
//	app: string
//	source_url: string
//	source_urls: array
//	async: boolean
func (a *RenderAPI) WordCloud(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "render.word-cloud", params, options...)
}

// ReportsAPI holds the reports calls.
type ReportsAPI struct{ client *Client }

// Reports returns the reports calls.
func (c *Client) Reports() *ReportsAPI {
	return &ReportsAPI{c}
}

// Create calls POST /v1/reports: Send the team a short note about a problem (a quick report, not a support ticket)
//
//	message (required): string
//	tool: string
//	area: string [studio|dashboard|plugin]
//	where: object
//	env: object
//	kind: string [manual|error]
//	request_id: string
//	error: object
//	settings: object
//	files: array
//	view: object
//	release: string
//	hp: string
func (a *ReportsAPI) Create(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "reports", params, options...)
}

// SubscriptionAPI holds the subscription calls.
type SubscriptionAPI struct{ client *Client }

// Subscription returns the subscription calls.
func (c *Client) Subscription() *SubscriptionAPI {
	return &SubscriptionAPI{c}
}

// Get calls GET /v1/subscription: The authenticated customer's own subscription status, plan detail, and current usage.
func (a *SubscriptionAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "subscription", params, options...)
}

// TemplatesAPI holds the templates calls.
type TemplatesAPI struct{ client *Client }

// Templates returns the templates calls.
func (c *Client) Templates() *TemplatesAPI {
	return &TemplatesAPI{c}
}

// Create calls POST /v1/templates: Create a template
//
//	name (required): string
//	kind: string [html]
//	description: string
//	html (required): string
//	css: string
//	variables: array
func (a *TemplatesAPI) Create(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates.post", params, options...)
}

// Delete calls DELETE /v1/templates/{id}: Delete a template
//
//	id (required): string
func (a *TemplatesAPI) Delete(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates.{id}.delete", params, options...)
}

// File calls PUT /v1/templates/{id}/file: Replace the file of a DOCX / ODT template
//
//	id (required): string
//	file (required): file
//	variables: array
func (a *TemplatesAPI) File(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates.{id}.file.put", params, options...)
}

// Get calls GET /v1/templates/{id}: Get a template
//
//	id (required): string
func (a *TemplatesAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates.{id}", params, options...)
}

// List calls GET /v1/templates: List templates
//
//	kind: string [html|docx]
func (a *TemplatesAPI) List(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates", params, options...)
}

// Update calls PUT /v1/templates/{id}: Update a template
//
//	id (required): string
//	name: string
//	description: string
//	html: string
//	css: string
//	variables: array
func (a *TemplatesAPI) Update(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates.{id}.put", params, options...)
}

// Upload calls POST /v1/templates/upload: Create a DOCX / ODT template
//
//	name (required): string
//	description: string
//	file (required): file
//	variables: array
func (a *TemplatesAPI) Upload(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "templates.upload", params, options...)
}

// UsageAPI holds the usage calls.
type UsageAPI struct{ client *Client }

// Usage returns the usage calls.
func (c *Client) Usage() *UsageAPI {
	return &UsageAPI{c}
}

// Activity calls GET /v1/usage/activity: Use over time and per tool
//
//	range: string
//	key_id: string
//	tz: integer
func (a *UsageAPI) Activity(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "usage.activity", params, options...)
}

// Breakdown calls GET /v1/usage/breakdown: Usage activity behind the usage page: per day, per operation, why requests failed, per key, AI cost and jobs, plus what the plan includes
//
//	range: string [period|7d|30d|month]
//	key_id: string
//	key: string
func (a *UsageAPI) Breakdown(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "usage.breakdown", params, options...)
}

// Calls calls GET /v1/usage/calls: Request log of your keys (time, status, request id, key, operation, size, and the reason for a failure), optionally of one operation
//
//	operation: string
//	key_id: string
//	key: string
//	limit: integer
//	range: string [period|7d|30d|month]
//	before: integer
//	page: integer
func (a *UsageAPI) Calls(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "usage.calls", params, options...)
}

// Get calls GET /v1/usage: The authenticated customer's own usage: current-period snapshot, per-category totals, recent period history, and (if they have more than one key) a per-key breakdown.
//
//	months: integer
func (a *UsageAPI) Get(ctx context.Context, params Params, options ...CallOption) (*Response, error) {
	return a.client.Call(ctx, "usage", params, options...)
}
