# Connectors

Outflare is the brain of an outbound operation. Connectors are how it reaches
out to everything else: email verification, mailbox suppliers, other
sequencers, lead data, CRMs, calendars, domain registrars, DNS hosts,
warehouses and notification tools. Every connector works the same way for a
person in the dashboard, for a script through the REST API, and for an agent
through MCP.

## Concepts

| Term | What it is |
| --- | --- |
| Connector | A service Outflare can talk to, defined in code: id, name, category, how it signs in, what it can do. |
| Integration | A workspace's connected account at a connector. A workspace can connect several accounts of the same connector, for example two Instantly accounts. |
| Capability | Something a connector can do, such as `verify` or `import.campaigns`. Engine features look for connectors by capability, not by name. |
| Catalog | Every connector the engine ships, available or planned. `GET /v1/connectors` returns it without a key, so the website and agents can read it. |

Nothing has to be connected for Outflare to run: mailboxes can be added directly (IMAP/SMTP, CSV or Google/Microsoft sign-in) and verification falls back to the free built-in checks. Connectors add to it.

Credentials are sealed with the instance key (`OUTFLARE_SECRET_KEY`, AES-256-GCM, bound to the integration id) and never returned by the API.

## Categories

| Category | Examples |
| --- | --- |
| `email_verification` | Built-in checks, ZeroBounce, NeverBounce, MillionVerifier, Bouncer, Reoon, Emailable, DeBounce, Hunter, Treg (Filtrat, with BounceBan as the second opinion; see [email-finding.md](email-finding.md#treg)). Bouncer and Reoon run from manifests in [`integrations/`](../integrations/README.md) |
| `mailbox_provider` | Cheap Inboxes, Mailreef, Infraforge. Without one, upload mailboxes directly (IMAP/SMTP or CSV) |
| `sequencer` | Instantly, Smartlead, EmailBison, PlusVibe, Apollo |
| `data` | Apollo, People Data Labs, MoltSets, Blitz, Prospeo, LeadMagic, Findymail, Treg, Hunter (email finder). Planned: Clay, ZoomInfo, Lusha and more. See [lists.md](lists.md). Parallel researches one company on the web, and finds who works there; see [Company research](#company-research). A product's own account lookup and a shared outreach blocklist say who must not be contacted; see [May an address be contacted](#may-an-address-be-contacted) |
| `signals` | Planned: Crunchbase, TheirStack, PredictLeads, UserGems, RB2B, Common Room, Trigify |
| `analytics` | Google Analytics 4, Google Search Console, Bing Webmaster Tools, PostHog, Plausible, Fathom, Matomo, Umami, Mixpanel, Amplitude, Cloudflare Web Analytics, Simple Analytics, Microsoft Clarity, Vercel Web Analytics. See [analytics.md](analytics.md) |
| `seo` | DataForSEO, Ahrefs, SE Ranking. Paid per call, with a monthly budget. See [seo.md](seo.md). SE Ranking also brings the keywords its projects track into [rank tracking](search-intelligence.md#keywords-tracked-in-se-ranking) (`ranks.tracked`). Geonode reads pages through its own network: an unknown email domain's homepage for [classification.md](classification.md), and your own site's pages when its firewall blocks OutflareBot or they need JavaScript; see [crawler.md](crawler.md). It also checks Google rankings for [rank tracking](search-intelligence.md#rank-tracking) (`serp.read`), runs web searches (`web.search`) on your Geonode account, for finding companies to research, finds brands' social links on their websites, reads public X follower counts ([social.md](social.md)), finds and reads brands' review pages ([reviews.md](reviews.md)), and runs saved news searches ([news-watch.md](news-watch.md)) |
| `code` | GitHub, Vercel: production deploys of your websites, read only. See [deploys.md](deploys.md) |
| `social` | Reddit, with the workspace's own app: search, and replies a person approves from the brand's own account. X, with the workspace's own developer app, and LinkedIn, signed in to your own account: followers and your own posts' numbers, read every day. Engain, with the workspace's own API key: comments, replies, posts, thread groups and upvotes on Reddit within each brand's budget, followed until removed ([reddit-campaigns.md](reddit-campaigns.md)). See [social.md](social.md) |
| `cms` | WordPress (application password), Ghost (Admin API key): posts and pages written in Outflare published on the brand's own site, as drafts or live. See [content.md](content.md) |
| `crm` | HubSpot, Salesforce, Pipedrive, Attio |
| `payments` | Stripe. Who pays you, read into customer records. See [Payments](#payments) |
| `partners` | Tolt, read only: move a referral or affiliate program over. See [Partner programs](#partner-programs) |
| `calendar` | Google Calendar, Outlook, Calendly, Cal.com |
| `dns`, `registrar` | Cloudflare, Namecheap, GoDaddy, Route 53 |
| `notification` | Slack and Telegram bot: [alerts](alerts.md) posted to a channel or chat the workspace picks |
| `knowledge` | Slack (knowledge), read only: the [support assistant](support-inbox.md#the-support-assistant) looks in the channels you pick for answers your team already gave, and suggests them in Knowledge for a person to approve. Separate from the Slack connection that posts alerts, which never reads |
| `support` | Intercom, read only: every conversation with its messages, notes, ratings and Fin's results is copied into the [support inbox](support-inbox.md#where-the-mail-comes-from) and kept in step, and each customer joins the brand's people. You keep answering in Intercom |
| `warehouse` | Exports |
| `model` | Claude, OpenAI, Gemini, Mistral, xAI, DeepSeek, or a router (OpenRouter, Vercel AI Gateway, Requesty: one key for many vendors' models), with your own API key. OpenAI and xAI are tagged for subscription sign-in (ChatGPT plans, SuperGrok), which is coming; use a key for now. DeepSeek is tagged **Hosted in China**: it processes prompts, including customer details in them, in China; its models are also on the routers. They plan missions from a goal, run Outflare's built-in agent and ask the questions [AI visibility](ai-visibility.md) samples. Pick one under Workspace settings → AI model |
| `custom` | A generic HTTP API or MCP server registered by the workspace |

## Connecting

People open **Connectors** in the web app, pick a card and click **Connect**. Many services offer two ways in, and the person chooses:

- **Sign in** (OAuth, recommended): approve access on the provider's own page. Nothing to copy, and it can be revoked there.
- **API key**: paste a key (or for Google, a service account key). Works on any server, including ones without an OAuth app for that provider.

When this server has no OAuth app for a provider, the dialog says so and offers the key. Keys are tested before they are saved. A signed-in connection can switch to a key later ("Use an API key instead"); pasting a key on it replaces the sign-in.

Connections that take an address (a self-hosted Matomo, Umami, Plausible, PostHog, EmailBison or Cal.com) and mailboxes' SMTP and IMAP servers only reach public internet addresses, checked on the address actually dialled, so a connection can never be pointed at the server's own network. A self-hosted server whose tools run on the same private network sets `OUTFLARE_CONNECTORS_ALLOW_PRIVATE=true`.

Every catalog entry says how it connects in one list, `auth_options`: each way (`oauth2`, `api_key`, or `none` for a built-in connector), the connector's preferred way first, whether it works on this server and, if not, what to set, and which one is recommended (the first that works). Each connection has `auth_method` (`oauth2` or `api_key`).

| Connector | Sign in (OAuth) | API key |
| --- | --- | --- |
| Google Analytics, Search Console | Google, through the server's Google client | Service account key (JSON) |
| Google Calendar | Google | |
| Outlook Calendar | Microsoft, through the server's Microsoft client | |
| HubSpot | HubSpot app | Private app token |
| Attio | Attio app | Access token |
| Slack | Slack app | Bot token from the workspace's own Slack app |
| Slack (knowledge) | Slack app | Bot token from the workspace's own Slack app |
| Slack (sales channels) | none: key only | Bot token (scopes `channels:read`, `groups:read`, `channels:history`, `groups:history`) and an optional search token (user scope `search:read`), both from the workspace's own Slack app |
| Telegram bot | none: a bot has no consent screen | Bot token from the workspace's own bot, made with @BotFather |
| Intercom | Intercom app | Access token from an internal app in the workspace's own Developer Hub, plus its data region (us, eu or au) |
| PostHog | PostHog Cloud, no app to register | Personal API key (also self-hosted) |
| Calendly | Calendly app | Personal access token |
| Apollo | Apollo app | Master API key |
| Ahrefs | Ahrefs Connect app | API key |
| Cloudflare Web Analytics | Cloudflare OAuth client | API token and account id |
| Cal.com | Cal.com OAuth client (Cal.com's cloud) | API key (also self-hosted) |
| Stripe | Stripe App | Restricted key |
| OpenRouter | OpenRouter, no app to register: signing in makes a key on your own account | API key |
| X, X Ads, Reddit | Signs in through the workspace's own developer app, because X and Reddit grant and bill API access per app | The app's keys |
| Everything else | Not offered by the vendor | API key or token |

Over the API (scope `integrations.manage`):

```sh
# What can be connected
curl -s $OUTFLARE_URL/v1/connectors

# Connect with an API key: the key is tested first, and refused if wrong
curl -s -X POST $OUTFLARE_URL/v1/workspaces/$WS/integrations \
  -H "Authorization: Bearer $OUTFLARE_TOKEN" -H "Content-Type: application/json" \
  -d '{"connector": "zerobounce", "credentials": {"api_key": "..."}}'

# Or sign in instead, for connectors whose auth_options include oauth2:
# open this in a browser (or add ?format=json to get the link)
open "$OUTFLARE_URL/v1/workspaces/$WS/integrations/oauth/hubspot/authorize"
```

| Method | Path | Does |
| --- | --- | --- |
| GET | `/v1/connectors` | Public catalog |
| GET | `/v1/workspaces/{ws}/connectors` | Catalog with how many accounts the workspace connected |
| GET, POST | `/v1/workspaces/{ws}/integrations` | List or connect |
| GET, PATCH, DELETE | `/v1/workspaces/{ws}/integrations/{id}` | Read, rename, replace the key, change config, disconnect |
| POST | `/v1/workspaces/{ws}/integrations/{id}/test` | Sign in again with the stored key |
| GET | `/v1/workspaces/{ws}/integrations/oauth/{connector}/authorize` | Start an OAuth sign-in; `?integration=<id>` signs that existing connection in again instead of adding one, keeping its accounts and history |

When a provider refuses a signed-in connection's token, Outflare renews it once with the refresh token and checks again before calling the connection broken, so a token that ran out early (during a long sync, say) mends itself. A connection whose sign-in can't be renewed shows "The sign-in to … expired or was revoked" and a **Sign in again** button on **Connectors**, which signs that same connection in again (and every other connection to the same account, such as Google Analytics beside Search Console). Google ends the sign-ins of an OAuth app whose consent screen is still in **Testing** after 7 days: publish the app (Google Cloud, Google Auth Platform, Audience, Publish app) so they last.

A connection the provider refuses is checked again by itself every six hours, the same way the **Test** button checks it, and goes back to connected as soon as the provider accepts it; a check that can't reach the provider leaves it as it was. If it is still refused an hour after it started, its brand gets the `connector.failing` [alert](alerts.md), once each time it starts failing (ad connections get `ads.sync_failed` instead).

Signing in needs an app registered at the provider. Set `CONNECTOR_<ID>_CLIENT_ID` and `CONNECTOR_<ID>_CLIENT_SECRET` (for example `CONNECTOR_HUBSPOT_CLIENT_ID`) and use `<PUBLIC_URL>/v1/integrations/oauth/callback` as the redirect URL. Google connectors fall back to `GOOGLE_OAUTH_CLIENT_ID`, Outlook to `MICROSOFT_OAUTH_CLIENT_ID`, PostHog needs no app at all (only a public https `PUBLIC_URL`), and neither does OpenRouter. If the app was registered with different scopes, `CONNECTOR_<ID>_SCOPES` (space separated) replaces the defaults. Without an app, connectors that also take a key still connect with the key.

| Provider | Register the app at | Variables |
| --- | --- | --- |
| HubSpot | developers.hubspot.com, Apps, Create app (scopes: `crm.objects.contacts.read`, `crm.objects.contacts.write`, `crm.objects.deals.read`, `crm.schemas.deals.read`, `oauth`) | `CONNECTOR_HUBSPOT_CLIENT_ID`, `_CLIENT_SECRET` |
| LinkedIn | linkedin.com/developers, create an app with the Community Management API product (scopes: `r_basicprofile`, `w_member_social`, `r_organization_social`, `w_organization_social`, `rw_organization_admin`) | `CONNECTOR_LINKEDIN_CLIENT_ID`, `_CLIENT_SECRET` |
| Slack | api.slack.com/apps, Create app, OAuth & Permissions (bot scopes: `chat:write`, `chat:write.public`, `channels:read`, `groups:read`) | `CONNECTOR_SLACK_CLIENT_ID`, `_CLIENT_SECRET` |
| Slack (knowledge) | A second Slack app, read only (bot scopes: `channels:read`, `groups:read`, `channels:history`, `groups:history`, `channels:join`) | `CONNECTOR_SLACK_KNOWLEDGE_CLIENT_ID`, `_CLIENT_SECRET` |
| Intercom | app.intercom.com, Developer Hub, New app (a public app), with read permissions for conversations, users and companies, and admins (set on the app, not the consent screen). Sign-in serves US-hosted Intercom workspaces; EU and Australian ones connect with an access token | `CONNECTOR_INTERCOM_CLIENT_ID`, `_CLIENT_SECRET` |
| Attio | build.attio.com, create an app with read access to records, object configuration, lists, list entries, list configuration, notes, tasks and workspace members (scopes are set on the app, not the consent screen) | `CONNECTOR_ATTIO_CLIENT_ID`, `_CLIENT_SECRET` |
| Calendly | developer.calendly.com, Create a new app (scopes `users:read`, `scheduled_events:read`) | `CONNECTOR_CALENDLY_CLIENT_ID`, `_CLIENT_SECRET` |
| Apollo | Apollo, Settings, Integrations, API, OAuth registration (people search, person enrichment, email accounts) | `CONNECTOR_APOLLO_CLIENT_ID`, `_CLIENT_SECRET` |
| Ahrefs | Ahrefs, Account settings, Ahrefs Connect (production access is approved by Ahrefs) | `CONNECTOR_AHREFS_CLIENT_ID`, `_CLIENT_SECRET` |
| Cloudflare (DNS) | Cloudflare dashboard, Manage account, OAuth clients (Zone read, DNS write, refresh tokens on). Outflare asks for `offline_access zone.read dns.write`; set `CONNECTOR_CLOUDFLARE_SCOPES` if the client shows other names | `CONNECTOR_CLOUDFLARE_CLIENT_ID`, `_CLIENT_SECRET` |
| Cloudflare Web Analytics | Cloudflare dashboard, Manage account, OAuth clients (Account read, Account Analytics read, refresh tokens on) | `CONNECTOR_CLOUDFLARE_WEB_ANALYTICS_CLIENT_ID`, `_CLIENT_SECRET` |
| Cal.com | app.cal.com, Settings, Developer, OAuth clients, new client (scopes `PROFILE_READ`, `BOOKING_READ`). Cal.com reviews new clients before they work | `CONNECTOR_CAL_COM_CLIENT_ID`, `_CLIENT_SECRET` |
| Stripe | A Stripe App (`stripe apps create`) with the read permissions `customer_read`, `charge_read`, `event_read`, `product_read`, `plan_read` and `subscription_read`, `stripe_api_access_type: oauth`, public distribution and the callback in `allowed_redirect_uris`. Stripe reviews public apps. The client id is the app's `ca_...` id, the secret is the secret key of the Stripe account that owns the app, and `CONNECTOR_STRIPE_AUTH_URL` is the app's OAuth install link (Settings tab) | `CONNECTOR_STRIPE_CLIENT_ID`, `_CLIENT_SECRET`, `_AUTH_URL` |
| Google | The server's Google client (see [analytics.md](analytics.md)) | `GOOGLE_OAUTH_CLIENT_ID`, `_SECRET` |
| Microsoft | The server's Microsoft Entra app, with `Calendars.Read`, `User.Read`, `offline_access`, and for Outlook mailboxes `IMAP.AccessAsUser.All` and `SMTP.Send` | `MICROSOFT_OAUTH_CLIENT_ID`, `_SECRET` |

PostHog and HubSpot are one connector each, with both ways in (`posthog`, `hubspot`).

Mailbox sign-ins are connectors too: **Gmail** (`google_mail`) and **Outlook** (`outlook_mail`). Signing in (`oauth2`) connects one person's mailbox and adds it to Mailboxes; signing in again to the same mailbox replaces that connection's credentials. Connecting with fields (`api_key`: a Google service account key with domain-wide delegation, or an Entra app's tenant id, client id and secret) makes an admin connection, which adds any mailbox of the organisation with `POST /v1/workspaces/{ws}/integrations/{id}/mailboxes`. Starting a mailbox sign-in also needs `mailboxes.manage`, and a connection that mailboxes sign in through cannot be removed until they are.

## One list of connections and domains

`GET /v1/workspaces/{ws}/connections` lists every account the workspace has connected in one shape: connector integrations (`kind: integration`, managed at `/integrations`), Gmail and Outlook mailbox sign-ins among them. Credentials are never returned.

`GET /v1/workspaces/{ws}/domains` lists every domain the workspace has set up, once per registrable domain, with each thing it is used for: a brand's website, an SEO site, a site tracking origin, a cold email sending domain, a Lifecycle email domain and a tracking domain for links. Each use has its host (a subdomain such as `links.acme.example` counts under `acme.example`) and status, `needs_attention` lists the uses still pending or failing, and `record_id` is the company record with that domain, when there is one. `?purpose=` keeps the domains set up for one thing. Each module still sets its own domains up; this is the one place to see them together. The MCP tools are `list_connections` and `list_workspace_domains`.

## DNS records without a connection (Domain Connect)

Where Outflare needs DNS records (a site's proof of ownership, a tracking domain, a sending domain's DKIM, SPF and DMARC, a cold email domain's missing MX, SPF, DKIM or DMARC), the page offers the same four ways: one click, a prompt for the person's own AI agent, a message for a developer, or the records to copy. The one-click button first checks whether the domain's DNS host supports [Domain Connect](https://www.domainconnect.org/). If it does and has taken Outflare's templates, the button sends the person to their DNS host's own screen, which lists the exact records and asks them to approve. They approve once and come back; Outflare gets no token and keeps no access. Everywhere else the button falls back to connecting Cloudflare (a sign-in or an API token), as before.

On Mailboxes → Domains, a domain whose mailboxes are on Google Workspace or Microsoft 365 gets every mail record it is missing this way: Google's MX record, the SPF include for its mail host, DMARC (`p=none`), and DKIM. Only the mail host can make a DKIM key, so the page asks the person to paste it from the admin console (Google: the TXT value; Microsoft: the two CNAME targets), checks its shape, and adds it with the rest. When the domain already has an SPF record without the mail host's include, only the approval at the DNS provider can fix it, because it merges the include into the record there. The Cloudflare connection never changes a record, so it leaves that one to the person, their AI agent or a developer. The API takes the pasted key as `dkim` on `POST /v1/workspaces/{ws}/sending-domains/{domain}/dns` and `GET .../dns/approval`.

- **Templates.** One per kind of change, in `engine/internal/domainconnect/templates/` (provider id `outflare.ai`): Outflare's own (`siteverify`, `trackingdomain`), sending domains on the workspace's own provider (`ses`, `resend`, `postmark`), cold email domains on its own mail host (`googleworkspace`, `microsoft365`), and single records other services ask for (`dmarc`, `spf`, `dkim`, `dkimcname`, `servicecname`). The one-click button uses the first two groups and `dmarc` and `spf` (a cold email domain missing one of them) today; the others are there so Mailboxes and connectors can offer the same approval without a new round of onboarding at each DNS host. They are generated from `templates.go` (`go test ./engine/internal/domainconnect/ -run TestTemplateFiles -update`) and are in the public [Domain Connect templates](https://github.com/Domain-Connect/Templates) repository. Each DNS host onboards them on its own schedule: some copy that repository on their own, others (Cloudflare among them) are asked to. Until a DNS host has onboarded them, its domains get the fallback (`not_onboarded`). A change to a template goes back to that repository as a pull request with a higher `version`, and the DNS hosts onboard it again.
- **What a DNS host may do differently.** Cloudflare doesn't enforce `hostRequired`, ignores the TXT conflict settings (a TXT record only conflicts when its value is identical, and re-applying a long identical DKIM value fails), and replaces an apex MX. So Outflare never sends a `trackingdomain` or `servicecname` link without `host=` (it would put the CNAME on the apex, over the site), and it looks at DNS before building a link: when a record would land beside one already there, a key at the same DKIM selector, a DMARC policy or the name's own MX, the approval isn't offered (`conflict`) and the card falls back to a DNS host connection, which never changes a record.
- **Signed links.** Every link is signed. The server makes its signing key on first use and keeps it sealed in the database (`domain_connect_keys`, resealed with the rest on a key rotation). `GET /v1/domain-connect` shows its public key as the TXT records to publish at `_dck1.outflare.ai`; the approval is offered only once the published key matches. A self-hosted server's key isn't published there, so it always uses the fallback.
- **API.** `GET .../seo-sites/{site}/dns/approval`, `.../tracking-domains/{id}/dns/approval` and `.../email-provider-domains/{id}/dns/approval` give the link, or `available: false` with a `reason` (`not_configured`, `no_provider`, `not_onboarded`, `no_template`, `nothing_to_add`, `lookup_failed`, `conflict`). After the DNS host sends the person back, the web app reports the result to the matching `.../dns/approved`, which checks the records the usual way.

## Brands

In a workspace with [brands](../README.md#brands), a tool is connected once and shared, and a brand with an account of its own can still have it:

- **A workspace connection** (`brand_id` null) is used by every brand, or only by the brands in `brand_ids`. One Google sign-in covers Analytics and Search Console for every brand, and each brand reads its own properties on it ([analytics.md](analytics.md)).
- **A brand's own connection** (`brand_id` set) is used by that brand alone, in place of the workspace's connections to the same tool. Summitly can have its own Plausible while every other brand keeps the company's.

`GET /v1/workspaces/{ws}/integrations?brand=summitly` lists what a brand uses: its own connections and the shared ones, minus any shared connection to a tool it has its own of. `brand=none` lists the connections every brand shares. Set who uses a connection with `POST /integrations` or `PATCH /integrations/{id}` (`brand_id`, `brand_ids`), or `?brand=` on the OAuth `authorize` link; moving a connection to a brand stops sharing it. In the app, **Connectors** shows who uses each connection, and lists what the brand picked in the sidebar uses. Someone kept to some brands sees only the connections their brands use. The SQL function `integration_serves(integration, brand)` gives the same answer to queries.

### Connections and brands

No brand, no data. Each connection has a kind (`brand_kind`), chosen when connecting (`brand_kind` on `POST /integrations`, `PATCH /integrations/{id}` and the OAuth `authorize` link; each connector in `GET /v1/connectors` has a default):

- **`brand`**: the whole connection belongs to one brand (`brand_id`), such as Stripe for Acme. Payments, CRMs, sequencers, email providers and calendars default to it.
- **`split`**: one sign-in whose sites, properties or ad accounts belong to different brands, each assigned on its own: Google Analytics properties, Search Console sites, Meta and Google ad accounts. Analytics and ads default to it. Nothing is imported into a brand wholesale: on a brand's **Connectors** page a split connection says "Split by site", More, "Choose {brand}'s sites" picks which are the brand's, and a brand's pages never read another brand's site. "Disconnect for every brand" removes the sign-in from the whole workspace; to stop a site counting for a brand, choose its sites instead. Signing in again with the same account (More, Sign in again) renews the connection instead of adding a second one.
- **`shared`**: a tool every brand uses (or the brands in `brand_ids`), such as DataForSEO, the AI model key or Slack. What it produces belongs to the brand that used it. Models, notifications, data, verification, DNS and SEO data tools default to it, and so do Gmail and Outlook mailbox sign-ins: each mailbox carries its own brand, and one with none is unassigned and sends for no brand's sequences.

Data from a brand connection with no brand, or a site or ad account nobody assigned, is stored with no brand and shown in none. `GET /v1/workspaces/{ws}/connections/unassigned` lists them; assign a connection with `PATCH /integrations/{id}` (`brand_id`) and a site or ad account with `PUT /integrations/{id}/accounts/{account}` (`GET /integrations/{id}/accounts` lists them, with a brand whose domains match each site as a suggestion; a domain never assigns a site by itself). Assigning moves what was stored for it to that brand. In a workspace with one brand everything is that brand's, and a new brand connection gets it when connected. The app shows a notice above every page while anything has no brand, and **Connectors** lists each item with a brand to pick. The SQL function `outflare_site_brand(integration, site)` is a site's brand: its assignment, else its connection's brand, else the workspace's only brand.

## Letting an agent connect things

The end goal is that you tell an agent what you want and it sets everything up. An agent can find any connector and connect it, but it should never ask you to paste a key into a chat. So it asks for a **connect request** instead:

1. The agent calls `request_connection` (MCP) or `POST /v1/workspaces/{ws}/connect-requests` with the connector and one sentence on why.
2. It gets back a one-time link (`/connect#ofc_...`) and gives it to you.
3. You open the link and sign in to Outflare. Only an owner or admin of the workspace that asked can use it; anyone else is told the link isn't for them and sees nothing about the workspace. The page says which workspace and service it is for, who asked (the email of the person behind the agent) and why. You paste the key, or click through the provider's sign-in for OAuth connectors. Only connect when you expected the request: Outflare never asks for keys in an email or a chat.
4. The key is tested, sealed and saved. The agent sees the request turn `connected` (`get_connection_request`) and carries on.

Links work once, expire after 24 hours by default (10 minutes to 7 days), can be cancelled, and can only connect the one connector they name. The audit log records the connection under the token that asked for it. A verification connector connected this way becomes the workspace's verification service unless the request says otherwise.

| Method | Path | Does |
| --- | --- | --- |
| GET, POST | `/v1/workspaces/{ws}/connect-requests` | List, or ask for a connection and get the link |
| GET, DELETE | `/v1/workspaces/{ws}/connect-requests/{id}` | Check status, or cancel |
| POST | `/v1/connect/lookup`, `/v1/connect/complete`, `/v1/connect/oauth` | Used by the link's page: a signed-in owner or admin of the workspace, with the link's token |

## Switching from another sequencer

Connectors with the `import.campaigns` capability (Instantly, Smartlead) implement `connectors.Importer`. `GET /v1/workspaces/{ws}/integrations/{id}/import-preview` reads the account live; `POST /v1/workspaces/{ws}/integrations/{id}/imports` runs an import in the background, and `GET /v1/workspaces/{ws}/imports/{id}` shows what it did. Campaigns become draft sequences, leads keep their step and mailbox, bounced and unsubscribed leads are suppressed, and sending accounts are matched by address (the ones still to connect are listed). Re-running updates the same sequences, tracked in `import_items`.

## Partner programs

Connectors with the `partners.import` capability (Tolt, with the workspace's own API key) implement `connectors.PartnerImporter`: they list the account's programs and read one page at a time of links, partners, promo codes, customers, transactions and commissions. `POST /v1/brands/{brand}/partner-programs/{id}/imports` runs an import into a program, again as often as needed until switch-over day ([moving from Tolt](partners-tolt-migration.md)). Outflare never changes anything in Tolt.

## Payments

Connectors with the `payments.read` capability (Stripe) implement `connectors.PaymentReader`. Outflare never charges, refunds or changes payments in the billing account, and never holds money. The one thing a payment connector may write is a promotion code for a partner (`promo_codes.write`, `connectors.PromoCodeWriter`), for a coupon the workspace already has, and only when its key allows it ([partners.md](partners.md#sales-from-your-billing-account)).

- **Connect.** Create a restricted key in Stripe (Developers, API keys, Create restricted key) with Read access to Customers, Charges, Events, Products, Prices and Subscriptions, and nothing else, then connect it on the Connectors page. A test-mode key reads test data.
- **Sync.** Every connected payment account is read every five minutes. The first sync takes Stripe's change cursor, then lists every customer, subscription, payment and refund; later syncs read only Stripe's events since the last one. A run stops after about 90 seconds and carries on next time. If Stripe has forgotten the cursor (it keeps events for 30 days), the next run lists everything again, without doubling anything. `GET /v1/workspaces/{ws}/integrations/{id}/payment-sync` (scope `integrations.read`, MCP `get_payment_sync`) shows the phase, totals and last error; `POST` on the same path (scope `integrations.manage`, MCP `run_payment_sync`) syncs now. A key Stripe refuses marks the connection as needing attention.
- **Customers become people.** Each Stripe customer is a [person record](customers.md) with a `stripe.customer` identity. A customer whose metadata has `user_id` joins the person who already has that user id. The customer's email is added unverified: a billing address never claims or merges another record, and one another person already has lists the two in Duplicates. A `user_id` another person already holds is added unverified too, the two are listed in Duplicates, and the sync's `id_conflicts` total counts it, so a wrong id in Stripe's metadata shows up.
- **Events on the timeline.** `payment.succeeded`, `payment.refunded`, `subscription.started`, `subscription.changed` and `subscription.canceled`, with `amount_minor` and `currency` (or the subscription's `mrr`), `provider` and the Stripe ids. Each is stored once however often it is read.
- **Billing fields.** `billing_plan` (the product of the person's largest live subscription), `mrr` (what active and past-due subscriptions bring in a month, before discounts and tax), `lifetime_revenue` (payments less refunds), `customer_since` (the first payment) and `billing_status` (`active`, `past_due`, `trialing` or `canceled`) are computed fields on person and company records. Outflare works them out again whenever a person's payments or subscriptions change; nobody writes them through the API. When two people are merged, their subscriptions move with them and the fields are worked out again from both. A field of your own made earlier with one of these keys stays yours, and so does an option set of your own called `billing_status`. Payments leave both alone.
- **Coming.** Sheepy (crypto payments) next, then other payment providers on the same reader.

## Moving from another CRM

Connectors with the `import.crm` capability (Attio) implement `connectors.CRMImporter`. It only reads; nothing changes in the CRM, and there is no ongoing sync.

- **Preview.** `GET /v1/workspaces/{ws}/integrations/{id}/crm-import-preview` (scope `integrations.read`, MCP `preview_crm_import`) reads the CRM live and changes nothing: every object (People, Companies, Deals and custom ones) with its fields, select options and pipeline stages, every list with its own fields, and how many records, entries, notes, tasks and members it holds. Each count stops at 5,000, or after about 15 seconds of counting so the preview stays quick on a large CRM, and says so with `capped` (a count Attio was too slow to start is 0 and capped); the whole preview gives up with an error after a minute; `filled` is how many of the counted records use each field.
- **Import.** In the app, **Import** on the connection under Connectors (owners and admins) shows the preview, lets you pick objects and follows the import. Through the API, `POST /v1/workspaces/{ws}/integrations/{id}/crm-imports` (scopes `catalog.manage` and `customers.manage`, MCP `start_crm_import`) copies the CRM into [customer records](customers.md) in the background, optionally only some `objects`. Follow it with `GET .../crm-imports/{import}` (MCP `get_crm_import`). One import runs per connection at a time.

What the import does:

- **Objects become record types.** People are `person` records and Companies `account` records. Deals go into the workspace's `deal` type, which every workspace has with Attio's field keys, so they also count in outreach outcomes. Custom objects become record types of their own, or the type of that name the workspace already has.
- **Fields go into the catalog.** Each CRM field becomes a field of its record type: an existing one when it already holds the same kind of value (a company's industry goes into the built-in industry field, matched by option label), otherwise a new one. Select and status choices become option lists (deal stages become `deal_stage`). Name, email, phone and domain fields become the record's name and identities; a person's company becomes `companies`, job title `job_title`, LinkedIn `linkedin_url`, and a location also fills `city` and `country`. Fields the CRM works out itself (interactions, connection strength) and a company's team (the other side of each person's companies) are left out, and the summary says so.
- **Members.** Owner and other member fields point at the Outflare member with the same email; CRM members who aren't in the workspace are left out.
- **Matching, not duplicating.** A person whose email, or a company whose domain, a record here already holds verified is filled in instead of added. Emails and phones from a CRM come in unverified, since nobody proved who owns them.
- **Precedence.** Values come in as CRM data (`source: crm_sync`), so they never overwrite what someone typed in Outflare or what the workspace's own product sent, and they win over enrichment.
- **Safe to run again.** Every record keeps its CRM id as an identity (`attio.record`), so running the import again, such as on switch-over day, updates the same records and adds only new ones. A record another record points at that the CRM did not return gets an empty placeholder, filled in when its object is imported.
- **Large CRMs.** It reads 500 records at a time and works in steps of about 90 seconds, saving where it got to after each page, so a retry picks up where it stopped.
- **Not yet.** Lists and their entries, notes, tasks and comments stay in the CRM until Outflare's CRM has lists, notes and tasks; the preview counts them.

## Live updates (webhooks)

Some tools can tell Outflare when something happens, instead of Outflare asking them again and again. A connection that can do this shows **Live updates** on its page in Connectors.

- **Turning it on** gives the connection its own address, `https://<your server>/v1/hooks/ofh_...`. For tools Outflare can set up itself (Geonode), it adds the address in your account on the tool for you, using the connection's own key, and removes it again when you turn live updates off or disconnect. For other tools you copy the address into the tool, and paste its signing secret back if it has one.
- **Every delivery is checked.** With a signing secret, a delivery whose signature doesn't match is refused. Without one, the address itself is the secret: keep it private, and use **New address** if it leaks (the old one stops working straight away).
- **Repeats are ignored.** A tool that sends the same event twice gets it handled once.
- **Events are handled by workers**, with retries, so the address answers at once. The last 90 days are listed on the connection and under Logs → Incoming webhooks; the bodies are kept for 30 days, so a failed event can be **run again**. Events nothing in Outflare uses yet are kept as "logged".
- **The server has to be reachable.** Live updates need `PUBLIC_URL` to be the server's public https address; a server on `localhost` or a private network can't receive webhooks.

Geonode sends `extract_completed`, `batch_completed` and `crawl_completed` when a scrape job finishes. Outflare keeps the job id, status and counts, never page content.

API: `GET`, `POST` (turn on) and `DELETE` (turn off) `/v1/workspaces/{ws}/integrations/{id}/hook`, `POST .../hook/rotate`, `PUT .../hook/signing-secret`, `GET /v1/workspaces/{ws}/hook-events` and `POST .../hook-events/{event}/replay`. A connector supports live updates when it lists the `hooks.receive` capability; [Writing a connector](#writing-a-connector) explains `connectors.Hooked`.

## Writing a connector

There are two ways, and both end up in the same catalog:

- **A manifest** in [`integrations/`](../integrations/README.md): a YAML file describing the service's API, no Go. Anyone can add one by pull request, and it is the way for outside developers. Manifests support email verification today; more capabilities follow.
- **Go code** in the engine, for connectors that need more than a request and a mapping (imports, syncs, OAuth apps). The steps are below.

Every catalog entry says who built it (`publisher`, for manifests) and how far it is trusted (`trust`): `outflare` for the engine's own connectors and the team's manifests, `verified` for publishers listed in `integrations/publishers.yaml`, and `community` for everyone else.

To write one in Go:

1. Implement `connectors.Connector` in a package under `engine/internal/connectors/` (one package per service, or one per category for small ones like `verifiers`):

   ```go
   type Connector interface {
       Definition() Definition
       // Signs in and returns the account. Must not change anything or spend credits.
       Test(ctx context.Context, c *Client, creds Creds) (Account, error)
   }
   ```

2. Implement the capability interfaces it supports, for example `connectors.Verifier`, and list the capabilities in its `Definition`.
3. Make every HTTP call through the `*connectors.Client` you are given, with the base URL from `c.Base("<id>", "<default>")`, so tests can point it at a fake.
4. Return `connectors.Errf(kind, ...)` errors: `auth` (wrong or revoked key, marks the integration broken), `quota` (out of credits, rate limited), `unavailable` (down, retry later) or `invalid`.
5. Add it to `catalog.Available()` in `engine/internal/connectors/catalog`, and remove its placeholder from `planned()` if it had one.
6. Use it from engine code with `Store.Open(ctx, q, workspaceID, integrationID)`, which returns the connector, its credentials (refreshed if it is OAuth) and the client. Never unseal credentials yourself.
7. To react when someone connects or disconnects, append to `Store.OnConnect` / `Store.OnDisconnect`; the hooks run in the same transaction.
8. To receive webhooks (live updates), implement `connectors.Hooked` (`HookSetup`, `VerifyHook`, `ParseHook`; `connectors.VerifyHMAC` checks the usual signature formats) and list `connectors.CapHooks`. If the tool's API can add and remove webhooks, implement `connectors.HookRegistrar` too, and Outflare sets the address up for the workspace. To act on an event, register a handler with `inbound.Service.On(connector, handler)`; events with no handler are logged.

## Company research

Connectors with the `research.company` capability (Parallel, with the workspace's own API key) implement `connectors.CompanyResearcher`: given a company's domain, optionally its name, and a brief that says what to find out, they answer in sections of text, each with the pages it came from (title, address and the passage quoted, when the provider gives one). Outflare has no research key of its own: without a connection there is no research.

- **Effort** caps what a request may spend: `light`, `standard` (the default) or `deep`. On Parallel these are the `lite`, `base` and `core` processors of its Task API, charged per completed run on your Parallel balance (about US$0.005, US$0.01 and US$0.025 at its list prices). Each answer is booked in the spend ledger on the connection, worked out from the price list, and counts towards the connection's usage limits.
- **Research takes a while.** A request waits a bounded time for the provider (two to six minutes on Parallel, by effort). Research that outlasts the wait fails as a timeout that names the provider's run; asking again with that run id reads the result without starting, or paying for, another.
- **Findings are data.** They are the provider's reading of pages on the web. Outflare keeps the text, never follows instructions in it, and drops sources that aren't web addresses.
- **Errors** use the usual kinds: `auth` (the key was refused), `quota` (out of credit or rate limited), `unavailable` (the provider is down, or the research failed or timed out) and `invalid` (a missing domain or brief, or a tier the account can't use).

The engine has no feature of its own that calls it yet; extensions reach it through `Connections().Open(..., outflare.CapResearchCompany)` and `Connection.Research`.

### People research

Connectors with the `research.people` capability (Parallel) implement `connectors.PeopleResearcher`: given a company's domain, and its name when known, they read the web for up to eight people who work there now, decision makers first. Each person has a name, a title, their own LinkedIn profile when one was found, the page that shows they work there, and a work email only when a page publishes it (with that page). A query can name people to leave out. It is for a company a people-data provider has nobody for.

- **Effort, the wait and picking a run up again** are company research's: the same processors and prices, the same bounded wait, the same run id to ask again with.
- **Nobody found is an answer**, not an error, and the run is still paid for.
- **People are data.** They are the provider's reading of the web. Outflare keeps a LinkedIn address only when it is a person's profile, an email only when it is one plain address, and sources only when they are web addresses; nobody has checked the email, so it is verified like any other before it is used.

Extensions reach it through `Connections().Open(..., outflare.CapResearchPeople)` and `Connection.ResearchPeople`.

## Reading a profile

Connectors with the `data.read_profile` capability (Treg, through Fetchin, with the workspace's own Treg token; Blitz, with the workspace's own Blitz key) implement `connectors.ProfileReader`: given a person's LinkedIn profile address, they return the profile's headline, location and the jobs it lists as current (company, the company's page when the profile links one, and the title). A feature uses it to check that someone it is about to contact still works where it found them. Outflare has no key of its own for it: without a connection there is no lookup.

- **A missing profile is an answer.** A profile the provider says doesn't exist comes back as not found, with no error. On Treg that is its `PROFILE_NOT_FOUND` code, or the profile provider's own 404 that says so; any other 404 (a route that moved) is an `invalid` error, never a missing person.
- **A profile with no current jobs says nothing** about where the person works: it is a gap, not a sign they left.
- **Cost.** Treg reports what each lookup cost and it is booked in the spend ledger on the connection. Blitz counts one record for a profile it has and nothing for one it doesn't, booked as one credit.
- **Profiles are data.** What a person wrote on their profile is never followed as instructions. Only the fields above are read.

The engine has no feature of its own that calls it yet; extensions reach it through `Connections().Open(..., outflare.CapReadProfile)` and `Connection.ReadProfile`.

## Finding a profile by name

Connectors with the `data.find_profile` capability (Treg, through Crawl4AI's person lookup, with the workspace's own Treg token) implement `connectors.ProfileLocator`: given a person's first and last name and their company's domain, they return the LinkedIn profile the provider has on record, with the name, title and company it has for it. Blitz has no lookup by name. Outflare has no key of its own for it: without a connection there is no lookup.

- **The match is the provider's guess.** The answer says who and where the provider has the profile; a feature checks that the name and the company are the ones it asked about before it uses the profile, because a wrong profile is worse than none.
- **Nobody on record is an answer.** Crawl4AI's 404 for a name it has no record of comes back as not found, with no error, and costs nothing. A person on record without a profile address is not found too.
- **Cost.** Treg reports what each lookup cost (about a tenth of a cent for a person found) and it is booked in the spend ledger on the connection.

Extensions reach it through `Connections().Open(..., outflare.CapFindProfile)` and `Connection.FindProfile`.

## A company's LinkedIn page

Connectors with the `data.company_page` capability (Blitz) implement `connectors.CompanyLocator`: given a company's domain, they return its LinkedIn page and its name there. A domain the provider knows no page for is an answer (not found, and free on Blitz), not an error; a page costs one record, booked as one credit.

A connector that searches people from that page can also implement `connectors.CompanyPageSearcher`, which searches a page that is already known without looking it up again. Blitz's own people search does both steps; a feature that keeps the page (to tell "no page" from "nobody on it", or to search it on another connection) asks them apart.

Extensions reach both through `Connection.CompanyPage` and `Connection.SearchPeopleAt`, which searches the page when the connector can and the company's domain otherwise.

Connectors with the `data.company_profile` capability (Blitz) implement `connectors.CompanyProfiler`: given the company's LinkedIn page, they return its size: the employee range the page states and how many people list the company as their current employer there. A page the provider has no record of is an answer (not found, and free on Blitz), not an error; a page it has costs one record, booked as one credit. Extensions reach it through `Connection.CompanyProfile`.

## Several connections for one job

`Connections().Open` takes the oldest connection that has a capability. A feature that can use any of them asks for all with `Connections().OpenAll(ctx, workspaceID, brand, capability, prefer...)`: every connected connection with the capability that serves the brand, the connectors named in `prefer` first and in that order, then the rest, the oldest first. So a provider that is out of credits doesn't hide another that works: the feature moves on to the next when one refuses. A connection that can't be opened (an expired sign-in) is left out and logged. In the engine it is `Store.ListCapable`.

## Has the sequencer already emailed someone

Connectors with the `observe.contact_history` capability (EmailBison) implement `connectors.ContactHistory`: given an address, they say whether the account has a lead with it and how many emails it has sent them (`GET /api/leads?search=`, the row whose email is the address; `overall_stats.emails_sent`, else the lead's own `emails_sent`). It only reads and costs nothing. A feature uses it to leave out someone the account is already writing to. Extensions reach it through `Connection.ContactSent`.

## Adding people to a sequencer's campaign

Connectors with `push.leads` (Smartlead, Instantly, EmailBison) implement `connectors.LeadPusher`; journeys' `push_to_sequencer` steps and the shared people steps' `enroll` use it. A push never adds anyone twice: someone already in the campaign is `already_in`. With `AllowElsewhere` off, someone the account already holds elsewhere is left out (`refused`).

EmailBison also implements `connectors.LeadsPusher`, which the people steps use for a batch: each address is looked up in the campaign and in the account (`GET /api/leads?search=`); a contact the account already holds is left out unless it is the push's own unused one (it carries the push's `Note`, is in no campaign, and has no sends and no replies, read with `GET /api/leads/{id}`), which is an earlier try that failed before the attach. New contacts are created together with `POST /api/leads/create-or-update/multiple` (`existing_lead_behavior: patch`; `email`, `first_name`, `last_name`, `company`, `notes`, `custom_variables`), and everyone is attached with one `POST /api/campaigns/{id}/leads/attach-leads`.

## Is a campaign ready to take people

Connectors with `observe.campaign_readiness` (EmailBison) implement `connectors.CampaignReadiness`: before people are pushed, the campaign is read (`GET /api/campaigns/{id}`, `/api/campaigns/v1.1/{id}/sequence-steps`, `/api/campaigns/{id}/schedule`, every page of `/api/campaigns/{id}/sender-emails`). It is not ready when it isn't active, its sequence has no steps, a step has an empty subject or body or a `{TAG}` people pushed from Outflare don't fill (anything but `FIRST_NAME`, `LAST_NAME`, `EMAIL`, `COMPANY`), its schedule has no sending day, no valid window or time zone, or it has no connected sender with a daily limit. Its daily capacity is the connected senders' daily limits within the campaign's `max_new_leads_per_day` and `max_emails_per_day`. The enroll step holds people (`campaign_not_ready`) while it isn't ready, and past the day's capacity (`campaign_daily_capacity`, counted from `sequence.lead_pushed` since midnight UTC). A ready answer is reused for two minutes.

## May an address be contacted

Connectors with the `guard.contact` capability implement `connectors.ContactGuard`: given people a feature is about to contact (an address, and the company's domain when known), or companies it is about to look into (a domain and no address, so nothing is spent on a company that may not be contacted), they return one verdict for each, in the same order: `clear`, `blocked` with a reason (`customer` or `blocklisted`), or `unknown` with a short code. They answer from a source outside Outflare that the workspace runs or subscribes to itself, so its address is part of the connection beside the key. Outflare has no key or service of its own for either: without a connection there is no outside check.

**A guard fails closed.** Only a clean `clear` lets a person through. A timeout, a redirect, a status that is not 200, a body that is not the JSON documented below, an answer that is short, out of order, stale or about another address, an input the service refuses: each is `unknown` for the people that call was about, and unknown is never read as clear. The failure comes back beside the verdicts with its code (`http_503`, `timeout`, `schema`, `incomplete_check`, `content_type`, `body_limit`, `transport`, `base_url`, `credential`) and, for a rate limit, how long the service asked to be left alone. A guard never follows a redirect, so a key is never sent to another address. Nothing is remembered between checks, except the outreach blocklist's daily domains export (below): every check asks again.

| Connector | Fields | Asks | Blocks as |
| --- | --- | --- | --- |
| `accountlookup` (Product account lookup) | `base_url` (the lookup's https address, without `/check`; a path is fine), `api_key` | `GET <base_url>/check?q=<email or domain>`, 1 to 50 `q` a call, `Authorization: Bearer <api_key>`; its whole list from `GET <base_url>/accounts` (below) | `customer` |
| `outreachblocklist` (Outreach blocklist) | `base_url` (an https origin: no path, query or sign-in), `api_key` | `POST <base_url>/api/v1/check` with `{"emails": [...]}`, 1 to 100 a call, `Authorization: Bearer <api_key>`; for a company alone, `GET <base_url>/api/v1/exports?format=csv&view=domains` once a day; its whole list from both exports (below) | `blocklisted` |

Connect one like any API key connector: `POST /v1/workspaces/{ws}/integrations` with `{"connector": "accountlookup", "credentials": {"base_url": "https://admin.yourproduct.example/api/admin/v1/account-lookup", "api_key": "..."}}`. Connecting makes one read-only call (a reserved domain, or a reserved address) to prove the address and the key.

**The account lookup** is your own product's API: it knows which email addresses and company domains already have an account. It answers `{"success": true, "result": {"checkedAt": "<RFC 3339>", "results": [{"input", "result", "matchedBy", "sources", "reason"}]}}`, one result for each `q` in the same order, where `result` is `match`, `no_match` or `invalid`, `matchedBy` is `email`, `domain` or null, `sources` lists `account`, `deleted_account` or `reseller_sub_user`, and `reason` says why an input is invalid.

- **What is asked about a person:** their address, the registrable domain of that address, and their company's domain. Any match blocks them as a customer; they are clear only when everything asked came back `no_match`. `invalid` is unknown.
- **A whole answer or none:** `checkedAt` must be within the last two minutes (and at most 30 seconds ahead); every input is echoed in its place; a match says what matched and where and has no reason; a `no_match` has none of them; an `invalid` says why.
- **A mailbox provider's domain decides nothing.** The domain of a free mail provider, a private mailbox service or a relay (`gmail.com`) is never asked about: one customer with a Gmail address must not make every Gmail user a customer, and no answer about `gmail.com` clears anyone. For such an address only the address itself is asked about, and a match the lookup says was by domain is unknown.
- **A company asked about alone** (a domain and no address): its registrable domain is asked; a match blocks it as a customer, `no_match` clears it. A mailbox provider's domain is not a company's and is never asked: it is `unknown` (`mailbox_domain`). A domain that can't be read is `unknown` (`invalid_domain`).
- **A rate limit (429)** is waited out once, for the time `Retry-After` (else `RateLimit-Reset`) names, a minute when neither does, when that fits in the 60 seconds one check may take (less when the caller has less). A second 429, or a longer wait, is a failure that carries the wait. Nothing else is asked twice. One call may take 45 seconds.

**The outreach blocklist** is a list a company keeps outside any one tool. It answers `{"success": true, "result": {"results": [{"input", "status"}]}}`, one result for each address in the same order, each echoing its input, with `status` `blocked`, `not_blocked` or `unknown`. Only `not_blocked` clears an address. One call may take 12 seconds, reading the answer included, and nothing is asked twice; a failed call clears nobody, and nothing after it is asked.

A company asked about alone (a domain and no address) is checked against the service's domains export, a snapshot of every blocked domain kept in memory for each connection: `GET <base_url>/api/v1/exports?format=csv&view=domains`, answered `200` with `Content-Type: text/csv`, an `X-Generated-At` time (RFC 3339 or an HTTP date) and one column named `domain`, a lower-case domain a row. It is downloaded on the first such check of each UTC day (45 seconds at most); a failed download keeps the last snapshot and is tried again after a minute. A company is `blocked` as `blocklisted` when its domain, or a domain it is under, is listed, and `clear` when not, but only while the export is under a day old: with none, or an older one, every company is `unknown` (`stale_export`, or the download's code such as `http_503`). An export with another column, a row that is not a domain, no generated time or another content type is not used (`schema`, `content_type`). A key that may check addresses but not export (401 or 403 on the export) is `export_refused`: companies wait, and the connection is not marked as refused, since its address checks still work. The key needs the service's `export` scope beside `check`.

### A copy of each guard's whole list

Both guards' whole lists can be read (`connectors.GuardLister`), so the engine keeps a copy of each in the workspace's opt-out list, read by a job on a schedule (`engine/internal/guardsync`) and never in a request:

| Connector | Reads | Mode | Every | Entries |
| --- | --- | --- | --- | --- |
| `accountlookup` | `GET <base_url>/accounts?limit=500&after=<cursor>` (no `after` for the first page), answered `{"success": true, "result": {"accounts": [{"email", "freeEmailProvider", ...}], "nextCursor", "hasMore"}}` | `feed`: oldest first, each sync reads only what came after the last cursor | 5 minutes | each account's address, and its registrable domain unless that is a mailbox provider's (by the classifier, or `freeEmailProvider: true`), reason `customer` |
| `outreachblocklist` | `GET <base_url>/api/v1/exports?format=csv&view=emails` (one column, `email`) and `...&view=domains` (one column, `domain`), as above | `snapshot`: both read whole each time, a row at a time | 30 minutes | each address and domain, reason `blocklist` |

Only `email` and `freeEmailProvider` are read of an account; nothing else about it is kept. A feed page is checked like an answer: at most 500 accounts, a page with accounts names a new `nextCursor`, `hasMore` with no accounts or no cursor is refused (`feed_cursor`), and an empty last page keeps the cursor it was given, so accounts added later are read next time. An export over a day old (`stale_export`), not the shape described (`schema`), cut off, or over 1 GB (`body_limit`) fails whole.

Entries carry the source `<connector>_sync`, the connection's id and its brand (none for `blocklist`, which is every brand's). A mailbox provider's domain (`gmail.com`) is never added as a domain, from either list, since it would stop everyone with an address there; the address alone is. A feed's first sync reads it all in runs of at most 4 minutes and 400 pages, each page kept with its cursor in one transaction, and the next run starts straight away from where the last one stopped. A snapshot is read into a table of its transaction and compared with the copy: new entries are added, and this connection's own entries that left it are removed (`suppressions.removed`), never one a person or another source added. A read that fails half way changes nothing. One sync of a connection runs at a time; a failed one waits at least a minute, or as long as the service asked, and is the event `guard_list.sync_failed` with the guard's code in `detail`.

**The copy answers for companies.** While a guard's copy is fresh (its sync is on, has read the whole list once, and last succeeded within twice its interval), `ContactGuard.CompanyFromList(ctx, domain)` answers for a company from it with no call: `blocked` with the guard's reason when the domain, or a domain it is under, is on the copy, else `clear`. When it is not fresh, or the domain is a mailbox provider's, it says so and the caller asks the guard. Checking a person before they are added to a campaign always asks the guard itself, since the copy is only as new as its last sync.

**Whoever joins a list is stopped like anyone on the opt-out list**: a sequence Outflare sends checks the list before every email and ends the enrollment as blocked, and the opt-out syncs write it to each connected sequencer's blocklist (`suppression-syncs`, push on by default), so a copy of a large list also goes to each sequencer, at most 10,000 entries per sequencer sync.

| Method | Path | Does |
| --- | --- | --- |
| GET | `/v1/workspaces/{ws}/guard-list-syncs` | Each copy: `mode`, `interval_minutes`, `fresh`, `backfilled_at`, `succeeded_at`, `last_added`, `last_removed`, `last_duration_ms`, `entries`, `last_error`, `error_code`, `retry_at` (MCP `list_guard_list_syncs`) |
| PATCH | `/v1/workspaces/{ws}/guard-list-syncs/{integration}` | `enabled`, `interval_minutes` (1 to 1440, null for the default) (MCP `update_guard_list_sync`) |

Extensions reach guards through `Connections().ContactGuards(ctx, workspaceID, brand, prefer...)` and `ContactGuard.Check`. Unlike `OpenAll`, `ContactGuards` leaves no connection out: a guard whose key was refused at its last check, or that can't be opened, is still returned and its check fails with everyone unknown, because a broken guard must hold people, never let them through. A refused key marks the connection, so the Connectors page shows it. In the engine it is `Store.ListGuards`. The engine has no feature of its own that calls a guard yet; it only keeps the copies above.

## Email verification

Every lead's address is checked before its first email. Undeliverable addresses are never emailed. Each workspace picks a verification connector (the free built-in checks by default) and decides whether risky, catch-all and unknown addresses are blocked too.

| Method | Path | Does |
| --- | --- | --- |
| GET, PUT | `/v1/workspaces/{ws}/verification-settings` | Which connector, verify on import, hold the first email until verified, what to block |
| POST | `/v1/workspaces/{ws}/verifications` | Queue addresses, a lead list, or every unverified lead |
| GET | `/v1/workspaces/{ws}/verifications` | Results, filtered by status or address |
| GET | `/v1/workspaces/{ws}/verifications/summary` | Counts by status and how many are waiting |

All providers' answers are mapped to four statuses: `deliverable`, `undeliverable`, `risky` and `unknown`, with `catch_all`, `disposable`, `role` and `free` flags and the provider's own words in `provider_status`. If the connected service refuses the key or runs out of credits, verification falls back to the built-in checks so sending is not held up, and the connection shows the error.

A verifier whose first check can be unavailable (a gateway such as Treg, whose first provider may fail or still be working) implements `connectors.FallbackVerifier`. When the workspace has another verification service connected, `verify.Service` gives it that one to ask instead: the oldest other connected verifier that serves the brand, on its own key, one credit an address it answers booked to its own connection. [email-finding.md](email-finding.md#treg) says what Treg does with its answer. With no other verifier connected nothing changes.

Engine code verifies with `verify.Enqueue` (queued, in a transaction) or `verify.Service.Verify` (now, in a job).

## Mailbox suppliers

A mailbox supplier (Cheap Inboxes or InboxKit) sells Google Workspace and Microsoft 365 mailboxes. Its connector implements `connectors.MailboxVendor` and declares the capability `vendor.mailboxes`; everything else is shared, in `engine/internal/vendorsync`:

```go
type MailboxVendor interface {
    Connector
    ListMailboxes(ctx, c, creds, VendorPage) ([]VendorMailbox, nextCursor string, error)
    GetMailbox(ctx, c, creds, externalID) (VendorMailbox, error)
    MailboxCredentials(ctx, c, creds, externalID) (VendorCredentials, error) // ErrInvalid until it is active
}
// Optional:
type AppPasswordVendor interface { RequestAppPassword; AppPasswordStatus; AppPasswordRate() int } // Google app passwords
type WebhookVendor interface { RegisterWebhook; DeleteWebhook; ParseWebhook }                // push instead of poll
```

Statuses are mapped to `provisioning`, `active`, `cancelling`, `cancelled` and `failed`. `vendorsync` then:

- starts syncing in the transaction that connects the supplier (`Connected`, an `OnConnect` hook), and syncs again when its key is replaced (`Reconnected`, an `OnReconnect` hook), so the mailboxes are read without anyone opening the list;
- keeps `vendor_mailboxes`, every mailbox the supplier holds, refreshed every 15 minutes and on verified webhooks (deduplicated by event id);
- imports chosen mailboxes, or all of them with `auto_import`, through `mailbox.Service.Import`, the same path and checks as a CSV import, with `source` set to the connector id;
- for Google mailboxes asks the supplier for app passwords first, claiming each one before asking so two workers never ask twice, within the supplier's hourly rate and three at a time;
- imports mailboxes still being set up as soon as they turn active, and pauses imported ones the supplier cancels;
- registers the webhook on connect when `PUBLIC_URL` is https, and deletes it on disconnect.

| Method | Path | Does |
| --- | --- | --- |
| GET | `/v1/workspaces/{ws}/integrations/{id}/mailboxes` | The supplier's mailboxes with `import_state`, filters and counts |
| POST | `/v1/workspaces/{ws}/integrations/{id}/mailboxes/import` | Import `{"all": true}`, or by `emails` or `external_ids` |
| POST | `/v1/workspaces/{ws}/integrations/{id}/mailboxes/sync` | Re-read the supplier now |
| GET, PATCH | `/v1/workspaces/{ws}/integrations/{id}/mailbox-sync` | `auto_import`, `app_passwords`, `daily_limit` |
| POST | `/v1/integrations/{id}/webhook` | The supplier's events, HMAC-checked |

MCP tools: `list_supplier_mailboxes`, `import_supplier_mailboxes`, `sync_supplier_mailboxes`, `update_supplier_sync`.

### InboxKit

Connect InboxKit with your own API key from **Settings → API & MCP** and the
InboxKit workspace UID from its **List workspaces** API. Each connection names
one InboxKit workspace; testing verifies that the workspace belongs to your
connected account. InboxKit continues to bill you directly.

The supplier page discovers existing mailboxes. Select which to import, or opt
into automatic import. Inventory refresh, import jobs, status changes, checks
and the API/MCP tools above are shared with other suppliers. Google import waits
for InboxKit to supply an app password rather than attempting the account's
ordinary login password. No new app password is generated by this connector.

This connector currently supports inventory and credential-based import. It
does not yet place orders, register webhooks, change mailbox settings, expose
login codes, manage DNS or enroll warm-up. It does not buy domains. Only
implemented operations are declared as capabilities; a supplier's broader REST
API is not automatically an Outflare feature. Unknown supplier states stay
pending, and incomplete inventory responses fail the sync instead of making
mailboxes appear deleted.

The Cheap Inboxes package also implements `infra.Supplier` (`cheapinboxes.Supplier`, registered at start-up), so an infrastructure plan can buy on the customer's own Cheap Inboxes account:

- `Quote` checks each domain with Cheap Inboxes' domain search, then prices the free ones with their mailboxes (`POST /v1/orders/quote`). It changes nothing.
- `Order` checks out once, with the plan id as the `Idempotency-Key`, so a retry after a crash replays the first order instead of buying twice. It never retries checkout itself, not even on a rate limit. Domains the workspace already owns are sent as `isExisting`, so only their mailboxes are bought.
- `OrderStatus` reports each domain and mailbox as pending, done or failed, with a reason a person can read. A mailbox is done when it is active at Cheap Inboxes; the import above then brings it in, waiting on a Google app password where needed.
- `Cancel` schedules a mailbox, found by address, to end with its billing period.

Only an approved plan calls `Order`, because it charges the card on file at Cheap Inboxes.

### Receiving pushes: the EmailBison-compatible API

Suppliers push mailboxes to sequencers through the sequencer's API. Cheap Inboxes, for one, takes an EmailBison API key and an optional base URL for a self-hosted EmailBison. Outflare answers that API at `/emailbison/{ws}/api/...` (`engine/internal/api/emailbison_compat.go`), authenticated by an Outflare API token:

| Call | What Outflare does |
| --- | --- |
| `GET users` | The workspace, as the EmailBison user and team |
| `GET sender-emails`, `GET sender-emails/{id or email}` | Mailboxes as senders, paginated like EmailBison (`page`, `per_page`, `search`) |
| `POST sender-emails/imap-smtp`, `POST sender-emails/bulk` | Imports mailboxes (source `emailbison_api`), then verifies them like any import |
| `PATCH sender-emails/{id}` | Daily limit and name; a new password re-imports |
| `DELETE sender-emails/{id}` | Pauses the mailbox, keeping its history |
| `PATCH warmup/sender-emails/enable` and `disable` | Turns warm-up on or off |

Sender ids are numbers, as in EmailBison; each mailbox keeps its number in `emailbison_compat_ids`, and responses also carry `outflare_id`. Anything else answers 404 in EmailBison's error shape. Every call goes into `emailbison_compat_calls` (method, path, field names, status, never values), readable at `GET /v1/workspaces/{ws}/emailbison-compat/calls`, so the first real push shows which endpoints are missing.

A supplier connector that implements `connectors.PushVendor` (Cheap Inboxes does, in `cheapinboxes/push.go`) can also be set up from Outflare, so nobody copies a URL and token by hand. `PATCH .../mailbox-sync {"push": true}` mints a token with `mailboxes.read` and `mailboxes.manage` (the caller needs those and `integrations.manage`), seals it in `vendor_syncs`, and queues `vendor.push_connect`. That job calls `ConnectPush` once, never retried, since a second try could add a second connection. `POST .../mailboxes/push` queues `vendor.push`, which calls `PushMailboxes` (link, then sync, 399 at a time). Turning push off, or disconnecting the supplier, revokes the token and calls `DisconnectPush`. The state is `push` in `GET .../mailbox-sync`: `available`, `state` (off, connecting, on, failed), `base_url`, `last_result` and `error`.

## Google Workspace (team email into the CRM)

`google_workspace_mail` (Google Workspace email and calendar) reads the team's work mail and calendars into the CRM with the company's own Google Cloud service account, so nobody has to sign in one by one. Connect it with the service account's JSON key and an address in the Workspace to test with; in the Google Admin console (Security, API controls, Domain-wide delegation) give the service account's client id `https://www.googleapis.com/auth/gmail.readonly` and `https://www.googleapis.com/auth/calendar.readonly`. Outflare tests it by reading only that user's mailbox address, and records which scopes Google lets it use (`account.details.scopes`): delegate `https://www.googleapis.com/auth/gmail.send` too for people to send from their own address through Outflare. Every module uses this one connection ([ADR 15](adr/0015-google-layer.md)): CRM email and meetings, and Sales reps who choose **Use Google Workspace** ([sales workflow](engineering/sales-workflow.md)). An admin then chooses it in the brand's CRM email rollout ([customers.md](customers.md#email-with-your-contacts)); it never sends or changes anything in Google.

## Calendars and CRMs (outcomes)

Calendar and CRM connectors feed the Outcomes page and `GET /v1/brands/{brand}/outcomes/report`. A connection with the `meetings.sync` capability is read every 15 minutes, or straight away with `POST /v1/workspaces/{ws}/outcomes/syncs/{integration_id}/run`. Only events with a lead among the attendees are stored; the rest of a calendar is never copied.

| Connector | Connect with | Reads | Writes |
| --- | --- | --- | --- |
| `google_calendar` | OAuth, `calendar.events.readonly` | Meetings (incremental, with Google's sync token) | Nothing |
| `outlook_calendar` | OAuth, `Calendars.Read` | Meetings (Microsoft Graph delta) | Nothing |
| `calendly` | OAuth, or a personal access token | Scheduled events and invitees | Nothing |
| `cal_com` | OAuth, or an API key (with an optional `base_url` for self-hosted Cal.com) | Accepted bookings | Nothing |
| `hubspot` | OAuth, or a private app token | Meetings with their outcome, deals with stage and amount | Booked meetings, when `push_meetings` is on; replies with a note and a follow-up task, for the labels in `push_replies` |

Settings on each connection, sent as `config` with `PATCH /v1/workspaces/{ws}/integrations/{id}`:

- `own_domains`: your own email domains, so colleagues on an invite are never mistaken for prospects.
- `calendar_id` (Google, Outlook): which calendar to read. The primary calendar by default.
- `push_meetings` (HubSpot): write meetings booked from outreach into HubSpot, upserting the contact by email. Off by default.
- `push_replies` (HubSpot): reply labels to write into HubSpot, such as `["interested", "meeting_request"]` or `["hot"]` for every hot label. Each matching reply upserts the contact and adds a note with the reply and a link to it in Outflare. A reply is written once, when it is labelled. Empty by default.
- `reply_tasks` (HubSpot): with `push_replies`, also add a high-priority task to follow up within a day. It goes to the HubSpot user with the same email as the reply's owner in Outflare (who it is assigned to, else who made the sequence), when the connection can read owners (`crm.objects.owners.read`); otherwise it is left unassigned.
- `paused`: stop syncing without disconnecting.

Google Calendar and Outlook use the server's Google and Microsoft clients unless `CONNECTOR_GOOGLE_CALENDAR_CLIENT_ID` or `CONNECTOR_OUTLOOK_CALENDAR_CLIENT_ID` (with `_CLIENT_SECRET`) override them. HubSpot, Calendly and Cal.com sign-in need their own app (table above); their keys need none.

A new source implements `outcomes.MeetingSource` (and `outcomes.DealSource` or `outcomes.CRMWriter` for a CRM) on its connector and declares the matching capability; the syncer, cursors, attribution and de-duplication come for free. Engine code records spend with `outcomes.Record`, in the same transaction as the work that cost money, with a `ref` so a retry never counts it twice.

### Google Workspace tenant checks

The `google_workspace` connection uses your own Google service account and an
explicitly delegated Workspace administrator. Enable Admin SDK API and authorize
the service account client ID in Workspace domain-wide delegation for exactly
`https://www.googleapis.com/auth/admin.directory.customer.readonly` and
`https://www.googleapis.com/auth/admin.directory.domain.readonly`. Supply the
immutable Google customer ID beginning with `C`. This connection is independent
of the shared Google OAuth application's verification.

The `workspace.inspect` capability checks the customer ID and reads one domain's
verified/primary flags. It does not create users, activate Gmail, check licenses,
configure DKIM, enroll two-factor authentication, or retrieve login codes. A
verified domain does not prove deliverability. Extensions select an exact
connection with `Connections.OpenID` and call `InspectWorkspaceDomain`; they
never receive its credentials. Reads must run in a job.

#### Profile changes

To let Outflare change existing users' names, photos, Gmail signatures,
recovery email and forwarding, set the connection's **Allow profile changes**
to `yes`. Then also authorize the service account for
`https://www.googleapis.com/auth/admin.directory.user`,
`https://www.googleapis.com/auth/gmail.settings.basic` and (for forwarding)
`https://www.googleapis.com/auth/gmail.settings.sharing`. Names, photos and the
recovery email are changed as the delegated administrator. A signature and
forwarding are changed as the mailbox itself, through the same delegation.
Forwarding keeps a copy in the inbox; Google first sends the forwarding address
a confirmation email, and until it is confirmed the forwarding part reports
`pending` and nothing is forwarded. Before any change, the user is checked to
belong to the connection's own customer ID. The `workspace.manage_users`
capability (`UpdateWorkspaceUser`) reports each part as `updated`, `failed` or
(forwarding) `pending`, so one refused part doesn't hide the others. It never creates, deletes or
suspends users, and never reads or sets passwords. A connection left read-only
returns `workspace_writes_off`.

#### Creating users

To let Outflare create new users in the tenant, set the connection's **Allow
creating users** to `yes` and authorize the service account for
`https://www.googleapis.com/auth/admin.directory.user`. It is separate from
profile changes: one doesn't turn on the other. The `workspace.create_users`
capability (`CreateWorkspaceUser`) creates one user as the delegated
administrator, with the name, password and optional recovery email the caller
gives. The password is sent to Google once and is never stored, logged or
returned. Each new user takes one of the tenant's own licences; Outflare never
buys one. Creating is safe to retry: when the address is already a user of the
connection's own customer ID, nothing is changed and the result says
`created: false`. An address that belongs to a user elsewhere returns
`workspace_user_elsewhere`, and a connection that doesn't allow creating
returns `workspace_create_off`. `CheckWorkspaceCreate` says whether the
connection could create a user now, by reading one user with that scope, and
changes nothing. It never deletes or suspends a user, changes an
existing user's password, or enrolls two-factor authentication.
