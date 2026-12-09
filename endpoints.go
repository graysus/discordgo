// Discordgo - Discord bindings for Go
// Available at https://github.com/bwmarrin/discordgo

// Copyright 2015-2016 Bruce Marriner <bruce@sqls.net>.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file contains variables for all known Discord end points.  All functions
// throughout the Discordgo package use these variables for all connections
// to Discord.  These are all exported and you may modify them if needed.

package discordgo

import "strconv"

type Endpoints struct {
	// APIVersion is the Discord API version used for the REST and Websocket API.
	APIVersion string

	Status,
	Sm,
	SmActive,
	SmUpcoming string

	Discord,
	API,
	Guilds,
	Channels,
	Users,
	Gateway,
	GatewayBot,
	Webhooks,
	Stickers,
	StageInstances,
	SKUs string

	CDN,
	CDNAttachments,
	CDNAvatars,
	CDNIcons,
	CDNSplashes,
	CDNChannelIcons,
	CDNBanners,
	CDNGuilds,
	CDNRoleIcons string

	Voice,
	VoiceRegions string

	GuildCreate,
	Applications string

	OAuth2,
	OAuth2Applications string

	NitroStickersPacks string

	Oauth2,
	Oauth2Applications string
}

// Known Discord API Endpoints
func (e *Endpoints) SetupDiscord() {
	e.APIVersion = "9"

	e.Status = "https://status.discord.com/api/v2/"
	e.Sm = e.Status + "scheduled-maintenances/"
	e.SmActive = e.Sm + "active.json"
	e.SmUpcoming = e.Sm + "upcoming.json"

	e.Discord = "https://discord.com/"
	e.API = e.Discord + "api/v" + e.APIVersion + "/"
	e.Guilds = e.API + "guilds/"
	e.Channels = e.API + "channels/"
	e.Users = e.API + "users/"
	e.Gateway = e.API + "gateway"
	e.GatewayBot = e.Gateway + "/bot"
	e.Webhooks = e.API + "webhooks/"
	e.Stickers = e.API + "stickers/"
	e.StageInstances = e.API + "stage-instances"
	e.SKUs = e.API + "skus"

	e.CDN = "https://cdn.discordapp.com/"
	e.CDNAttachments = e.CDN + "attachments/"
	e.CDNAvatars = e.CDN + "avatars/"
	e.CDNIcons = e.CDN + "icons/"
	e.CDNSplashes = e.CDN + "splashes/"
	e.CDNChannelIcons = e.CDN + "channel-icons/"
	e.CDNBanners = e.CDN + "banners/"
	e.CDNGuilds = e.CDN + "guilds/"
	e.CDNRoleIcons = e.CDN + "role-icons/"

	e.Voice = e.API + "/voice/"
	e.VoiceRegions = e.Voice + "regions"

	e.GuildCreate = e.API + "guilds"

	e.Applications = e.API + "applications"

	e.OAuth2 = e.API + "oauth2/"
	e.OAuth2Applications = e.OAuth2 + "applications"
	e.NitroStickersPacks = e.API + "/sticker-packs"

	// TODO: Deprecated, remove in the next release
	e.Oauth2 = e.OAuth2
	e.Oauth2Applications = e.OAuth2Applications
}

