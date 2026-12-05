// Code generated from the Davix H2I API contract 3.0.0. DO NOT EDIT.

package h2i

// Every error code the API can return (Error.Code).
const (
	CodeAiConfigurationError      = "ai_configuration_error"
	CodeAiFeatureUnavailable      = "ai_feature_unavailable"
	CodeAiGenerationFailed        = "ai_generation_failed"
	CodeAiInputInvalid            = "ai_input_invalid"
	CodeAiInputTooLarge           = "ai_input_too_large"
	CodeAiModelIncompatible       = "ai_model_incompatible"
	CodeAiModelNotFound           = "ai_model_not_found"
	CodeAiNotConfigured           = "ai_not_configured"
	CodeAiOutputInvalid           = "ai_output_invalid"
	CodeAiParameterUnsupported    = "ai_parameter_unsupported"
	CodeAiProcessingFailed        = "ai_processing_failed"
	CodeAiProviderUnavailable     = "ai_provider_unavailable"
	CodeAiQuotaExceeded           = "ai_quota_exceeded"
	CodeAiRateLimited             = "ai_rate_limited"
	CodeAiSecurityRejected        = "ai_security_rejected"
	CodeAiTimeout                 = "ai_timeout"
	CodeApiKeyLocationNotAllowed  = "api_key_location_not_allowed"
	CodeAssistantUnavailable      = "assistant_unavailable"
	CodeAsyncLimitReached         = "async_limit_reached"
	CodeAsyncNotAllowed           = "async_not_allowed"
	CodeAsyncRequiresCustomerKey  = "async_requires_customer_key"
	CodeCertificateLimitReached   = "certificate_limit_reached"
	CodeCertificatesUnavailable   = "certificates_unavailable"
	CodeConversationFull          = "conversation_full"
	CodeDataConversionFailed      = "data_conversion_failed"
	CodeDemoBusy                  = "demo_busy"
	CodeDemoForbidden             = "demo_forbidden"
	CodeDemoLimitReached          = "demo_limit_reached"
	CodeDemoNotAvailable          = "demo_not_available"
	CodeDemoUnavailable           = "demo_unavailable"
	CodeDependencyUnavailable     = "dependency_unavailable"
	CodeDimensionExceeded         = "dimension_exceeded"
	CodeDuplicateCertificateName  = "duplicate_certificate_name"
	CodeDuplicatePresetName       = "duplicate_preset_name"
	CodeDuplicateTemplateName     = "duplicate_template_name"
	CodeEndpointApiDisabled       = "endpoint_api_disabled"
	CodeEndpointDisabled          = "endpoint_disabled"
	CodeEndpointNotAllowed        = "endpoint_not_allowed"
	CodeExpired                   = "expired"
	CodeFileTooLarge              = "file_too_large"
	CodeFontUnavailable           = "font_unavailable"
	CodeForbidden                 = "forbidden"
	CodeFormatNotAllowed          = "format_not_allowed"
	CodeHtmlRenderFailed          = "html_render_failed"
	CodeHtmlTooLarge              = "html_too_large"
	CodeIdempotencyKeyConflict    = "idempotency_key_conflict"
	CodeImageProcessingFailed     = "image_processing_failed"
	CodeInternalError             = "internal_error"
	CodeInvalidApiKey             = "invalid_api_key"
	CodeInvalidIdempotencyKey     = "invalid_idempotency_key"
	CodeInvalidParameter          = "invalid_parameter"
	CodeInvalidSignature          = "invalid_signature"
	CodeInvalidUpload             = "invalid_upload"
	CodeJobNotCancellable         = "job_not_cancellable"
	CodeJobNotFound               = "job_not_found"
	CodeKeyExpired                = "key_expired"
	CodeKeyLimitReached           = "key_limit_reached"
	CodeKeyNotFound               = "key_not_found"
	CodeKeyQuotaExceeded          = "key_quota_exceeded"
	CodeMessageTooLong            = "message_too_long"
	CodeMissingField              = "missing_field"
	CodeMonthlyQuotaExceeded      = "monthly_quota_exceeded"
	CodeNoSpeech                  = "no_speech"
	CodeNotFound                  = "not_found"
	CodeNotLinked                 = "not_linked"
	CodePdfPageLimitExceeded      = "pdf_page_limit_exceeded"
	CodePdfToolFailed             = "pdf_tool_failed"
	CodePlanQuotaNotConfigured    = "plan_quota_not_configured"
	CodePlanResolutionFailed      = "plan_resolution_failed"
	CodeRateLimitExceeded         = "rate_limit_exceeded"
	CodeRateLimitStoreUnavailable = "rate_limit_store_unavailable"
	CodeRateLimitUnavailable      = "rate_limit_unavailable"
	CodeRateLimited               = "rate_limited"
	CodeRenderSizeExceeded        = "render_size_exceeded"
	CodeRequestOpen               = "request_open"
	CodeRevokeFailed              = "revoke_failed"
	CodeRotateFailed              = "rotate_failed"
	CodeServerBusy                = "server_busy"
	CodeStorageFull               = "storage_full"
	CodeSubscriptionChargeback    = "subscription_chargeback"
	CodeSubscriptionDisabled      = "subscription_disabled"
	CodeSubscriptionPaused        = "subscription_paused"
	CodeSubscriptionRefunded      = "subscription_refunded"
	CodeTimeout                   = "timeout"
	CodeTooManyChats              = "too_many_chats"
	CodeTooManyFiles              = "too_many_files"
	CodeTotalUploadExceeded       = "total_upload_exceeded"
	CodeTranscriptionFailed       = "transcription_failed"
	CodeUnauthorized              = "unauthorized"
	CodeUnsupportedMediaType      = "unsupported_media_type"
	CodeUrlBlocked                = "url_blocked"
	CodeUrlFetchFailed            = "url_fetch_failed"
	CodeWordpressUnavailable      = "wordpress_unavailable"
)

