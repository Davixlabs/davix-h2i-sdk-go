// Code generated from the Davix H2I API contract 3.0.0. DO NOT EDIT.

package h2i

// The values a field accepts, for example h2i.ImageFormatWebp == "webp".
const (
	AccountActivityTypeAll     = "all"
	AccountActivityTypeSignin  = "signin"
	AccountActivityTypeKeys    = "keys"
	AccountActivityTypePlan    = "plan"
	AccountActivityTypeProfile = "profile"
	AccountActivityTypePrivacy = "privacy"
)

const (
	AccountAreaStudio    = "studio"
	AccountAreaDashboard = "dashboard"
	AccountAreaPlugin    = "plugin"
)

const (
	AccountKindManual = "manual"
	AccountKindError  = "error"
)

const (
	AccountPrivacyRequestTypeExport = "export"
	AccountPrivacyRequestTypeErase  = "erase"
)

const (
	AiAnswerStyleConcise  = "concise"
	AiAnswerStyleDetailed = "detailed"
)

const (
	AiAspectRatioV11  = "1:1"
	AiAspectRatioV169 = "16:9"
	AiAspectRatioV916 = "9:16"
	AiAspectRatioV43  = "4:3"
	AiAspectRatioV34  = "3:4"
	AiAspectRatioV32  = "3:2"
	AiAspectRatioV23  = "2:3"
	AiAspectRatioV219 = "21:9"
)

const (
	AiCategoriesItemSexual        = "sexual"
	AiCategoriesItemNudity        = "nudity"
	AiCategoriesItemViolence      = "violence"
	AiCategoriesItemGraphicInjury = "graphic_injury"
	AiCategoriesItemHateSymbols   = "hate_symbols"
	AiCategoriesItemSelfHarm      = "self_harm"
	AiCategoriesItemWeapons       = "weapons"
	AiCategoriesItemDrugs         = "drugs"
	AiCategoriesItemMinorsRisk    = "minors_risk"
	AiCategoriesItemSpamOrScam    = "spam_or_scam"
)

const (
	AiCategoryAny         = "any"
	AiCategorySerif       = "serif"
	AiCategorySansSerif   = "sans-serif"
	AiCategoryMonospace   = "monospace"
	AiCategoryDisplay     = "display"
	AiCategoryHandwriting = "handwriting"
)

const (
	AiConditionNew      = "new"
	AiConditionLikeNew  = "like-new"
	AiConditionGood     = "good"
	AiConditionFair     = "fair"
	AiConditionForParts = "for-parts"
)

const (
	AiContentCoverLetterToneProfessional = "professional"
	AiContentCoverLetterToneFriendly     = "friendly"
	AiContentCoverLetterToneEnthusiastic = "enthusiastic"
	AiContentCoverLetterToneConfident    = "confident"
	AiContentCoverLetterToneFormal       = "formal"
)

const (
	AiContentDocumentFormatMarkdown = "markdown"
	AiContentDocumentFormatPlain    = "plain"
	AiContentDocumentFormatHtml     = "html"
)

const (
	AiContentEmailReplyToneNeutral      = "neutral"
	AiContentEmailReplyToneFriendly     = "friendly"
	AiContentEmailReplyToneProfessional = "professional"
	AiContentEmailReplyToneApologetic   = "apologetic"
	AiContentEmailReplyToneFirm         = "firm"
	AiContentEmailReplyToneEnthusiastic = "enthusiastic"
)

const (
	AiContentHtmlDesignStyleStylesheet = "stylesheet"
	AiContentHtmlDesignStyleInline     = "inline"
)

const (
	AiContentListingPlatformGeneric  = "generic"
	AiContentListingPlatformEbay     = "ebay"
	AiContentListingPlatformEtsy     = "etsy"
	AiContentListingPlatformAmazon   = "amazon"
	AiContentListingPlatformFacebook = "facebook"
	AiContentListingPlatformOlx      = "olx"
	AiContentListingPlatformVinted   = "vinted"
)

const (
	AiContentQuizTypeMultipleChoice = "multiple_choice"
	AiContentQuizTypeTrueFalse      = "true_false"
	AiContentQuizTypeShortAnswer    = "short_answer"
	AiContentQuizTypeFlashcards     = "flashcards"
	AiContentQuizTypeMixed          = "mixed"
)

const (
	AiContentSocialPostPlatformTwitter   = "twitter"
	AiContentSocialPostPlatformLinkedin  = "linkedin"
	AiContentSocialPostPlatformFacebook  = "facebook"
	AiContentSocialPostPlatformInstagram = "instagram"
	AiContentSocialPostPlatformThreads   = "threads"
	AiContentSocialPostPlatformGeneric   = "generic"
)

const (
	AiCropHeadShoulders = "head-shoulders"
	AiCropBust          = "bust"
	AiCropFull          = "full"
)

const (
	AiDialectExcel       = "excel"
	AiDialectSheets      = "sheets"
	AiDialectLibreoffice = "libreoffice"
)

const (
	AiDifficultyEasy   = "easy"
	AiDifficultyMedium = "medium"
	AiDifficultyHard   = "hard"
	AiDifficultyMixed  = "mixed"
)

const (
	AiDocumentsChartOutputPng = "png"
	AiDocumentsChartOutputSvg = "svg"
)

const (
	AiDocumentsChecklistStrictnessLenient = "lenient"
	AiDocumentsChecklistStrictnessNormal  = "normal"
	AiDocumentsChecklistStrictnessStrict  = "strict"
)

const (
	AiDocumentsColumnTypeText     = "text"
	AiDocumentsColumnTypeNumber   = "number"
	AiDocumentsColumnTypeCategory = "category"
	AiDocumentsColumnTypeBoolean  = "boolean"
)

const (
	AiDocumentsDetectPiiTypesItemName        = "name"
	AiDocumentsDetectPiiTypesItemEmail       = "email"
	AiDocumentsDetectPiiTypesItemPhone       = "phone"
	AiDocumentsDetectPiiTypesItemAddress     = "address"
	AiDocumentsDetectPiiTypesItemIdNumber    = "id_number"
	AiDocumentsDetectPiiTypesItemFinancial   = "financial"
	AiDocumentsDetectPiiTypesItemDateOfBirth = "date_of_birth"
	AiDocumentsDetectPiiTypesItemHealth      = "health"
	AiDocumentsDetectPiiTypesItemCredential  = "credential"
	AiDocumentsDetectPiiTypesItemIpAddress   = "ip_address"
	AiDocumentsDetectPiiTypesItemOther       = "other"
)

const (
	AiDocumentsEntitiesTypesItemPerson       = "person"
	AiDocumentsEntitiesTypesItemOrganization = "organization"
	AiDocumentsEntitiesTypesItemPlace        = "place"
	AiDocumentsEntitiesTypesItemDate         = "date"
	AiDocumentsEntitiesTypesItemMoney        = "money"
	AiDocumentsEntitiesTypesItemEvent        = "event"
	AiDocumentsEntitiesTypesItemProduct      = "product"
	AiDocumentsEntitiesTypesItemLaw          = "law"
)

const (
	AiDocumentsFormulaModeWrite   = "write"
	AiDocumentsFormulaModeExplain = "explain"
	AiDocumentsFormulaModeFix     = "fix"
)

const (
	AiDocumentsHumanizeStrengthLight  = "light"
	AiDocumentsHumanizeStrengthMedium = "medium"
	AiDocumentsHumanizeStrengthStrong = "strong"
)

const (
	AiDocumentsHumanizeToneCasual       = "casual"
	AiDocumentsHumanizeToneFriendly     = "friendly"
	AiDocumentsHumanizeToneProfessional = "professional"
	AiDocumentsHumanizeToneFormal       = "formal"
	AiDocumentsHumanizeToneConfident    = "confident"
	AiDocumentsHumanizeToneSimple       = "simple"
	AiDocumentsHumanizeToneWarm         = "warm"
)

const (
	AiDocumentsRewriteStyleFormal     = "formal"
	AiDocumentsRewriteStyleCasual     = "casual"
	AiDocumentsRewriteStyleConcise    = "concise"
	AiDocumentsRewriteStyleFriendly   = "friendly"
	AiDocumentsRewriteStyleAcademic   = "academic"
	AiDocumentsRewriteStyleMarketing  = "marketing"
	AiDocumentsRewriteStyleSimplified = "simplified"
)

const (
	AiDocumentsSummarizeStyleParagraph = "paragraph"
	AiDocumentsSummarizeStyleBullets   = "bullets"
)

const (
	AiExportNone = "none"
	AiExportCsv  = "csv"
	AiExportJson = "json"
	AiExportAnki = "anki"
)

const (
	AiFillNatural = "natural"
	AiFillPlain   = "plain"
)

const (
	AiFocusAll        = "all"
	AiFocusSkills     = "skills"
	AiFocusExperience = "experience"
)

const (
	AiFontSans    = "sans"
	AiFontSerif   = "serif"
	AiFontMono    = "mono"
	AiFontRounded = "rounded"
)

const (
	AiFormalityFormal   = "formal"
	AiFormalityInformal = "informal"
	AiFormalityNeutral  = "neutral"
)

const (
	AiFormatPlain = "plain"
	AiFormatHtml  = "html"
)

const (
	AiGapsKeep = "keep"
	AiGapsDrop = "drop"
)

const (
	AiGenerationEditModeEdit              = "edit"
	AiGenerationEditModeReplaceBackground = "replace-background"
	AiGenerationEditModeRemoveObject      = "remove-object"
	AiGenerationEditModeReplaceObject     = "replace-object"
	AiGenerationEditModeGenerativeFill    = "generative-fill"
)

const (
	AiGenerationLogoBackgroundTransparent = "transparent"
	AiGenerationLogoBackgroundWhite       = "white"
	AiGenerationLogoBackgroundBlack       = "black"
	AiGenerationLogoBackgroundColor       = "color"
)

const (
	AiGenerationLogoStyleMinimal = "minimal"
	AiGenerationLogoStyleModern  = "modern"
	AiGenerationLogoStylePlayful = "playful"
	AiGenerationLogoStyleElegant = "elegant"
	AiGenerationLogoStyleBold    = "bold"
	AiGenerationLogoStyleVintage = "vintage"
	AiGenerationLogoStyleTech    = "tech"
	AiGenerationLogoStyleOrganic = "organic"
)

const (
	AiGenerationPortraitBackgroundKeep       = "keep"
	AiGenerationPortraitBackgroundNeutral    = "neutral"
	AiGenerationPortraitBackgroundOffice     = "office"
	AiGenerationPortraitBackgroundOutdoor    = "outdoor"
	AiGenerationPortraitBackgroundStudioGray = "studio-gray"
	AiGenerationPortraitBackgroundWhite      = "white"
	AiGenerationPortraitBackgroundCustom     = "custom"
)

const (
	AiGenerationPortraitStyleProfessionalHeadshot = "professional-headshot"
	AiGenerationPortraitStyleLinkedin             = "linkedin"
	AiGenerationPortraitStylePassportStyle        = "passport-style"
	AiGenerationPortraitStyleStudio               = "studio"
	AiGenerationPortraitStyleCinematic            = "cinematic"
	AiGenerationPortraitStyleOilPainting          = "oil-painting"
	AiGenerationPortraitStyleWatercolor           = "watercolor"
	AiGenerationPortraitStyleAnime                = "anime"
	AiGenerationPortraitStyleCartoon              = "cartoon"
	AiGenerationPortraitStylePencilSketch         = "pencil-sketch"
	AiGenerationPortraitStyleVintage              = "vintage"
	AiGenerationPortraitStyleCustom               = "custom"
)

const (
	AiGenerationPosterSizeA4      = "a4"
	AiGenerationPosterSizeA3      = "a3"
	AiGenerationPosterSizeLetter  = "letter"
	AiGenerationPosterSizeTabloid = "tabloid"
	AiGenerationPosterSizeCustom  = "custom"
)

const (
	AiGenerationProductBackgroundStudioWhite = "studio-white"
	AiGenerationProductBackgroundGradient    = "gradient"
	AiGenerationProductBackgroundLifestyle   = "lifestyle"
	AiGenerationProductBackgroundCustom      = "custom"
)

const (
	AiGenerationRemoveBackgroundOutputCutout = "cutout"
	AiGenerationRemoveBackgroundOutputMask   = "mask"
)

const (
	AiGenerationSketchModeSketch = "sketch"
	AiGenerationSketchModeRoom   = "room"
	AiGenerationSketchModeTryOn  = "try-on"
)

const (
	AiGenerationSocialPlatformInstagramSquare = "instagram-square"
	AiGenerationSocialPlatformInstagramStory  = "instagram-story"
	AiGenerationSocialPlatformTwitter         = "twitter"
	AiGenerationSocialPlatformFacebook        = "facebook"
	AiGenerationSocialPlatformLinkedin        = "linkedin"
	AiGenerationSocialPlatformPinterest       = "pinterest"
)

const (
	AiGenerationThumbnailPlatformYoutube = "youtube"
	AiGenerationThumbnailPlatformBlog    = "blog"
	AiGenerationThumbnailPlatformGeneric = "generic"
)

const (
	AiGroundingStrict = "strict"
	AiGroundingFlag   = "flag"
	AiGroundingOff    = "off"
)

const (
	AiGroupByCategory = "category"
	AiGroupByDate     = "date"
	AiGroupByMerchant = "merchant"
	AiGroupByNone     = "none"
)

const (
	AiImagesCaptionToneNeutral      = "neutral"
	AiImagesCaptionToneFriendly     = "friendly"
	AiImagesCaptionToneProfessional = "professional"
	AiImagesCaptionTonePlayful      = "playful"
)

const (
	AiImagesDescribeDetailBrief    = "brief"
	AiImagesDescribeDetailStandard = "standard"
	AiImagesDescribeDetailDetailed = "detailed"
)

const (
	AiImagesModerateStrictnessLow    = "low"
	AiImagesModerateStrictnessMedium = "medium"
	AiImagesModerateStrictnessHigh   = "high"
)

const (
	AiImagesPromptDetailShort  = "short"
	AiImagesPromptDetailMedium = "medium"
	AiImagesPromptDetailLong   = "long"
)

const (
	AiImagesPromptTargetGeneric         = "generic"
	AiImagesPromptTargetMidjourney      = "midjourney"
	AiImagesPromptTargetStableDiffusion = "stable-diffusion"
	AiImagesPromptTargetDallE           = "dall-e"
	AiImagesPromptTargetFlux            = "flux"
)

const (
	AiIncludeEndpoints = "endpoints"
)

const (
	AiIncludeItemEntities  = "entities"
	AiIncludeItemDates     = "dates"
	AiIncludeItemAmounts   = "amounts"
	AiIncludeItemAddresses = "addresses"
)

const (
	AiKindLetter       = "letter"
	AiKindReport       = "report"
	AiKindArticle      = "article"
	AiKindProposal     = "proposal"
	AiKindMemo         = "memo"
	AiKindEssay        = "essay"
	AiKindPressRelease = "press-release"
	AiKindPolicy       = "policy"
	AiKindOther        = "other"
)

const (
	AiLayoutStacked    = "stacked"
	AiLayoutHorizontal = "horizontal"
	AiLayoutMarkOnly   = "mark-only"
)

const (
	AiLengthShort  = "short"
	AiLengthMedium = "medium"
	AiLengthLong   = "long"
)

const (
	AiLevelSchool     = "school"
	AiLevelHighSchool = "high-school"
	AiLevelUniversity = "university"
)

const (
	AiLikenessHigh   = "high"
	AiLikenessMedium = "medium"
)

const (
	AiLocaleComma     = "comma"
	AiLocaleSemicolon = "semicolon"
)

const (
	AiModeGrammar  = "grammar"
	AiModeSpelling = "spelling"
	AiModeBoth     = "both"
)

const (
	AiNamesTitle    = "title"
	AiNamesType     = "type"
	AiNamesNumbered = "numbered"
)

const (
	AiOcrFormulaTableTargetAuto     = "auto"
	AiOcrFormulaTableTargetLatex    = "latex"
	AiOcrFormulaTableTargetMarkdown = "markdown"
	AiOcrFormulaTableTargetCsv      = "csv"
	AiOcrFormulaTableTargetHtml     = "html"
)

const (
	AiOcrMathFormatPlain = "plain"
	AiOcrMathFormatLatex = "latex"
)

const (
	AiOnUnsupportedError  = "error"
	AiOnUnsupportedIgnore = "ignore"
)

const (
	AiOutputSeparate = "separate"
	AiOutputCombined = "combined"
)

const (
	AiOutputFormatPng  = "png"
	AiOutputFormatJpeg = "jpeg"
	AiOutputFormatWebp = "webp"
)

const (
	AiOutputModalityText  = "text"
	AiOutputModalityImage = "image"
	AiOutputModalityAudio = "audio"
)

const (
	AiPreferAny    = "any"
	AiPreferFree   = "free"
	AiPreferSystem = "system"
)

const (
	AiPreserveStructure = "structure"
	AiPreserveColors    = "colors"
	AiPreserveSubject   = "subject"
	AiPreserveNone      = "none"
)

const (
	AiQualityStandard = "standard"
	AiQualityHigh     = "high"
)

const (
	AiRoleSystem    = "system"
	AiRoleUser      = "user"
	AiRoleAssistant = "assistant"
)

const (
	AiScaleV2 = 2
	AiScaleV4 = 4
)

const (
	AiSeparatorEmpty  = "_"
	AiSeparatorEmpty2 = "-"
	AiSeparatorEmpty3 = " "
	AiSeparatorEmpty4 = "."
)

const (
	AiSizeV512 = "512"
	AiSizeV1k  = "1K"
	AiSizeV2k  = "2K"
)

const (
	AiStrategyAuto   = "auto"
	AiStrategyLocal  = "local"
	AiStrategyVision = "vision"
)

const (
	AiStrengthLow    = "low"
	AiStrengthMedium = "medium"
	AiStrengthHigh   = "high"
)

const (
	AiTargetAspectRatioV11  = "1:1"
	AiTargetAspectRatioV169 = "16:9"
	AiTargetAspectRatioV916 = "9:16"
	AiTargetAspectRatioV43  = "4:3"
	AiTargetAspectRatioV34  = "3:4"
	AiTargetAspectRatioV32  = "3:2"
	AiTargetAspectRatioV23  = "2:3"
	AiTargetAspectRatioV219 = "21:9"
)

const (
	AiTargetLengthShorter = "shorter"
	AiTargetLengthSame    = "same"
	AiTargetLengthLonger  = "longer"
)

const (
	AiTextPositionTop    = "top"
	AiTextPositionCenter = "center"
	AiTextPositionBottom = "bottom"
)

const (
	AiToCsv  = "csv"
	AiToTsv  = "tsv"
	AiToJson = "json"
	AiToXlsx = "xlsx"
)

const (
	AiToneNeutral      = "neutral"
	AiToneFriendly     = "friendly"
	AiToneProfessional = "professional"
	AiTonePersuasive   = "persuasive"
	AiTonePlayful      = "playful"
)

const (
	AiTone2Neutral      = "neutral"
	AiTone2Friendly     = "friendly"
	AiTone2Professional = "professional"
	AiTone2Playful      = "playful"
	AiTone2Persuasive   = "persuasive"
)

const (
	AiTypeString   = "string"
	AiTypeNumber   = "number"
	AiTypeDate     = "date"
	AiTypeCurrency = "currency"
	AiTypeBoolean  = "boolean"
	AiTypeList     = "list"
)

const (
	AlignLeft   = "left"
	AlignCenter = "center"
	AlignRight  = "right"
)

const (
	CleanAll      = "all"
	CleanLocation = "location"
	CleanPersonal = "personal"
)

const (
	ColorSpaceSrgb      = "srgb"
	ColorSpaceGrayscale = "grayscale"
	ColorSpaceCmyk      = "cmyk"
)

const (
	DataActionAuto   = "auto"
	DataActionRead   = "read"
	DataActionCreate = "create"
)

const (
	DataAddressTypeHome = "home"
	DataAddressTypeWork = "work"
)

const (
	DataAggregateFirst         = "first"
	DataAggregateLast          = "last"
	DataAggregateSum           = "sum"
	DataAggregateMean          = "mean"
	DataAggregateCount         = "count"
	DataAggregateMin           = "min"
	DataAggregateMax           = "max"
	DataAggregateMedian        = "median"
	DataAggregateConcat        = "concat"
	DataAggregateCountDistinct = "count_distinct"
)

const (
	DataAlgorithmLevenshtein = "levenshtein"
	DataAlgorithmJaroWinkler = "jaro-winkler"
	DataAlgorithmTrigram     = "trigram"
	DataAlgorithmTokenSort   = "token-sort"
	DataAlgorithmTokenSet    = "token-set"
	DataAlgorithmPhonetic    = "phonetic"
)

const (
	DataArrayStyleIndex = "index"
	DataArrayStyleComma = "comma"
	DataArrayStyleJson  = "json"
)

const (
	DataBankFromAuto    = "auto"
	DataBankFromOfx     = "ofx"
	DataBankFromQif     = "qif"
	DataBankFromMt940   = "mt940"
	DataBankFromCamt053 = "camt053"
	DataBankFromTable   = "table"
)

const (
	DataBankSortFile     = "file"
	DataBankSortDate     = "date"
	DataBankSortDateDesc = "date_desc"
)

const (
	DataBankToTable   = "table"
	DataBankToQif     = "qif"
	DataBankToOfx     = "ofx"
	DataBankToCamt053 = "camt053"
)

const (
	DataBlockNone        = "none"
	DataBlockFirstLetter = "first-letter"
	DataBlockPrefix3     = "prefix-3"
	DataBlockSoundex     = "soundex"
	DataBlockToken       = "token"
)

const (
	DataBordersNone   = "none"
	DataBordersHeader = "header"
	DataBordersAll    = "all"
)

const (
	DataCalendarMethodPublish = "PUBLISH"
	DataCalendarMethodRequest = "REQUEST"
	DataCalendarMethodCancel  = "CANCEL"
)

const (
	DataCalendarSortStart = "start"
	DataCalendarSortNone  = "none"
)

const (
	DataColumnsAll    = "all"
	DataColumnsCommon = "common"
)

const (
	DataConfigFromAuto       = "auto"
	DataConfigFromJson       = "json"
	DataConfigFromYaml       = "yaml"
	DataConfigFromToml       = "toml"
	DataConfigFromIni        = "ini"
	DataConfigFromEnv        = "env"
	DataConfigFromProperties = "properties"
)

const (
	DataConfigToJson       = "json"
	DataConfigToYaml       = "yaml"
	DataConfigToToml       = "toml"
	DataConfigToIni        = "ini"
	DataConfigToEnv        = "env"
	DataConfigToProperties = "properties"
)

const (
	DataContactsSortName = "name"
	DataContactsSortNone = "none"
)

const (
	DataDateOrderAuto = "auto"
	DataDateOrderDmy  = "dmy"
	DataDateOrderMdy  = "mdy"
	DataDateOrderYmd  = "ymd"
)

const (
	DataDecimalAuto  = "auto"
	DataDecimalDot   = "dot"
	DataDecimalComma = "comma"
)

const (
	DataDedupeOutputAll        = "all"
	DataDedupeOutputUnique     = "unique"
	DataDedupeOutputDuplicates = "duplicates"
)

const (
	DataDirectionAll    = "all"
	DataDirectionCredit = "credit"
	DataDirectionDebit  = "debit"
)

const (
	DataEmailTypeInternet = "internet"
	DataEmailTypeWork     = "work"
	DataEmailTypeHome     = "home"
)

const (
	DataEmptyValuesKeep = "keep"
	DataEmptyValuesDrop = "drop"
	DataEmptyValuesFill = "fill"
)

const (
	DataFilterAll     = "all"
	DataFilterValid   = "valid"
	DataFilterInvalid = "invalid"
)

const (
	DataFromCrsV4326 = "4326"
	DataFromCrsV3857 = "3857"
)

const (
	DataFuzzyMatchOutputMatches        = "matches"
	DataFuzzyMatchOutputAllLeft        = "all-left"
	DataFuzzyMatchOutputUnmatchedLeft  = "unmatched-left"
	DataFuzzyMatchOutputUnmatchedRight = "unmatched-right"
)

const (
	DataFuzzyMatchToCsv  = "csv"
	DataFuzzyMatchToTsv  = "tsv"
	DataFuzzyMatchToXlsx = "xlsx"
	DataFuzzyMatchToJson = "json"
)

const (
	DataGeoToGeojson = "geojson"
	DataGeoToKml     = "kml"
	DataGeoToGpx     = "gpx"
	DataGeoToCsv     = "csv"
	DataGeoToWkt     = "wkt"
)

const (
	DataHeadersKeep  = "keep"
	DataHeadersTrim  = "trim"
	DataHeadersSnake = "snake"
	DataHeadersLower = "lower"
	DataHeadersUpper = "upper"
	DataHeadersTitle = "title"
)

const (
	DataJoinTypeInner = "inner"
	DataJoinTypeLeft  = "left"
	DataJoinTypeRight = "right"
	DataJoinTypeOuter = "outer"
)

const (
	DataLocalizationFromAuto       = "auto"
	DataLocalizationFromTable      = "table"
	DataLocalizationFromJson       = "json"
	DataLocalizationFromArb        = "arb"
	DataLocalizationFromPo         = "po"
	DataLocalizationFromXliff      = "xliff"
	DataLocalizationFromAndroid    = "android"
	DataLocalizationFromStrings    = "strings"
	DataLocalizationFromProperties = "properties"
	DataLocalizationFromYaml       = "yaml"
)

const (
	DataLocalizationToTable      = "table"
	DataLocalizationToJson       = "json"
	DataLocalizationToArb        = "arb"
	DataLocalizationToPo         = "po"
	DataLocalizationToXliff      = "xliff"
	DataLocalizationToAndroid    = "android"
	DataLocalizationToStrings    = "strings"
	DataLocalizationToProperties = "properties"
	DataLocalizationToYaml       = "yaml"
)

const (
	DataLogsFormatAuto   = "auto"
	DataLogsFormatAccess = "access"
	DataLogsFormatSyslog = "syslog"
	DataLogsFormatJson   = "json"
	DataLogsFormatLogfmt = "logfmt"
	DataLogsFormatCustom = "custom"
)

const (
	DataLogsSortFile     = "file"
	DataLogsSortTime     = "time"
	DataLogsSortTimeDesc = "time_desc"
)

const (
	DataMergeModeAppend = "append"
	DataMergeModeJoin   = "join"
)

const (
	DataNameBySheet     = "sheet"
	DataNameByFileSheet = "file-sheet"
	DataNameByIndex     = "index"
)

const (
	DataNameOrderFirstLast = "first_last"
	DataNameOrderLastFirst = "last_first"
)

const (
	DataOpSelect = "select"
	DataOpDrop   = "drop"
	DataOpRename = "rename"
	DataOpFilter = "filter"
	DataOpSort   = "sort"
	DataOpLimit  = "limit"
	DataOpOffset = "offset"
	DataOpSet    = "set"
	DataOpCast   = "cast"
	DataOpDedupe = "dedupe"
)

const (
	DataOutliersMethodZscore = "zscore"
	DataOutliersMethodMad    = "mad"
	DataOutliersMethodIqr    = "iqr"
)

const (
	DataOutliersOutputAnnotate = "annotate"
	DataOutliersOutputOutliers = "outliers"
	DataOutliersOutputSummary  = "summary"
)

const (
	DataPathQueryModeAll    = "all"
	DataPathQueryModeFirst  = "first"
	DataPathQueryModeLast   = "last"
	DataPathQueryModeCount  = "count"
	DataPathQueryModeExists = "exists"
)

const (
	DataPathQuerySortAsc  = "asc"
	DataPathQuerySortDesc = "desc"
)

const (
	DataPhoneTypeCell  = "cell"
	DataPhoneTypeWork  = "work"
	DataPhoneTypeHome  = "home"
	DataPhoneTypeVoice = "voice"
	DataPhoneTypeFax   = "fax"
)

const (
	DataQuoteStyleQuoted = "quoted"
	DataQuoteStylePlain  = "plain"
	DataQuoteStyleAuto   = "auto"
)

const (
	DataRepairJsonOutputJson    = "json"
	DataRepairJsonOutputNdjson  = "ndjson"
	DataRepairJsonOutputCompact = "compact"
)

const (
	DataRequireAll = "all"
	DataRequireAny = "any"
)