// Get known end points of Fluxer instance
func (e *Endpoints) SetupFluxer(instance string, inf *FluxerInstanceInfo) {
	e.APIVersion = "1"

	e.Status = ""
	e.Sm = ""
	e.SmActive = ""
	e.SmUpcoming = ""

	if inf.Endpoints.Webapp != nil {
		e.Discord = *inf.Endpoints.Webapp
	} else {
		e.Discord = ""
	}

	e.API = AddEndChar(inf.Endpoints.APIPublic, "/") + "v" + e.APIVersion + "/"
	e.Guilds = e.API + "guilds/"
	e.Channels = e.API + "channels/"
	e.Users = e.API + "users/"
	e.Gateway = e.API + "gateway"
	e.GatewayBot = e.Gateway + "/bot"
	e.Webhooks = e.API + "webhooks/"
	e.Stickers = e.API + "stickers/"
	e.StageInstances = e.API + "stage-instances"
	e.SKUs = e.API + "skus"

	if inf.Endpoints.Media != nil {
		e.CDN = AddEndChar(*inf.Endpoints.Media, "/")
	} else {
		e.CDN = ""
	}
	e.CDNAttachments = e.CDN + "attachments/"
	e.CDNAvatars = e.CDN + "avatars/"
	e.CDNIcons = e.CDN + "icons/"
	e.CDNSplashes = e.CDN + "splashes/"
	e.CDNChannelIcons = e.CDN + "channel-icons/"
	e.CDNBanners = e.CDN + "banners/"
	e.CDNGuilds = e.CDN + "guilds/"
	e.CDNRoleIcons = e.CDN + "role-icons/"

	e.Voice = e.API + "/voice/"
	e.VoiceRegions = e.Voice + "regions"

	e.GuildCreate = e.API + "guilds"

	e.Applications = e.API + "applications"

	e.OAuth2 = e.API + "oauth2/"
	e.OAuth2Applications = e.OAuth2 + "applications"
	e.NitroStickersPacks = e.API + "/sticker-packs"

	// TODO: Deprecated, remove in the next release
	e.Oauth2 = e.OAuth2
	e.Oauth2Applications = e.OAuth2Applications
}

func (e *Endpoints) User(uID string) string { return e.Users + uID }
func (e *Endpoints) UserAvatar(uID, aID string) string {
	return e.CDNAvatars + uID + "/" + aID + ".png"
}
func (e *Endpoints) UserAvatarAnimated(uID, aID string) string {
	return e.CDNAvatars + uID + "/" + aID + ".gif"
}
func (e *Endpoints) DefaultUserAvatar(idx int) string {
	return e.CDN + "embed/avatars/" + strconv.Itoa(idx) + ".png"
}
func (e *Endpoints) UserBanner(uID, cID string) string {
	return e.CDNBanners + uID + "/" + cID + ".png"
}
func (e *Endpoints) UserBannerAnimated(uID, cID string) string {
	return e.CDNBanners + uID + "/" + cID + ".gif"
}

func (e *Endpoints) UserGuilds(uID string) string           { return e.Users + uID + "/guilds" }
func (e *Endpoints) UserGuild(uID, gID string) string       { return e.Users + uID + "/guilds/" + gID }
func (e *Endpoints) UserGuildMember(uID, gID string) string { return e.UserGuild(uID, gID) + "/member" }
func (e *Endpoints) UserChannels(uID string) string         { return e.Users + uID + "/channels" }
func (e *Endpoints) UserApplicationRoleConnection(aID string) string {
	return e.Users + "@me/applications/" + aID + "/role-connection"
}
func (e *Endpoints) UserConnections(uID string) string { return e.Users + uID + "/connections" }