// ErrorCodes lists them all.
var ErrorCodes = []string{
	CodeAiConfigurationError,
	CodeAiFeatureUnavailable,
	CodeAiGenerationFailed,
	CodeAiInputInvalid,
	CodeAiInputTooLarge,
	CodeAiModelIncompatible,
	CodeAiModelNotFound,
	CodeAiNotConfigured,
	CodeAiOutputInvalid,
	CodeAiParameterUnsupported,
	CodeAiProcessingFailed,
	CodeAiProviderUnavailable,
	CodeAiQuotaExceeded,
	CodeAiRateLimited,
	CodeAiSecurityRejected,
	CodeAiTimeout,
	CodeApiKeyLocationNotAllowed,
	CodeAssistantUnavailable,
	CodeAsyncLimitReached,
	CodeAsyncNotAllowed,
	CodeAsyncRequiresCustomerKey,
	CodeCertificateLimitReached,
	CodeCertificatesUnavailable,
	CodeConversationFull,
	CodeDataConversionFailed,
	CodeDemoBusy,
	CodeDemoForbidden,
	CodeDemoLimitReached,
	CodeDemoNotAvailable,
	CodeDemoUnavailable,
	CodeDependencyUnavailable,
	CodeDimensionExceeded,
	CodeDuplicateCertificateName,
	CodeDuplicatePresetName,
	CodeDuplicateTemplateName,
	CodeEndpointApiDisabled,
	CodeEndpointDisabled,
	CodeEndpointNotAllowed,
	CodeExpired,
	CodeFileTooLarge,
	CodeFontUnavailable,
	CodeForbidden,
	CodeFormatNotAllowed,
	CodeHtmlRenderFailed,
	CodeHtmlTooLarge,
	CodeIdempotencyKeyConflict,
	CodeImageProcessingFailed,
	CodeInternalError,
	CodeInvalidApiKey,
	CodeInvalidIdempotencyKey,
	CodeInvalidParameter,
	CodeInvalidSignature,
	CodeInvalidUpload,
	CodeJobNotCancellable,
	CodeJobNotFound,
	CodeKeyExpired,
	CodeKeyLimitReached,
	CodeKeyNotFound,
	CodeKeyQuotaExceeded,
	CodeMessageTooLong,
	CodeMissingField,
	CodeMonthlyQuotaExceeded,
	CodeNoSpeech,
	CodeNotFound,
	CodeNotLinked,
	CodePdfPageLimitExceeded,
	CodePdfToolFailed,
	CodePlanQuotaNotConfigured,
	CodePlanResolutionFailed,
	CodeRateLimitExceeded,
	CodeRateLimitStoreUnavailable,
	CodeRateLimitUnavailable,
	CodeRateLimited,
	CodeRenderSizeExceeded,
	CodeRequestOpen,
	CodeRevokeFailed,
	CodeRotateFailed,
	CodeServerBusy,
	CodeStorageFull,
	CodeSubscriptionChargeback,
	CodeSubscriptionDisabled,
	CodeSubscriptionPaused,
	CodeSubscriptionRefunded,
	CodeTimeout,
	CodeTooManyChats,
	CodeTooManyFiles,
	CodeTotalUploadExceeded,
	CodeTranscriptionFailed,
	CodeUnauthorized,
	CodeUnsupportedMediaType,
	CodeUrlBlocked,
	CodeUrlFetchFailed,
	CodeWordpressUnavailable,
}