const (
	DataReshapeOperationUnpivot   = "unpivot"
	DataReshapeOperationPivot     = "pivot"
	DataReshapeOperationTranspose = "transpose"
)

const (
	DataSheetNamesAuto      = "auto"
	DataSheetNamesSheet     = "sheet"
	DataSheetNamesFile      = "file"
	DataSheetNamesFileSheet = "file-sheet"
)

const (
	DataSideBoth = "both"
	DataSideHigh = "high"
	DataSideLow  = "low"
)

const (
	DataTableFormatCsv    = "csv"
	DataTableFormatTsv    = "tsv"
	DataTableFormatXlsx   = "xlsx"
	DataTableFormatJson   = "json"
	DataTableFormatNdjson = "ndjson"
	DataTableFormatMd     = "md"
	DataTableFormatHtml   = "html"
)

const (
	DataTableToCsv    = "csv"
	DataTableToTsv    = "tsv"
	DataTableToXlsx   = "xlsx"
	DataTableToJson   = "json"
	DataTableToNdjson = "ndjson"
	DataTableToMd     = "md"
	DataTableToHtml   = "html"
)

const (
	DataTargetAuto     = "auto"
	DataTargetRows     = "rows"
	DataTargetDocument = "document"
)

const (
	DataTemplateCustomers    = "customers"
	DataTemplateOrders       = "orders"
	DataTemplateProducts     = "products"
	DataTemplateEmployees    = "employees"
	DataTemplateTransactions = "transactions"
)

const (
	DataTextCaseKeep  = "keep"
	DataTextCaseLower = "lower"
	DataTextCaseUpper = "upper"
	DataTextCaseTitle = "title"
)

const (
	DataThemeBlue   = "blue"
	DataThemeGreen  = "green"
	DataThemeRed    = "red"
	DataThemePurple = "purple"
	DataThemeOrange = "orange"
	DataThemeTeal   = "teal"
	DataThemeDark   = "dark"
	DataThemeMono   = "mono"
)

const (
	DataToXlsx   = "xlsx"
	DataToOds    = "ods"
	DataToMd     = "md"
	DataToHtml   = "html"
	DataToXls    = "xls"
	DataToCsv    = "csv"
	DataToJson   = "json"
	DataToXml    = "xml"
	DataToTsv    = "tsv"
	DataToNdjson = "ndjson"
	DataToYaml   = "yaml"
	DataToToml   = "toml"
	DataToSql    = "sql"
)

const (
	DataToCrsV4326 = "4326"
	DataToCrsV3857 = "3857"
)

const (
	DataTrendNone          = "none"
	DataTrendLinear        = "linear"
	DataTrendMovingAverage = "moving_average"
	DataTrendExponential   = "exponential"
)

const (
	DataVersionV30 = "3.0"
	DataVersionV40 = "4.0"
)

const (
	DataWorkbooksFormatXlsx   = "xlsx"
	DataWorkbooksFormatCsv    = "csv"
	DataWorkbooksFormatTsv    = "tsv"
	DataWorkbooksFormatJson   = "json"
	DataWorkbooksFormatNdjson = "ndjson"
	DataWorkbooksFormatMd     = "md"
	DataWorkbooksFormatHtml   = "html"
)

const (
	DataWorkbooksModeSheets = "sheets"
	DataWorkbooksModeAppend = "append"
)

const (
	DataWorkbooksOperationSplit   = "split"
	DataWorkbooksOperationCombine = "combine"
)

const (
	DataWorkbooksToXlsx = "xlsx"
	DataWorkbooksToCsv  = "csv"
	DataWorkbooksToJson = "json"
)

const (
	DiagramOutputSvg  = "svg"
	DiagramOutputPng  = "png"
	DiagramOutputJpeg = "jpeg"
	DiagramOutputWebp = "webp"
	DiagramOutputAvif = "avif"
)

const (
	DirectionAuto = "auto"
	DirectionLtr  = "ltr"
	DirectionRtl  = "rtl"
)

const (
	Direction2Ltr = "ltr"
	Direction2Rtl = "rtl"
)

const (
	DocumentsAccessibilityLevelA   = "A"
	DocumentsAccessibilityLevelAa  = "AA"
	DocumentsAccessibilityLevelAaa = "AAA"
)

const (
	DocumentsBulletEmpty  = "-"
	DocumentsBulletEmpty2 = "*"
	DocumentsBulletEmpty3 = "+"
)

const (
	DocumentsCaptionPositionBelow   = "below"
	DocumentsCaptionPositionOverlay = "overlay"
)

const (
	DocumentsChangesAccept = "accept"
	DocumentsChangesReject = "reject"
	DocumentsChangesKeep   = "keep"
)

const (
	DocumentsCharsetUtf8        = "utf-8"
	DocumentsCharsetUtf16le     = "utf-16le"
	DocumentsCharsetUtf16be     = "utf-16be"
	DocumentsCharsetLatin1      = "latin1"
	DocumentsCharsetAscii       = "ascii"
	DocumentsCharsetWindows1252 = "windows-1252"
	DocumentsCharsetWindows1251 = "windows-1251"
	DocumentsCharsetIso88592    = "iso-8859-2"
	DocumentsCharsetIso885915   = "iso-8859-15"
	DocumentsCharsetShiftJis    = "shift_jis"
	DocumentsCharsetGbk         = "gbk"
	DocumentsCharsetBig5        = "big5"
	DocumentsCharsetEucKr       = "euc-kr"
)

const (
	DocumentsCitationsOutputText     = "text"
	DocumentsCitationsOutputHtml     = "html"
	DocumentsCitationsOutputMarkdown = "markdown"
	DocumentsCitationsOutputBibtex   = "bibtex"
	DocumentsCitationsOutputRis      = "ris"
	DocumentsCitationsOutputCslJson  = "csl-json"
)

const (
	DocumentsCitationsSortAlphabetical = "alphabetical"
	DocumentsCitationsSortGiven        = "given"
)

const (
	DocumentsCleanHtmlModeSanitize = "sanitize"
	DocumentsCleanHtmlModeArticle  = "article"
	DocumentsCleanHtmlModeText     = "text"
	DocumentsCleanHtmlModeMarkdown = "markdown"
)

const (
	DocumentsCompareLevelWord      = "word"
	DocumentsCompareLevelParagraph = "paragraph"
)

const (
	DocumentsCompressionDeflate = "deflate"
	DocumentsCompressionStore   = "store"
)

const (
	DocumentsConvertToJpeg = "jpeg"
	DocumentsConvertToPng  = "png"
	DocumentsConvertToSvg  = "svg"
	DocumentsConvertToPdf  = "pdf"
	DocumentsConvertToPdfa = "pdfa"
	DocumentsConvertToDocx = "docx"
	DocumentsConvertToXlsx = "xlsx"
	DocumentsConvertToPptx = "pptx"
	DocumentsConvertToOdt  = "odt"
	DocumentsConvertToOds  = "ods"
	DocumentsConvertToOdp  = "odp"
	DocumentsConvertToRtf  = "rtf"
	DocumentsConvertToEpub = "epub"
	DocumentsConvertToTxt  = "txt"
	DocumentsConvertToMd   = "md"
	DocumentsConvertToHtml = "html"
	DocumentsConvertToDoc  = "doc"
	DocumentsConvertToXls  = "xls"
	DocumentsConvertToPpt  = "ppt"
	DocumentsConvertToPps  = "pps"
	DocumentsConvertToPpsx = "ppsx"
	DocumentsConvertToCsv  = "csv"
)

const (
	DocumentsDirAuto = "auto"
	DocumentsDirLtr  = "ltr"
	DocumentsDirRtl  = "rtl"
)

const (
	DocumentsEbookFormatAuto     = "auto"
	DocumentsEbookFormatMarkdown = "markdown"
	DocumentsEbookFormatHtml     = "html"
	DocumentsEbookFormatText     = "text"
)

const (
	DocumentsEinvoiceCreateOutputXml = "xml"
	DocumentsEinvoiceCreateOutputPdf = "pdf"
)

const (
	DocumentsEinvoiceCreateTemplateClassic = "classic"
	DocumentsEinvoiceCreateTemplateModern  = "modern"
	DocumentsEinvoiceCreateTemplateMinimal = "minimal"
	DocumentsEinvoiceCreateTemplateBold    = "bold"
)

const (
	DocumentsEinvoiceCreateTypeInvoice    = "invoice"
	DocumentsEinvoiceCreateTypeCreditNote = "credit_note"
	DocumentsEinvoiceCreateTypeCorrected  = "corrected"
	DocumentsEinvoiceCreateTypePrepayment = "prepayment"
	DocumentsEinvoiceCreateTypeDebitNote  = "debit_note"
	DocumentsEinvoiceCreateTypeSelfBilled = "self_billed"
)

const (
	DocumentsEmailHtmlFontSans   = "sans"
	DocumentsEmailHtmlFontSerif  = "serif"
	DocumentsEmailHtmlFontSystem = "system"
	DocumentsEmailHtmlFontMono   = "mono"
)

const (
	DocumentsEmailHtmlTypeHeading = "heading"
	DocumentsEmailHtmlTypeText    = "text"
	DocumentsEmailHtmlTypeButton  = "button"
	DocumentsEmailHtmlTypeImage   = "image"
	DocumentsEmailHtmlTypeDivider = "divider"
	DocumentsEmailHtmlTypeSpacer  = "spacer"
	DocumentsEmailHtmlTypeList    = "list"
	DocumentsEmailHtmlTypeQuote   = "quote"
	DocumentsEmailHtmlTypeColumns = "columns"
	DocumentsEmailHtmlTypeSocial  = "social"
	DocumentsEmailHtmlTypeFooter  = "footer"
	DocumentsEmailHtmlTypeHtml    = "html"
)

const (
	DocumentsEncodeActionEncode = "encode"
	DocumentsEncodeActionDecode = "decode"
)

const (
	DocumentsEncodingHex       = "hex"
	DocumentsEncodingBase64    = "base64"
	DocumentsEncodingBase64url = "base64url"
)

const (
	DocumentsEncryptionAes256    = "aes256"
	DocumentsEncryptionAes192    = "aes192"
	DocumentsEncryptionAes128    = "aes128"
	DocumentsEncryptionZipcrypto = "zipcrypto"
)

const (
	DocumentsExtractText      = "text"
	DocumentsExtractHtml      = "html"
	DocumentsExtractOuterHtml = "outer_html"
	DocumentsExtractAttribute = "attribute"
)

const (
	DocumentsFeedKindAuto    = "auto"
	DocumentsFeedKindRss     = "rss"
	DocumentsFeedKindAtom    = "atom"
	DocumentsFeedKindJson    = "json"
	DocumentsFeedKindSitemap = "sitemap"
)

const (
	DocumentsFeedOutputJson = "json"
	DocumentsFeedOutputCsv  = "csv"
)

const (
	DocumentsFeedSortSource = "source"
	DocumentsFeedSortNewest = "newest"
	DocumentsFeedSortOldest = "oldest"
)

const (
	DocumentsFontSerif = "serif"
	DocumentsFontSans  = "sans"
	DocumentsFontMono  = "mono"
)

const (
	DocumentsFontToWoff2 = "woff2"
	DocumentsFontToWoff  = "woff"
	DocumentsFontToSfnt  = "sfnt"
	DocumentsFontToInfo  = "info"
)

const (
	DocumentsFormatPdf  = "pdf"
	DocumentsFormatHtml = "html"
)

const (
	DocumentsFormatCodeActionBeautify = "beautify"
	DocumentsFormatCodeActionMinify   = "minify"
)

const (
	DocumentsFormatCodeLanguageJson       = "json"
	DocumentsFormatCodeLanguageCss        = "css"
	DocumentsFormatCodeLanguageHtml       = "html"
	DocumentsFormatCodeLanguageXml        = "xml"
	DocumentsFormatCodeLanguageSql        = "sql"
	DocumentsFormatCodeLanguageJavascript = "javascript"
)

const (
	DocumentsFromAuto = "auto"
	DocumentsFromSrt  = "srt"
	DocumentsFromVtt  = "vtt"
	DocumentsFromAss  = "ass"
	DocumentsFromSbv  = "sbv"
	DocumentsFromLrc  = "lrc"
)

const (
	DocumentsFromScanToDocx = "docx"
	DocumentsFromScanToOdt  = "odt"
	DocumentsFromScanToPdf  = "pdf"
	DocumentsFromScanToHtml = "html"
	DocumentsFromScanToMd   = "md"
	DocumentsFromScanToTxt  = "txt"
)

const (
	DocumentsHeadingStyleAtx    = "atx"
	DocumentsHeadingStyleSetext = "setext"
)

const (
	DocumentsImagesKeep   = "keep"
	DocumentsImagesAlt    = "alt"
	DocumentsImagesRemove = "remove"
)

const (
	DocumentsImportFormatAuto    = "auto"
	DocumentsImportFormatJson    = "json"
	DocumentsImportFormatBibtex  = "bibtex"
	DocumentsImportFormatRis     = "ris"
	DocumentsImportFormatCslJson = "csl-json"
)

const (
	DocumentsInvoiceTemplateClassic = "classic"
	DocumentsInvoiceTemplateModern  = "modern"
	DocumentsInvoiceTemplateMinimal = "minimal"
)

const (
	DocumentsInvoiceTypeInvoice    = "invoice"
	DocumentsInvoiceTypeReceipt    = "receipt"
	DocumentsInvoiceTypeCreditNote = "credit_note"
	DocumentsInvoiceTypeQuote      = "quote"
)

const (
	DocumentsKeywordCaseUpper = "upper"
	DocumentsKeywordCaseLower = "lower"
	DocumentsKeywordCaseKeep  = "keep"
)

const (
	DocumentsLayoutGrid   = "grid"
	DocumentsLayoutComic  = "comic"
	DocumentsLayoutSingle = "single"
)

const (
	DocumentsLinksKeep     = "keep"
	DocumentsLinksNofollow = "nofollow"
	DocumentsLinksText     = "text"
	DocumentsLinksRemove   = "remove"
)

const (
	DocumentsMailMergeToDocx = "docx"
	DocumentsMailMergeToOdt  = "odt"
	DocumentsMailMergeToPdf  = "pdf"
)

const (
	DocumentsManifestNone = "none"
	DocumentsManifestGnu  = "gnu"
	DocumentsManifestBsd  = "bsd"
	DocumentsManifestJson = "json"
)

const (
	DocumentsMediaKindAll   = "all"
	DocumentsMediaKindImage = "image"
	DocumentsMediaKindAudio = "audio"
	DocumentsMediaKindVideo = "video"
)

const (
	DocumentsMediaOperationList    = "list"
	DocumentsMediaOperationExtract = "extract"
)

const (
	DocumentsMinImpactMinor    = "minor"
	DocumentsMinImpactModerate = "moderate"
	DocumentsMinImpactSerious  = "serious"
	DocumentsMinImpactCritical = "critical"
)

const (
	DocumentsMissingKeep  = "keep"
	DocumentsMissingBlank = "blank"
	DocumentsMissingError = "error"
)

const (
	DocumentsNamesOriginal = "original"
	DocumentsNamesNumbered = "numbered"
	DocumentsNamesByPart   = "by-part"
)

const (
	DocumentsNewlineKeep = "keep"
	DocumentsNewlineLf   = "lf"
	DocumentsNewlineCrlf = "crlf"
	DocumentsNewlineCr   = "cr"
)

const (
	DocumentsNormalizeNone = "none"
	DocumentsNormalizeNfc  = "NFC"
	DocumentsNormalizeNfd  = "NFD"
	DocumentsNormalizeNfkc = "NFKC"
	DocumentsNormalizeNfkd = "NFKD"
)

const (
	DocumentsOnInvalidReplace = "replace"
	DocumentsOnInvalidSkip    = "skip"
	DocumentsOnInvalidError   = "error"
)

const (
	DocumentsOutlineOutputJson     = "json"
	DocumentsOutlineOutputMarkdown = "markdown"
	DocumentsOutlineOutputText     = "text"
)

const (
	DocumentsPageProgressionAuto = "auto"
	DocumentsPageProgressionLtr  = "ltr"
	DocumentsPageProgressionRtl  = "rtl"
)

const (
	DocumentsPageSizeA4     = "a4"
	DocumentsPageSizeA5     = "a5"
	DocumentsPageSizeLetter = "letter"
	DocumentsPageSizeSquare = "square"
)

const (
	DocumentsPdfaLevelV1b = "1b"
	DocumentsPdfaLevelV2b = "2b"
	DocumentsPdfaLevelV3b = "3b"
)

const (
	DocumentsProfileEn16931        = "en16931"
	DocumentsProfilePeppol         = "peppol"
	DocumentsProfileXrechnung      = "xrechnung"
	DocumentsProfileFacturxMinimum = "facturx-minimum"
	DocumentsProfileFacturxBasicwl = "facturx-basicwl"
	DocumentsProfileFacturxBasic   = "facturx-basic"
	DocumentsProfileFacturxEn16931 = "facturx-en16931"
)

const (
	DocumentsProtectOperationStatus     = "status"
	DocumentsProtectOperationEncrypt    = "encrypt"
	DocumentsProtectOperationDecrypt    = "decrypt"
	DocumentsProtectOperationRestrict   = "restrict"
	DocumentsProtectOperationUnrestrict = "unrestrict"
)

const (
	DocumentsRulesEn16931   = "en16931"
	DocumentsRulesPeppol    = "peppol"
	DocumentsRulesXrechnung = "xrechnung"
	DocumentsRulesBasic     = "basic"
)

const (
	DocumentsSchemeBase64          = "base64"
	DocumentsSchemeBase64url       = "base64url"
	DocumentsSchemeHex             = "hex"
	DocumentsSchemeUrl             = "url"
	DocumentsSchemeHtml            = "html"
	DocumentsSchemePunycode        = "punycode"
	DocumentsSchemeQuotedPrintable = "quoted-printable"
	DocumentsSchemeBinary          = "binary"
	DocumentsSchemeAscii85         = "ascii85"
	DocumentsSchemeRot13           = "rot13"
	DocumentsSchemeUnicode         = "unicode"
	DocumentsSchemeMorse           = "morse"
	DocumentsSchemeJwt             = "jwt"
)

const (
	DocumentsScrapeOutputJson = "json"
	DocumentsScrapeOutputCsv  = "csv"
	DocumentsScrapeOutputText = "text"
)

const (
	DocumentsSizeV169 = "16:9"
	DocumentsSizeV43  = "4:3"
)

const (
	DocumentsSplitAuto     = "auto"
	DocumentsSplitRule     = "rule"
	DocumentsSplitHeadings = "headings"
)

const (
	DocumentsSplitOnH1   = "h1"
	DocumentsSplitOnH2   = "h2"
	DocumentsSplitOnH3   = "h3"
	DocumentsSplitOnFile = "file"
	DocumentsSplitOnNone = "none"
)

const (
	DocumentsStyleApa       = "apa"
	DocumentsStyleMla       = "mla"
	DocumentsStyleChicago   = "chicago"
	DocumentsStyleHarvard   = "harvard"
	DocumentsStyleIeee      = "ieee"
	DocumentsStyleVancouver = "vancouver"
)

const (
	DocumentsSubtitlesToSrt  = "srt"
	DocumentsSubtitlesToVtt  = "vtt"
	DocumentsSubtitlesToAss  = "ass"
	DocumentsSubtitlesToSbv  = "sbv"
	DocumentsSubtitlesToLrc  = "lrc"
	DocumentsSubtitlesToTxt  = "txt"
	DocumentsSubtitlesToJson = "json"
)

const (
	DocumentsSyntaxUbl = "ubl"
	DocumentsSyntaxCii = "cii"
)

const (
	DocumentsTextDiffModeLine     = "line"
	DocumentsTextDiffModeWord     = "word"
	DocumentsTextDiffModeChar     = "char"
	DocumentsTextDiffModeSentence = "sentence"
)

const (
	DocumentsTextFormatTxt  = "txt"
	DocumentsTextFormatMd   = "md"
	DocumentsTextFormatJson = "json"
)

const (
	DocumentsTextOutputInline = "inline"
	DocumentsTextOutputUrl    = "url"
)

const (
	DocumentsThemeLight  = "light"
	DocumentsThemeDark   = "dark"
	DocumentsThemeOcean  = "ocean"
	DocumentsThemeSunset = "sunset"
	DocumentsThemePaper  = "paper"
)

const (
	DocumentsUrlModeComponent = "component"
	DocumentsUrlModeUri       = "uri"
	DocumentsUrlModeForm      = "form"
)

const (
	DocumentsWordCountLanguageEn = "en"
	DocumentsWordCountLanguageDe = "de"
	DocumentsWordCountLanguageEs = "es"
	DocumentsWordCountLanguageFr = "fr"
)

const (
	FilesCategoryImage  = "image"
	FilesCategoryPdf    = "pdf"
	FilesCategoryRender = "render"
	FilesCategoryOther  = "other"
)

const (
	FilesSortCreatedAtDesc = "created_at_desc"
	FilesSortCreatedAtAsc  = "created_at_asc"
	FilesSortSizeDesc      = "size_desc"
	FilesSortSizeAsc       = "size_asc"
)

const (
	FilesStatusAvailable = "available"
	FilesStatusExpired   = "expired"
	FilesStatusAll       = "all"
)

const (
	FitCover   = "cover"
	FitContain = "contain"
)

const (
	FlipAxisHorizontal = "horizontal"
	FlipAxisVertical   = "vertical"
)

const (
	FontSans  = "sans"
	FontSerif = "serif"
	FontMono  = "mono"
)

const (
	FormatPng  = "png"
	FormatJpeg = "jpeg"
	FormatWebp = "webp"
)

const (
	ImageFormatJpeg = "jpeg"
	ImageFormatPng  = "png"
	ImageFormatWebp = "webp"
	ImageFormatAvif = "avif"
	ImageFormatGif  = "gif"
	ImageFormatTiff = "tiff"
)

const (
	ImageGravityCenter    = "center"
	ImageGravityNorth     = "north"
	ImageGravityNortheast = "northeast"
	ImageGravityEast      = "east"
	ImageGravitySoutheast = "southeast"
	ImageGravitySouth     = "south"
	ImageGravitySouthwest = "southwest"
	ImageGravityWest      = "west"
	ImageGravityNorthwest = "northwest"
	ImageGravityEntropy   = "entropy"
	ImageGravityAttention = "attention"
)

const (
	ImagesAlignCenter = "center"
	ImagesAlignLeft   = "left"
	ImagesAlignRight  = "right"
)

const (
	ImagesAnimateFormatGif = "gif"
)

const (
	ImagesAvatarShapeSquare  = "square"
	ImagesAvatarShapeRounded = "rounded"
	ImagesAvatarShapeCircle  = "circle"
)

const (
	ImagesAvatarStyleInitials  = "initials"
	ImagesAvatarStyleIdenticon = "identicon"
	ImagesAvatarStyleGradient  = "gradient"
	ImagesAvatarStylePixel     = "pixel"
)

const (
	ImagesBeautifyFrameNone    = "none"
	ImagesBeautifyFrameMacos   = "macos"
	ImagesBeautifyFrameWindows = "windows"
	ImagesBeautifyFrameBrowser = "browser"
)

const (
	ImagesBlendFitCover   = "cover"
	ImagesBlendFitContain = "contain"
	ImagesBlendFitFill    = "fill"
)

const (
	ImagesBlendGravityCenter    = "center"
	ImagesBlendGravityNorth     = "north"
	ImagesBlendGravityNortheast = "northeast"
	ImagesBlendGravityEast      = "east"
	ImagesBlendGravitySoutheast = "southeast"
	ImagesBlendGravitySouth     = "south"
	ImagesBlendGravitySouthwest = "southwest"
	ImagesBlendGravityWest      = "west"
	ImagesBlendGravityNorthwest = "northwest"
)

const (
	ImagesBlendModeClear      = "clear"
	ImagesBlendModeSource     = "source"
	ImagesBlendModeOver       = "over"
	ImagesBlendModeIn         = "in"
	ImagesBlendModeOut        = "out"
	ImagesBlendModeAtop       = "atop"
	ImagesBlendModeDest       = "dest"
	ImagesBlendModeDestOver   = "dest-over"
	ImagesBlendModeDestIn     = "dest-in"
	ImagesBlendModeDestOut    = "dest-out"
	ImagesBlendModeDestAtop   = "dest-atop"
	ImagesBlendModeXor        = "xor"
	ImagesBlendModeAdd        = "add"
	ImagesBlendModeSaturate   = "saturate"
	ImagesBlendModeMultiply   = "multiply"
	ImagesBlendModeScreen     = "screen"
	ImagesBlendModeOverlay    = "overlay"
	ImagesBlendModeDarken     = "darken"
	ImagesBlendModeLighten    = "lighten"
	ImagesBlendModeColorDodge = "color-dodge"
	ImagesBlendModeColorBurn  = "color-burn"
	ImagesBlendModeHardLight  = "hard-light"
	ImagesBlendModeSoftLight  = "soft-light"
	ImagesBlendModeDifference = "difference"
	ImagesBlendModeExclusion  = "exclusion"
)

const (
	ImagesBlurRegionsModeBlur     = "blur"
	ImagesBlurRegionsModePixelate = "pixelate"
	ImagesBlurRegionsModeCover    = "cover"
)

const (
	ImagesBlurRegionsShapeRectangle = "rectangle"
	ImagesBlurRegionsShapeEllipse   = "ellipse"
)

const (
	ImagesBlurRegionsUnitPx      = "px"
	ImagesBlurRegionsUnitPercent = "percent"
)

const (
	ImagesBodySquare  = "square"
	ImagesBodyRounded = "rounded"
	ImagesBodyDots    = "dots"
	ImagesBodyDiamond = "diamond"
	ImagesBodyStar    = "star"
)

const (
	ImagesChannelExtractRed   = "red"
	ImagesChannelExtractGreen = "green"
	ImagesChannelExtractBlue  = "blue"
	ImagesChannelExtractAlpha = "alpha"
)

const (
	ImagesChecksItemColors          = "colors"
	ImagesChecksItemPalette         = "palette"
	ImagesChecksItemHash            = "hash"
	ImagesChecksItemSimilarity      = "similarity"
	ImagesChecksItemTransparency    = "transparency"
	ImagesChecksItemQuality         = "quality"
	ImagesChecksItemEfficiency      = "efficiency"
	ImagesChecksItemDimensions      = "dimensions"
	ImagesChecksItemAspectratio     = "aspectratio"
	ImagesChecksItemFormat          = "format"
	ImagesChecksItemAnimation       = "animation"
	ImagesChecksItemMetadatasummary = "metadatasummary"
	ImagesChecksItemOptimization    = "optimization"
	ImagesChecksItemStats           = "stats"
)

const (
	ImagesChromaSubsamplingV444 = "4:4:4"
	ImagesChromaSubsamplingV420 = "4:2:0"
)

const (
	ImagesCollageLayoutGrid     = "grid"
	ImagesCollageLayoutRow      = "row"
	ImagesCollageLayoutColumn   = "column"
	ImagesCollageLayoutMasonry  = "masonry"
	ImagesCollageLayoutMosaic   = "mosaic"
	ImagesCollageLayoutPolaroid = "polaroid"
)

const (
	ImagesColorBlindnessLayoutSingle     = "single"
	ImagesColorBlindnessLayoutSideBySide = "side-by-side"
	ImagesColorBlindnessLayoutAll        = "all"
)

const (
	ImagesColorBlindnessTypeProtanopia    = "protanopia"
	ImagesColorBlindnessTypeDeuteranopia  = "deuteranopia"
	ImagesColorBlindnessTypeTritanopia    = "tritanopia"
	ImagesColorBlindnessTypeAchromatopsia = "achromatopsia"
)

const (
	ImagesColorspaceSrgb      = "srgb"
	ImagesColorspaceGrayscale = "grayscale"
	ImagesColorspaceCmyk      = "cmyk"
)

const (
	ImagesCompositeGradientLinear = "linear"
	ImagesCompositeGradientRadial = "radial"
)

const (
	ImagesCompositeTypeImage    = "image"
	ImagesCompositeTypeText     = "text"
	ImagesCompositeTypeColor    = "color"
	ImagesCompositeTypeGradient = "gradient"
)

const (
	ImagesCutBackgroundAuto = "auto"
	ImagesCutBackgroundNone = "none"
)

