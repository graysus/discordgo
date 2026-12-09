package discordgo

import (
	"encoding/json"
	"net/http"
	"strings"
)

type FluxerEndpointInfo struct {
	API       string `json:"api"`
	APIClient string `json:"api_client"`
	APIPublic string `json:"api_public"`

	Gateway     string  `json:"gateway"`
	Media       *string `json:"media"`
	UploadRelay *string `json:"upload_relay"`
	StaticCdn   *string `json:"static_cdn"`
	Marketing   *string `json:"marketing"`
	Admin       *string `json:"admin"`
	Invite      *string `json:"invite"`
	Gift        *string `json:"gift"`
	Webapp      *string `json:"webapp"`
}

type FluxerFeaturesInfo struct {
	VoiceEnabled               bool    `json:"voice_enabled"`
	StripeEnabled              bool    `json:"stripe_enabled"`
	PremiumEnabled             bool    `json:"premium_enabled"`
	StripeServiceable          bool    `json:"stripe_serviceable"`
	SelfHosted                 bool    `json:"self_hosted"`
	PresignedAttachmentUploads bool    `json:"presigned_attachment_uploads"`
	EmailsEnabled              bool    `json:"emails_enabled"`
	PhoneVerificationEnabled   bool    `json:"phone_verification_enabled"`
	DiscoveryEnabled           bool    `json:"discovery_enabled"`
	AccountIdentity            *string `json:"account_identity"`
	TagStyle                   *string `json:"tag_style"`
	IdentifierFirst            bool    `json:"identifier_first"`
	InstantAccounts            bool    `json:"instant_accounts"`
	EmailCodes                 bool    `json:"email_codes"`
	DateOfBirthStep            bool    `json:"date_of_birth_step"`
	InstantAccountAvailability *string `json:"instant_account_availability"`
	InteractionTier            *string `json:"interaction_tier"`
	GuildJoinGate              *string `json:"guild_join_gate"`
	EmailDeliveryState         *string `json:"email_delivery_state"`
	VerificationBasis          *string `json:"verification_basis"`
}

type FluxerGIFProviderInfo struct {
	Provider            *string `json:"provider"`
	DisplayName         *string `json:"display_name"`
	AttributionRequired bool    `json:"attribution_required"`
}

type FluxerSSOInfo struct {
	Enabled              bool    `json:"enabled"`
	Enforced             bool    `json:"enforced"`
	UsernameFromProvider bool    `json:"username_from_provider"`
	DisplayName          *string `json:"display_name"`
	ButtonLabel          *string `json:"button_label"`
	RedirectURI          *string `json:"redirect_uri"`
	ProviderTrait        *string `json:"provider_trait"`
}

type FluxerCommunityInfo struct {
	SingleCommunity        bool    `json:"single_community"`
	SingleCommunityGuildID *string `json:"single_community_guild_id"` // TODO: type not known
	DirectMessagesDisabled bool    `json:"direct_messages_disabled"`
	FriendsDisabled        bool    `json:"friends_disabled"`
	PersonalNotesEnabled   bool    `json:"personal_notes_enabled"`
	GuildCreateAccess      bool    `json:"guild_create_access"`
}

type FluxerServicesInfo struct {
	GifEnabled     bool `json:"gif_enabled"`
	YoutubeEnabled bool `json:"youtube_enabled"`
	BlueskyEnabled bool `json:"bluesky_enabled"`

	ConnectionProviders []string `json:"connection_providers"` // TODO: type not known
}

type FluxerLimitFilterInfo struct { // TODO: type not known
	Traits        []string `json:"traits"`
	GuildFeatures []string `json:"guildFeatures"`
}

