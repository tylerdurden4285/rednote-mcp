# rednote-mcp

Manage your own RedNote (小红书 / Xiaohongshu) posts from your computer: publish, find, edit and delete them, and post or delete comments.

It runs a small server on your machine that drives a real browser, logged in as you. You can use it two ways:

- **From an AI assistant** (Claude Code or any MCP client), by asking it in plain language.
- **From scripts**, through ordinary HTTP requests.

This is an unofficial tool. RedNote can change its website at any time, and automated activity may break its terms or get an account restricted. Use your own account, go slowly, and decide whether that risk is acceptable.

## What you need

- Linux with a desktop (for the first login).
- [Go](https://go.dev/dl/), at the version in `go.mod` or newer.
- A RedNote account and the RedNote app on your phone, to scan the login QR code.

The first start downloads its own copy of Chromium (about 150–190 MB, once).

## Setup

**1. Build**

```bash
go build -o bin/rednote-mcp .
go build -o bin/rednote-login ./cmd/creatorlogin
```

**2. Choose your settings**

```bash
# Where your login is saved. Treat this file like a password.
export COOKIES_PATH="$HOME/.local/share/rednote-mcp/cookies.json"

# Outside mainland China (posting, comments and search then use rednote.com):
export XHS_CREATOR_HOST=creator.rednote.com
# In mainland China, leave XHS_CREATOR_HOST unset.
```

**3. Log in (once)**

```bash
./bin/rednote-login
```

A browser window opens. Scan the QR code with the RedNote app (if you see a phone number form, click the QR icon in the corner of the login box), then wait. The window closes by itself after your login is saved.

Logging in with a visible window is the easiest way: you can see any extra check RedNote asks for and complete it yourself.

No screen on the machine? The helper still needs a display (a virtual one such as `xvfb-run` should work, but we haven't tried it). Add `-shot qr.png`, copy that image to a screen you can see, and scan it. QR codes expire quickly, and `qr.png` should be deleted afterwards.

**4. Start the server**

```bash
./bin/rednote-mcp                    # in the background, no window
./bin/rednote-mcp -headless=false    # show the browser, useful when something goes wrong
```

Run it with the same settings as step 2.

## Use it with an AI assistant

Any model works (Claude, GPT, Kimi, Qwen, DeepSeek, GLM, local models). The server never talks to a model itself. What matters is the app the model runs in:

**Apps that support MCP.** With the server running, add `http://127.0.0.1:18060/mcp` as an HTTP (streamable HTTP) MCP server. In Claude Code:

```bash
claude mcp add --transport http rednote http://127.0.0.1:18060/mcp
```

Many other apps take a JSON entry like this (key names differ a little between apps):

```json
{ "mcpServers": { "rednote": { "type": "http", "url": "http://127.0.0.1:18060/mcp" } } }
```

**Your own code on an OpenAI-compatible API.** Use an MCP client library to list the server's tools and pass them to the model as function tools, or describe the HTTP requests below as functions.

**Agents that can only run commands.** They can use the HTTP requests below with `curl`.

Then ask for what you want, for example "find my posts about cats" or "publish this photo, visible only to me". Some tool descriptions are in Chinese.

Give the agent the skill in [skills/rednote-mcp](skills/rednote-mcp/SKILL.md), which covers the tools, the steps and the safety rules ([中文版](skills/rednote-mcp/SKILL.zh.md)). If your agent supports skills, copy that folder into its skills directory, for example:

```bash
cp -r skills/rednote-mcp ~/.claude/skills/
```

Agents without skill support can read the same file, or [AGENTS.md](AGENTS.md).

So far this has been tried from Claude Code and with plain HTTP requests only.

## Use it from scripts

| What | Request |
|---|---|
| Am I logged in? | `GET /api/v1/login/status` |
| List or search my posts | `GET /api/v1/notes?keyword=cat` |
| Publish a photo post | `POST /api/v1/publish` |
| Edit a post | `POST /api/v1/notes/edit` |
| Delete a post | `POST /api/v1/notes/delete` |
| Get your profile and posts, with each post's `id` and `xsecToken` | `GET /api/v1/user/me` |
| Read a post and its comments | `POST /api/v1/feeds/detail` |
| Comment on a post | `POST /api/v1/feeds/comment` |
| Delete your comment | `POST /api/v1/feeds/comment/delete` |

```bash
# Publish, visible only to you
curl -X POST http://127.0.0.1:18060/api/v1/publish -H 'Content-Type: application/json' \
  -d '{"title":"hello","content":"my first post","images":["/full/path/photo.png"],"visibility":"仅自己可见"}'

# Edit: "title" is the current title
curl -X POST http://127.0.0.1:18060/api/v1/notes/edit -H 'Content-Type: application/json' \
  -d '{"title":"hello","new_title":"hello again"}'

# Delete (cannot be undone)
curl -X POST http://127.0.0.1:18060/api/v1/notes/delete -H 'Content-Type: application/json' \
  -d '{"title":"hello again"}'

# Comment on a post
curl -X POST http://127.0.0.1:18060/api/v1/feeds/comment -H 'Content-Type: application/json' \
  -d '{"feed_id":"POST_ID","xsec_token":"TOKEN","content":"nice"}'

# Delete your comment (cannot be undone)
curl -X POST http://127.0.0.1:18060/api/v1/feeds/comment/delete -H 'Content-Type: application/json' \
  -d '{"feed_id":"POST_ID","xsec_token":"TOKEN","comment_id":"COMMENT_ID"}'
```

Visibility values: `公开可见` (everyone, the default), `仅自己可见` (only you), `仅互关好友可见` (mutual friends).

## Good to know

- Edit and delete find a post by its **exact title**, and refuse if two posts share it.
- To change who can see a post, send `visibility` to the edit request, for example `{"title":"hello","visibility":"公开可见"}`.
- AI assistants use the `post_comment_to_feed` and `delete_comment` tools for comments.
- Comments cannot be edited, because the RedNote website has no option for it. Delete the comment and post a new one.
- A picture comment carries its images in `pictures` (`urlDefault`), and its `content` can be empty.
- A voice comment has an empty `content`. Its `audioInfo` holds RedNote's own transcript (`asrText`, which can contain mistakes), the length in milliseconds and the audio link.
- A post read returns only some replies. When a comment has fewer `subComments` than its `subCommentCount`, read again with `load_all_comments` and `comment_config.click_more_replies` both true.
- Editing the text **replaces all of it**. Hashtags typed this way may stay plain text.
- Requests are slow (often 10–60 seconds, longer for publishing) because a real browser is doing the work.
- If publishing a picture post fails, a screenshot and a network log are saved in the `rednote-debug` folder of your temp directory, and the error message gives their paths so your AI assistant can read them. The screenshot shows your account name, so check it before sharing.
- The browser can start at most 6 times per hour, to stop retry loops from getting your account flagged. `XHS_ALLOW_LAUNCH=1` lifts this; set it when starting the server.

## Do I need a VPN?

No, not if RedNote loads normally for you. If you do use a proxy or VPN, set it before **both** login and server, and keep the same country each time, because a login that jumps between countries looks suspicious:

```bash
export XHS_PROXY=socks5://127.0.0.1:1080
```

## Settings

| Variable or flag | Meaning | Default |
|---|---|---|
| `COOKIES_PATH` | Saved login file | `cookies.json` in the current folder |
| `XHS_CREATOR_HOST` | `creator.rednote.com` outside mainland China | `creator.xiaohongshu.com` |
| `XHS_PROXY` | Proxy for the browser | none |
| `LISTEN_FDS` (set by systemd) | With a systemd socket unit on the port, the first request starts the server | none |
| `XHS_IDLE_MINUTES` | The server stops itself after this many minutes without a request; `0` keeps it running | `30` |
| `AUTH_TOKEN` or `-token` | Require `Authorization: Bearer <token>` | off |
| `-port` | Listen address | `127.0.0.1:18060` |
| `-headless=false` | Show the browser window | hidden |

## Security

- Your saved login gives full access to your account. Never share it or commit it.
- The server only accepts connections from your own computer and rejects requests sent by other websites.
- If you change `-port` to let other machines connect, set `AUTH_TOKEN` first.

## Status

Checked against a real account on the international site: login status, publish photo post, list/search own posts, edit, delete, post and delete a comment (over HTTP), own profile, notifications, home feed, post detail, user profile, like and unlike a post, like and unlike a comment from notifications, voice and picture comments, starting on the first request through systemd, downloading a video from its direct link.

Not checked: video publishing, replies, favorites, logout, QR login through the API.

Known problem: searching **other people's** posts (`search_feeds`, `/api/v1/feeds/search`) times out on the international site. Searching your own posts works.

## Credits

Built on [xiaohongshu-mcp](https://github.com/xpzouying/xiaohongshu-mcp) by xpzouying and contributors. Apache 2.0; see [LICENSE](LICENSE) and [NOTICE](NOTICE).