const (
	ImagesDatesIso = "iso"
	ImagesDatesRaw = "raw"
)

const (
	ImagesDevicePhone   = "phone"
	ImagesDeviceTablet  = "tablet"
	ImagesDeviceLaptop  = "laptop"
	ImagesDeviceBrowser = "browser"
	ImagesDeviceMonitor = "monitor"
)

const (
	ImagesDisplayStandalone = "standalone"
	ImagesDisplayMinimalUi  = "minimal-ui"
	ImagesDisplayFullscreen = "fullscreen"
	ImagesDisplayBrowser    = "browser"
)

const (
	ImagesEditAnimationFormatGif  = "gif"
	ImagesEditAnimationFormatWebp = "webp"
	ImagesEditAnimationFormatApng = "apng"
)

const (
	ImagesEmbedFormatJpeg = "jpeg"
	ImagesEmbedFormatJpg  = "jpg"
	ImagesEmbedFormatPng  = "png"
)

const (
	ImagesErrorCorrectionL = "L"
	ImagesErrorCorrectionM = "M"
	ImagesErrorCorrectionQ = "Q"
	ImagesErrorCorrectionH = "H"
)

const (
	ImagesEyeBallSquare  = "square"
	ImagesEyeBallRounded = "rounded"
	ImagesEyeBallCircle  = "circle"
	ImagesEyeBallDiamond = "diamond"
)

const (
	ImagesEyeFrameSquare  = "square"
	ImagesEyeFrameRounded = "rounded"
	ImagesEyeFrameCircle  = "circle"
	ImagesEyeFrameLeaf    = "leaf"
)

const (
	ImagesFileTypePng = "png"
	ImagesFileTypeSvg = "svg"
	ImagesFileTypePdf = "pdf"
)

const (
	ImagesFilterSepia     = "sepia"
	ImagesFilterVintage   = "vintage"
	ImagesFilterDuotone   = "duotone"
	ImagesFilterPosterize = "posterize"
	ImagesFilterPixelate  = "pixelate"
	ImagesFilterHalftone  = "halftone"
	ImagesFilterSketch    = "sketch"
	ImagesFilterVignette  = "vignette"
	ImagesFilterGrain     = "grain"
)

const (
	ImagesFlipNone       = "none"
	ImagesFlipHorizontal = "horizontal"
	ImagesFlipVertical   = "vertical"
	ImagesFlipBoth       = "both"
)

const (
	ImagesFocusAuto           = "auto"
	ImagesFocusEllipse        = "ellipse"
	ImagesFocusRectangle      = "rectangle"
	ImagesFocusBandHorizontal = "band-horizontal"
	ImagesFocusBandVertical   = "band-vertical"
)

const (
	ImagesFontImpact = "impact"
	ImagesFontSans   = "sans"
	ImagesFontSerif  = "serif"
	ImagesFontMono   = "mono"
	ImagesFontComic  = "comic"
)

const (
	ImagesHashTypePhash  = "phash"
	ImagesHashTypeMd5    = "md5"
	ImagesHashTypeSha1   = "sha1"
	ImagesHashTypeSha256 = "sha256"
)

const (
	ImagesIccProfileSrgb = "srgb"
	ImagesIccProfileP3   = "p3"
	ImagesIccProfileCmyk = "cmyk"
)

const (
	ImagesInterpolatorNearest                         = "nearest"
	ImagesInterpolatorBilinear                        = "bilinear"
	ImagesInterpolatorBicubic                         = "bicubic"
	ImagesInterpolatorLocallyboundedbicubic           = "locallyBoundedBicubic"
	ImagesInterpolatorNohalo                          = "nohalo"
	ImagesInterpolatorVertexsplitquadraticbasisspline = "vertexSplitQuadraticBasisSpline"
)

const (
	ImagesInvisibleWatermarkFormatPng  = "png"
	ImagesInvisibleWatermarkFormatJpeg = "jpeg"
)

const (
	ImagesKernelNearest  = "nearest"
	ImagesKernelLinear   = "linear"
	ImagesKernelCubic    = "cubic"
	ImagesKernelMitchell = "mitchell"
	ImagesKernelLanczos2 = "lanczos2"
	ImagesKernelLanczos3 = "lanczos3"
	ImagesKernelMks2013  = "mks2013"
	ImagesKernelMks2021  = "mks2021"
)

const (
	ImagesLabelsNone     = "none"
	ImagesLabelsFilename = "filename"
	ImagesLabelsIndex    = "index"
)

const (
	ImagesLogoShapeSquare  = "square"
	ImagesLogoShapeCircle  = "circle"
	ImagesLogoShapeRounded = "rounded"
)

const (
	ImagesMemeStyleOverlay   = "overlay"
	ImagesMemeStyleBarTop    = "bar-top"
	ImagesMemeStyleBarBottom = "bar-bottom"
	ImagesMemeStyleBarBoth   = "bar-both"
)

const (
	ImagesMetadataStrip = "strip"
	ImagesMetadataKeep  = "keep"
	ImagesMetadataSet   = "set"
)

const (
	ImagesMrzTypeAuto = "auto"
	ImagesMrzTypeTd1  = "td1"
	ImagesMrzTypeTd2  = "td2"
	ImagesMrzTypeTd3  = "td3"
)

const (
	ImagesOcrOutputText = "text"
	ImagesOcrOutputPdf  = "pdf"
	ImagesOcrOutputJson = "json"
	ImagesOcrOutputTsv  = "tsv"
	ImagesOcrOutputHocr = "hocr"
	ImagesOcrOutputAlto = "alto"
	ImagesOcrOutputCsv  = "csv"
	ImagesOcrOutputXlsx = "xlsx"
)

const (
	ImagesOpAutoorient     = "autoOrient"
	ImagesOpCrop           = "crop"
	ImagesOpResize         = "resize"
	ImagesOpRotate         = "rotate"
	ImagesOpFlip           = "flip"
	ImagesOpEnhance        = "enhance"
	ImagesOpBackground     = "background"
	ImagesOpPadding        = "padding"
	ImagesOpBorder         = "border"
	ImagesOpWatermark      = "watermark"
	ImagesOpOptimize       = "optimize"
	ImagesOpTrim           = "trim"
	ImagesOpColorspace     = "colorSpace"
	ImagesOpConvolve       = "convolve"
	ImagesOpAffine         = "affine"
	ImagesOpChannelextract = "channelExtract"
	ImagesOpNoise          = "noise"
	ImagesOpVignette       = "vignette"
	ImagesOpPixelate       = "pixelate"
	ImagesOpPosterize      = "posterize"
	ImagesOpDuotone        = "duotone"
	ImagesOpEmboss         = "emboss"
	ImagesOpEdgedetect     = "edgeDetect"
	ImagesOpTile           = "tile"
	ImagesOpSlice          = "slice"
	ImagesOpGrid           = "grid"
	ImagesOpContactsheet   = "contactSheet"
	ImagesOpSpritesheet    = "spriteSheet"
)

const (
	ImagesOperationEmbed   = "embed"
	ImagesOperationExtract = "extract"
)

const (
	ImagesOrderReading = "reading"
	ImagesOrderSize    = "size"
)

const (
	ImagesOutputFormatJpeg = "jpeg"
	ImagesOutputFormatPng  = "png"
	ImagesOutputFormatWebp = "webp"
	ImagesOutputFormatGif  = "gif"
	ImagesOutputFormatAvif = "avif"
	ImagesOutputFormatTiff = "tiff"
	ImagesOutputFormatBmp  = "bmp"
	ImagesOutputFormatIco  = "ico"
	ImagesOutputFormatApng = "apng"
	ImagesOutputFormatJxl  = "jxl"
	ImagesOutputFormatJp2  = "jp2"
)

const (
	ImagesPageA4      = "a4"
	ImagesPageA3      = "a3"
	ImagesPageA5      = "a5"
	ImagesPageLetter  = "letter"
	ImagesPageLegal   = "legal"
	ImagesPageTabloid = "tabloid"
)

const (
	ImagesPageSizeA4     = "a4"
	ImagesPageSizeLetter = "letter"
	ImagesPageSizeAuto   = "auto"
)

const (
	ImagesPatternNone     = "none"
	ImagesPatternGrid     = "grid"
	ImagesPatternDiagonal = "diagonal"
	ImagesPatternCross    = "cross"
)

const (
	ImagesPdfModePerimage = "perImage"
	ImagesPdfModeCombined = "combined"
)

const (
	ImagesPictureFileTypePng  = "png"
	ImagesPictureFileTypeJpeg = "jpeg"
	ImagesPictureFileTypeWebp = "webp"
	ImagesPictureFileTypeAvif = "avif"
	ImagesPictureFileTypeSvg  = "svg"
)

const (
	ImagesPositionCentre      = "centre"
	ImagesPositionTop         = "top"
	ImagesPositionBottom      = "bottom"
	ImagesPositionLeft        = "left"
	ImagesPositionRight       = "right"
	ImagesPositionTopLeft     = "top-left"
	ImagesPositionTopRight    = "top-right"
	ImagesPositionBottomLeft  = "bottom-left"
	ImagesPositionBottomRight = "bottom-right"
	ImagesPositionEntropy     = "entropy"
	ImagesPositionAttention   = "attention"
)

const (
	ImagesPosterTilesFitCover   = "cover"
	ImagesPosterTilesFitStretch = "stretch"
	ImagesPosterTilesFitContain = "contain"
)

const (
	ImagesPresetA0           = "a0"
	ImagesPresetA1           = "a1"
	ImagesPresetA2           = "a2"
	ImagesPresetA3           = "a3"
	ImagesPresetA4           = "a4"
	ImagesPresetA5           = "a5"
	ImagesPresetA6           = "a6"
	ImagesPresetA7           = "a7"
	ImagesPresetB4           = "b4"
	ImagesPresetB5           = "b5"
	ImagesPresetLetter       = "letter"
	ImagesPresetLegal        = "legal"
	ImagesPresetTabloid      = "tabloid"
	ImagesPresetPhoto10x15   = "photo-10x15"
	ImagesPresetPhoto13x18   = "photo-13x18"
	ImagesPresetPhoto4x6     = "photo-4x6"
	ImagesPresetPhoto5x7     = "photo-5x7"
	ImagesPresetPhoto8x10    = "photo-8x10"
	ImagesPresetPassport     = "passport"
	ImagesPresetIdCard       = "id-card"
	ImagesPresetBusinessCard = "business-card"
	ImagesPresetPostcard     = "postcard"
	ImagesPresetSquare10     = "square-10"
)

const (
	ImagesProfilePictureShapeCircle   = "circle"
	ImagesProfilePictureShapeRounded  = "rounded"
	ImagesProfilePictureShapeSquircle = "squircle"
	ImagesProfilePictureShapeSquare   = "square"
	ImagesProfilePictureShapeHexagon  = "hexagon"
)

const (
	ImagesQrStyledFileTypePng  = "png"
	ImagesQrStyledFileTypeJpeg = "jpeg"
	ImagesQrStyledFileTypeWebp = "webp"
	ImagesQrStyledFileTypeSvg  = "svg"
)

const (
	ImagesQrStyledFrameNone   = "none"
	ImagesQrStyledFrameBox    = "box"
	ImagesQrStyledFrameBanner = "banner"
)

const (
	ImagesQrStyledGradientNone   = "none"
	ImagesQrStyledGradientLinear = "linear"
	ImagesQrStyledGradientRadial = "radial"
)

const (
	ImagesRedactTextModeBox      = "box"
	ImagesRedactTextModeBlur     = "blur"
	ImagesRedactTextModePixelate = "pixelate"
)

const (
	ImagesRemoveBackgroundModeEdges = "edges"
	ImagesRemoveBackgroundModeAll   = "all"
)

const (
	ImagesResampleLanczos3 = "lanczos3"
	ImagesResampleLanczos2 = "lanczos2"
	ImagesResampleCubic    = "cubic"
	ImagesResampleMitchell = "mitchell"
	ImagesResampleNearest  = "nearest"
)

const (
	ImagesResizeKernelNearest  = "nearest"
	ImagesResizeKernelLinear   = "linear"
	ImagesResizeKernelCubic    = "cubic"
	ImagesResizeKernelMitchell = "mitchell"
	ImagesResizeKernelLanczos2 = "lanczos2"
	ImagesResizeKernelLanczos3 = "lanczos3"
	ImagesResizeKernelMks2013  = "mks2013"
	ImagesResizeKernelMks2021  = "mks2021"
)

const (
	ImagesResizePhysicalFitCover   = "cover"
	ImagesResizePhysicalFitContain = "contain"
	ImagesResizePhysicalFitFill    = "fill"
	ImagesResizePhysicalFitInside  = "inside"
	ImagesResizePhysicalFitOutside = "outside"
)

const (
	ImagesResizePhysicalUnitMm = "mm"
	ImagesResizePhysicalUnitCm = "cm"
	ImagesResizePhysicalUnitIn = "in"
	ImagesResizePhysicalUnitPt = "pt"
	ImagesResizePhysicalUnitPx = "px"
)

const (
	ImagesResizeToA    = "a"
	ImagesResizeToB    = "b"
	ImagesResizeToNone = "none"
)

const (
	ImagesRotateN = "N"
	ImagesRotateR = "R"
	ImagesRotateL = "L"
	ImagesRotateI = "I"
)

const (
	ImagesScanCleanupModeColor = "color"
	ImagesScanCleanupModeGray  = "gray"
	ImagesScanCleanupModeBw    = "bw"
)

const (
	ImagesSheetNone   = "none"
	ImagesSheetV4x6   = "4x6"
	ImagesSheetV5x7   = "5x7"
	ImagesSheetA4     = "a4"
	ImagesSheetLetter = "letter"
	ImagesSheetA6     = "a6"
)

const (
	ImagesSignatureModeSoft = "soft"
	ImagesSignatureModeHard = "hard"
)

const (
	ImagesSimilarityModePairs   = "pairs"
	ImagesSimilarityModeTofirst = "tofirst"
)

const (
	ImagesSocialPackFitCover   = "cover"
	ImagesSocialPackFitContain = "contain"
	ImagesSocialPackFitFill    = "fill"
)

const (
	ImagesStampShapeRound            = "round"
	ImagesStampShapeOval             = "oval"
	ImagesStampShapeRectangle        = "rectangle"
	ImagesStampShapeRoundedRectangle = "rounded-rectangle"
)

const (
	ImagesSvgEditOutputSvg = "svg"
	ImagesSvgEditOutputPng = "png"
)

const (
	ImagesSymbologyCode128    = "code128"
	ImagesSymbologyCode39     = "code39"
	ImagesSymbologyEan13      = "ean13"
	ImagesSymbologyEan8       = "ean8"
	ImagesSymbologyUpca       = "upca"
	ImagesSymbologyItf        = "itf"
	ImagesSymbologyCodabar    = "codabar"
	ImagesSymbologyDatamatrix = "datamatrix"
	ImagesSymbologyPdf417     = "pdf417"
	ImagesSymbologyAztec      = "aztec"
	ImagesSymbologyQrcode     = "qrcode"
)

const (
	ImagesTransformBlendModeOver       = "over"
	ImagesTransformBlendModeMultiply   = "multiply"
	ImagesTransformBlendModeScreen     = "screen"
	ImagesTransformBlendModeOverlay    = "overlay"
	ImagesTransformBlendModeDarken     = "darken"
	ImagesTransformBlendModeLighten    = "lighten"
	ImagesTransformBlendModeColorDodge = "color-dodge"
	ImagesTransformBlendModeColorBurn  = "color-burn"
	ImagesTransformBlendModeHardLight  = "hard-light"
	ImagesTransformBlendModeSoftLight  = "soft-light"
	ImagesTransformBlendModeDifference = "difference"
	ImagesTransformBlendModeExclusion  = "exclusion"
	ImagesTransformBlendModeAdd        = "add"
	ImagesTransformBlendModeSaturate   = "saturate"
)

const (
	ImagesVectorizeFileTypeSvg = "svg"
	ImagesVectorizeFileTypePdf = "pdf"
)

const (
	MetaDirectionInput  = "input"
	MetaDirectionOutput = "output"
)

const (
	MetaFamilyImage    = "image"
	MetaFamilyDocument = "document"
	MetaFamilyData     = "data"
)

const (
	MetaStatusSupported = "supported"
	MetaStatusPlanned   = "planned"
	MetaStatusAll       = "all"
)

const (
	ModeRead    = "read"
	ModeMerge   = "merge"
	ModeReplace = "replace"
	ModeStrip   = "strip"
	ModeKeep    = "keep"
)

const (
	OrientationAuto      = "auto"
	OrientationPortrait  = "portrait"
	OrientationLandscape = "landscape"
)

const (
	Orientation2Portrait  = "portrait"
	Orientation2Landscape = "landscape"
)

const (
	OutputPdf = "pdf"
	OutputZip = "zip"
)

const (
	OutputBundleZip = "zip"
)

const (
	PaperA4     = "a4"
	PaperLetter = "letter"
)

const (
	PdfsActionDelete = "delete"
	PdfsActionKeep   = "keep"
)

const (
	PdfsAlignmentLeft   = "left"
	PdfsAlignmentCenter = "center"
	PdfsAlignmentRight  = "right"
)

const (
	PdfsAnchorOccurrenceFirst = "first"
	PdfsAnchorOccurrenceLast  = "last"
	PdfsAnchorOccurrenceAll   = "all"
)

const (
	PdfsAnchorPositionRight = "right"
	PdfsAnchorPositionLeft  = "left"
	PdfsAnchorPositionBelow = "below"
	PdfsAnchorPositionAbove = "above"
	PdfsAnchorPositionOver  = "over"
)

const (
	PdfsAnnotationsOperationList    = "list"
	PdfsAnnotationsOperationRemove  = "remove"
	PdfsAnnotationsOperationFlatten = "flatten"
)

const (
	PdfsAttachmentsOperationList    = "list"
	PdfsAttachmentsOperationAdd     = "add"
	PdfsAttachmentsOperationExtract = "extract"
	PdfsAttachmentsOperationRemove  = "remove"
)

const (
	PdfsAutoRotateModeOsd       = "osd"
	PdfsAutoRotateModePortrait  = "portrait"
	PdfsAutoRotateModeLandscape = "landscape"
)

const (
	PdfsBatesPositionBottomRight  = "bottom-right"
	PdfsBatesPositionBottomLeft   = "bottom-left"
	PdfsBatesPositionBottomCenter = "bottom-center"
	PdfsBatesPositionTopRight     = "top-right"
	PdfsBatesPositionTopLeft      = "top-left"
	PdfsBatesPositionTopCenter    = "top-center"
)

const (
	PdfsBindingLeft  = "left"
	PdfsBindingRight = "right"
)

const (
	PdfsBookmarksOperationList   = "list"
	PdfsBookmarksOperationSet    = "set"
	PdfsBookmarksOperationClear  = "clear"
	PdfsBookmarksOperationToc    = "toc"
	PdfsBookmarksOperationLabels = "labels"
)

const (
	PdfsChecksItemStructure     = "structure"
	PdfsChecksItemFonts         = "fonts"
	PdfsChecksItemSignatures    = "signatures"
	PdfsChecksItemSecurity      = "security"
	PdfsChecksItemPdfa          = "pdfa"
	PdfsChecksItemPdfua         = "pdfua"
	PdfsChecksItemAccessibility = "accessibility"
	PdfsChecksItemProperties    = "properties"
)

const (
	PdfsColorRegistration = "registration"
	PdfsColorBlack        = "black"
)

const (
	PdfsCompareModeText   = "text"
	PdfsCompareModeVisual = "visual"
	PdfsCompareModePages  = "pages"
)

const (
	PdfsCompatibilityV14 = "1.4"
	PdfsCompatibilityV15 = "1.5"
	PdfsCompatibilityV16 = "1.6"
	PdfsCompatibilityV17 = "1.7"
)

const (
	PdfsDarkModeModeInvert = "invert"
	PdfsDarkModeModeNight  = "night"
	PdfsDarkModeModeSepia  = "sepia"
)

const (
	PdfsDirectionClockwise        = "clockwise"
	PdfsDirectionCounterclockwise = "counterclockwise"
)

const (
	PdfsEngineSharp = "sharp"
	PdfsEngineQpdf  = "qpdf"
	PdfsEngineGs    = "gs"
)

const (
	PdfsExtractOutputSingle   = "single"
	PdfsExtractOutputPerpage  = "perPage"
	PdfsExtractOutputPerrange = "perRange"
)

const (
	PdfsFitContain = "contain"
	PdfsFitCover   = "cover"
	PdfsFitStretch = "stretch"
	PdfsFitNone    = "none"
)

const (
	PdfsFlattenAnnotationsAll    = "all"
	PdfsFlattenAnnotationsPrint  = "print"
	PdfsFlattenAnnotationsScreen = "screen"
)

const (
	PdfsFontHelvetica     = "helvetica"
	PdfsFontHelveticaBold = "helvetica-bold"
	PdfsFontTimes         = "times"
	PdfsFontCourier       = "courier"
)

const (
	PdfsFormsBulkOutputZip    = "zip"
	PdfsFormsBulkOutputMerged = "merged"
)

const (
	PdfsFormsFormatJson = "json"
	PdfsFormsFormatFdf  = "fdf"
	PdfsFormsFormatXfdf = "xfdf"
)

const (
	PdfsFormsOperationFlatten        = "flatten"
	PdfsFormsOperationFill           = "fill"
	PdfsFormsOperationFillandflatten = "fillAndFlatten"
	PdfsFormsOperationListfields     = "listFields"
	PdfsFormsOperationCreatefield    = "createField"
	PdfsFormsOperationEditfield      = "editField"
	PdfsFormsOperationExportdata     = "exportData"
	PdfsFormsOperationImportdata     = "importData"
)

const (
	PdfsImageColorSpaceSrgb      = "srgb"
	PdfsImageColorSpaceGrayscale = "grayscale"
)

const (
	PdfsInspectPdfaFlavourAuto = "auto"
	PdfsInspectPdfaFlavourV1a  = "1a"
	PdfsInspectPdfaFlavourV1b  = "1b"
	PdfsInspectPdfaFlavourV2a  = "2a"
	PdfsInspectPdfaFlavourV2b  = "2b"
	PdfsInspectPdfaFlavourV2u  = "2u"
	PdfsInspectPdfaFlavourV3a  = "3a"
	PdfsInspectPdfaFlavourV3b  = "3b"
	PdfsInspectPdfaFlavourV3u  = "3u"
)

const (
	PdfsKeepFirst = "first"
	PdfsKeepLast  = "last"
)

const (
	PdfsKeyLengthV40  = 40
	PdfsKeyLengthV128 = 128
	PdfsKeyLengthV256 = 256
)

const (
	PdfsKindAll      = "all"
	PdfsKindExternal = "external"
	PdfsKindInternal = "internal"
	PdfsKindEmail    = "email"
)

const (
	PdfsLayersOperationList = "list"
	PdfsLayersOperationSet  = "set"
)

const (
	PdfsLayoutOperationCrop    = "crop"
	PdfsLayoutOperationResize  = "resize"
	PdfsLayoutOperationBooklet = "booklet"
)

const (
	PdfsLeftoverKeep  = "keep"
	PdfsLeftoverDrop  = "drop"
	PdfsLeftoverError = "error"
)

const (
	PdfsLevelAll    = "all"
	PdfsLevelPrint  = "print"
	PdfsLevelScreen = "screen"
)

const (
	PdfsLinksOperationList     = "list"
	PdfsLinksOperationCheck    = "check"
	PdfsLinksOperationRemove   = "remove"
	PdfsLinksOperationAutoLink = "auto-link"
)

const (
	PdfsMatchAny = "any"
	PdfsMatchAll = "all"
)

const (
	PdfsMergeModeConcatenate = "concatenate"
	PdfsMergeModeCollate     = "collate"
)

const (
	PdfsModifyAll      = "all"
	PdfsModifyAnnotate = "annotate"
	PdfsModifyForm     = "form"
	PdfsModifyAssembly = "assembly"
	PdfsModifyNone     = "none"
)

const (
	PdfsNumberingArabic = "arabic"
	PdfsNumberingRoman  = "roman"
	PdfsNumberingRoman2 = "ROMAN"
	PdfsNumberingAlpha  = "alpha"
	PdfsNumberingAlpha2 = "ALPHA"
)

const (
	PdfsOcrModeAuto  = "auto"
	PdfsOcrModeTable = "table"
)

const (
	PdfsOcrOutputText = "text"
	PdfsOcrOutputPdf  = "pdf"
	PdfsOcrOutputPdfa = "pdfa"
	PdfsOcrOutputDocx = "docx"
	PdfsOcrOutputJson = "json"
	PdfsOcrOutputTsv  = "tsv"
	PdfsOcrOutputHocr = "hocr"
	PdfsOcrOutputAlto = "alto"
)

const (
	PdfsOpRotate               = "rotate"
	PdfsOpDeletepages          = "deletePages"
	PdfsOpReorder              = "reorder"
	PdfsOpSetpagesize          = "setPageSize"
	PdfsOpSetcropbox           = "setCropBox"
	PdfsOpInsertblankpage      = "insertBlankPage"
	PdfsOpInsertimage          = "insertImage"
	PdfsOpDrawshape            = "drawShape"
	PdfsOpAddlink              = "addLink"
	PdfsOpAddbookmark          = "addBookmark"
	PdfsOpAnnotate             = "annotate"
	PdfsOpSetviewerpreferences = "setViewerPreferences"
	PdfsOpNup                  = "nUp"
	PdfsOpSplitpage            = "splitPage"
)

const (
	PdfsOptimizeProfileScreen   = "screen"
	PdfsOptimizeProfileEbook    = "ebook"
	PdfsOptimizeProfilePrinter  = "printer"
	PdfsOptimizeProfilePrepress = "prepress"
)

const (
	PdfsOrientationAuto      = "auto"
	PdfsOrientationPortrait  = "portrait"
	PdfsOrientationLandscape = "landscape"
	PdfsOrientationKeep      = "keep"
)

const (
	PdfsPatternsItemEmail      = "email"
	PdfsPatternsItemSsn        = "ssn"
	PdfsPatternsItemCreditcard = "creditCard"
)

const (
	PdfsPlaceSignaturePositionBottomRight  = "bottom-right"
	PdfsPlaceSignaturePositionBottomLeft   = "bottom-left"
	PdfsPlaceSignaturePositionBottomCenter = "bottom-center"
	PdfsPlaceSignaturePositionTopRight     = "top-right"
	PdfsPlaceSignaturePositionTopLeft      = "top-left"
	PdfsPlaceSignaturePositionTopCenter    = "top-center"
	PdfsPlaceSignaturePositionCenter       = "center"
)

const (
	PdfsPreflightProfileWeb      = "web"
	PdfsPreflightProfilePrint    = "print"
	PdfsPreflightProfilePrepress = "prepress"
)

const (
	PdfsPrintFull = "full"
	PdfsPrintLow  = "low"
	PdfsPrintNone = "none"
)

const (
	PdfsQualityKeep     = "keep"
	PdfsQualityScreen   = "screen"
	PdfsQualityEbook    = "ebook"
	PdfsQualityPrinter  = "printer"
	PdfsQualityPrepress = "prepress"
)

const (
	PdfsRemoveItemJavascript    = "javascript"
	PdfsRemoveItemActions       = "actions"
	PdfsRemoveItemAttachments   = "attachments"
	PdfsRemoveItemEmbeddedMedia = "embedded_media"
	PdfsRemoveItemLinks         = "links"
	PdfsRemoveItemMetadata      = "metadata"
)

const (
	PdfsSecurityOperationEncrypt = "encrypt"
	PdfsSecurityOperationDecrypt = "decrypt"
)

const (
	PdfsSplitByCodeModeSeparator = "separator"
	PdfsSplitByCodeModeValue     = "value"
)

const (
	PdfsSplitModeEvery     = "every"
	PdfsSplitModeBookmarks = "bookmarks"
	PdfsSplitModeBlank     = "blank"
	PdfsSplitModeSize      = "size"
)

const (
	PdfsStandardsItemPdfa          = "pdfa"
	PdfsStandardsItemPdfua         = "pdfua"
	PdfsStandardsItemAccessibility = "accessibility"
)

const (
	PdfsStartWithFirst  = "first"
	PdfsStartWithSecond = "second"
)