type FluxerLimitOverrideInfo struct {
	MaxGuildMembers *uint64 `json:"max_guild_members,omitempty"`

	// TODO: would bool be better for some of these? the JSON formats all them as numbers
	FeatureAnimatedAvatar      *uint64 `json:"feature_animated_avatar,omitempty"`
	FeatureAnimatedBanner      *uint64 `json:"feature_animated_banner,omitempty"`
	FeatureCustomDiscriminator *uint64 `json:"feature_custom_discriminator,omitempty"`
	FeatureEarlyAccess         *uint64 `json:"feature_early_access,omitempty"`
	FeatureGlobalExpressions   *uint64 `json:"feature_global_expressions,omitempty"`
	FeatureHigherVideoQuality  *uint64 `json:"feature_higher_video_quality,omitempty"`
	FeaturePerGuildProfiles    *uint64 `json:"feature_per_guild_profiles,omitempty"`
	FeatureVoiceEntranceSounds *uint64 `json:"feature_voice_entrance_sounds,omitempty"`

	MaxGuildEmojis             *uint64 `json:"max_guild_emojis,omitempty"`
	MaxGuildEmojisAnimatedMore *uint64 `json:"max_guild_emojis_animated_more,omitempty"`
	MaxGuildEmojisAnimated     *uint64 `json:"max_guild_emojis_animated,omitempty"`
	MaxGuildEmojisStaticMore   *uint64 `json:"max_guild_emojis_static_more,omitempty"`
	MaxGuildEmojisStatic       *uint64 `json:"max_guild_emojis_static,omitempty"`
	MaxGuildStickersMore       *uint64 `json:"max_guild_stickers_more,omitempty"`
	MaxGuildStickers           *uint64 `json:"max_guild_stickers,omitempty"`
	MaxBookmarks               *uint64 `json:"max_bookmarks,omitempty"`
	MaxCustomBackgrounds       *uint64 `json:"max_custom_backgrounds,omitempty"`
	MaxFavoriteMemes           *uint64 `json:"max_favorite_memes,omitempty"`
	MaxGuilds                  *uint64 `json:"max_guilds,omitempty"`
	MaxAttachmentFileSize      *uint64 `json:"max_attachment_file_size,omitempty"`
	MaxMessageLength           *uint64 `json:"max_message_length,omitempty"`
}

type FluxerLimitRuleInfo struct {
	ID string `json:"id"`

	Filters   FluxerLimitFilterInfo   `json:"filters,omitempty"`
	Overrides FluxerLimitOverrideInfo `json:"overrides"`
}

type FluxerLimitsInfo struct {
	Version          uint8                 `json:"version"`
	TraitDefinitions []string              `json:"traitDefinitions"`
	Rules            []FluxerLimitRuleInfo `json:"rules"`
	DefaultsHash     string                `json:"defaultsHash"`
}

type FluxerAppBrandingInfo struct {
	ProductName string `json:"product_name"`

	IconURL                      *string `json:"icon_url"`
	SymbolURL                    *string `json:"symbol_url"`
	LogoURL                      *string `json:"logo_url"`
	WordmarkURL                  *string `json:"wordmark_url"`
	FaviconURL                   *string `json:"favicon_url"`
	FaviconDarkURL               *string `json:"favicon_dark_url"`
	StatusPageURL                *string `json:"status_page_url"`
	StatusPageIncidentHistoryURL *string `json:"status_page_incident_history_url"`
	SignInBackdropURL            *string `json:"sign_in_backdrop_url"`

	PremiumProductName            *string `json:"premium_product_name"`
	PremiumInfoURL                *string `json:"premium_info_url"`
	PremiumPageColor              *string `json:"premium_page_color"`
	PremiumShowcaseExpressionsURL *string `json:"premium_showcase_expressions_url"`
	PremiumShowcaseProfileURL     *string `json:"premium_showcase_profile_url"`
	PremiumShowcaseStreamURL      *string `json:"premium_showcase_stream_url"`
	PremiumShowcaseUploadURL      *string `json:"premium_showcase_upload_url"`

	ThemeColor         *string  `json:"theme_color"`
	CustomCSS          *string  `json:"custom_css"`
	UploadLimitMessage *string  `json:"upload_limit_message"`
	TrustedDomains     []string `json:"trusted_domains"`
	StatusPageInstatus bool     `json:"status_page_instatus"`
}