func (e *Endpoints) Guild(gID string) string               { return e.Guilds + gID }
func (e *Endpoints) GuildAutoModeration(gID string) string { return e.Guild(gID) + "/auto-moderation" }
func (e *Endpoints) GuildAutoModerationRules(gID string) string {
	return e.GuildAutoModeration(gID) + "/rules"
}
func (e *Endpoints) GuildAutoModerationRule(gID, rID string) string {
	return e.GuildAutoModerationRules(gID) + "/" + rID
}
func (e *Endpoints) GuildThreads(gID string) string       { return e.Guild(gID) + "/threads" }
func (e *Endpoints) GuildActiveThreads(gID string) string { return e.GuildThreads(gID) + "/active" }
func (e *Endpoints) GuildPreview(gID string) string       { return e.Guilds + gID + "/preview" }
func (e *Endpoints) GuildChannels(gID string) string      { return e.Guilds + gID + "/channels" }
func (e *Endpoints) GuildMembers(gID string) string       { return e.Guilds + gID + "/members" }
func (e *Endpoints) GuildMembersSearch(gID string) string { return e.GuildMembers(gID) + "/search" }
func (e *Endpoints) GuildMember(gID, uID string) string   { return e.Guilds + gID + "/members/" + uID }
func (e *Endpoints) GuildMemberRole(gID, uID, rID string) string {
	return e.Guilds + gID + "/members/" + uID + "/roles/" + rID
}
func (e *Endpoints) GuildBans(gID string) string         { return e.Guilds + gID + "/bans" }
func (e *Endpoints) GuildBan(gID, uID string) string     { return e.Guilds + gID + "/bans/" + uID }
func (e *Endpoints) GuildIntegrations(gID string) string { return e.Guilds + gID + "/integrations" }
func (e *Endpoints) GuildIntegration(gID, iID string) string {
	return e.Guilds + gID + "/integrations/" + iID
}
func (e *Endpoints) GuildRoles(gID string) string     { return e.Guilds + gID + "/roles" }
func (e *Endpoints) GuildRole(gID, rID string) string { return e.Guilds + gID + "/roles/" + rID }
func (e *Endpoints) GuildRoleMemberCounts(gID string) string {
	return e.GuildRoles(gID) + "/member-counts"
}
func (e *Endpoints) GuildInvites(gID string) string    { return e.Guilds + gID + "/invites" }
func (e *Endpoints) GuildWidget(gID string) string     { return e.Guilds + gID + "/widget" }
func (e *Endpoints) GuildEmbed(gID string) string      { return e.Guilds + gID + "/widget" }
func (e *Endpoints) GuildPrune(gID string) string      { return e.Guilds + gID + "/prune" }
func (e *Endpoints) GuildIcon(gID, hash string) string { return e.CDNIcons + gID + "/" + hash + ".png" }
func (e *Endpoints) GuildIconAnimated(gID, hash string) string {
	return e.CDNIcons + gID + "/" + hash + ".gif"
}
func (e *Endpoints) GuildSplash(gID, hash string) string {
	return e.CDNSplashes + gID + "/" + hash + ".png"
}
func (e *Endpoints) GuildWebhooks(gID string) string   { return e.Guilds + gID + "/webhooks" }
func (e *Endpoints) GuildAuditLogs(gID string) string  { return e.Guilds + gID + "/audit-logs" }
func (e *Endpoints) GuildEmojis(gID string) string     { return e.Guilds + gID + "/emojis" }
func (e *Endpoints) GuildEmoji(gID, eID string) string { return e.Guilds + gID + "/emojis/" + eID }
func (e *Endpoints) GuildBanner(gID, hash string) string {
	return e.CDNBanners + gID + "/" + hash + ".png"
}
func (e *Endpoints) GuildBannerAnimated(gID, hash string) string {
	return e.CDNBanners + gID + "/" + hash + ".gif"
}
func (e *Endpoints) GuildStickers(gID string) string     { return e.Guilds + gID + "/stickers" }
func (e *Endpoints) GuildSticker(gID, sID string) string { return e.Guilds + gID + "/stickers/" + sID }
func (e *Endpoints) StageInstance(cID string) string     { return e.StageInstances + "/" + cID }
func (e *Endpoints) GuildScheduledEvents(gID string) string {
	return e.Guilds + gID + "/scheduled-events"
}
func (e *Endpoints) GuildScheduledEvent(gID, eID string) string {
	return e.Guilds + gID + "/scheduled-events/" + eID
}
func (e *Endpoints) GuildScheduledEventUsers(gID, eID string) string {
	return e.GuildScheduledEvent(gID, eID) + "/users"
}
func (e *Endpoints) GuildOnboarding(gID string) string { return e.Guilds + gID + "/onboarding" }
func (e *Endpoints) GuildTemplate(tID string) string   { return e.Guilds + "templates/" + tID }
func (e *Endpoints) GuildTemplates(gID string) string  { return e.Guilds + gID + "/templates" }
func (e *Endpoints) GuildTemplateSync(gID, tID string) string {
	return e.Guilds + gID + "/templates/" + tID
}
func (e *Endpoints) GuildMemberAvatar(gId, uID, aID string) string {
	return e.CDNGuilds + gId + "/users/" + uID + "/avatars/" + aID + ".png"
}
func (e *Endpoints) GuildMemberAvatarAnimated(gId, uID, aID string) string {
	return e.CDNGuilds + gId + "/users/" + uID + "/avatars/" + aID + ".gif"
}
func (e *Endpoints) GuildMemberBanner(gId, uID, hash string) string {
	return e.CDNGuilds + gId + "/users/" + uID + "/banners/" + hash + ".png"
}
func (e *Endpoints) GuildMemberBannerAnimated(gId, uID, hash string) string {
	return e.CDNGuilds + gId + "/users/" + uID + "/banners/" + hash + ".gif"
}
func (e *Endpoints) GuildMemberVoiceState(gID, uID string) string {
	return e.Guild(gID) + "/voice-states/" + uID
}