const (
	PdfsTablesFormatJson = "json"
	PdfsTablesFormatCsv  = "csv"
	PdfsTablesFormatXlsx = "xlsx"
)

const (
	PdfsTextFormatText     = "text"
	PdfsTextFormatMarkdown = "markdown"
	PdfsTextFormatHtml     = "html"
)

const (
	PdfsToImagesFormatJpeg = "jpeg"
	PdfsToImagesFormatJpg  = "jpg"
	PdfsToImagesFormatPng  = "png"
	PdfsToImagesFormatWebp = "webp"
)

const (
	PdfsTypeText       = "text"
	PdfsTypeCheckbox   = "checkbox"
	PdfsTypeRadio      = "radio"
	PdfsTypeDropdown   = "dropdown"
	PdfsTypeOptionlist = "optionList"
)

const (
	PdfsUnitPt      = "pt"
	PdfsUnitPercent = "percent"
)

const (
	PdfsUnmatchedPrevious = "previous"
	PdfsUnmatchedOwn      = "own"
)

const (
	PdfsValidatePdfaFlavourAuto = "auto"
	PdfsValidatePdfaFlavourV1a  = "1a"
	PdfsValidatePdfaFlavourV1b  = "1b"
	PdfsValidatePdfaFlavourV2a  = "2a"
	PdfsValidatePdfaFlavourV2b  = "2b"
	PdfsValidatePdfaFlavourV2u  = "2u"
	PdfsValidatePdfaFlavourV3a  = "3a"
	PdfsValidatePdfaFlavourV3b  = "3b"
	PdfsValidatePdfaFlavourV3u  = "3u"
)

const (
	PdfsWatermarkModeStamp    = "stamp"
	PdfsWatermarkModeOverlay  = "overlay"
	PdfsWatermarkModeUnderlay = "underlay"
)

const (
	PictureOutputPng  = "png"
	PictureOutputJpeg = "jpeg"
	PictureOutputWebp = "webp"
	PictureOutputAvif = "avif"
)

const (
	RasterFormatPng  = "png"
	RasterFormatJpeg = "jpeg"
	RasterFormatWebp = "webp"
)

const (
	RenderAxisAuto    = "auto"
	RenderAxisDay     = "day"
	RenderAxisWeek    = "week"
	RenderAxisMonth   = "month"
	RenderAxisQuarter = "quarter"
	RenderAxisYear    = "year"
)

const (
	RenderBarcodeTypeCode128    = "code128"
	RenderBarcodeTypeCode39     = "code39"
	RenderBarcodeTypeEan13      = "ean13"
	RenderBarcodeTypeEan8       = "ean8"
	RenderBarcodeTypeUpca       = "upca"
	RenderBarcodeTypeItf14      = "itf14"
	RenderBarcodeTypeDatamatrix = "datamatrix"
	RenderBarcodeTypePdf417     = "pdf417"
)

const (
	RenderBordersRows = "rows"
	RenderBordersAll  = "all"
	RenderBordersNone = "none"
)

const (
	RenderBulletStyleDisc  = "disc"
	RenderBulletStyleDash  = "dash"
	RenderBulletStyleArrow = "arrow"
	RenderBulletStyleNone  = "none"
)

const (
	RenderBundleNone = "none"
	RenderBundleZip  = "zip"
)

const (
	RenderCalendarOrientationLandscape = "landscape"
	RenderCalendarOrientationPortrait  = "portrait"
)

const (
	RenderCalendarViewMonth = "month"
	RenderCalendarViewYear  = "year"
	RenderCalendarViewWeek  = "week"
)

const (
	RenderCaseLower = "lower"
	RenderCaseKeep  = "keep"
	RenderCaseTitle = "title"
)

const (
	RenderCodePositionRight  = "right"
	RenderCodePositionLeft   = "left"
	RenderCodePositionBottom = "bottom"
	RenderCodePositionTop    = "top"
)

const (
	RenderCodeThemeGithubDark     = "github-dark"
	RenderCodeThemeGithub         = "github"
	RenderCodeThemeOneDark        = "one-dark"
	RenderCodeThemeOneLight       = "one-light"
	RenderCodeThemeMonokai        = "monokai"
	RenderCodeThemeNord           = "nord"
	RenderCodeThemeDracula        = "dracula"
	RenderCodeThemeNightOwl       = "night-owl"
	RenderCodeThemeTokyoNight     = "tokyo-night"
	RenderCodeThemeSolarizedDark  = "solarized-dark"
	RenderCodeThemeSolarizedLight = "solarized-light"
	RenderCodeThemeVsDark         = "vs-dark"
	RenderCodeThemeVs             = "vs"
)

const (
	RenderColorBySingle = "single"
	RenderColorByGroup  = "group"
	RenderColorByValue  = "value"
)

const (
	RenderColorSchemeLight        = "light"
	RenderColorSchemeDark         = "dark"
	RenderColorSchemeNoPreference = "no-preference"
)

const (
	RenderDateFormatShort   = "short"
	RenderDateFormatLong    = "long"
	RenderDateFormatYear    = "year"
	RenderDateFormatNumeric = "numeric"
)

const (
	RenderDesignCertificate  = "certificate"
	RenderDesignBusinessCard = "business-card"
	RenderDesignFlyer        = "flyer"
)

const (
	RenderDesignsOrientationAuto      = "auto"
	RenderDesignsOrientationLandscape = "landscape"
	RenderDesignsOrientationPortrait  = "portrait"
)

const (
	RenderDesignsTemplateClassic = "classic"
	RenderDesignsTemplateModern  = "modern"
	RenderDesignsTemplateBold    = "bold"
)

const (
	RenderDeviceIphoneSe       = "iphone-se"
	RenderDeviceIphone14       = "iphone-14"
	RenderDeviceIphone14ProMax = "iphone-14-pro-max"
	RenderDevicePixel7         = "pixel-7"
	RenderDeviceGalaxyS20      = "galaxy-s20"
	RenderDeviceIpad           = "ipad"
	RenderDeviceIpadPro        = "ipad-pro"
	RenderDeviceAndroidTablet  = "android-tablet"
	RenderDeviceLaptop         = "laptop"
	RenderDeviceDesktop        = "desktop"
	RenderDeviceDesktop4k      = "desktop-4k"
)

const (
	RenderDiagramThemeDefault = "default"
	RenderDiagramThemeNeutral = "neutral"
	RenderDiagramThemeDark    = "dark"
	RenderDiagramThemeForest  = "forest"
	RenderDiagramThemeBase    = "base"
)

const (
	RenderDisplayBlock  = "block"
	RenderDisplayInline = "inline"
)

const (
	RenderEngineDot   = "dot"
	RenderEngineNeato = "neato"
	RenderEngineFdp   = "fdp"
	RenderEngineCirco = "circo"
	RenderEngineTwopi = "twopi"
	RenderEngineOsage = "osage"
)

const (
	RenderFitStrict  = "strict"
	RenderFitCover   = "cover"
	RenderFitContain = "contain"
	RenderFitStretch = "stretch"
)

const (
	RenderFontSans    = "sans"
	RenderFontSerif   = "serif"
	RenderFontMono    = "mono"
	RenderFontRounded = "rounded"
	RenderFontHand    = "hand"
)

const (
	RenderHandwritingPaperLined   = "lined"
	RenderHandwritingPaperSquared = "squared"
	RenderHandwritingPaperDotted  = "dotted"
	RenderHandwritingPaperBlank   = "blank"
	RenderHandwritingPaperLegal   = "legal"
)

const (
	RenderHtmlToImageFormatPng  = "png"
	RenderHtmlToImageFormatJpeg = "jpeg"
	RenderHtmlToImageFormatWebp = "webp"
	RenderHtmlToImageFormatAvif = "avif"
)

const (
	RenderHtmlToPdfFormatA0      = "A0"
	RenderHtmlToPdfFormatA1      = "A1"
	RenderHtmlToPdfFormatA2      = "A2"
	RenderHtmlToPdfFormatA3      = "A3"
	RenderHtmlToPdfFormatA4      = "A4"
	RenderHtmlToPdfFormatA5      = "A5"
	RenderHtmlToPdfFormatA6      = "A6"
	RenderHtmlToPdfFormatLetter  = "Letter"
	RenderHtmlToPdfFormatLegal   = "Legal"
	RenderHtmlToPdfFormatTabloid = "Tabloid"
	RenderHtmlToPdfFormatLedger  = "Ledger"
)

const (
	RenderImagePositionTop        = "top"
	RenderImagePositionLeft       = "left"
	RenderImagePositionRight      = "right"
	RenderImagePositionBackground = "background"
)

const (
	RenderLabelsPaperA4     = "a4"
	RenderLabelsPaperLetter = "letter"
	RenderLabelsPaperLegal  = "legal"
	RenderLabelsPaperA5     = "a5"
)

const (
	RenderLanguageEn   = "en"
	RenderLanguageDe   = "de"
	RenderLanguageEs   = "es"
	RenderLanguageFr   = "fr"
	RenderLanguagePt   = "pt"
	RenderLanguageIt   = "it"
	RenderLanguageNone = "none"
)

const (
	RenderLayoutAvery5160     = "avery-5160"
	RenderLayoutAvery5161     = "avery-5161"
	RenderLayoutAvery5163     = "avery-5163"
	RenderLayoutAvery5167     = "avery-5167"
	RenderLayoutAvery5262     = "avery-5262"
	RenderLayoutAvery5160Name = "avery-5160-name"
	RenderLayoutAveryL7160    = "avery-l7160"
	RenderLayoutAveryL7161    = "avery-l7161"
	RenderLayoutAveryL7163    = "avery-l7163"
	RenderLayoutAveryL7651    = "avery-l7651"
	RenderLayoutAveryL7165    = "avery-l7165"
	RenderLayoutA42x7         = "a4-2x7"
	RenderLayoutA43x8         = "a4-3x8"
	RenderLayoutA44x10        = "a4-4x10"
	RenderLayoutCustom        = "custom"
)

const (
	RenderMapProjectionEquirectangular = "equirectangular"
	RenderMapProjectionMercator        = "mercator"
	RenderMapProjectionEqualEarth      = "equal-earth"
)

const (
	RenderMapViewWorld = "world"
	RenderMapViewFit   = "fit"
)

const (
	RenderMediaTypeScreen = "screen"
	RenderMediaTypePrint  = "print"
)

const (
	RenderModeOverlay    = "overlay"
	RenderModeSideBySide = "side-by-side"
	RenderModeMask       = "mask"
	RenderModeBlend      = "blend"
)

const (
	RenderModel3dProjectionOrthographic = "orthographic"
	RenderModel3dProjectionPerspective  = "perspective"
)

const (
	RenderModel3dViewIsometric   = "isometric"
	RenderModel3dViewFront       = "front"
	RenderModel3dViewBack        = "back"
	RenderModel3dViewLeft        = "left"
	RenderModel3dViewRight       = "right"
	RenderModel3dViewTop         = "top"
	RenderModel3dViewBottom      = "bottom"
	RenderModel3dViewPerspective = "perspective"
)

const (
	RenderOutputSvg  = "svg"
	RenderOutputPng  = "png"
	RenderOutputJpeg = "jpeg"
	RenderOutputWebp = "webp"
	RenderOutputAvif = "avif"
	RenderOutputPdf  = "pdf"
)

const (
	RenderOutput2Pdf = "pdf"
	RenderOutput2Png = "png"
)

const (
	RenderOutput3Png = "png"
	RenderOutput3Pdf = "pdf"
	RenderOutput3Svg = "svg"
)

const (
	RenderOutput4Png = "png"
	RenderOutput4Pdf = "pdf"
)

const (
	RenderPaletteDefault = "default"
	RenderPalettePastel  = "pastel"
	RenderPaletteVivid   = "vivid"
	RenderPaletteMono    = "mono"
	RenderPaletteOcean   = "ocean"
	RenderPaletteSunset  = "sunset"
)

const (
	RenderPaperA4     = "a4"
	RenderPaperLetter = "letter"
	RenderPaperA3     = "a3"
)

const (
	RenderPdfaV1b = "1b"
	RenderPdfaV2b = "2b"
	RenderPdfaV3b = "3b"
)

const (
	RenderPenFine   = "fine"
	RenderPenMedium = "medium"
	RenderPenThick  = "thick"
)

const (
	RenderPhotoShapeCircle  = "circle"
	RenderPhotoShapeRounded = "rounded"
	RenderPhotoShapeSquare  = "square"
)

const (
	RenderResumeTemplateClassic = "classic"
	RenderResumeTemplateModern  = "modern"
	RenderResumeTemplateMinimal = "minimal"
	RenderResumeTemplateSidebar = "sidebar"
	RenderResumeTemplateCompact = "compact"
)

const (
	RenderRotationNone    = "none"
	RenderRotationQuarter = "quarter"
	RenderRotationMixed   = "mixed"
)

const (
	RenderSameSiteStrict = "Strict"
	RenderSameSiteLax    = "Lax"
	RenderSameSiteNone   = "None"
)

const (
	RenderScopeHost   = "host"
	RenderScopeDomain = "domain"
	RenderScopePath   = "path"
)

const (
	RenderShapeRectangle = "rectangle"
	RenderShapeEllipse   = "ellipse"
	RenderShapeHeart     = "heart"
)

const (
	RenderSideFront = "front"
	RenderSideBack  = "back"
	RenderSideBoth  = "both"
)

const (
	RenderSiteCaptureColorSchemeLight = "light"
	RenderSiteCaptureColorSchemeDark  = "dark"
)

const (
	RenderSiteCaptureWaitUntilLoad             = "load"
	RenderSiteCaptureWaitUntilDomcontentloaded = "domcontentloaded"
	RenderSiteCaptureWaitUntilNetworkidle0     = "networkidle0"
	RenderSiteCaptureWaitUntilNetworkidle2     = "networkidle2"
)

const (
	RenderSizeByFixed = "fixed"
	RenderSizeByValue = "value"
)

const (
	RenderSortInput = "input"
	RenderSortStart = "start"
	RenderSortEnd   = "end"
)

const (
	RenderStyleNormal  = "normal"
	RenderStyleItalic  = "italic"
	RenderStyleOblique = "oblique"
)

const (
	RenderSyntaxAuto    = "auto"
	RenderSyntaxMermaid = "mermaid"
	RenderSyntaxDot     = "dot"
)

const (
	RenderTableThemeLight   = "light"
	RenderTableThemeDark    = "dark"
	RenderTableThemeBlue    = "blue"
	RenderTableThemeGreen   = "green"
	RenderTableThemeMinimal = "minimal"
)

const (
	RenderThemeLight = "light"
	RenderThemeDark  = "dark"
	RenderThemeWarm  = "warm"
	RenderThemeMono  = "mono"
)

const (
	RenderTimelineStyleGantt    = "gantt"
	RenderTimelineStyleTimeline = "timeline"
)

const (
	RenderTypeImage      = "image"
	RenderTypeStylesheet = "stylesheet"
	RenderTypeScript     = "script"
	RenderTypeFont       = "font"
	RenderTypeMedia      = "media"
	RenderTypeXhr        = "xhr"
	RenderTypeFetch      = "fetch"
	RenderTypeWebsocket  = "websocket"
	RenderTypeOther      = "other"
)

const (
	RenderUpZ = "z"
	RenderUpY = "y"
)

const (
	RenderValignTop    = "top"
	RenderValignMiddle = "middle"
	RenderValignBottom = "bottom"
)

const (
	RenderWaitUntilLoad             = "load"
	RenderWaitUntilDomcontentloaded = "domcontentloaded"
	RenderWaitUntilNetworkidle0     = "networkidle0"
	RenderWaitUntilNetworkidle2     = "networkidle2"
)

const (
	RenderWeekStartMonday   = "monday"
	RenderWeekStartSunday   = "sunday"
	RenderWeekStartSaturday = "saturday"
)

const (
	RenderWeightCount = "count"
	RenderWeightLog   = "log"
	RenderWeightRank  = "rank"
)

const (
	ResizeFitFit   = "fit"
	ResizeFitCover = "cover"
	ResizeFitPad   = "pad"
	ResizeFitForce = "force"
)

const (
	ResponseUrl    = "url"
	ResponseBinary = "binary"
	ResponseBase64 = "base64"
)

const (
	TemplatesKindHtml = "html"
	TemplatesKindDocx = "docx"
)

const (
	TemplatesPostKindHtml = "html"
)

const (
	ThemeLight = "light"
	ThemeDark  = "dark"
)

const (
	TypeBar        = "bar"
	TypeLine       = "line"
	TypeArea       = "area"
	TypeScatter    = "scatter"
	TypePie        = "pie"
	TypeDonut      = "donut"
	TypeStackedBar = "stacked-bar"
	TypeGroupedBar = "grouped-bar"
	TypeHistogram  = "histogram"
)

const (
	UsageRangePeriod = "period"
	UsageRangeV7d    = "7d"
	UsageRangeV30d   = "30d"
	UsageRangeMonth  = "month"
)

const (
	WatermarkPositionCenter      = "center"
	WatermarkPositionTopLeft     = "top-left"
	WatermarkPositionTopRight    = "top-right"
	WatermarkPositionBottomLeft  = "bottom-left"
	WatermarkPositionBottomRight = "bottom-right"
	WatermarkPositionTop         = "top"
	WatermarkPositionBottom      = "bottom"
	WatermarkPositionLeft        = "left"
	WatermarkPositionRight       = "right"
)

// EnumValues maps an enum name to its keys and values.
var EnumValues = map[string]map[string]any{}