type FluxerAppSetupInfo struct {
	Configured bool    `json:"configured"`
	AdminURL   *string `json:"admin_url"`
}

type FluxerAppLegalInfo struct {
	TermsUrl      string `json:"terms_url"`
	PrivacyUrl    string `json:"privacy_url"`
	GuidelinesUrl string `json:"guidelines_url"`
}

type FluxerAppRegistrationInfo struct {
	CollectDateOfBirth bool `json:"collect_date_of_birth"`
}

type FluxerAppPublicInfo struct {
	Branding     FluxerAppBrandingInfo     `json:"branding"`
	Setup        FluxerAppSetupInfo        `json:"setup"`
	Legal        FluxerAppLegalInfo        `json:"legal"`
	Registration FluxerAppRegistrationInfo `json:"registration"`
}

type FluxerGeosInfo struct {
	CountryCode string  `json:"country_code"`
	RegionCode  *string `json:"region_code"`
	Action      string  `json:"action"`
}

type FluxerAgePolicyInfo struct {
	Geos    []FluxerGeosInfo `json:"geos"`
	Version string           `json:"version"`
	Notice  *string          `json:"notice"`
}

type FluxerRegistrationInfo struct {
	Mode string `json:"mode"`

	AdminRegistrationURLsEnabled bool `json:"admin_registration_urls_enabled"`
}

type FluxerDomainMigrationInfo struct {
	Enabled                     bool    `json:"enabled"`
	AnonymousRolloutBasisPoints int64   `json:"anonymous_rollout_basis_points"`
	RolloutSalt                 *string `json:"rollout_salt"`
	StandaloneForwarding        bool    `json:"standalone_forwarding"`
}

type FluxerGuildBadgeInfo struct {
	Verified     *string `json:"verified"`
	Partnered    *string `json:"partnered"`
	Discoverable *string `json:"discoverable"`
}

// [https://fluxer.com]/.well-known/fluxer
type FluxerInstanceInfo struct {
	APICodeVersion uint8 `json:"api_code_version"`

	Endpoints FluxerEndpointInfo    `json:"endpoints"`
	Features  FluxerFeaturesInfo    `json:"features"`
	GIF       FluxerGIFProviderInfo `json:"gif"`
	SSO       FluxerSSOInfo         `json:"sso"`
	Community FluxerCommunityInfo   `json:"community"`
	Services  FluxerServicesInfo    `json:"services"`
	Limits    FluxerLimitsInfo      `json:"limits"`
	AppPublic FluxerAppPublicInfo   `json:"app_public"`
	AgePolicy FluxerAgePolicyInfo   `json:"age_policy"`

	Registration    FluxerRegistrationInfo    `json:"registration"`
	DomainMigration FluxerDomainMigrationInfo `json:"domain_migration"`
	VoiceOrigins    []string                  `json:"voice_origins"`

	GuildBadges              []string             `json:"guild_badges"` // TODO: type unknown
	GuildBadgesPartial       bool                 `json:"guild_badges_partial"`
	CustomBadgesVersion      string               `json:"custom_badges_version"`
	BuiltInGuildBadgeImages  FluxerGuildBadgeInfo `json:"built_in_guild_badge_images"`
	HiddenBuiltInGuildBadges []string             `json:"hidden_built_in_guild_badges"` // TODO: type unknown

	Captcha struct {
		// TODO: type not known
		Provider string `json:"provider"`
	} `json:"provider"`

	Push struct {
		PublicVAPIDKey string `json:"public_vapid_key"`
	} `json:"push"`
}

func AddEndChar(uri string, char string) string {
	if !strings.HasSuffix(uri, char) {
		uri += char
	}
	return uri
}

func GetFluxerInstanceInfo(instance string) (inf *FluxerInstanceInfo, err error) {
	instance = AddEndChar(instance, "/")

	resp, err := http.Get(instance + ".well-known/fluxer")
	if err != nil {
		return
	}
	defer resp.Body.Close()

	dec := json.NewDecoder(resp.Body)
	if err = dec.Decode(&inf); err != nil {
		inf = nil
		return
	}

	return
}