func (e *Endpoints) RoleIcon(rID, hash string) string {
	return e.CDNRoleIcons + rID + "/" + hash + ".png"
}

func (e *Endpoints) Channel(cID string) string              { return e.Channels + cID }
func (e *Endpoints) ChannelThreads(cID string) string       { return e.Channel(cID) + "/threads" }
func (e *Endpoints) ChannelActiveThreads(cID string) string { return e.ChannelThreads(cID) + "/active" }
func (e *Endpoints) ChannelPublicArchivedThreads(cID string) string {
	return e.ChannelThreads(cID) + "/archived/public"
}
func (e *Endpoints) ChannelPrivateArchivedThreads(cID string) string {
	return e.ChannelThreads(cID) + "/archived/private"
}
func (e *Endpoints) ChannelJoinedPrivateArchivedThreads(cID string) string {
	return e.Channel(cID) + "/users/@me/threads/archived/private"
}
func (e *Endpoints) ChannelPermissions(cID string) string { return e.Channels + cID + "/permissions" }
func (e *Endpoints) ChannelPermission(cID, tID string) string {
	return e.Channels + cID + "/permissions/" + tID
}
func (e *Endpoints) ChannelInvites(cID string) string  { return e.Channels + cID + "/invites" }
func (e *Endpoints) ChannelTyping(cID string) string   { return e.Channels + cID + "/typing" }
func (e *Endpoints) ChannelMessages(cID string) string { return e.Channels + cID + "/messages" }
func (e *Endpoints) ChannelMessage(cID, mID string) string {
	return e.Channels + cID + "/messages/" + mID
}
func (e *Endpoints) ChannelMessageThread(cID, mID string) string {
	return e.ChannelMessage(cID, mID) + "/threads"
}
func (e *Endpoints) ChannelMessagesBulkDelete(cID string) string {
	return e.Channel(cID) + "/messages/bulk-delete"
}
func (e *Endpoints) ChannelMessagesPins(cID string) string { return e.Channel(cID) + "/messages/pins" }
func (e *Endpoints) ChannelMessagePin(cID, mID string) string {
	return e.Channel(cID) + "/messages/pins/" + mID
}
func (e *Endpoints) ChannelMessageCrosspost(cID, mID string) string {
	return e.Channel(cID) + "/messages/" + mID + "/crosspost"
}
func (e *Endpoints) ChannelFollow(cID string) string     { return e.Channel(cID) + "/followers" }
func (e *Endpoints) ThreadMembers(tID string) string     { return e.Channel(tID) + "/thread-members" }
func (e *Endpoints) ThreadMember(tID, mID string) string { return e.ThreadMembers(tID) + "/" + mID }

func (e *Endpoints) GroupIcon(cID, hash string) string {
	return e.CDNChannelIcons + cID + "/" + hash + ".png"
}

func (e *Endpoints) Sticker(sID string) string { return e.Stickers + sID }

func (e *Endpoints) ChannelWebhooks(cID string) string     { return e.Channel(cID) + "/webhooks" }
func (e *Endpoints) Webhook(wID string) string             { return e.Webhooks + wID }
func (e *Endpoints) WebhookToken(wID, token string) string { return e.Webhooks + wID + "/" + token }
func (e *Endpoints) WebhookMessage(wID, token, messageID string) string {
	return e.WebhookToken(wID, token) + "/messages/" + messageID
}

func (e *Endpoints) MessageReactionsAll(cID, mID string) string {
	return e.ChannelMessage(cID, mID) + "/reactions"
}
func (e *Endpoints) MessageReactions(cID, mID, eID string) string {
	return e.ChannelMessage(cID, mID) + "/reactions/" + eID
}
func (e *Endpoints) MessageReaction(cID, mID, eID, uID string) string {
	return e.MessageReactions(cID, mID, eID) + "/" + uID
}

func (e *Endpoints) Poll(cID, mID string) string {
	return e.Channel(cID) + "/polls/" + mID
}
func (e *Endpoints) PollAnswerVoters(cID, mID string, aID int) string {
	return e.Poll(cID, mID) + "/answers/" + strconv.Itoa(aID)
}
func (e *Endpoints) PollExpire(cID, mID string) string {
	return e.Poll(cID, mID) + "/expire"
}

