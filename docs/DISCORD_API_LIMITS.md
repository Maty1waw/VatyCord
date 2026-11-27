# Discord integration constraints

VatyCord is intended to be a custom desktop product, not a rebranded Vencord distribution.

The official Discord OAuth2/API model does not expose a complete normal-user client API:

- `identify` can return the authorizing user's basic identity.
- `guilds` can return basic guild information for the authorizing user.
- `dm_channels.read` is marked as available only to approved partners.
- Discord's developer documentation explicitly distinguishes bot users from normal users. Bot users cannot have friends or join group DMs and must use bot authorization/API rules.
- Discord's developer documentation says developers must not automate standard user accounts outside supported OAuth2/bot API mechanisms (self-bots).

Consequently, a standalone third-party client cannot responsibly promise full parity with the official Discord client (normal-user messages, all DMs, voice and screen sharing) using only the public supported API. VatyCord must either use an approved Discord integration model with feature limitations, or obtain a supported arrangement from Discord. It must not ask users to paste account tokens or passwords.

Official references:
- https://discord.com/developers/docs/topics/oauth2
- https://discord.com/developers/docs/resources/user
- https://support-dev.discord.com/hc/en-us/articles/8563934450327-Discord-Developer-Policy