func init() {
	EnumValues["AccountActivityType"] = map[string]any{"ALL": AccountActivityTypeAll, "SIGNIN": AccountActivityTypeSignin, "KEYS": AccountActivityTypeKeys, "PLAN": AccountActivityTypePlan, "PROFILE": AccountActivityTypeProfile, "PRIVACY": AccountActivityTypePrivacy}
	EnumValues["AccountArea"] = map[string]any{"STUDIO": AccountAreaStudio, "DASHBOARD": AccountAreaDashboard, "PLUGIN": AccountAreaPlugin}
	EnumValues["AccountKind"] = map[string]any{"MANUAL": AccountKindManual, "ERROR": AccountKindError}
	EnumValues["AccountPrivacyRequestType"] = map[string]any{"EXPORT": AccountPrivacyRequestTypeExport, "ERASE": AccountPrivacyRequestTypeErase}
	EnumValues["AiAnswerStyle"] = map[string]any{"CONCISE": AiAnswerStyleConcise, "DETAILED": AiAnswerStyleDetailed}
	EnumValues["AiAspectRatio"] = map[string]any{"V_1_1": AiAspectRatioV11, "V_16_9": AiAspectRatioV169, "V_9_16": AiAspectRatioV916, "V_4_3": AiAspectRatioV43, "V_3_4": AiAspectRatioV34, "V_3_2": AiAspectRatioV32, "V_2_3": AiAspectRatioV23, "V_21_9": AiAspectRatioV219}
	EnumValues["AiCategoriesItem"] = map[string]any{"SEXUAL": AiCategoriesItemSexual, "NUDITY": AiCategoriesItemNudity, "VIOLENCE": AiCategoriesItemViolence, "GRAPHIC_INJURY": AiCategoriesItemGraphicInjury, "HATE_SYMBOLS": AiCategoriesItemHateSymbols, "SELF_HARM": AiCategoriesItemSelfHarm, "WEAPONS": AiCategoriesItemWeapons, "DRUGS": AiCategoriesItemDrugs, "MINORS_RISK": AiCategoriesItemMinorsRisk, "SPAM_OR_SCAM": AiCategoriesItemSpamOrScam}
	EnumValues["AiCategory"] = map[string]any{"ANY": AiCategoryAny, "SERIF": AiCategorySerif, "SANS_SERIF": AiCategorySansSerif, "MONOSPACE": AiCategoryMonospace, "DISPLAY": AiCategoryDisplay, "HANDWRITING": AiCategoryHandwriting}
	EnumValues["AiCondition"] = map[string]any{"NEW": AiConditionNew, "LIKE_NEW": AiConditionLikeNew, "GOOD": AiConditionGood, "FAIR": AiConditionFair, "FOR_PARTS": AiConditionForParts}
	EnumValues["AiContentCoverLetterTone"] = map[string]any{"PROFESSIONAL": AiContentCoverLetterToneProfessional, "FRIENDLY": AiContentCoverLetterToneFriendly, "ENTHUSIASTIC": AiContentCoverLetterToneEnthusiastic, "CONFIDENT": AiContentCoverLetterToneConfident, "FORMAL": AiContentCoverLetterToneFormal}
	EnumValues["AiContentDocumentFormat"] = map[string]any{"MARKDOWN": AiContentDocumentFormatMarkdown, "PLAIN": AiContentDocumentFormatPlain, "HTML": AiContentDocumentFormatHtml}
	EnumValues["AiContentEmailReplyTone"] = map[string]any{"NEUTRAL": AiContentEmailReplyToneNeutral, "FRIENDLY": AiContentEmailReplyToneFriendly, "PROFESSIONAL": AiContentEmailReplyToneProfessional, "APOLOGETIC": AiContentEmailReplyToneApologetic, "FIRM": AiContentEmailReplyToneFirm, "ENTHUSIASTIC": AiContentEmailReplyToneEnthusiastic}
	EnumValues["AiContentHtmlDesignStyle"] = map[string]any{"STYLESHEET": AiContentHtmlDesignStyleStylesheet, "INLINE": AiContentHtmlDesignStyleInline}
	EnumValues["AiContentListingPlatform"] = map[string]any{"GENERIC": AiContentListingPlatformGeneric, "EBAY": AiContentListingPlatformEbay, "ETSY": AiContentListingPlatformEtsy, "AMAZON": AiContentListingPlatformAmazon, "FACEBOOK": AiContentListingPlatformFacebook, "OLX": AiContentListingPlatformOlx, "VINTED": AiContentListingPlatformVinted}
	EnumValues["AiContentQuizType"] = map[string]any{"MULTIPLE_CHOICE": AiContentQuizTypeMultipleChoice, "TRUE_FALSE": AiContentQuizTypeTrueFalse, "SHORT_ANSWER": AiContentQuizTypeShortAnswer, "FLASHCARDS": AiContentQuizTypeFlashcards, "MIXED": AiContentQuizTypeMixed}
	EnumValues["AiContentSocialPostPlatform"] = map[string]any{"TWITTER": AiContentSocialPostPlatformTwitter, "LINKEDIN": AiContentSocialPostPlatformLinkedin, "FACEBOOK": AiContentSocialPostPlatformFacebook, "INSTAGRAM": AiContentSocialPostPlatformInstagram, "THREADS": AiContentSocialPostPlatformThreads, "GENERIC": AiContentSocialPostPlatformGeneric}
	EnumValues["AiCrop"] = map[string]any{"HEAD_SHOULDERS": AiCropHeadShoulders, "BUST": AiCropBust, "FULL": AiCropFull}
	EnumValues["AiDialect"] = map[string]any{"EXCEL": AiDialectExcel, "SHEETS": AiDialectSheets, "LIBREOFFICE": AiDialectLibreoffice}
	EnumValues["AiDifficulty"] = map[string]any{"EASY": AiDifficultyEasy, "MEDIUM": AiDifficultyMedium, "HARD": AiDifficultyHard, "MIXED": AiDifficultyMixed}
	EnumValues["AiDocumentsChartOutput"] = map[string]any{"PNG": AiDocumentsChartOutputPng, "SVG": AiDocumentsChartOutputSvg}
	EnumValues["AiDocumentsChecklistStrictness"] = map[string]any{"LENIENT": AiDocumentsChecklistStrictnessLenient, "NORMAL": AiDocumentsChecklistStrictnessNormal, "STRICT": AiDocumentsChecklistStrictnessStrict}
	EnumValues["AiDocumentsColumnType"] = map[string]any{"TEXT": AiDocumentsColumnTypeText, "NUMBER": AiDocumentsColumnTypeNumber, "CATEGORY": AiDocumentsColumnTypeCategory, "BOOLEAN": AiDocumentsColumnTypeBoolean}
	EnumValues["AiDocumentsDetectPiiTypesItem"] = map[string]any{"NAME": AiDocumentsDetectPiiTypesItemName, "EMAIL": AiDocumentsDetectPiiTypesItemEmail, "PHONE": AiDocumentsDetectPiiTypesItemPhone, "ADDRESS": AiDocumentsDetectPiiTypesItemAddress, "ID_NUMBER": AiDocumentsDetectPiiTypesItemIdNumber, "FINANCIAL": AiDocumentsDetectPiiTypesItemFinancial, "DATE_OF_BIRTH": AiDocumentsDetectPiiTypesItemDateOfBirth, "HEALTH": AiDocumentsDetectPiiTypesItemHealth, "CREDENTIAL": AiDocumentsDetectPiiTypesItemCredential, "IP_ADDRESS": AiDocumentsDetectPiiTypesItemIpAddress, "OTHER": AiDocumentsDetectPiiTypesItemOther}
	EnumValues["AiDocumentsEntitiesTypesItem"] = map[string]any{"PERSON": AiDocumentsEntitiesTypesItemPerson, "ORGANIZATION": AiDocumentsEntitiesTypesItemOrganization, "PLACE": AiDocumentsEntitiesTypesItemPlace, "DATE": AiDocumentsEntitiesTypesItemDate, "MONEY": AiDocumentsEntitiesTypesItemMoney, "EVENT": AiDocumentsEntitiesTypesItemEvent, "PRODUCT": AiDocumentsEntitiesTypesItemProduct, "LAW": AiDocumentsEntitiesTypesItemLaw}
	EnumValues["AiDocumentsFormulaMode"] = map[string]any{"WRITE": AiDocumentsFormulaModeWrite, "EXPLAIN": AiDocumentsFormulaModeExplain, "FIX": AiDocumentsFormulaModeFix}
	EnumValues["AiDocumentsHumanizeStrength"] = map[string]any{"LIGHT": AiDocumentsHumanizeStrengthLight, "MEDIUM": AiDocumentsHumanizeStrengthMedium, "STRONG": AiDocumentsHumanizeStrengthStrong}
	EnumValues["AiDocumentsHumanizeTone"] = map[string]any{"CASUAL": AiDocumentsHumanizeToneCasual, "FRIENDLY": AiDocumentsHumanizeToneFriendly, "PROFESSIONAL": AiDocumentsHumanizeToneProfessional, "FORMAL": AiDocumentsHumanizeToneFormal, "CONFIDENT": AiDocumentsHumanizeToneConfident, "SIMPLE": AiDocumentsHumanizeToneSimple, "WARM": AiDocumentsHumanizeToneWarm}
	EnumValues["AiDocumentsRewriteStyle"] = map[string]any{"FORMAL": AiDocumentsRewriteStyleFormal, "CASUAL": AiDocumentsRewriteStyleCasual, "CONCISE": AiDocumentsRewriteStyleConcise, "FRIENDLY": AiDocumentsRewriteStyleFriendly, "ACADEMIC": AiDocumentsRewriteStyleAcademic, "MARKETING": AiDocumentsRewriteStyleMarketing, "SIMPLIFIED": AiDocumentsRewriteStyleSimplified}
	EnumValues["AiDocumentsSummarizeStyle"] = map[string]any{"PARAGRAPH": AiDocumentsSummarizeStyleParagraph, "BULLETS": AiDocumentsSummarizeStyleBullets}
	EnumValues["AiExport"] = map[string]any{"NONE": AiExportNone, "CSV": AiExportCsv, "JSON": AiExportJson, "ANKI": AiExportAnki}
	EnumValues["AiFill"] = map[string]any{"NATURAL": AiFillNatural, "PLAIN": AiFillPlain}
	EnumValues["AiFocus"] = map[string]any{"ALL": AiFocusAll, "SKILLS": AiFocusSkills, "EXPERIENCE": AiFocusExperience}
	EnumValues["AiFont"] = map[string]any{"SANS": AiFontSans, "SERIF": AiFontSerif, "MONO": AiFontMono, "ROUNDED": AiFontRounded}
	EnumValues["AiFormality"] = map[string]any{"FORMAL": AiFormalityFormal, "INFORMAL": AiFormalityInformal, "NEUTRAL": AiFormalityNeutral}
	EnumValues["AiFormat"] = map[string]any{"PLAIN": AiFormatPlain, "HTML": AiFormatHtml}
	EnumValues["AiGaps"] = map[string]any{"KEEP": AiGapsKeep, "DROP": AiGapsDrop}
	EnumValues["AiGenerationEditMode"] = map[string]any{"EDIT": AiGenerationEditModeEdit, "REPLACE_BACKGROUND": AiGenerationEditModeReplaceBackground, "REMOVE_OBJECT": AiGenerationEditModeRemoveObject, "REPLACE_OBJECT": AiGenerationEditModeReplaceObject, "GENERATIVE_FILL": AiGenerationEditModeGenerativeFill}
	EnumValues["AiGenerationLogoBackground"] = map[string]any{"TRANSPARENT": AiGenerationLogoBackgroundTransparent, "WHITE": AiGenerationLogoBackgroundWhite, "BLACK": AiGenerationLogoBackgroundBlack, "COLOR": AiGenerationLogoBackgroundColor}
	EnumValues["AiGenerationLogoStyle"] = map[string]any{"MINIMAL": AiGenerationLogoStyleMinimal, "MODERN": AiGenerationLogoStyleModern, "PLAYFUL": AiGenerationLogoStylePlayful, "ELEGANT": AiGenerationLogoStyleElegant, "BOLD": AiGenerationLogoStyleBold, "VINTAGE": AiGenerationLogoStyleVintage, "TECH": AiGenerationLogoStyleTech, "ORGANIC": AiGenerationLogoStyleOrganic}
	EnumValues["AiGenerationPortraitBackground"] = map[string]any{"KEEP": AiGenerationPortraitBackgroundKeep, "NEUTRAL": AiGenerationPortraitBackgroundNeutral, "OFFICE": AiGenerationPortraitBackgroundOffice, "OUTDOOR": AiGenerationPortraitBackgroundOutdoor, "STUDIO_GRAY": AiGenerationPortraitBackgroundStudioGray, "WHITE": AiGenerationPortraitBackgroundWhite, "CUSTOM": AiGenerationPortraitBackgroundCustom}
	EnumValues["AiGenerationPortraitStyle"] = map[string]any{"PROFESSIONAL_HEADSHOT": AiGenerationPortraitStyleProfessionalHeadshot, "LINKEDIN": AiGenerationPortraitStyleLinkedin, "PASSPORT_STYLE": AiGenerationPortraitStylePassportStyle, "STUDIO": AiGenerationPortraitStyleStudio, "CINEMATIC": AiGenerationPortraitStyleCinematic, "OIL_PAINTING": AiGenerationPortraitStyleOilPainting, "WATERCOLOR": AiGenerationPortraitStyleWatercolor, "ANIME": AiGenerationPortraitStyleAnime, "CARTOON": AiGenerationPortraitStyleCartoon, "PENCIL_SKETCH": AiGenerationPortraitStylePencilSketch, "VINTAGE": AiGenerationPortraitStyleVintage, "CUSTOM": AiGenerationPortraitStyleCustom}
	EnumValues["AiGenerationPosterSize"] = map[string]any{"A4": AiGenerationPosterSizeA4, "A3": AiGenerationPosterSizeA3, "LETTER": AiGenerationPosterSizeLetter, "TABLOID": AiGenerationPosterSizeTabloid, "CUSTOM": AiGenerationPosterSizeCustom}
	EnumValues["AiGenerationProductBackground"] = map[string]any{"STUDIO_WHITE": AiGenerationProductBackgroundStudioWhite, "GRADIENT": AiGenerationProductBackgroundGradient, "LIFESTYLE": AiGenerationProductBackgroundLifestyle, "CUSTOM": AiGenerationProductBackgroundCustom}
	EnumValues["AiGenerationRemoveBackgroundOutput"] = map[string]any{"CUTOUT": AiGenerationRemoveBackgroundOutputCutout, "MASK": AiGenerationRemoveBackgroundOutputMask}
	EnumValues["AiGenerationSketchMode"] = map[string]any{"SKETCH": AiGenerationSketchModeSketch, "ROOM": AiGenerationSketchModeRoom, "TRY_ON": AiGenerationSketchModeTryOn}
	EnumValues["AiGenerationSocialPlatform"] = map[string]any{"INSTAGRAM_SQUARE": AiGenerationSocialPlatformInstagramSquare, "INSTAGRAM_STORY": AiGenerationSocialPlatformInstagramStory, "TWITTER": AiGenerationSocialPlatformTwitter, "FACEBOOK": AiGenerationSocialPlatformFacebook, "LINKEDIN": AiGenerationSocialPlatformLinkedin, "PINTEREST": AiGenerationSocialPlatformPinterest}
	EnumValues["AiGenerationThumbnailPlatform"] = map[string]any{"YOUTUBE": AiGenerationThumbnailPlatformYoutube, "BLOG": AiGenerationThumbnailPlatformBlog, "GENERIC": AiGenerationThumbnailPlatformGeneric}
	EnumValues["AiGrounding"] = map[string]any{"STRICT": AiGroundingStrict, "FLAG": AiGroundingFlag, "OFF": AiGroundingOff}
	EnumValues["AiGroupBy"] = map[string]any{"CATEGORY": AiGroupByCategory, "DATE": AiGroupByDate, "MERCHANT": AiGroupByMerchant, "NONE": AiGroupByNone}
	EnumValues["AiImagesCaptionTone"] = map[string]any{"NEUTRAL": AiImagesCaptionToneNeutral, "FRIENDLY": AiImagesCaptionToneFriendly, "PROFESSIONAL": AiImagesCaptionToneProfessional, "PLAYFUL": AiImagesCaptionTonePlayful}
	EnumValues["AiImagesDescribeDetail"] = map[string]any{"BRIEF": AiImagesDescribeDetailBrief, "STANDARD": AiImagesDescribeDetailStandard, "DETAILED": AiImagesDescribeDetailDetailed}
	EnumValues["AiImagesModerateStrictness"] = map[string]any{"LOW": AiImagesModerateStrictnessLow, "MEDIUM": AiImagesModerateStrictnessMedium, "HIGH": AiImagesModerateStrictnessHigh}
	EnumValues["AiImagesPromptDetail"] = map[string]any{"SHORT": AiImagesPromptDetailShort, "MEDIUM": AiImagesPromptDetailMedium, "LONG": AiImagesPromptDetailLong}
	EnumValues["AiImagesPromptTarget"] = map[string]any{"GENERIC": AiImagesPromptTargetGeneric, "MIDJOURNEY": AiImagesPromptTargetMidjourney, "STABLE_DIFFUSION": AiImagesPromptTargetStableDiffusion, "DALL_E": AiImagesPromptTargetDallE, "FLUX": AiImagesPromptTargetFlux}
	EnumValues["AiInclude"] = map[string]any{"ENDPOINTS": AiIncludeEndpoints}
	EnumValues["AiIncludeItem"] = map[string]any{"ENTITIES": AiIncludeItemEntities, "DATES": AiIncludeItemDates, "AMOUNTS": AiIncludeItemAmounts, "ADDRESSES": AiIncludeItemAddresses}
	EnumValues["AiKind"] = map[string]any{"LETTER": AiKindLetter, "REPORT": AiKindReport, "ARTICLE": AiKindArticle, "PROPOSAL": AiKindProposal, "MEMO": AiKindMemo, "ESSAY": AiKindEssay, "PRESS_RELEASE": AiKindPressRelease, "POLICY": AiKindPolicy, "OTHER": AiKindOther}
	EnumValues["AiLayout"] = map[string]any{"STACKED": AiLayoutStacked, "HORIZONTAL": AiLayoutHorizontal, "MARK_ONLY": AiLayoutMarkOnly}
	EnumValues["AiLength"] = map[string]any{"SHORT": AiLengthShort, "MEDIUM": AiLengthMedium, "LONG": AiLengthLong}
	EnumValues["AiLevel"] = map[string]any{"SCHOOL": AiLevelSchool, "HIGH_SCHOOL": AiLevelHighSchool, "UNIVERSITY": AiLevelUniversity}
	EnumValues["AiLikeness"] = map[string]any{"HIGH": AiLikenessHigh, "MEDIUM": AiLikenessMedium}
	EnumValues["AiLocale"] = map[string]any{"COMMA": AiLocaleComma, "SEMICOLON": AiLocaleSemicolon}
	EnumValues["AiMode"] = map[string]any{"GRAMMAR": AiModeGrammar, "SPELLING": AiModeSpelling, "BOTH": AiModeBoth}
	EnumValues["AiNames"] = map[string]any{"TITLE": AiNamesTitle, "TYPE": AiNamesType, "NUMBERED": AiNamesNumbered}
	EnumValues["AiOcrFormulaTableTarget"] = map[string]any{"AUTO": AiOcrFormulaTableTargetAuto, "LATEX": AiOcrFormulaTableTargetLatex, "MARKDOWN": AiOcrFormulaTableTargetMarkdown, "CSV": AiOcrFormulaTableTargetCsv, "HTML": AiOcrFormulaTableTargetHtml}
	EnumValues["AiOcrMathFormat"] = map[string]any{"PLAIN": AiOcrMathFormatPlain, "LATEX": AiOcrMathFormatLatex}
	EnumValues["AiOnUnsupported"] = map[string]any{"ERROR": AiOnUnsupportedError, "IGNORE": AiOnUnsupportedIgnore}
	EnumValues["AiOutput"] = map[string]any{"SEPARATE": AiOutputSeparate, "COMBINED": AiOutputCombined}
	EnumValues["AiOutputFormat"] = map[string]any{"PNG": AiOutputFormatPng, "JPEG": AiOutputFormatJpeg, "WEBP": AiOutputFormatWebp}
	EnumValues["AiOutputModality"] = map[string]any{"TEXT": AiOutputModalityText, "IMAGE": AiOutputModalityImage, "AUDIO": AiOutputModalityAudio}
	EnumValues["AiPrefer"] = map[string]any{"ANY": AiPreferAny, "FREE": AiPreferFree, "SYSTEM": AiPreferSystem}
	EnumValues["AiPreserve"] = map[string]any{"STRUCTURE": AiPreserveStructure, "COLORS": AiPreserveColors, "SUBJECT": AiPreserveSubject, "NONE": AiPreserveNone}
	EnumValues["AiQuality"] = map[string]any{"STANDARD": AiQualityStandard, "HIGH": AiQualityHigh}
	EnumValues["AiRole"] = map[string]any{"SYSTEM": AiRoleSystem, "USER": AiRoleUser, "ASSISTANT": AiRoleAssistant}
	EnumValues["AiScale"] = map[string]any{"V_2": AiScaleV2, "V_4": AiScaleV4}
	EnumValues["AiSeparator"] = map[string]any{"EMPTY": AiSeparatorEmpty, "EMPTY_2": AiSeparatorEmpty2, "EMPTY_3": AiSeparatorEmpty3, "EMPTY_4": AiSeparatorEmpty4}
	EnumValues["AiSize"] = map[string]any{"V_512": AiSizeV512, "V_1K": AiSizeV1k, "V_2K": AiSizeV2k}
	EnumValues["AiStrategy"] = map[string]any{"AUTO": AiStrategyAuto, "LOCAL": AiStrategyLocal, "VISION": AiStrategyVision}
	EnumValues["AiStrength"] = map[string]any{"LOW": AiStrengthLow, "MEDIUM": AiStrengthMedium, "HIGH": AiStrengthHigh}
	EnumValues["AiTargetAspectRatio"] = map[string]any{"V_1_1": AiTargetAspectRatioV11, "V_16_9": AiTargetAspectRatioV169, "V_9_16": AiTargetAspectRatioV916, "V_4_3": AiTargetAspectRatioV43, "V_3_4": AiTargetAspectRatioV34, "V_3_2": AiTargetAspectRatioV32, "V_2_3": AiTargetAspectRatioV23, "V_21_9": AiTargetAspectRatioV219}
	EnumValues["AiTargetLength"] = map[string]any{"SHORTER": AiTargetLengthShorter, "SAME": AiTargetLengthSame, "LONGER": AiTargetLengthLonger}
	EnumValues["AiTextPosition"] = map[string]any{"TOP": AiTextPositionTop, "CENTER": AiTextPositionCenter, "BOTTOM": AiTextPositionBottom}
	EnumValues["AiTo"] = map[string]any{"CSV": AiToCsv, "TSV": AiToTsv, "JSON": AiToJson, "XLSX": AiToXlsx}
	EnumValues["AiTone"] = map[string]any{"NEUTRAL": AiToneNeutral, "FRIENDLY": AiToneFriendly, "PROFESSIONAL": AiToneProfessional, "PERSUASIVE": AiTonePersuasive, "PLAYFUL": AiTonePlayful}
	EnumValues["AiTone2"] = map[string]any{"NEUTRAL": AiTone2Neutral, "FRIENDLY": AiTone2Friendly, "PROFESSIONAL": AiTone2Professional, "PLAYFUL": AiTone2Playful, "PERSUASIVE": AiTone2Persuasive}
	EnumValues["AiType"] = map[string]any{"STRING": AiTypeString, "NUMBER": AiTypeNumber, "DATE": AiTypeDate, "CURRENCY": AiTypeCurrency, "BOOLEAN": AiTypeBoolean, "LIST": AiTypeList}
	EnumValues["Align"] = map[string]any{"LEFT": AlignLeft, "CENTER": AlignCenter, "RIGHT": AlignRight}
	EnumValues["Clean"] = map[string]any{"ALL": CleanAll, "LOCATION": CleanLocation, "PERSONAL": CleanPersonal}
	EnumValues["ColorSpace"] = map[string]any{"SRGB": ColorSpaceSrgb, "GRAYSCALE": ColorSpaceGrayscale, "CMYK": ColorSpaceCmyk}
	EnumValues["DataAction"] = map[string]any{"AUTO": DataActionAuto, "READ": DataActionRead, "CREATE": DataActionCreate}
	EnumValues["DataAddressType"] = map[string]any{"HOME": DataAddressTypeHome, "WORK": DataAddressTypeWork}
	EnumValues["DataAggregate"] = map[string]any{"FIRST": DataAggregateFirst, "LAST": DataAggregateLast, "SUM": DataAggregateSum, "MEAN": DataAggregateMean, "COUNT": DataAggregateCount, "MIN": DataAggregateMin, "MAX": DataAggregateMax, "MEDIAN": DataAggregateMedian, "CONCAT": DataAggregateConcat, "COUNT_DISTINCT": DataAggregateCountDistinct}
	EnumValues["DataAlgorithm"] = map[string]any{"LEVENSHTEIN": DataAlgorithmLevenshtein, "JARO_WINKLER": DataAlgorithmJaroWinkler, "TRIGRAM": DataAlgorithmTrigram, "TOKEN_SORT": DataAlgorithmTokenSort, "TOKEN_SET": DataAlgorithmTokenSet, "PHONETIC": DataAlgorithmPhonetic}
	EnumValues["DataArrayStyle"] = map[string]any{"INDEX": DataArrayStyleIndex, "COMMA": DataArrayStyleComma, "JSON": DataArrayStyleJson}
	EnumValues["DataBankFrom"] = map[string]any{"AUTO": DataBankFromAuto, "OFX": DataBankFromOfx, "QIF": DataBankFromQif, "MT940": DataBankFromMt940, "CAMT053": DataBankFromCamt053, "TABLE": DataBankFromTable}
	EnumValues["DataBankSort"] = map[string]any{"FILE": DataBankSortFile, "DATE": DataBankSortDate, "DATE_DESC": DataBankSortDateDesc}
	EnumValues["DataBankTo"] = map[string]any{"TABLE": DataBankToTable, "QIF": DataBankToQif, "OFX": DataBankToOfx, "CAMT053": DataBankToCamt053}
	EnumValues["DataBlock"] = map[string]any{"NONE": DataBlockNone, "FIRST_LETTER": DataBlockFirstLetter, "PREFIX_3": DataBlockPrefix3, "SOUNDEX": DataBlockSoundex, "TOKEN": DataBlockToken}
	EnumValues["DataBorders"] = map[string]any{"NONE": DataBordersNone, "HEADER": DataBordersHeader, "ALL": DataBordersAll}
	EnumValues["DataCalendarMethod"] = map[string]any{"PUBLISH": DataCalendarMethodPublish, "REQUEST": DataCalendarMethodRequest, "CANCEL": DataCalendarMethodCancel}
	EnumValues["DataCalendarSort"] = map[string]any{"START": DataCalendarSortStart, "NONE": DataCalendarSortNone}
	EnumValues["DataColumns"] = map[string]any{"ALL": DataColumnsAll, "COMMON": DataColumnsCommon}
	EnumValues["DataConfigFrom"] = map[string]any{"AUTO": DataConfigFromAuto, "JSON": DataConfigFromJson, "YAML": DataConfigFromYaml, "TOML": DataConfigFromToml, "INI": DataConfigFromIni, "ENV": DataConfigFromEnv, "PROPERTIES": DataConfigFromProperties}
	EnumValues["DataConfigTo"] = map[string]any{"JSON": DataConfigToJson, "YAML": DataConfigToYaml, "TOML": DataConfigToToml, "INI": DataConfigToIni, "ENV": DataConfigToEnv, "PROPERTIES": DataConfigToProperties}
	EnumValues["DataContactsSort"] = map[string]any{"NAME": DataContactsSortName, "NONE": DataContactsSortNone}
	EnumValues["DataDateOrder"] = map[string]any{"AUTO": DataDateOrderAuto, "DMY": DataDateOrderDmy, "MDY": DataDateOrderMdy, "YMD": DataDateOrderYmd}
	EnumValues["DataDecimal"] = map[string]any{"AUTO": DataDecimalAuto, "DOT": DataDecimalDot, "COMMA": DataDecimalComma}
	EnumValues["DataDedupeOutput"] = map[string]any{"ALL": DataDedupeOutputAll, "UNIQUE": DataDedupeOutputUnique, "DUPLICATES": DataDedupeOutputDuplicates}
	EnumValues["DataDirection"] = map[string]any{"ALL": DataDirectionAll, "CREDIT": DataDirectionCredit, "DEBIT": DataDirectionDebit}
	EnumValues["DataEmailType"] = map[string]any{"INTERNET": DataEmailTypeInternet, "WORK": DataEmailTypeWork, "HOME": DataEmailTypeHome}
	EnumValues["DataEmptyValues"] = map[string]any{"KEEP": DataEmptyValuesKeep, "DROP": DataEmptyValuesDrop, "FILL": DataEmptyValuesFill}
	EnumValues["DataFilter"] = map[string]any{"ALL": DataFilterAll, "VALID": DataFilterValid, "INVALID": DataFilterInvalid}
	EnumValues["DataFromCrs"] = map[string]any{"V_4326": DataFromCrsV4326, "V_3857": DataFromCrsV3857}
	EnumValues["DataFuzzyMatchOutput"] = map[string]any{"MATCHES": DataFuzzyMatchOutputMatches, "ALL_LEFT": DataFuzzyMatchOutputAllLeft, "UNMATCHED_LEFT": DataFuzzyMatchOutputUnmatchedLeft, "UNMATCHED_RIGHT": DataFuzzyMatchOutputUnmatchedRight}
	EnumValues["DataFuzzyMatchTo"] = map[string]any{"CSV": DataFuzzyMatchToCsv, "TSV": DataFuzzyMatchToTsv, "XLSX": DataFuzzyMatchToXlsx, "JSON": DataFuzzyMatchToJson}
	EnumValues["DataGeoTo"] = map[string]any{"GEOJSON": DataGeoToGeojson, "KML": DataGeoToKml, "GPX": DataGeoToGpx, "CSV": DataGeoToCsv, "WKT": DataGeoToWkt}
	EnumValues["DataHeaders"] = map[string]any{"KEEP": DataHeadersKeep, "TRIM": DataHeadersTrim, "SNAKE": DataHeadersSnake, "LOWER": DataHeadersLower, "UPPER": DataHeadersUpper, "TITLE": DataHeadersTitle}
	EnumValues["DataJoinType"] = map[string]any{"INNER": DataJoinTypeInner, "LEFT": DataJoinTypeLeft, "RIGHT": DataJoinTypeRight, "OUTER": DataJoinTypeOuter}
	EnumValues["DataLocalizationFrom"] = map[string]any{"AUTO": DataLocalizationFromAuto, "TABLE": DataLocalizationFromTable, "JSON": DataLocalizationFromJson, "ARB": DataLocalizationFromArb, "PO": DataLocalizationFromPo, "XLIFF": DataLocalizationFromXliff, "ANDROID": DataLocalizationFromAndroid, "STRINGS": DataLocalizationFromStrings, "PROPERTIES": DataLocalizationFromProperties, "YAML": DataLocalizationFromYaml}
	EnumValues["DataLocalizationTo"] = map[string]any{"TABLE": DataLocalizationToTable, "JSON": DataLocalizationToJson, "ARB": DataLocalizationToArb, "PO": DataLocalizationToPo, "XLIFF": DataLocalizationToXliff, "ANDROID": DataLocalizationToAndroid, "STRINGS": DataLocalizationToStrings, "PROPERTIES": DataLocalizationToProperties, "YAML": DataLocalizationToYaml}
	EnumValues["DataLogsFormat"] = map[string]any{"AUTO": DataLogsFormatAuto, "ACCESS": DataLogsFormatAccess, "SYSLOG": DataLogsFormatSyslog, "JSON": DataLogsFormatJson, "LOGFMT": DataLogsFormatLogfmt, "CUSTOM": DataLogsFormatCustom}
	EnumValues["DataLogsSort"] = map[string]any{"FILE": DataLogsSortFile, "TIME": DataLogsSortTime, "TIME_DESC": DataLogsSortTimeDesc}
	EnumValues["DataMergeMode"] = map[string]any{"APPEND": DataMergeModeAppend, "JOIN": DataMergeModeJoin}
	EnumValues["DataNameBy"] = map[string]any{"SHEET": DataNameBySheet, "FILE_SHEET": DataNameByFileSheet, "INDEX": DataNameByIndex}
	EnumValues["DataNameOrder"] = map[string]any{"FIRST_LAST": DataNameOrderFirstLast, "LAST_FIRST": DataNameOrderLastFirst}
	EnumValues["DataOp"] = map[string]any{"SELECT": DataOpSelect, "DROP": DataOpDrop, "RENAME": DataOpRename, "FILTER": DataOpFilter, "SORT": DataOpSort, "LIMIT": DataOpLimit, "OFFSET": DataOpOffset, "SET": DataOpSet, "CAST": DataOpCast, "DEDUPE": DataOpDedupe}
	EnumValues["DataOutliersMethod"] = map[string]any{"ZSCORE": DataOutliersMethodZscore, "MAD": DataOutliersMethodMad, "IQR": DataOutliersMethodIqr}
	EnumValues["DataOutliersOutput"] = map[string]any{"ANNOTATE": DataOutliersOutputAnnotate, "OUTLIERS": DataOutliersOutputOutliers, "SUMMARY": DataOutliersOutputSummary}
	EnumValues["DataPathQueryMode"] = map[string]any{"ALL": DataPathQueryModeAll, "FIRST": DataPathQueryModeFirst, "LAST": DataPathQueryModeLast, "COUNT": DataPathQueryModeCount, "EXISTS": DataPathQueryModeExists}
	EnumValues["DataPathQuerySort"] = map[string]any{"ASC": DataPathQuerySortAsc, "DESC": DataPathQuerySortDesc}
	EnumValues["DataPhoneType"] = map[string]any{"CELL": DataPhoneTypeCell, "WORK": DataPhoneTypeWork, "HOME": DataPhoneTypeHome, "VOICE": DataPhoneTypeVoice, "FAX": DataPhoneTypeFax}
	EnumValues["DataQuoteStyle"] = map[string]any{"QUOTED": DataQuoteStyleQuoted, "PLAIN": DataQuoteStylePlain, "AUTO": DataQuoteStyleAuto}
	EnumValues["DataRepairJsonOutput"] = map[string]any{"JSON": DataRepairJsonOutputJson, "NDJSON": DataRepairJsonOutputNdjson, "COMPACT": DataRepairJsonOutputCompact}
	EnumValues["DataRequire"] = map[string]any{"ALL": DataRequireAll, "ANY": DataRequireAny}
	EnumValues["DataReshapeOperation"] = map[string]any{"UNPIVOT": DataReshapeOperationUnpivot, "PIVOT": DataReshapeOperationPivot, "TRANSPOSE": DataReshapeOperationTranspose}
	EnumValues["DataSheetNames"] = map[string]any{"AUTO": DataSheetNamesAuto, "SHEET": DataSheetNamesSheet, "FILE": DataSheetNamesFile, "FILE_SHEET": DataSheetNamesFileSheet}
	EnumValues["DataSide"] = map[string]any{"BOTH": DataSideBoth, "HIGH": DataSideHigh, "LOW": DataSideLow}
	EnumValues["DataTableFormat"] = map[string]any{"CSV": DataTableFormatCsv, "TSV": DataTableFormatTsv, "XLSX": DataTableFormatXlsx, "JSON": DataTableFormatJson, "NDJSON": DataTableFormatNdjson, "MD": DataTableFormatMd, "HTML": DataTableFormatHtml}
	EnumValues["DataTableTo"] = map[string]any{"CSV": DataTableToCsv, "TSV": DataTableToTsv, "XLSX": DataTableToXlsx, "JSON": DataTableToJson, "NDJSON": DataTableToNdjson, "MD": DataTableToMd, "HTML": DataTableToHtml}
	EnumValues["DataTarget"] = map[string]any{"AUTO": DataTargetAuto, "ROWS": DataTargetRows, "DOCUMENT": DataTargetDocument}
	EnumValues["DataTemplate"] = map[string]any{"CUSTOMERS": DataTemplateCustomers, "ORDERS": DataTemplateOrders, "PRODUCTS": DataTemplateProducts, "EMPLOYEES": DataTemplateEmployees, "TRANSACTIONS": DataTemplateTransactions}
	EnumValues["DataTextCase"] = map[string]any{"KEEP": DataTextCaseKeep, "LOWER": DataTextCaseLower, "UPPER": DataTextCaseUpper, "TITLE": DataTextCaseTitle}
	EnumValues["DataTheme"] = map[string]any{"BLUE": DataThemeBlue, "GREEN": DataThemeGreen, "RED": DataThemeRed, "PURPLE": DataThemePurple, "ORANGE": DataThemeOrange, "TEAL": DataThemeTeal, "DARK": DataThemeDark, "MONO": DataThemeMono}
	EnumValues["DataTo"] = map[string]any{"XLSX": DataToXlsx, "ODS": DataToOds, "MD": DataToMd, "HTML": DataToHtml, "XLS": DataToXls, "CSV": DataToCsv, "JSON": DataToJson, "XML": DataToXml, "TSV": DataToTsv, "NDJSON": DataToNdjson, "YAML": DataToYaml, "TOML": DataToToml, "SQL": DataToSql}
	EnumValues["DataToCrs"] = map[string]any{"V_4326": DataToCrsV4326, "V_3857": DataToCrsV3857}
	EnumValues["DataTrend"] = map[string]any{"NONE": DataTrendNone, "LINEAR": DataTrendLinear, "MOVING_AVERAGE": DataTrendMovingAverage, "EXPONENTIAL": DataTrendExponential}
	EnumValues["DataVersion"] = map[string]any{"V_3_0": DataVersionV30, "V_4_0": DataVersionV40}
	EnumValues["DataWorkbooksFormat"] = map[string]any{"XLSX": DataWorkbooksFormatXlsx, "CSV": DataWorkbooksFormatCsv, "TSV": DataWorkbooksFormatTsv, "JSON": DataWorkbooksFormatJson, "NDJSON": DataWorkbooksFormatNdjson, "MD": DataWorkbooksFormatMd, "HTML": DataWorkbooksFormatHtml}
	EnumValues["DataWorkbooksMode"] = map[string]any{"SHEETS": DataWorkbooksModeSheets, "APPEND": DataWorkbooksModeAppend}
	EnumValues["DataWorkbooksOperation"] = map[string]any{"SPLIT": DataWorkbooksOperationSplit, "COMBINE": DataWorkbooksOperationCombine}
	EnumValues["DataWorkbooksTo"] = map[string]any{"XLSX": DataWorkbooksToXlsx, "CSV": DataWorkbooksToCsv, "JSON": DataWorkbooksToJson}
	EnumValues["DiagramOutput"] = map[string]any{"SVG": DiagramOutputSvg, "PNG": DiagramOutputPng, "JPEG": DiagramOutputJpeg, "WEBP": DiagramOutputWebp, "AVIF": DiagramOutputAvif}
	EnumValues["Direction"] = map[string]any{"AUTO": DirectionAuto, "LTR": DirectionLtr, "RTL": DirectionRtl}
	EnumValues["Direction2"] = map[string]any{"LTR": Direction2Ltr, "RTL": Direction2Rtl}
	EnumValues["DocumentsAccessibilityLevel"] = map[string]any{"A": DocumentsAccessibilityLevelA, "AA": DocumentsAccessibilityLevelAa, "AAA": DocumentsAccessibilityLevelAaa}
	EnumValues["DocumentsBullet"] = map[string]any{"EMPTY": DocumentsBulletEmpty, "EMPTY_2": DocumentsBulletEmpty2, "EMPTY_3": DocumentsBulletEmpty3}
	EnumValues["DocumentsCaptionPosition"] = map[string]any{"BELOW": DocumentsCaptionPositionBelow, "OVERLAY": DocumentsCaptionPositionOverlay}
	EnumValues["DocumentsChanges"] = map[string]any{"ACCEPT": DocumentsChangesAccept, "REJECT": DocumentsChangesReject, "KEEP": DocumentsChangesKeep}
	EnumValues["DocumentsCharset"] = map[string]any{"UTF_8": DocumentsCharsetUtf8, "UTF_16LE": DocumentsCharsetUtf16le, "UTF_16BE": DocumentsCharsetUtf16be, "LATIN1": DocumentsCharsetLatin1, "ASCII": DocumentsCharsetAscii, "WINDOWS_1252": DocumentsCharsetWindows1252, "WINDOWS_1251": DocumentsCharsetWindows1251, "ISO_8859_2": DocumentsCharsetIso88592, "ISO_8859_15": DocumentsCharsetIso885915, "SHIFT_JIS": DocumentsCharsetShiftJis, "GBK": DocumentsCharsetGbk, "BIG5": DocumentsCharsetBig5, "EUC_KR": DocumentsCharsetEucKr}
	EnumValues["DocumentsCitationsOutput"] = map[string]any{"TEXT": DocumentsCitationsOutputText, "HTML": DocumentsCitationsOutputHtml, "MARKDOWN": DocumentsCitationsOutputMarkdown, "BIBTEX": DocumentsCitationsOutputBibtex, "RIS": DocumentsCitationsOutputRis, "CSL_JSON": DocumentsCitationsOutputCslJson}
	EnumValues["DocumentsCitationsSort"] = map[string]any{"ALPHABETICAL": DocumentsCitationsSortAlphabetical, "GIVEN": DocumentsCitationsSortGiven}
	EnumValues["DocumentsCleanHtmlMode"] = map[string]any{"SANITIZE": DocumentsCleanHtmlModeSanitize, "ARTICLE": DocumentsCleanHtmlModeArticle, "TEXT": DocumentsCleanHtmlModeText, "MARKDOWN": DocumentsCleanHtmlModeMarkdown}
	EnumValues["DocumentsCompareLevel"] = map[string]any{"WORD": DocumentsCompareLevelWord, "PARAGRAPH": DocumentsCompareLevelParagraph}
	EnumValues["DocumentsCompression"] = map[string]any{"DEFLATE": DocumentsCompressionDeflate, "STORE": DocumentsCompressionStore}
	EnumValues["DocumentsConvertTo"] = map[string]any{"JPEG": DocumentsConvertToJpeg, "PNG": DocumentsConvertToPng, "SVG": DocumentsConvertToSvg, "PDF": DocumentsConvertToPdf, "PDFA": DocumentsConvertToPdfa, "DOCX": DocumentsConvertToDocx, "XLSX": DocumentsConvertToXlsx, "PPTX": DocumentsConvertToPptx, "ODT": DocumentsConvertToOdt, "ODS": DocumentsConvertToOds, "ODP": DocumentsConvertToOdp, "RTF": DocumentsConvertToRtf, "EPUB": DocumentsConvertToEpub, "TXT": DocumentsConvertToTxt, "MD": DocumentsConvertToMd, "HTML": DocumentsConvertToHtml, "DOC": DocumentsConvertToDoc, "XLS": DocumentsConvertToXls, "PPT": DocumentsConvertToPpt, "PPS": DocumentsConvertToPps, "PPSX": DocumentsConvertToPpsx, "CSV": DocumentsConvertToCsv}
	EnumValues["DocumentsDir"] = map[string]any{"AUTO": DocumentsDirAuto, "LTR": DocumentsDirLtr, "RTL": DocumentsDirRtl}
	EnumValues["DocumentsEbookFormat"] = map[string]any{"AUTO": DocumentsEbookFormatAuto, "MARKDOWN": DocumentsEbookFormatMarkdown, "HTML": DocumentsEbookFormatHtml, "TEXT": DocumentsEbookFormatText}
	EnumValues["DocumentsEinvoiceCreateOutput"] = map[string]any{"XML": DocumentsEinvoiceCreateOutputXml, "PDF": DocumentsEinvoiceCreateOutputPdf}
	EnumValues["DocumentsEinvoiceCreateTemplate"] = map[string]any{"CLASSIC": DocumentsEinvoiceCreateTemplateClassic, "MODERN": DocumentsEinvoiceCreateTemplateModern, "MINIMAL": DocumentsEinvoiceCreateTemplateMinimal, "BOLD": DocumentsEinvoiceCreateTemplateBold}
	EnumValues["DocumentsEinvoiceCreateType"] = map[string]any{"INVOICE": DocumentsEinvoiceCreateTypeInvoice, "CREDIT_NOTE": DocumentsEinvoiceCreateTypeCreditNote, "CORRECTED": DocumentsEinvoiceCreateTypeCorrected, "PREPAYMENT": DocumentsEinvoiceCreateTypePrepayment, "DEBIT_NOTE": DocumentsEinvoiceCreateTypeDebitNote, "SELF_BILLED": DocumentsEinvoiceCreateTypeSelfBilled}
	EnumValues["DocumentsEmailHtmlFont"] = map[string]any{"SANS": DocumentsEmailHtmlFontSans, "SERIF": DocumentsEmailHtmlFontSerif, "SYSTEM": DocumentsEmailHtmlFontSystem, "MONO": DocumentsEmailHtmlFontMono}
	EnumValues["DocumentsEmailHtmlType"] = map[string]any{"HEADING": DocumentsEmailHtmlTypeHeading, "TEXT": DocumentsEmailHtmlTypeText, "BUTTON": DocumentsEmailHtmlTypeButton, "IMAGE": DocumentsEmailHtmlTypeImage, "DIVIDER": DocumentsEmailHtmlTypeDivider, "SPACER": DocumentsEmailHtmlTypeSpacer, "LIST": DocumentsEmailHtmlTypeList, "QUOTE": DocumentsEmailHtmlTypeQuote, "COLUMNS": DocumentsEmailHtmlTypeColumns, "SOCIAL": DocumentsEmailHtmlTypeSocial, "FOOTER": DocumentsEmailHtmlTypeFooter, "HTML": DocumentsEmailHtmlTypeHtml}
	EnumValues["DocumentsEncodeAction"] = map[string]any{"ENCODE": DocumentsEncodeActionEncode, "DECODE": DocumentsEncodeActionDecode}
	EnumValues["DocumentsEncoding"] = map[string]any{"HEX": DocumentsEncodingHex, "BASE64": DocumentsEncodingBase64, "BASE64URL": DocumentsEncodingBase64url}
	EnumValues["DocumentsEncryption"] = map[string]any{"AES256": DocumentsEncryptionAes256, "AES192": DocumentsEncryptionAes192, "AES128": DocumentsEncryptionAes128, "ZIPCRYPTO": DocumentsEncryptionZipcrypto}
	EnumValues["DocumentsExtract"] = map[string]any{"TEXT": DocumentsExtractText, "HTML": DocumentsExtractHtml, "OUTER_HTML": DocumentsExtractOuterHtml, "ATTRIBUTE": DocumentsExtractAttribute}
	EnumValues["DocumentsFeedKind"] = map[string]any{"AUTO": DocumentsFeedKindAuto, "RSS": DocumentsFeedKindRss, "ATOM": DocumentsFeedKindAtom, "JSON": DocumentsFeedKindJson, "SITEMAP": DocumentsFeedKindSitemap}
	EnumValues["DocumentsFeedOutput"] = map[string]any{"JSON": DocumentsFeedOutputJson, "CSV": DocumentsFeedOutputCsv}
	EnumValues["DocumentsFeedSort"] = map[string]any{"SOURCE": DocumentsFeedSortSource, "NEWEST": DocumentsFeedSortNewest, "OLDEST": DocumentsFeedSortOldest}
	EnumValues["DocumentsFont"] = map[string]any{"SERIF": DocumentsFontSerif, "SANS": DocumentsFontSans, "MONO": DocumentsFontMono}
	EnumValues["DocumentsFontTo"] = map[string]any{"WOFF2": DocumentsFontToWoff2, "WOFF": DocumentsFontToWoff, "SFNT": DocumentsFontToSfnt, "INFO": DocumentsFontToInfo}
	EnumValues["DocumentsFormat"] = map[string]any{"PDF": DocumentsFormatPdf, "HTML": DocumentsFormatHtml}
	EnumValues["DocumentsFormatCodeAction"] = map[string]any{"BEAUTIFY": DocumentsFormatCodeActionBeautify, "MINIFY": DocumentsFormatCodeActionMinify}
	EnumValues["DocumentsFormatCodeLanguage"] = map[string]any{"JSON": DocumentsFormatCodeLanguageJson, "CSS": DocumentsFormatCodeLanguageCss, "HTML": DocumentsFormatCodeLanguageHtml, "XML": DocumentsFormatCodeLanguageXml, "SQL": DocumentsFormatCodeLanguageSql, "JAVASCRIPT": DocumentsFormatCodeLanguageJavascript}
	EnumValues["DocumentsFrom"] = map[string]any{"AUTO": DocumentsFromAuto, "SRT": DocumentsFromSrt, "VTT": DocumentsFromVtt, "ASS": DocumentsFromAss, "SBV": DocumentsFromSbv, "LRC": DocumentsFromLrc}
	EnumValues["DocumentsFromScanTo"] = map[string]any{"DOCX": DocumentsFromScanToDocx, "ODT": DocumentsFromScanToOdt, "PDF": DocumentsFromScanToPdf, "HTML": DocumentsFromScanToHtml, "MD": DocumentsFromScanToMd, "TXT": DocumentsFromScanToTxt}
	EnumValues["DocumentsHeadingStyle"] = map[string]any{"ATX": DocumentsHeadingStyleAtx, "SETEXT": DocumentsHeadingStyleSetext}
	EnumValues["DocumentsImages"] = map[string]any{"KEEP": DocumentsImagesKeep, "ALT": DocumentsImagesAlt, "REMOVE": DocumentsImagesRemove}
	EnumValues["DocumentsImportFormat"] = map[string]any{"AUTO": DocumentsImportFormatAuto, "JSON": DocumentsImportFormatJson, "BIBTEX": DocumentsImportFormatBibtex, "RIS": DocumentsImportFormatRis, "CSL_JSON": DocumentsImportFormatCslJson}
	EnumValues["DocumentsInvoiceTemplate"] = map[string]any{"CLASSIC": DocumentsInvoiceTemplateClassic, "MODERN": DocumentsInvoiceTemplateModern, "MINIMAL": DocumentsInvoiceTemplateMinimal}
	EnumValues["DocumentsInvoiceType"] = map[string]any{"INVOICE": DocumentsInvoiceTypeInvoice, "RECEIPT": DocumentsInvoiceTypeReceipt, "CREDIT_NOTE": DocumentsInvoiceTypeCreditNote, "QUOTE": DocumentsInvoiceTypeQuote}
	EnumValues["DocumentsKeywordCase"] = map[string]any{"UPPER": DocumentsKeywordCaseUpper, "LOWER": DocumentsKeywordCaseLower, "KEEP": DocumentsKeywordCaseKeep}
	EnumValues["DocumentsLayout"] = map[string]any{"GRID": DocumentsLayoutGrid, "COMIC": DocumentsLayoutComic, "SINGLE": DocumentsLayoutSingle}
	EnumValues["DocumentsLinks"] = map[string]any{"KEEP": DocumentsLinksKeep, "NOFOLLOW": DocumentsLinksNofollow, "TEXT": DocumentsLinksText, "REMOVE": DocumentsLinksRemove}
	EnumValues["DocumentsMailMergeTo"] = map[string]any{"DOCX": DocumentsMailMergeToDocx, "ODT": DocumentsMailMergeToOdt, "PDF": DocumentsMailMergeToPdf}
	EnumValues["DocumentsManifest"] = map[string]any{"NONE": DocumentsManifestNone, "GNU": DocumentsManifestGnu, "BSD": DocumentsManifestBsd, "JSON": DocumentsManifestJson}
	EnumValues["DocumentsMediaKind"] = map[string]any{"ALL": DocumentsMediaKindAll, "IMAGE": DocumentsMediaKindImage, "AUDIO": DocumentsMediaKindAudio, "VIDEO": DocumentsMediaKindVideo}
	EnumValues["DocumentsMediaOperation"] = map[string]any{"LIST": DocumentsMediaOperationList, "EXTRACT": DocumentsMediaOperationExtract}
	EnumValues["DocumentsMinImpact"] = map[string]any{"MINOR": DocumentsMinImpactMinor, "MODERATE": DocumentsMinImpactModerate, "SERIOUS": DocumentsMinImpactSerious, "CRITICAL": DocumentsMinImpactCritical}
	EnumValues["DocumentsMissing"] = map[string]any{"KEEP": DocumentsMissingKeep, "BLANK": DocumentsMissingBlank, "ERROR": DocumentsMissingError}
	EnumValues["DocumentsNames"] = map[string]any{"ORIGINAL": DocumentsNamesOriginal, "NUMBERED": DocumentsNamesNumbered, "BY_PART": DocumentsNamesByPart}
	EnumValues["DocumentsNewline"] = map[string]any{"KEEP": DocumentsNewlineKeep, "LF": DocumentsNewlineLf, "CRLF": DocumentsNewlineCrlf, "CR": DocumentsNewlineCr}
	EnumValues["DocumentsNormalize"] = map[string]any{"NONE": DocumentsNormalizeNone, "NFC": DocumentsNormalizeNfc, "NFD": DocumentsNormalizeNfd, "NFKC": DocumentsNormalizeNfkc, "NFKD": DocumentsNormalizeNfkd}
	EnumValues["DocumentsOnInvalid"] = map[string]any{"REPLACE": DocumentsOnInvalidReplace, "SKIP": DocumentsOnInvalidSkip, "ERROR": DocumentsOnInvalidError}
	EnumValues["DocumentsOutlineOutput"] = map[string]any{"JSON": DocumentsOutlineOutputJson, "MARKDOWN": DocumentsOutlineOutputMarkdown, "TEXT": DocumentsOutlineOutputText}
	EnumValues["DocumentsPageProgression"] = map[string]any{"AUTO": DocumentsPageProgressionAuto, "LTR": DocumentsPageProgressionLtr, "RTL": DocumentsPageProgressionRtl}
	EnumValues["DocumentsPageSize"] = map[string]any{"A4": DocumentsPageSizeA4, "A5": DocumentsPageSizeA5, "LETTER": DocumentsPageSizeLetter, "SQUARE": DocumentsPageSizeSquare}
	EnumValues["DocumentsPdfaLevel"] = map[string]any{"V_1B": DocumentsPdfaLevelV1b, "V_2B": DocumentsPdfaLevelV2b, "V_3B": DocumentsPdfaLevelV3b}
	EnumValues["DocumentsProfile"] = map[string]any{"EN16931": DocumentsProfileEn16931, "PEPPOL": DocumentsProfilePeppol, "XRECHNUNG": DocumentsProfileXrechnung, "FACTURX_MINIMUM": DocumentsProfileFacturxMinimum, "FACTURX_BASICWL": DocumentsProfileFacturxBasicwl, "FACTURX_BASIC": DocumentsProfileFacturxBasic, "FACTURX_EN16931": DocumentsProfileFacturxEn16931}
	EnumValues["DocumentsProtectOperation"] = map[string]any{"STATUS": DocumentsProtectOperationStatus, "ENCRYPT": DocumentsProtectOperationEncrypt, "DECRYPT": DocumentsProtectOperationDecrypt, "RESTRICT": DocumentsProtectOperationRestrict, "UNRESTRICT": DocumentsProtectOperationUnrestrict}
	EnumValues["DocumentsRules"] = map[string]any{"EN16931": DocumentsRulesEn16931, "PEPPOL": DocumentsRulesPeppol, "XRECHNUNG": DocumentsRulesXrechnung, "BASIC": DocumentsRulesBasic}
	EnumValues["DocumentsScheme"] = map[string]any{"BASE64": DocumentsSchemeBase64, "BASE64URL": DocumentsSchemeBase64url, "HEX": DocumentsSchemeHex, "URL": DocumentsSchemeUrl, "HTML": DocumentsSchemeHtml, "PUNYCODE": DocumentsSchemePunycode, "QUOTED_PRINTABLE": DocumentsSchemeQuotedPrintable, "BINARY": DocumentsSchemeBinary, "ASCII85": DocumentsSchemeAscii85, "ROT13": DocumentsSchemeRot13, "UNICODE": DocumentsSchemeUnicode, "MORSE": DocumentsSchemeMorse, "JWT": DocumentsSchemeJwt}
	EnumValues["DocumentsScrapeOutput"] = map[string]any{"JSON": DocumentsScrapeOutputJson, "CSV": DocumentsScrapeOutputCsv, "TEXT": DocumentsScrapeOutputText}
	EnumValues["DocumentsSize"] = map[string]any{"V_16_9": DocumentsSizeV169, "V_4_3": DocumentsSizeV43}
	EnumValues["DocumentsSplit"] = map[string]any{"AUTO": DocumentsSplitAuto, "RULE": DocumentsSplitRule, "HEADINGS": DocumentsSplitHeadings}
	EnumValues["DocumentsSplitOn"] = map[string]any{"H1": DocumentsSplitOnH1, "H2": DocumentsSplitOnH2, "H3": DocumentsSplitOnH3, "FILE": DocumentsSplitOnFile, "NONE": DocumentsSplitOnNone}
	EnumValues["DocumentsStyle"] = map[string]any{"APA": DocumentsStyleApa, "MLA": DocumentsStyleMla, "CHICAGO": DocumentsStyleChicago, "HARVARD": DocumentsStyleHarvard, "IEEE": DocumentsStyleIeee, "VANCOUVER": DocumentsStyleVancouver}
	EnumValues["DocumentsSubtitlesTo"] = map[string]any{"SRT": DocumentsSubtitlesToSrt, "VTT": DocumentsSubtitlesToVtt, "ASS": DocumentsSubtitlesToAss, "SBV": DocumentsSubtitlesToSbv, "LRC": DocumentsSubtitlesToLrc, "TXT": DocumentsSubtitlesToTxt, "JSON": DocumentsSubtitlesToJson}
	EnumValues["DocumentsSyntax"] = map[string]any{"UBL": DocumentsSyntaxUbl, "CII": DocumentsSyntaxCii}
	EnumValues["DocumentsTextDiffMode"] = map[string]any{"LINE": DocumentsTextDiffModeLine, "WORD": DocumentsTextDiffModeWord, "CHAR": DocumentsTextDiffModeChar, "SENTENCE": DocumentsTextDiffModeSentence}
	EnumValues["DocumentsTextFormat"] = map[string]any{"TXT": DocumentsTextFormatTxt, "MD": DocumentsTextFormatMd, "JSON": DocumentsTextFormatJson}
	EnumValues["DocumentsTextOutput"] = map[string]any{"INLINE": DocumentsTextOutputInline, "URL": DocumentsTextOutputUrl}
	EnumValues["DocumentsTheme"] = map[string]any{"LIGHT": DocumentsThemeLight, "DARK": DocumentsThemeDark, "OCEAN": DocumentsThemeOcean, "SUNSET": DocumentsThemeSunset, "PAPER": DocumentsThemePaper}
	EnumValues["DocumentsUrlMode"] = map[string]any{"COMPONENT": DocumentsUrlModeComponent, "URI": DocumentsUrlModeUri, "FORM": DocumentsUrlModeForm}
	EnumValues["DocumentsWordCountLanguage"] = map[string]any{"EN": DocumentsWordCountLanguageEn, "DE": DocumentsWordCountLanguageDe, "ES": DocumentsWordCountLanguageEs, "FR": DocumentsWordCountLanguageFr}
	EnumValues["FilesCategory"] = map[string]any{"IMAGE": FilesCategoryImage, "PDF": FilesCategoryPdf, "RENDER": FilesCategoryRender, "OTHER": FilesCategoryOther}
	EnumValues["FilesSort"] = map[string]any{"CREATED_AT_DESC": FilesSortCreatedAtDesc, "CREATED_AT_ASC": FilesSortCreatedAtAsc, "SIZE_DESC": FilesSortSizeDesc, "SIZE_ASC": FilesSortSizeAsc}
	EnumValues["FilesStatus"] = map[string]any{"AVAILABLE": FilesStatusAvailable, "EXPIRED": FilesStatusExpired, "ALL": FilesStatusAll}
	EnumValues["Fit"] = map[string]any{"COVER": FitCover, "CONTAIN": FitContain}
	EnumValues["FlipAxis"] = map[string]any{"HORIZONTAL": FlipAxisHorizontal, "VERTICAL": FlipAxisVertical}
	EnumValues["Font"] = map[string]any{"SANS": FontSans, "SERIF": FontSerif, "MONO": FontMono}
	EnumValues["Format"] = map[string]any{"PNG": FormatPng, "JPEG": FormatJpeg, "WEBP": FormatWebp}
	EnumValues["ImageFormat"] = map[string]any{"JPEG": ImageFormatJpeg, "PNG": ImageFormatPng, "WEBP": ImageFormatWebp, "AVIF": ImageFormatAvif, "GIF": ImageFormatGif, "TIFF": ImageFormatTiff}
	EnumValues["ImageGravity"] = map[string]any{"CENTER": ImageGravityCenter, "NORTH": ImageGravityNorth, "NORTHEAST": ImageGravityNortheast, "EAST": ImageGravityEast, "SOUTHEAST": ImageGravitySoutheast, "SOUTH": ImageGravitySouth, "SOUTHWEST": ImageGravitySouthwest, "WEST": ImageGravityWest, "NORTHWEST": ImageGravityNorthwest, "ENTROPY": ImageGravityEntropy, "ATTENTION": ImageGravityAttention}
	EnumValues["ImagesAlign"] = map[string]any{"CENTER": ImagesAlignCenter, "LEFT": ImagesAlignLeft, "RIGHT": ImagesAlignRight}
	EnumValues["ImagesAnimateFormat"] = map[string]any{"GIF": ImagesAnimateFormatGif}
	EnumValues["ImagesAvatarShape"] = map[string]any{"SQUARE": ImagesAvatarShapeSquare, "ROUNDED": ImagesAvatarShapeRounded, "CIRCLE": ImagesAvatarShapeCircle}
	EnumValues["ImagesAvatarStyle"] = map[string]any{"INITIALS": ImagesAvatarStyleInitials, "IDENTICON": ImagesAvatarStyleIdenticon, "GRADIENT": ImagesAvatarStyleGradient, "PIXEL": ImagesAvatarStylePixel}
	EnumValues["ImagesBeautifyFrame"] = map[string]any{"NONE": ImagesBeautifyFrameNone, "MACOS": ImagesBeautifyFrameMacos, "WINDOWS": ImagesBeautifyFrameWindows, "BROWSER": ImagesBeautifyFrameBrowser}
	EnumValues["ImagesBlendFit"] = map[string]any{"COVER": ImagesBlendFitCover, "CONTAIN": ImagesBlendFitContain, "FILL": ImagesBlendFitFill}
	EnumValues["ImagesBlendGravity"] = map[string]any{"CENTER": ImagesBlendGravityCenter, "NORTH": ImagesBlendGravityNorth, "NORTHEAST": ImagesBlendGravityNortheast, "EAST": ImagesBlendGravityEast, "SOUTHEAST": ImagesBlendGravitySoutheast, "SOUTH": ImagesBlendGravitySouth, "SOUTHWEST": ImagesBlendGravitySouthwest, "WEST": ImagesBlendGravityWest, "NORTHWEST": ImagesBlendGravityNorthwest}
	EnumValues["ImagesBlendMode"] = map[string]any{"CLEAR": ImagesBlendModeClear, "SOURCE": ImagesBlendModeSource, "OVER": ImagesBlendModeOver, "IN": ImagesBlendModeIn, "OUT": ImagesBlendModeOut, "ATOP": ImagesBlendModeAtop, "DEST": ImagesBlendModeDest, "DEST_OVER": ImagesBlendModeDestOver, "DEST_IN": ImagesBlendModeDestIn, "DEST_OUT": ImagesBlendModeDestOut, "DEST_ATOP": ImagesBlendModeDestAtop, "XOR": ImagesBlendModeXor, "ADD": ImagesBlendModeAdd, "SATURATE": ImagesBlendModeSaturate, "MULTIPLY": ImagesBlendModeMultiply, "SCREEN": ImagesBlendModeScreen, "OVERLAY": ImagesBlendModeOverlay, "DARKEN": ImagesBlendModeDarken, "LIGHTEN": ImagesBlendModeLighten, "COLOR_DODGE": ImagesBlendModeColorDodge, "COLOR_BURN": ImagesBlendModeColorBurn, "HARD_LIGHT": ImagesBlendModeHardLight, "SOFT_LIGHT": ImagesBlendModeSoftLight, "DIFFERENCE": ImagesBlendModeDifference, "EXCLUSION": ImagesBlendModeExclusion}
	EnumValues["ImagesBlurRegionsMode"] = map[string]any{"BLUR": ImagesBlurRegionsModeBlur, "PIXELATE": ImagesBlurRegionsModePixelate, "COVER": ImagesBlurRegionsModeCover}
	EnumValues["ImagesBlurRegionsShape"] = map[string]any{"RECTANGLE": ImagesBlurRegionsShapeRectangle, "ELLIPSE": ImagesBlurRegionsShapeEllipse}
	EnumValues["ImagesBlurRegionsUnit"] = map[string]any{"PX": ImagesBlurRegionsUnitPx, "PERCENT": ImagesBlurRegionsUnitPercent}
	EnumValues["ImagesBody"] = map[string]any{"SQUARE": ImagesBodySquare, "ROUNDED": ImagesBodyRounded, "DOTS": ImagesBodyDots, "DIAMOND": ImagesBodyDiamond, "STAR": ImagesBodyStar}
	EnumValues["ImagesChannelExtract"] = map[string]any{"RED": ImagesChannelExtractRed, "GREEN": ImagesChannelExtractGreen, "BLUE": ImagesChannelExtractBlue, "ALPHA": ImagesChannelExtractAlpha}
	EnumValues["ImagesChecksItem"] = map[string]any{"COLORS": ImagesChecksItemColors, "PALETTE": ImagesChecksItemPalette, "HASH": ImagesChecksItemHash, "SIMILARITY": ImagesChecksItemSimilarity, "TRANSPARENCY": ImagesChecksItemTransparency, "QUALITY": ImagesChecksItemQuality, "EFFICIENCY": ImagesChecksItemEfficiency, "DIMENSIONS": ImagesChecksItemDimensions, "ASPECTRATIO": ImagesChecksItemAspectratio, "FORMAT": ImagesChecksItemFormat, "ANIMATION": ImagesChecksItemAnimation, "METADATASUMMARY": ImagesChecksItemMetadatasummary, "OPTIMIZATION": ImagesChecksItemOptimization, "STATS": ImagesChecksItemStats}
	EnumValues["ImagesChromaSubsampling"] = map[string]any{"V_4_4_4": ImagesChromaSubsamplingV444, "V_4_2_0": ImagesChromaSubsamplingV420}
	EnumValues["ImagesCollageLayout"] = map[string]any{"GRID": ImagesCollageLayoutGrid, "ROW": ImagesCollageLayoutRow, "COLUMN": ImagesCollageLayoutColumn, "MASONRY": ImagesCollageLayoutMasonry, "MOSAIC": ImagesCollageLayoutMosaic, "POLAROID": ImagesCollageLayoutPolaroid}
	EnumValues["ImagesColorBlindnessLayout"] = map[string]any{"SINGLE": ImagesColorBlindnessLayoutSingle, "SIDE_BY_SIDE": ImagesColorBlindnessLayoutSideBySide, "ALL": ImagesColorBlindnessLayoutAll}
	EnumValues["ImagesColorBlindnessType"] = map[string]any{"PROTANOPIA": ImagesColorBlindnessTypeProtanopia, "DEUTERANOPIA": ImagesColorBlindnessTypeDeuteranopia, "TRITANOPIA": ImagesColorBlindnessTypeTritanopia, "ACHROMATOPSIA": ImagesColorBlindnessTypeAchromatopsia}
	EnumValues["ImagesColorspace"] = map[string]any{"SRGB": ImagesColorspaceSrgb, "GRAYSCALE": ImagesColorspaceGrayscale, "CMYK": ImagesColorspaceCmyk}
	EnumValues["ImagesCompositeGradient"] = map[string]any{"LINEAR": ImagesCompositeGradientLinear, "RADIAL": ImagesCompositeGradientRadial}
	EnumValues["ImagesCompositeType"] = map[string]any{"IMAGE": ImagesCompositeTypeImage, "TEXT": ImagesCompositeTypeText, "COLOR": ImagesCompositeTypeColor, "GRADIENT": ImagesCompositeTypeGradient}
	EnumValues["ImagesCutBackground"] = map[string]any{"AUTO": ImagesCutBackgroundAuto, "NONE": ImagesCutBackgroundNone}
	EnumValues["ImagesDates"] = map[string]any{"ISO": ImagesDatesIso, "RAW": ImagesDatesRaw}
	EnumValues["ImagesDevice"] = map[string]any{"PHONE": ImagesDevicePhone, "TABLET": ImagesDeviceTablet, "LAPTOP": ImagesDeviceLaptop, "BROWSER": ImagesDeviceBrowser, "MONITOR": ImagesDeviceMonitor}
	EnumValues["ImagesDisplay"] = map[string]any{"STANDALONE": ImagesDisplayStandalone, "MINIMAL_UI": ImagesDisplayMinimalUi, "FULLSCREEN": ImagesDisplayFullscreen, "BROWSER": ImagesDisplayBrowser}
	EnumValues["ImagesEditAnimationFormat"] = map[string]any{"GIF": ImagesEditAnimationFormatGif, "WEBP": ImagesEditAnimationFormatWebp, "APNG": ImagesEditAnimationFormatApng}
	EnumValues["ImagesEmbedFormat"] = map[string]any{"JPEG": ImagesEmbedFormatJpeg, "JPG": ImagesEmbedFormatJpg, "PNG": ImagesEmbedFormatPng}
	EnumValues["ImagesErrorCorrection"] = map[string]any{"L": ImagesErrorCorrectionL, "M": ImagesErrorCorrectionM, "Q": ImagesErrorCorrectionQ, "H": ImagesErrorCorrectionH}
	EnumValues["ImagesEyeBall"] = map[string]any{"SQUARE": ImagesEyeBallSquare, "ROUNDED": ImagesEyeBallRounded, "CIRCLE": ImagesEyeBallCircle, "DIAMOND": ImagesEyeBallDiamond}
	EnumValues["ImagesEyeFrame"] = map[string]any{"SQUARE": ImagesEyeFrameSquare, "ROUNDED": ImagesEyeFrameRounded, "CIRCLE": ImagesEyeFrameCircle, "LEAF": ImagesEyeFrameLeaf}
	EnumValues["ImagesFileType"] = map[string]any{"PNG": ImagesFileTypePng, "SVG": ImagesFileTypeSvg, "PDF": ImagesFileTypePdf}
	EnumValues["ImagesFilter"] = map[string]any{"SEPIA": ImagesFilterSepia, "VINTAGE": ImagesFilterVintage, "DUOTONE": ImagesFilterDuotone, "POSTERIZE": ImagesFilterPosterize, "PIXELATE": ImagesFilterPixelate, "HALFTONE": ImagesFilterHalftone, "SKETCH": ImagesFilterSketch, "VIGNETTE": ImagesFilterVignette, "GRAIN": ImagesFilterGrain}
	EnumValues["ImagesFlip"] = map[string]any{"NONE": ImagesFlipNone, "HORIZONTAL": ImagesFlipHorizontal, "VERTICAL": ImagesFlipVertical, "BOTH": ImagesFlipBoth}
	EnumValues["ImagesFocus"] = map[string]any{"AUTO": ImagesFocusAuto, "ELLIPSE": ImagesFocusEllipse, "RECTANGLE": ImagesFocusRectangle, "BAND_HORIZONTAL": ImagesFocusBandHorizontal, "BAND_VERTICAL": ImagesFocusBandVertical}
	EnumValues["ImagesFont"] = map[string]any{"IMPACT": ImagesFontImpact, "SANS": ImagesFontSans, "SERIF": ImagesFontSerif, "MONO": ImagesFontMono, "COMIC": ImagesFontComic}
	EnumValues["ImagesHashType"] = map[string]any{"PHASH": ImagesHashTypePhash, "MD5": ImagesHashTypeMd5, "SHA1": ImagesHashTypeSha1, "SHA256": ImagesHashTypeSha256}
	EnumValues["ImagesIccProfile"] = map[string]any{"SRGB": ImagesIccProfileSrgb, "P3": ImagesIccProfileP3, "CMYK": ImagesIccProfileCmyk}
	EnumValues["ImagesInterpolator"] = map[string]any{"NEAREST": ImagesInterpolatorNearest, "BILINEAR": ImagesInterpolatorBilinear, "BICUBIC": ImagesInterpolatorBicubic, "LOCALLYBOUNDEDBICUBIC": ImagesInterpolatorLocallyboundedbicubic, "NOHALO": ImagesInterpolatorNohalo, "VERTEXSPLITQUADRATICBASISSPLINE": ImagesInterpolatorVertexsplitquadraticbasisspline}
	EnumValues["ImagesInvisibleWatermarkFormat"] = map[string]any{"PNG": ImagesInvisibleWatermarkFormatPng, "JPEG": ImagesInvisibleWatermarkFormatJpeg}
	EnumValues["ImagesKernel"] = map[string]any{"NEAREST": ImagesKernelNearest, "LINEAR": ImagesKernelLinear, "CUBIC": ImagesKernelCubic, "MITCHELL": ImagesKernelMitchell, "LANCZOS2": ImagesKernelLanczos2, "LANCZOS3": ImagesKernelLanczos3, "MKS2013": ImagesKernelMks2013, "MKS2021": ImagesKernelMks2021}
	EnumValues["ImagesLabels"] = map[string]any{"NONE": ImagesLabelsNone, "FILENAME": ImagesLabelsFilename, "INDEX": ImagesLabelsIndex}
	EnumValues["ImagesLogoShape"] = map[string]any{"SQUARE": ImagesLogoShapeSquare, "CIRCLE": ImagesLogoShapeCircle, "ROUNDED": ImagesLogoShapeRounded}
	EnumValues["ImagesMemeStyle"] = map[string]any{"OVERLAY": ImagesMemeStyleOverlay, "BAR_TOP": ImagesMemeStyleBarTop, "BAR_BOTTOM": ImagesMemeStyleBarBottom, "BAR_BOTH": ImagesMemeStyleBarBoth}
	EnumValues["ImagesMetadata"] = map[string]any{"STRIP": ImagesMetadataStrip, "KEEP": ImagesMetadataKeep, "SET": ImagesMetadataSet}
	EnumValues["ImagesMrzType"] = map[string]any{"AUTO": ImagesMrzTypeAuto, "TD1": ImagesMrzTypeTd1, "TD2": ImagesMrzTypeTd2, "TD3": ImagesMrzTypeTd3}
	EnumValues["ImagesOcrOutput"] = map[string]any{"TEXT": ImagesOcrOutputText, "PDF": ImagesOcrOutputPdf, "JSON": ImagesOcrOutputJson, "TSV": ImagesOcrOutputTsv, "HOCR": ImagesOcrOutputHocr, "ALTO": ImagesOcrOutputAlto, "CSV": ImagesOcrOutputCsv, "XLSX": ImagesOcrOutputXlsx}
	EnumValues["ImagesOp"] = map[string]any{"AUTOORIENT": ImagesOpAutoorient, "CROP": ImagesOpCrop, "RESIZE": ImagesOpResize, "ROTATE": ImagesOpRotate, "FLIP": ImagesOpFlip, "ENHANCE": ImagesOpEnhance, "BACKGROUND": ImagesOpBackground, "PADDING": ImagesOpPadding, "BORDER": ImagesOpBorder, "WATERMARK": ImagesOpWatermark, "OPTIMIZE": ImagesOpOptimize, "TRIM": ImagesOpTrim, "COLORSPACE": ImagesOpColorspace, "CONVOLVE": ImagesOpConvolve, "AFFINE": ImagesOpAffine, "CHANNELEXTRACT": ImagesOpChannelextract, "NOISE": ImagesOpNoise, "VIGNETTE": ImagesOpVignette, "PIXELATE": ImagesOpPixelate, "POSTERIZE": ImagesOpPosterize, "DUOTONE": ImagesOpDuotone, "EMBOSS": ImagesOpEmboss, "EDGEDETECT": ImagesOpEdgedetect, "TILE": ImagesOpTile, "SLICE": ImagesOpSlice, "GRID": ImagesOpGrid, "CONTACTSHEET": ImagesOpContactsheet, "SPRITESHEET": ImagesOpSpritesheet}
	EnumValues["ImagesOperation"] = map[string]any{"EMBED": ImagesOperationEmbed, "EXTRACT": ImagesOperationExtract}
	EnumValues["ImagesOrder"] = map[string]any{"READING": ImagesOrderReading, "SIZE": ImagesOrderSize}
	EnumValues["ImagesOutputFormat"] = map[string]any{"JPEG": ImagesOutputFormatJpeg, "PNG": ImagesOutputFormatPng, "WEBP": ImagesOutputFormatWebp, "GIF": ImagesOutputFormatGif, "AVIF": ImagesOutputFormatAvif, "TIFF": ImagesOutputFormatTiff, "BMP": ImagesOutputFormatBmp, "ICO": ImagesOutputFormatIco, "APNG": ImagesOutputFormatApng, "JXL": ImagesOutputFormatJxl, "JP2": ImagesOutputFormatJp2}
	EnumValues["ImagesPage"] = map[string]any{"A4": ImagesPageA4, "A3": ImagesPageA3, "A5": ImagesPageA5, "LETTER": ImagesPageLetter, "LEGAL": ImagesPageLegal, "TABLOID": ImagesPageTabloid}
	EnumValues["ImagesPageSize"] = map[string]any{"A4": ImagesPageSizeA4, "LETTER": ImagesPageSizeLetter, "AUTO": ImagesPageSizeAuto}
	EnumValues["ImagesPattern"] = map[string]any{"NONE": ImagesPatternNone, "GRID": ImagesPatternGrid, "DIAGONAL": ImagesPatternDiagonal, "CROSS": ImagesPatternCross}
	EnumValues["ImagesPdfMode"] = map[string]any{"PERIMAGE": ImagesPdfModePerimage, "COMBINED": ImagesPdfModeCombined}
	EnumValues["ImagesPictureFileType"] = map[string]any{"PNG": ImagesPictureFileTypePng, "JPEG": ImagesPictureFileTypeJpeg, "WEBP": ImagesPictureFileTypeWebp, "AVIF": ImagesPictureFileTypeAvif, "SVG": ImagesPictureFileTypeSvg}
	EnumValues["ImagesPosition"] = map[string]any{"CENTRE": ImagesPositionCentre, "TOP": ImagesPositionTop, "BOTTOM": ImagesPositionBottom, "LEFT": ImagesPositionLeft, "RIGHT": ImagesPositionRight, "TOP_LEFT": ImagesPositionTopLeft, "TOP_RIGHT": ImagesPositionTopRight, "BOTTOM_LEFT": ImagesPositionBottomLeft, "BOTTOM_RIGHT": ImagesPositionBottomRight, "ENTROPY": ImagesPositionEntropy, "ATTENTION": ImagesPositionAttention}
	EnumValues["ImagesPosterTilesFit"] = map[string]any{"COVER": ImagesPosterTilesFitCover, "STRETCH": ImagesPosterTilesFitStretch, "CONTAIN": ImagesPosterTilesFitContain}
	EnumValues["ImagesPreset"] = map[string]any{"A0": ImagesPresetA0, "A1": ImagesPresetA1, "A2": ImagesPresetA2, "A3": ImagesPresetA3, "A4": ImagesPresetA4, "A5": ImagesPresetA5, "A6": ImagesPresetA6, "A7": ImagesPresetA7, "B4": ImagesPresetB4, "B5": ImagesPresetB5, "LETTER": ImagesPresetLetter, "LEGAL": ImagesPresetLegal, "TABLOID": ImagesPresetTabloid, "PHOTO_10X15": ImagesPresetPhoto10x15, "PHOTO_13X18": ImagesPresetPhoto13x18, "PHOTO_4X6": ImagesPresetPhoto4x6, "PHOTO_5X7": ImagesPresetPhoto5x7, "PHOTO_8X10": ImagesPresetPhoto8x10, "PASSPORT": ImagesPresetPassport, "ID_CARD": ImagesPresetIdCard, "BUSINESS_CARD": ImagesPresetBusinessCard, "POSTCARD": ImagesPresetPostcard, "SQUARE_10": ImagesPresetSquare10}
	EnumValues["ImagesProfilePictureShape"] = map[string]any{"CIRCLE": ImagesProfilePictureShapeCircle, "ROUNDED": ImagesProfilePictureShapeRounded, "SQUIRCLE": ImagesProfilePictureShapeSquircle, "SQUARE": ImagesProfilePictureShapeSquare, "HEXAGON": ImagesProfilePictureShapeHexagon}
	EnumValues["ImagesQrStyledFileType"] = map[string]any{"PNG": ImagesQrStyledFileTypePng, "JPEG": ImagesQrStyledFileTypeJpeg, "WEBP": ImagesQrStyledFileTypeWebp, "SVG": ImagesQrStyledFileTypeSvg}
	EnumValues["ImagesQrStyledFrame"] = map[string]any{"NONE": ImagesQrStyledFrameNone, "BOX": ImagesQrStyledFrameBox, "BANNER": ImagesQrStyledFrameBanner}
	EnumValues["ImagesQrStyledGradient"] = map[string]any{"NONE": ImagesQrStyledGradientNone, "LINEAR": ImagesQrStyledGradientLinear, "RADIAL": ImagesQrStyledGradientRadial}
	EnumValues["ImagesRedactTextMode"] = map[string]any{"BOX": ImagesRedactTextModeBox, "BLUR": ImagesRedactTextModeBlur, "PIXELATE": ImagesRedactTextModePixelate}
	EnumValues["ImagesRemoveBackgroundMode"] = map[string]any{"EDGES": ImagesRemoveBackgroundModeEdges, "ALL": ImagesRemoveBackgroundModeAll}
	EnumValues["ImagesResample"] = map[string]any{"LANCZOS3": ImagesResampleLanczos3, "LANCZOS2": ImagesResampleLanczos2, "CUBIC": ImagesResampleCubic, "MITCHELL": ImagesResampleMitchell, "NEAREST": ImagesResampleNearest}
	EnumValues["ImagesResizeKernel"] = map[string]any{"NEAREST": ImagesResizeKernelNearest, "LINEAR": ImagesResizeKernelLinear, "CUBIC": ImagesResizeKernelCubic, "MITCHELL": ImagesResizeKernelMitchell, "LANCZOS2": ImagesResizeKernelLanczos2, "LANCZOS3": ImagesResizeKernelLanczos3, "MKS2013": ImagesResizeKernelMks2013, "MKS2021": ImagesResizeKernelMks2021}
	EnumValues["ImagesResizePhysicalFit"] = map[string]any{"COVER": ImagesResizePhysicalFitCover, "CONTAIN": ImagesResizePhysicalFitContain, "FILL": ImagesResizePhysicalFitFill, "INSIDE": ImagesResizePhysicalFitInside, "OUTSIDE": ImagesResizePhysicalFitOutside}
	EnumValues["ImagesResizePhysicalUnit"] = map[string]any{"MM": ImagesResizePhysicalUnitMm, "CM": ImagesResizePhysicalUnitCm, "IN": ImagesResizePhysicalUnitIn, "PT": ImagesResizePhysicalUnitPt, "PX": ImagesResizePhysicalUnitPx}
	EnumValues["ImagesResizeTo"] = map[string]any{"A": ImagesResizeToA, "B": ImagesResizeToB, "NONE": ImagesResizeToNone}
	EnumValues["ImagesRotate"] = map[string]any{"N": ImagesRotateN, "R": ImagesRotateR, "L": ImagesRotateL, "I": ImagesRotateI}
	EnumValues["ImagesScanCleanupMode"] = map[string]any{"COLOR": ImagesScanCleanupModeColor, "GRAY": ImagesScanCleanupModeGray, "BW": ImagesScanCleanupModeBw}
	EnumValues["ImagesSheet"] = map[string]any{"NONE": ImagesSheetNone, "V_4X6": ImagesSheetV4x6, "V_5X7": ImagesSheetV5x7, "A4": ImagesSheetA4, "LETTER": ImagesSheetLetter, "A6": ImagesSheetA6}
	EnumValues["ImagesSignatureMode"] = map[string]any{"SOFT": ImagesSignatureModeSoft, "HARD": ImagesSignatureModeHard}
	EnumValues["ImagesSimilarityMode"] = map[string]any{"PAIRS": ImagesSimilarityModePairs, "TOFIRST": ImagesSimilarityModeTofirst}
	EnumValues["ImagesSocialPackFit"] = map[string]any{"COVER": ImagesSocialPackFitCover, "CONTAIN": ImagesSocialPackFitContain, "FILL": ImagesSocialPackFitFill}
	EnumValues["ImagesStampShape"] = map[string]any{"ROUND": ImagesStampShapeRound, "OVAL": ImagesStampShapeOval, "RECTANGLE": ImagesStampShapeRectangle, "ROUNDED_RECTANGLE": ImagesStampShapeRoundedRectangle}
	EnumValues["ImagesSvgEditOutput"] = map[string]any{"SVG": ImagesSvgEditOutputSvg, "PNG": ImagesSvgEditOutputPng}
	EnumValues["ImagesSymbology"] = map[string]any{"CODE128": ImagesSymbologyCode128, "CODE39": ImagesSymbologyCode39, "EAN13": ImagesSymbologyEan13, "EAN8": ImagesSymbologyEan8, "UPCA": ImagesSymbologyUpca, "ITF": ImagesSymbologyItf, "CODABAR": ImagesSymbologyCodabar, "DATAMATRIX": ImagesSymbologyDatamatrix, "PDF417": ImagesSymbologyPdf417, "AZTEC": ImagesSymbologyAztec, "QRCODE": ImagesSymbologyQrcode}
	EnumValues["ImagesTransformBlendMode"] = map[string]any{"OVER": ImagesTransformBlendModeOver, "MULTIPLY": ImagesTransformBlendModeMultiply, "SCREEN": ImagesTransformBlendModeScreen, "OVERLAY": ImagesTransformBlendModeOverlay, "DARKEN": ImagesTransformBlendModeDarken, "LIGHTEN": ImagesTransformBlendModeLighten, "COLOR_DODGE": ImagesTransformBlendModeColorDodge, "COLOR_BURN": ImagesTransformBlendModeColorBurn, "HARD_LIGHT": ImagesTransformBlendModeHardLight, "SOFT_LIGHT": ImagesTransformBlendModeSoftLight, "DIFFERENCE": ImagesTransformBlendModeDifference, "EXCLUSION": ImagesTransformBlendModeExclusion, "ADD": ImagesTransformBlendModeAdd, "SATURATE": ImagesTransformBlendModeSaturate}
	EnumValues["ImagesVectorizeFileType"] = map[string]any{"SVG": ImagesVectorizeFileTypeSvg, "PDF": ImagesVectorizeFileTypePdf}
	EnumValues["MetaDirection"] = map[string]any{"INPUT": MetaDirectionInput, "OUTPUT": MetaDirectionOutput}
	EnumValues["MetaFamily"] = map[string]any{"IMAGE": MetaFamilyImage, "DOCUMENT": MetaFamilyDocument, "DATA": MetaFamilyData}
	EnumValues["MetaStatus"] = map[string]any{"SUPPORTED": MetaStatusSupported, "PLANNED": MetaStatusPlanned, "ALL": MetaStatusAll}
	EnumValues["Mode"] = map[string]any{"READ": ModeRead, "MERGE": ModeMerge, "REPLACE": ModeReplace, "STRIP": ModeStrip, "KEEP": ModeKeep}
	EnumValues["Orientation"] = map[string]any{"AUTO": OrientationAuto, "PORTRAIT": OrientationPortrait, "LANDSCAPE": OrientationLandscape}
	EnumValues["Orientation2"] = map[string]any{"PORTRAIT": Orientation2Portrait, "LANDSCAPE": Orientation2Landscape}
	EnumValues["Output"] = map[string]any{"PDF": OutputPdf, "ZIP": OutputZip}
	EnumValues["OutputBundle"] = map[string]any{"ZIP": OutputBundleZip}
	EnumValues["Paper"] = map[string]any{"A4": PaperA4, "LETTER": PaperLetter}
	EnumValues["PdfsAction"] = map[string]any{"DELETE": PdfsActionDelete, "KEEP": PdfsActionKeep}
	EnumValues["PdfsAlignment"] = map[string]any{"LEFT": PdfsAlignmentLeft, "CENTER": PdfsAlignmentCenter, "RIGHT": PdfsAlignmentRight}
	EnumValues["PdfsAnchorOccurrence"] = map[string]any{"FIRST": PdfsAnchorOccurrenceFirst, "LAST": PdfsAnchorOccurrenceLast, "ALL": PdfsAnchorOccurrenceAll}
	EnumValues["PdfsAnchorPosition"] = map[string]any{"RIGHT": PdfsAnchorPositionRight, "LEFT": PdfsAnchorPositionLeft, "BELOW": PdfsAnchorPositionBelow, "ABOVE": PdfsAnchorPositionAbove, "OVER": PdfsAnchorPositionOver}
	EnumValues["PdfsAnnotationsOperation"] = map[string]any{"LIST": PdfsAnnotationsOperationList, "REMOVE": PdfsAnnotationsOperationRemove, "FLATTEN": PdfsAnnotationsOperationFlatten}
	EnumValues["PdfsAttachmentsOperation"] = map[string]any{"LIST": PdfsAttachmentsOperationList, "ADD": PdfsAttachmentsOperationAdd, "EXTRACT": PdfsAttachmentsOperationExtract, "REMOVE": PdfsAttachmentsOperationRemove}
	EnumValues["PdfsAutoRotateMode"] = map[string]any{"OSD": PdfsAutoRotateModeOsd, "PORTRAIT": PdfsAutoRotateModePortrait, "LANDSCAPE": PdfsAutoRotateModeLandscape}
	EnumValues["PdfsBatesPosition"] = map[string]any{"BOTTOM_RIGHT": PdfsBatesPositionBottomRight, "BOTTOM_LEFT": PdfsBatesPositionBottomLeft, "BOTTOM_CENTER": PdfsBatesPositionBottomCenter, "TOP_RIGHT": PdfsBatesPositionTopRight, "TOP_LEFT": PdfsBatesPositionTopLeft, "TOP_CENTER": PdfsBatesPositionTopCenter}
	EnumValues["PdfsBinding"] = map[string]any{"LEFT": PdfsBindingLeft, "RIGHT": PdfsBindingRight}
	EnumValues["PdfsBookmarksOperation"] = map[string]any{"LIST": PdfsBookmarksOperationList, "SET": PdfsBookmarksOperationSet, "CLEAR": PdfsBookmarksOperationClear, "TOC": PdfsBookmarksOperationToc, "LABELS": PdfsBookmarksOperationLabels}
	EnumValues["PdfsChecksItem"] = map[string]any{"STRUCTURE": PdfsChecksItemStructure, "FONTS": PdfsChecksItemFonts, "SIGNATURES": PdfsChecksItemSignatures, "SECURITY": PdfsChecksItemSecurity, "PDFA": PdfsChecksItemPdfa, "PDFUA": PdfsChecksItemPdfua, "ACCESSIBILITY": PdfsChecksItemAccessibility, "PROPERTIES": PdfsChecksItemProperties}
	EnumValues["PdfsColor"] = map[string]any{"REGISTRATION": PdfsColorRegistration, "BLACK": PdfsColorBlack}
	EnumValues["PdfsCompareMode"] = map[string]any{"TEXT": PdfsCompareModeText, "VISUAL": PdfsCompareModeVisual, "PAGES": PdfsCompareModePages}
	EnumValues["PdfsCompatibility"] = map[string]any{"V_1_4": PdfsCompatibilityV14, "V_1_5": PdfsCompatibilityV15, "V_1_6": PdfsCompatibilityV16, "V_1_7": PdfsCompatibilityV17}
	EnumValues["PdfsDarkModeMode"] = map[string]any{"INVERT": PdfsDarkModeModeInvert, "NIGHT": PdfsDarkModeModeNight, "SEPIA": PdfsDarkModeModeSepia}
	EnumValues["PdfsDirection"] = map[string]any{"CLOCKWISE": PdfsDirectionClockwise, "COUNTERCLOCKWISE": PdfsDirectionCounterclockwise}
	EnumValues["PdfsEngine"] = map[string]any{"SHARP": PdfsEngineSharp, "QPDF": PdfsEngineQpdf, "GS": PdfsEngineGs}
	EnumValues["PdfsExtractOutput"] = map[string]any{"SINGLE": PdfsExtractOutputSingle, "PERPAGE": PdfsExtractOutputPerpage, "PERRANGE": PdfsExtractOutputPerrange}
	EnumValues["PdfsFit"] = map[string]any{"CONTAIN": PdfsFitContain, "COVER": PdfsFitCover, "STRETCH": PdfsFitStretch, "NONE": PdfsFitNone}
	EnumValues["PdfsFlattenAnnotations"] = map[string]any{"ALL": PdfsFlattenAnnotationsAll, "PRINT": PdfsFlattenAnnotationsPrint, "SCREEN": PdfsFlattenAnnotationsScreen}
	EnumValues["PdfsFont"] = map[string]any{"HELVETICA": PdfsFontHelvetica, "HELVETICA_BOLD": PdfsFontHelveticaBold, "TIMES": PdfsFontTimes, "COURIER": PdfsFontCourier}
	EnumValues["PdfsFormsBulkOutput"] = map[string]any{"ZIP": PdfsFormsBulkOutputZip, "MERGED": PdfsFormsBulkOutputMerged}
	EnumValues["PdfsFormsFormat"] = map[string]any{"JSON": PdfsFormsFormatJson, "FDF": PdfsFormsFormatFdf, "XFDF": PdfsFormsFormatXfdf}
	EnumValues["PdfsFormsOperation"] = map[string]any{"FLATTEN": PdfsFormsOperationFlatten, "FILL": PdfsFormsOperationFill, "FILLANDFLATTEN": PdfsFormsOperationFillandflatten, "LISTFIELDS": PdfsFormsOperationListfields, "CREATEFIELD": PdfsFormsOperationCreatefield, "EDITFIELD": PdfsFormsOperationEditfield, "EXPORTDATA": PdfsFormsOperationExportdata, "IMPORTDATA": PdfsFormsOperationImportdata}
	EnumValues["PdfsImageColorSpace"] = map[string]any{"SRGB": PdfsImageColorSpaceSrgb, "GRAYSCALE": PdfsImageColorSpaceGrayscale}
	EnumValues["PdfsInspectPdfaFlavour"] = map[string]any{"AUTO": PdfsInspectPdfaFlavourAuto, "V_1A": PdfsInspectPdfaFlavourV1a, "V_1B": PdfsInspectPdfaFlavourV1b, "V_2A": PdfsInspectPdfaFlavourV2a, "V_2B": PdfsInspectPdfaFlavourV2b, "V_2U": PdfsInspectPdfaFlavourV2u, "V_3A": PdfsInspectPdfaFlavourV3a, "V_3B": PdfsInspectPdfaFlavourV3b, "V_3U": PdfsInspectPdfaFlavourV3u}
	EnumValues["PdfsKeep"] = map[string]any{"FIRST": PdfsKeepFirst, "LAST": PdfsKeepLast}
	EnumValues["PdfsKeyLength"] = map[string]any{"V_40": PdfsKeyLengthV40, "V_128": PdfsKeyLengthV128, "V_256": PdfsKeyLengthV256}
	EnumValues["PdfsKind"] = map[string]any{"ALL": PdfsKindAll, "EXTERNAL": PdfsKindExternal, "INTERNAL": PdfsKindInternal, "EMAIL": PdfsKindEmail}
	EnumValues["PdfsLayersOperation"] = map[string]any{"LIST": PdfsLayersOperationList, "SET": PdfsLayersOperationSet}
	EnumValues["PdfsLayoutOperation"] = map[string]any{"CROP": PdfsLayoutOperationCrop, "RESIZE": PdfsLayoutOperationResize, "BOOKLET": PdfsLayoutOperationBooklet}
	EnumValues["PdfsLeftover"] = map[string]any{"KEEP": PdfsLeftoverKeep, "DROP": PdfsLeftoverDrop, "ERROR": PdfsLeftoverError}
	EnumValues["PdfsLevel"] = map[string]any{"ALL": PdfsLevelAll, "PRINT": PdfsLevelPrint, "SCREEN": PdfsLevelScreen}
	EnumValues["PdfsLinksOperation"] = map[string]any{"LIST": PdfsLinksOperationList, "CHECK": PdfsLinksOperationCheck, "REMOVE": PdfsLinksOperationRemove, "AUTO_LINK": PdfsLinksOperationAutoLink}
	EnumValues["PdfsMatch"] = map[string]any{"ANY": PdfsMatchAny, "ALL": PdfsMatchAll}
	EnumValues["PdfsMergeMode"] = map[string]any{"CONCATENATE": PdfsMergeModeConcatenate, "COLLATE": PdfsMergeModeCollate}
	EnumValues["PdfsModify"] = map[string]any{"ALL": PdfsModifyAll, "ANNOTATE": PdfsModifyAnnotate, "FORM": PdfsModifyForm, "ASSEMBLY": PdfsModifyAssembly, "NONE": PdfsModifyNone}
	EnumValues["PdfsNumbering"] = map[string]any{"ARABIC": PdfsNumberingArabic, "ROMAN": PdfsNumberingRoman, "ROMAN_2": PdfsNumberingRoman2, "ALPHA": PdfsNumberingAlpha, "ALPHA_2": PdfsNumberingAlpha2}
	EnumValues["PdfsOcrMode"] = map[string]any{"AUTO": PdfsOcrModeAuto, "TABLE": PdfsOcrModeTable}
	EnumValues["PdfsOcrOutput"] = map[string]any{"TEXT": PdfsOcrOutputText, "PDF": PdfsOcrOutputPdf, "PDFA": PdfsOcrOutputPdfa, "DOCX": PdfsOcrOutputDocx, "JSON": PdfsOcrOutputJson, "TSV": PdfsOcrOutputTsv, "HOCR": PdfsOcrOutputHocr, "ALTO": PdfsOcrOutputAlto}
	EnumValues["PdfsOp"] = map[string]any{"ROTATE": PdfsOpRotate, "DELETEPAGES": PdfsOpDeletepages, "REORDER": PdfsOpReorder, "SETPAGESIZE": PdfsOpSetpagesize, "SETCROPBOX": PdfsOpSetcropbox, "INSERTBLANKPAGE": PdfsOpInsertblankpage, "INSERTIMAGE": PdfsOpInsertimage, "DRAWSHAPE": PdfsOpDrawshape, "ADDLINK": PdfsOpAddlink, "ADDBOOKMARK": PdfsOpAddbookmark, "ANNOTATE": PdfsOpAnnotate, "SETVIEWERPREFERENCES": PdfsOpSetviewerpreferences, "NUP": PdfsOpNup, "SPLITPAGE": PdfsOpSplitpage}
	EnumValues["PdfsOptimizeProfile"] = map[string]any{"SCREEN": PdfsOptimizeProfileScreen, "EBOOK": PdfsOptimizeProfileEbook, "PRINTER": PdfsOptimizeProfilePrinter, "PREPRESS": PdfsOptimizeProfilePrepress}
	EnumValues["PdfsOrientation"] = map[string]any{"AUTO": PdfsOrientationAuto, "PORTRAIT": PdfsOrientationPortrait, "LANDSCAPE": PdfsOrientationLandscape, "KEEP": PdfsOrientationKeep}
	EnumValues["PdfsPatternsItem"] = map[string]any{"EMAIL": PdfsPatternsItemEmail, "SSN": PdfsPatternsItemSsn, "CREDITCARD": PdfsPatternsItemCreditcard}
	EnumValues["PdfsPlaceSignaturePosition"] = map[string]any{"BOTTOM_RIGHT": PdfsPlaceSignaturePositionBottomRight, "BOTTOM_LEFT": PdfsPlaceSignaturePositionBottomLeft, "BOTTOM_CENTER": PdfsPlaceSignaturePositionBottomCenter, "TOP_RIGHT": PdfsPlaceSignaturePositionTopRight, "TOP_LEFT": PdfsPlaceSignaturePositionTopLeft, "TOP_CENTER": PdfsPlaceSignaturePositionTopCenter, "CENTER": PdfsPlaceSignaturePositionCenter}
	EnumValues["PdfsPreflightProfile"] = map[string]any{"WEB": PdfsPreflightProfileWeb, "PRINT": PdfsPreflightProfilePrint, "PREPRESS": PdfsPreflightProfilePrepress}
	EnumValues["PdfsPrint"] = map[string]any{"FULL": PdfsPrintFull, "LOW": PdfsPrintLow, "NONE": PdfsPrintNone}
	EnumValues["PdfsQuality"] = map[string]any{"KEEP": PdfsQualityKeep, "SCREEN": PdfsQualityScreen, "EBOOK": PdfsQualityEbook, "PRINTER": PdfsQualityPrinter, "PREPRESS": PdfsQualityPrepress}
	EnumValues["PdfsRemoveItem"] = map[string]any{"JAVASCRIPT": PdfsRemoveItemJavascript, "ACTIONS": PdfsRemoveItemActions, "ATTACHMENTS": PdfsRemoveItemAttachments, "EMBEDDED_MEDIA": PdfsRemoveItemEmbeddedMedia, "LINKS": PdfsRemoveItemLinks, "METADATA": PdfsRemoveItemMetadata}
	EnumValues["PdfsSecurityOperation"] = map[string]any{"ENCRYPT": PdfsSecurityOperationEncrypt, "DECRYPT": PdfsSecurityOperationDecrypt}
	EnumValues["PdfsSplitByCodeMode"] = map[string]any{"SEPARATOR": PdfsSplitByCodeModeSeparator, "VALUE": PdfsSplitByCodeModeValue}
	EnumValues["PdfsSplitMode"] = map[string]any{"EVERY": PdfsSplitModeEvery, "BOOKMARKS": PdfsSplitModeBookmarks, "BLANK": PdfsSplitModeBlank, "SIZE": PdfsSplitModeSize}
	EnumValues["PdfsStandardsItem"] = map[string]any{"PDFA": PdfsStandardsItemPdfa, "PDFUA": PdfsStandardsItemPdfua, "ACCESSIBILITY": PdfsStandardsItemAccessibility}
	EnumValues["PdfsStartWith"] = map[string]any{"FIRST": PdfsStartWithFirst, "SECOND": PdfsStartWithSecond}
	EnumValues["PdfsTablesFormat"] = map[string]any{"JSON": PdfsTablesFormatJson, "CSV": PdfsTablesFormatCsv, "XLSX": PdfsTablesFormatXlsx}
	EnumValues["PdfsTextFormat"] = map[string]any{"TEXT": PdfsTextFormatText, "MARKDOWN": PdfsTextFormatMarkdown, "HTML": PdfsTextFormatHtml}
	EnumValues["PdfsToImagesFormat"] = map[string]any{"JPEG": PdfsToImagesFormatJpeg, "JPG": PdfsToImagesFormatJpg, "PNG": PdfsToImagesFormatPng, "WEBP": PdfsToImagesFormatWebp}
	EnumValues["PdfsType"] = map[string]any{"TEXT": PdfsTypeText, "CHECKBOX": PdfsTypeCheckbox, "RADIO": PdfsTypeRadio, "DROPDOWN": PdfsTypeDropdown, "OPTIONLIST": PdfsTypeOptionlist}
	EnumValues["PdfsUnit"] = map[string]any{"PT": PdfsUnitPt, "PERCENT": PdfsUnitPercent}
	EnumValues["PdfsUnmatched"] = map[string]any{"PREVIOUS": PdfsUnmatchedPrevious, "OWN": PdfsUnmatchedOwn}
	EnumValues["PdfsValidatePdfaFlavour"] = map[string]any{"AUTO": PdfsValidatePdfaFlavourAuto, "V_1A": PdfsValidatePdfaFlavourV1a, "V_1B": PdfsValidatePdfaFlavourV1b, "V_2A": PdfsValidatePdfaFlavourV2a, "V_2B": PdfsValidatePdfaFlavourV2b, "V_2U": PdfsValidatePdfaFlavourV2u, "V_3A": PdfsValidatePdfaFlavourV3a, "V_3B": PdfsValidatePdfaFlavourV3b, "V_3U": PdfsValidatePdfaFlavourV3u}
	EnumValues["PdfsWatermarkMode"] = map[string]any{"STAMP": PdfsWatermarkModeStamp, "OVERLAY": PdfsWatermarkModeOverlay, "UNDERLAY": PdfsWatermarkModeUnderlay}
	EnumValues["PictureOutput"] = map[string]any{"PNG": PictureOutputPng, "JPEG": PictureOutputJpeg, "WEBP": PictureOutputWebp, "AVIF": PictureOutputAvif}
	EnumValues["RasterFormat"] = map[string]any{"PNG": RasterFormatPng, "JPEG": RasterFormatJpeg, "WEBP": RasterFormatWebp}
	EnumValues["RenderAxis"] = map[string]any{"AUTO": RenderAxisAuto, "DAY": RenderAxisDay, "WEEK": RenderAxisWeek, "MONTH": RenderAxisMonth, "QUARTER": RenderAxisQuarter, "YEAR": RenderAxisYear}
	EnumValues["RenderBarcodeType"] = map[string]any{"CODE128": RenderBarcodeTypeCode128, "CODE39": RenderBarcodeTypeCode39, "EAN13": RenderBarcodeTypeEan13, "EAN8": RenderBarcodeTypeEan8, "UPCA": RenderBarcodeTypeUpca, "ITF14": RenderBarcodeTypeItf14, "DATAMATRIX": RenderBarcodeTypeDatamatrix, "PDF417": RenderBarcodeTypePdf417}
	EnumValues["RenderBorders"] = map[string]any{"ROWS": RenderBordersRows, "ALL": RenderBordersAll, "NONE": RenderBordersNone}
	EnumValues["RenderBulletStyle"] = map[string]any{"DISC": RenderBulletStyleDisc, "DASH": RenderBulletStyleDash, "ARROW": RenderBulletStyleArrow, "NONE": RenderBulletStyleNone}
	EnumValues["RenderBundle"] = map[string]any{"NONE": RenderBundleNone, "ZIP": RenderBundleZip}
	EnumValues["RenderCalendarOrientation"] = map[string]any{"LANDSCAPE": RenderCalendarOrientationLandscape, "PORTRAIT": RenderCalendarOrientationPortrait}
	EnumValues["RenderCalendarView"] = map[string]any{"MONTH": RenderCalendarViewMonth, "YEAR": RenderCalendarViewYear, "WEEK": RenderCalendarViewWeek}
	EnumValues["RenderCase"] = map[string]any{"LOWER": RenderCaseLower, "KEEP": RenderCaseKeep, "TITLE": RenderCaseTitle}
	EnumValues["RenderCodePosition"] = map[string]any{"RIGHT": RenderCodePositionRight, "LEFT": RenderCodePositionLeft, "BOTTOM": RenderCodePositionBottom, "TOP": RenderCodePositionTop}
	EnumValues["RenderCodeTheme"] = map[string]any{"GITHUB_DARK": RenderCodeThemeGithubDark, "GITHUB": RenderCodeThemeGithub, "ONE_DARK": RenderCodeThemeOneDark, "ONE_LIGHT": RenderCodeThemeOneLight, "MONOKAI": RenderCodeThemeMonokai, "NORD": RenderCodeThemeNord, "DRACULA": RenderCodeThemeDracula, "NIGHT_OWL": RenderCodeThemeNightOwl, "TOKYO_NIGHT": RenderCodeThemeTokyoNight, "SOLARIZED_DARK": RenderCodeThemeSolarizedDark, "SOLARIZED_LIGHT": RenderCodeThemeSolarizedLight, "VS_DARK": RenderCodeThemeVsDark, "VS": RenderCodeThemeVs}
	EnumValues["RenderColorBy"] = map[string]any{"SINGLE": RenderColorBySingle, "GROUP": RenderColorByGroup, "VALUE": RenderColorByValue}
	EnumValues["RenderColorScheme"] = map[string]any{"LIGHT": RenderColorSchemeLight, "DARK": RenderColorSchemeDark, "NO_PREFERENCE": RenderColorSchemeNoPreference}
	EnumValues["RenderDateFormat"] = map[string]any{"SHORT": RenderDateFormatShort, "LONG": RenderDateFormatLong, "YEAR": RenderDateFormatYear, "NUMERIC": RenderDateFormatNumeric}
	EnumValues["RenderDesign"] = map[string]any{"CERTIFICATE": RenderDesignCertificate, "BUSINESS_CARD": RenderDesignBusinessCard, "FLYER": RenderDesignFlyer}
	EnumValues["RenderDesignsOrientation"] = map[string]any{"AUTO": RenderDesignsOrientationAuto, "LANDSCAPE": RenderDesignsOrientationLandscape, "PORTRAIT": RenderDesignsOrientationPortrait}
	EnumValues["RenderDesignsTemplate"] = map[string]any{"CLASSIC": RenderDesignsTemplateClassic, "MODERN": RenderDesignsTemplateModern, "BOLD": RenderDesignsTemplateBold}
	EnumValues["RenderDevice"] = map[string]any{"IPHONE_SE": RenderDeviceIphoneSe, "IPHONE_14": RenderDeviceIphone14, "IPHONE_14_PRO_MAX": RenderDeviceIphone14ProMax, "PIXEL_7": RenderDevicePixel7, "GALAXY_S20": RenderDeviceGalaxyS20, "IPAD": RenderDeviceIpad, "IPAD_PRO": RenderDeviceIpadPro, "ANDROID_TABLET": RenderDeviceAndroidTablet, "LAPTOP": RenderDeviceLaptop, "DESKTOP": RenderDeviceDesktop, "DESKTOP_4K": RenderDeviceDesktop4k}
	EnumValues["RenderDiagramTheme"] = map[string]any{"DEFAULT": RenderDiagramThemeDefault, "NEUTRAL": RenderDiagramThemeNeutral, "DARK": RenderDiagramThemeDark, "FOREST": RenderDiagramThemeForest, "BASE": RenderDiagramThemeBase}
	EnumValues["RenderDisplay"] = map[string]any{"BLOCK": RenderDisplayBlock, "INLINE": RenderDisplayInline}
	EnumValues["RenderEngine"] = map[string]any{"DOT": RenderEngineDot, "NEATO": RenderEngineNeato, "FDP": RenderEngineFdp, "CIRCO": RenderEngineCirco, "TWOPI": RenderEngineTwopi, "OSAGE": RenderEngineOsage}
	EnumValues["RenderFit"] = map[string]any{"STRICT": RenderFitStrict, "COVER": RenderFitCover, "CONTAIN": RenderFitContain, "STRETCH": RenderFitStretch}
	EnumValues["RenderFont"] = map[string]any{"SANS": RenderFontSans, "SERIF": RenderFontSerif, "MONO": RenderFontMono, "ROUNDED": RenderFontRounded, "HAND": RenderFontHand}
	EnumValues["RenderHandwritingPaper"] = map[string]any{"LINED": RenderHandwritingPaperLined, "SQUARED": RenderHandwritingPaperSquared, "DOTTED": RenderHandwritingPaperDotted, "BLANK": RenderHandwritingPaperBlank, "LEGAL": RenderHandwritingPaperLegal}
	EnumValues["RenderHtmlToImageFormat"] = map[string]any{"PNG": RenderHtmlToImageFormatPng, "JPEG": RenderHtmlToImageFormatJpeg, "WEBP": RenderHtmlToImageFormatWebp, "AVIF": RenderHtmlToImageFormatAvif}
	EnumValues["RenderHtmlToPdfFormat"] = map[string]any{"A0": RenderHtmlToPdfFormatA0, "A1": RenderHtmlToPdfFormatA1, "A2": RenderHtmlToPdfFormatA2, "A3": RenderHtmlToPdfFormatA3, "A4": RenderHtmlToPdfFormatA4, "A5": RenderHtmlToPdfFormatA5, "A6": RenderHtmlToPdfFormatA6, "LETTER": RenderHtmlToPdfFormatLetter, "LEGAL": RenderHtmlToPdfFormatLegal, "TABLOID": RenderHtmlToPdfFormatTabloid, "LEDGER": RenderHtmlToPdfFormatLedger}
	EnumValues["RenderImagePosition"] = map[string]any{"TOP": RenderImagePositionTop, "LEFT": RenderImagePositionLeft, "RIGHT": RenderImagePositionRight, "BACKGROUND": RenderImagePositionBackground}
	EnumValues["RenderLabelsPaper"] = map[string]any{"A4": RenderLabelsPaperA4, "LETTER": RenderLabelsPaperLetter, "LEGAL": RenderLabelsPaperLegal, "A5": RenderLabelsPaperA5}
	EnumValues["RenderLanguage"] = map[string]any{"EN": RenderLanguageEn, "DE": RenderLanguageDe, "ES": RenderLanguageEs, "FR": RenderLanguageFr, "PT": RenderLanguagePt, "IT": RenderLanguageIt, "NONE": RenderLanguageNone}
	EnumValues["RenderLayout"] = map[string]any{"AVERY_5160": RenderLayoutAvery5160, "AVERY_5161": RenderLayoutAvery5161, "AVERY_5163": RenderLayoutAvery5163, "AVERY_5167": RenderLayoutAvery5167, "AVERY_5262": RenderLayoutAvery5262, "AVERY_5160_NAME": RenderLayoutAvery5160Name, "AVERY_L7160": RenderLayoutAveryL7160, "AVERY_L7161": RenderLayoutAveryL7161, "AVERY_L7163": RenderLayoutAveryL7163, "AVERY_L7651": RenderLayoutAveryL7651, "AVERY_L7165": RenderLayoutAveryL7165, "A4_2X7": RenderLayoutA42x7, "A4_3X8": RenderLayoutA43x8, "A4_4X10": RenderLayoutA44x10, "CUSTOM": RenderLayoutCustom}
	EnumValues["RenderMapProjection"] = map[string]any{"EQUIRECTANGULAR": RenderMapProjectionEquirectangular, "MERCATOR": RenderMapProjectionMercator, "EQUAL_EARTH": RenderMapProjectionEqualEarth}
	EnumValues["RenderMapView"] = map[string]any{"WORLD": RenderMapViewWorld, "FIT": RenderMapViewFit}
	EnumValues["RenderMediaType"] = map[string]any{"SCREEN": RenderMediaTypeScreen, "PRINT": RenderMediaTypePrint}
	EnumValues["RenderMode"] = map[string]any{"OVERLAY": RenderModeOverlay, "SIDE_BY_SIDE": RenderModeSideBySide, "MASK": RenderModeMask, "BLEND": RenderModeBlend}
	EnumValues["RenderModel3dProjection"] = map[string]any{"ORTHOGRAPHIC": RenderModel3dProjectionOrthographic, "PERSPECTIVE": RenderModel3dProjectionPerspective}
	EnumValues["RenderModel3dView"] = map[string]any{"ISOMETRIC": RenderModel3dViewIsometric, "FRONT": RenderModel3dViewFront, "BACK": RenderModel3dViewBack, "LEFT": RenderModel3dViewLeft, "RIGHT": RenderModel3dViewRight, "TOP": RenderModel3dViewTop, "BOTTOM": RenderModel3dViewBottom, "PERSPECTIVE": RenderModel3dViewPerspective}
	EnumValues["RenderOutput"] = map[string]any{"SVG": RenderOutputSvg, "PNG": RenderOutputPng, "JPEG": RenderOutputJpeg, "WEBP": RenderOutputWebp, "AVIF": RenderOutputAvif, "PDF": RenderOutputPdf}
	EnumValues["RenderOutput2"] = map[string]any{"PDF": RenderOutput2Pdf, "PNG": RenderOutput2Png}
	EnumValues["RenderOutput3"] = map[string]any{"PNG": RenderOutput3Png, "PDF": RenderOutput3Pdf, "SVG": RenderOutput3Svg}
	EnumValues["RenderOutput4"] = map[string]any{"PNG": RenderOutput4Png, "PDF": RenderOutput4Pdf}
	EnumValues["RenderPalette"] = map[string]any{"DEFAULT": RenderPaletteDefault, "PASTEL": RenderPalettePastel, "VIVID": RenderPaletteVivid, "MONO": RenderPaletteMono, "OCEAN": RenderPaletteOcean, "SUNSET": RenderPaletteSunset}
	EnumValues["RenderPaper"] = map[string]any{"A4": RenderPaperA4, "LETTER": RenderPaperLetter, "A3": RenderPaperA3}
	EnumValues["RenderPdfa"] = map[string]any{"V_1B": RenderPdfaV1b, "V_2B": RenderPdfaV2b, "V_3B": RenderPdfaV3b}
	EnumValues["RenderPen"] = map[string]any{"FINE": RenderPenFine, "MEDIUM": RenderPenMedium, "THICK": RenderPenThick}
	EnumValues["RenderPhotoShape"] = map[string]any{"CIRCLE": RenderPhotoShapeCircle, "ROUNDED": RenderPhotoShapeRounded, "SQUARE": RenderPhotoShapeSquare}
	EnumValues["RenderResumeTemplate"] = map[string]any{"CLASSIC": RenderResumeTemplateClassic, "MODERN": RenderResumeTemplateModern, "MINIMAL": RenderResumeTemplateMinimal, "SIDEBAR": RenderResumeTemplateSidebar, "COMPACT": RenderResumeTemplateCompact}
	EnumValues["RenderRotation"] = map[string]any{"NONE": RenderRotationNone, "QUARTER": RenderRotationQuarter, "MIXED": RenderRotationMixed}
	EnumValues["RenderSameSite"] = map[string]any{"STRICT": RenderSameSiteStrict, "LAX": RenderSameSiteLax, "NONE": RenderSameSiteNone}
	EnumValues["RenderScope"] = map[string]any{"HOST": RenderScopeHost, "DOMAIN": RenderScopeDomain, "PATH": RenderScopePath}
	EnumValues["RenderShape"] = map[string]any{"RECTANGLE": RenderShapeRectangle, "ELLIPSE": RenderShapeEllipse, "HEART": RenderShapeHeart}
	EnumValues["RenderSide"] = map[string]any{"FRONT": RenderSideFront, "BACK": RenderSideBack, "BOTH": RenderSideBoth}
	EnumValues["RenderSiteCaptureColorScheme"] = map[string]any{"LIGHT": RenderSiteCaptureColorSchemeLight, "DARK": RenderSiteCaptureColorSchemeDark}
	EnumValues["RenderSiteCaptureWaitUntil"] = map[string]any{"LOAD": RenderSiteCaptureWaitUntilLoad, "DOMCONTENTLOADED": RenderSiteCaptureWaitUntilDomcontentloaded, "NETWORKIDLE0": RenderSiteCaptureWaitUntilNetworkidle0, "NETWORKIDLE2": RenderSiteCaptureWaitUntilNetworkidle2}
	EnumValues["RenderSizeBy"] = map[string]any{"FIXED": RenderSizeByFixed, "VALUE": RenderSizeByValue}
	EnumValues["RenderSort"] = map[string]any{"INPUT": RenderSortInput, "START": RenderSortStart, "END": RenderSortEnd}
	EnumValues["RenderStyle"] = map[string]any{"NORMAL": RenderStyleNormal, "ITALIC": RenderStyleItalic, "OBLIQUE": RenderStyleOblique}
	EnumValues["RenderSyntax"] = map[string]any{"AUTO": RenderSyntaxAuto, "MERMAID": RenderSyntaxMermaid, "DOT": RenderSyntaxDot}
	EnumValues["RenderTableTheme"] = map[string]any{"LIGHT": RenderTableThemeLight, "DARK": RenderTableThemeDark, "BLUE": RenderTableThemeBlue, "GREEN": RenderTableThemeGreen, "MINIMAL": RenderTableThemeMinimal}
	EnumValues["RenderTheme"] = map[string]any{"LIGHT": RenderThemeLight, "DARK": RenderThemeDark, "WARM": RenderThemeWarm, "MONO": RenderThemeMono}
	EnumValues["RenderTimelineStyle"] = map[string]any{"GANTT": RenderTimelineStyleGantt, "TIMELINE": RenderTimelineStyleTimeline}
	EnumValues["RenderType"] = map[string]any{"IMAGE": RenderTypeImage, "STYLESHEET": RenderTypeStylesheet, "SCRIPT": RenderTypeScript, "FONT": RenderTypeFont, "MEDIA": RenderTypeMedia, "XHR": RenderTypeXhr, "FETCH": RenderTypeFetch, "WEBSOCKET": RenderTypeWebsocket, "OTHER": RenderTypeOther}
	EnumValues["RenderUp"] = map[string]any{"Z": RenderUpZ, "Y": RenderUpY}
	EnumValues["RenderValign"] = map[string]any{"TOP": RenderValignTop, "MIDDLE": RenderValignMiddle, "BOTTOM": RenderValignBottom}
	EnumValues["RenderWaitUntil"] = map[string]any{"LOAD": RenderWaitUntilLoad, "DOMCONTENTLOADED": RenderWaitUntilDomcontentloaded, "NETWORKIDLE0": RenderWaitUntilNetworkidle0, "NETWORKIDLE2": RenderWaitUntilNetworkidle2}
	EnumValues["RenderWeekStart"] = map[string]any{"MONDAY": RenderWeekStartMonday, "SUNDAY": RenderWeekStartSunday, "SATURDAY": RenderWeekStartSaturday}
	EnumValues["RenderWeight"] = map[string]any{"COUNT": RenderWeightCount, "LOG": RenderWeightLog, "RANK": RenderWeightRank}
	EnumValues["ResizeFit"] = map[string]any{"FIT": ResizeFitFit, "COVER": ResizeFitCover, "PAD": ResizeFitPad, "FORCE": ResizeFitForce}
	EnumValues["Response"] = map[string]any{"URL": ResponseUrl, "BINARY": ResponseBinary, "BASE64": ResponseBase64}
	EnumValues["TemplatesKind"] = map[string]any{"HTML": TemplatesKindHtml, "DOCX": TemplatesKindDocx}
	EnumValues["TemplatesPostKind"] = map[string]any{"HTML": TemplatesPostKindHtml}
	EnumValues["Theme"] = map[string]any{"LIGHT": ThemeLight, "DARK": ThemeDark}
	EnumValues["Type"] = map[string]any{"BAR": TypeBar, "LINE": TypeLine, "AREA": TypeArea, "SCATTER": TypeScatter, "PIE": TypePie, "DONUT": TypeDonut, "STACKED_BAR": TypeStackedBar, "GROUPED_BAR": TypeGroupedBar, "HISTOGRAM": TypeHistogram}
	EnumValues["UsageRange"] = map[string]any{"PERIOD": UsageRangePeriod, "V_7D": UsageRangeV7d, "V_30D": UsageRangeV30d, "MONTH": UsageRangeMonth}
	EnumValues["WatermarkPosition"] = map[string]any{"CENTER": WatermarkPositionCenter, "TOP_LEFT": WatermarkPositionTopLeft, "TOP_RIGHT": WatermarkPositionTopRight, "BOTTOM_LEFT": WatermarkPositionBottomLeft, "BOTTOM_RIGHT": WatermarkPositionBottomRight, "TOP": WatermarkPositionTop, "BOTTOM": WatermarkPositionBottom, "LEFT": WatermarkPositionLeft, "RIGHT": WatermarkPositionRight}
}