func (e *Endpoints) ApplicationSKUs(aID string) string {
	return e.Application(aID) + "/skus"
}

func (e *Endpoints) Entitlements(aID string) string {
	return e.Application(aID) + "/entitlements"
}
func (e *Endpoints) Entitlement(aID, eID string) string {
	return e.Entitlements(aID) + "/" + eID
}
func (e *Endpoints) EntitlementConsume(aID, eID string) string {
	return e.Entitlement(aID, eID) + "/consume"
}

func (e *Endpoints) Subscriptions(skuID string) string {
	return e.SKUs + "/" + skuID + "/subscriptions"
}
func (e *Endpoints) Subscription(skuID, subID string) string {
	return e.Subscriptions(skuID) + "/" + subID
}

func (e *Endpoints) ApplicationGlobalCommands(aID string) string {
	return e.Application(aID) + "/commands"
}
func (e *Endpoints) ApplicationGlobalCommand(aID, cID string) string {
	return e.ApplicationGlobalCommands(aID) + "/" + cID
}

func (e *Endpoints) ApplicationGuildCommands(aID, gID string) string {
	return e.Application(aID) + "/guilds/" + gID + "/commands"
}
func (e *Endpoints) ApplicationGuildCommand(aID, gID, cID string) string {
	return e.ApplicationGuildCommands(aID, gID) + "/" + cID
}
func (e *Endpoints) ApplicationCommandPermissions(aID, gID, cID string) string {
	return e.ApplicationGuildCommand(aID, gID, cID) + "/permissions"
}
func (e *Endpoints) ApplicationCommandsGuildPermissions(aID, gID string) string {
	return e.ApplicationGuildCommands(aID, gID) + "/permissions"
}
func (e *Endpoints) Interaction(aID, iToken string) string {
	return e.API + "interactions/" + aID + "/" + iToken
}
func (e *Endpoints) InteractionResponse(iID, iToken string) string {
	return e.Interaction(iID, iToken) + "/callback"
}
func (e *Endpoints) InteractionResponseActions(aID, iToken string) string {
	return e.WebhookMessage(aID, iToken, "@original")
}
func (e *Endpoints) FollowupMessage(aID, iToken string) string {
	return e.WebhookToken(aID, iToken)
}
func (e *Endpoints) FollowupMessageActions(aID, iToken, mID string) string {
	return e.WebhookMessage(aID, iToken, mID)
}

func (e *Endpoints) Invite(iID string) string { return e.API + "invites/" + iID }

func (e *Endpoints) Emoji(eID string) string         { return e.CDN + "emojis/" + eID + ".png" }
func (e *Endpoints) EmojiAnimated(eID string) string { return e.CDN + "emojis/" + eID + ".gif" }

func (e *Endpoints) Application(aID string) string { return e.Applications + "/" + aID }
func (e *Endpoints) ApplicationRoleConnectionMetadata(aID string) string {
	return e.Application(aID) + "/role-connections/metadata"
}

func (e *Endpoints) ApplicationEmojis(aID string) string { return e.Application(aID) + "/emojis" }
func (e *Endpoints) ApplicationEmoji(aID, eID string) string {
	return e.Application(aID) + "/emojis/" + eID
}

func (e *Endpoints) OAuth2Application(aID string) string { return e.OAuth2Applications + "/" + aID }
func (e *Endpoints) OAuth2ApplicationsBot(aID string) string {
	return e.OAuth2Applications + "/" + aID + "/bot"
}
func (e *Endpoints) OAuth2ApplicationAssets(aID string) string {
	return e.OAuth2Applications + "/" + aID + "/assets"
}

// TODO: remove with the other
func (e *Endpoints) Oauth2Application(aID string) string { return e.OAuth2Applications + "/" + aID }
func (e *Endpoints) Oauth2ApplicationsBot(aID string) string {
	return e.OAuth2Applications + "/" + aID + "/bot"
}
func (e *Endpoints) Oauth2ApplicationAssets(aID string) string {
	return e.OAuth2Applications + "/" + aID + "/assets"
}
