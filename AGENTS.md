# Instructions for AI agents

Setup, settings and endpoints are in [README.md](README.md). These rules apply whenever you operate the server on someone's account.

## Strict rules
1. Publishing, editing, deleting, commenting, liking and replying act publicly on a real account. Do them only when the user asked for that exact action.
2. Before deleting or editing, call `list_my_notes` and confirm the exact title. Deletion cannot be undone. Never delete a post to "clean up" unless the user asked.
3. Test posts use visibility `仅自己可见` (only the author). Remove only posts you created yourself.
4. Never print, copy or commit the session file (`COOKIES_PATH`) or QR images.
5. Do not call `delete_cookies` unless the user asked to log out.
6. If a call fails twice the same way, stop and tell the user. Do not loop: repeated browser starts and retries can get the account restricted.
7. Set `XHS_ALLOW_LAUNCH=1` only with the user's approval.
8. Keep the server on `127.0.0.1`. Exposing it needs `AUTH_TOKEN` and the user's approval.

## Login
- Check first with `check_login_status`. Do not start a login while logged in.
- Recommend a visible window: the user runs the login helper (`./cmd/creatorlogin`) on their desktop and scans the QR code with the RedNote app.
- Send a QR image elsewhere (`-shot`) only if the user asks. It expires quickly.

## Region and VPN
- Outside mainland China set `XHS_CREATOR_HOST=creator.rednote.com`.
- A VPN is optional. If one is used, login and server must go through the same country. Ask the user; do not pick one for them.

## Behaviour to expect
- The server stops itself after 30 minutes without a request (`XHS_IDLE_MINUTES`). A running call is never cut off. If a call is refused, start the server again.
- A call can take minutes and your client may time out first. Check the server log and `list_my_notes` before retrying, or you may publish twice.
- New posts show as under review (`审核中`) for a while; they can still be edited and deleted.
- Before switching the publish tab and uploading, the server closes the cookie popup (or removes it) and any full-screen grey mask, then checks the upload box really takes pictures. A wrong upload box fails at once instead of waiting 180 seconds.
- `edit_note` replaces the whole body.
- When a page runs out of time, the next request gets a fresh browser; the old one closes 15 minutes later so running jobs finish. This happens at most once every 10 minutes. Look for "timed out; the next request gets a fresh browser" in the server log.
- `search_feeds` (other people's posts) is known to time out. Use `list_my_notes` for the user's own posts.
- To see what the browser is doing, restart the server with `-headless=false`.

## Developing
`go build ./... && go vet ./... && go test ./...` before committing. Tests do not touch the real site.
