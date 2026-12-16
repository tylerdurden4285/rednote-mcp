---
name: rednote-mcp
description: Use when asked to publish, find, edit or delete RedNote (小红书 / Xiaohongshu) posts, or to post or delete comments, on the user's own account through the rednote-mcp server.
---

# rednote-mcp

中文版：[SKILL.zh.md](SKILL.zh.md)

Operates the user's real RedNote account through a local server at `http://127.0.0.1:18060` (MCP at `/mcp`). Building and settings are in the repository's `README.md`.

## Rules
1. Publish, edit, delete, comment, reply or like only when the user asked for that exact action.
2. Deletion cannot be undone. Confirm the exact title or comment first.
3. Test posts use visibility `仅自己可见` (only the author). Remove only what you created.
4. Never print, copy or commit the saved login file (`COOKIES_PATH`) or QR images.
5. If a call fails twice the same way, stop and tell the user. Retry loops can get the account restricted.
6. Set `XHS_ALLOW_LAUNCH=1` (lifts the 6 browser starts per hour limit) only with the user's approval.
7. Keep the server on `127.0.0.1`.

## Start
1. Check `GET /health`. If nothing answers, start the server as described in `README.md`, step 4.
2. Call `check_login_status`. If logged out, ask the user to run the login helper (`./cmd/creatorlogin`) and scan the QR code.

## Tasks

| Task | MCP tool | HTTP |
|---|---|---|
| Find the user's posts | `list_my_notes` (`keyword`) | `GET /api/v1/notes?keyword=` |
| Publish | `publish_content` (`title`, `content`, `images`, `tags`, `visibility`) | `POST /api/v1/publish` |
| Edit a post | `edit_note` (`title`, `new_title`, `new_content`, `visibility`) | `POST /api/v1/notes/edit` |
| Delete a post | `delete_note` (`title`) | `POST /api/v1/notes/delete` |
| Get post IDs and tokens | `get_my_profile` | `GET /api/v1/user/me` |
| Read a post's comments | `get_feed_detail` (`feed_id`, `xsec_token`) | `POST /api/v1/feeds/detail` |
| Comment | `post_comment_to_feed` (`feed_id`, `xsec_token`, `content`) | `POST /api/v1/feeds/comment` |
| Delete own comment | `delete_comment` (`feed_id`, `xsec_token`, `comment_id`) | `POST /api/v1/feeds/comment/delete` |

HTTP requests take the same field names as JSON.

## Publishing
- `title`: about 20 characters at most.
- `images`: at least one, as full local paths or URLs.
- `visibility`: `公开可见` (everyone, the default), `仅自己可见` (only the author), `仅互关好友可见` (mutual friends).
- If the user has not said who can see the post, ask before publishing, in these words: "Should I post it so only you can see it (private), or so everyone can see it (public)?" Never pick private for a real post on your own.
- Put hashtags in `tags`, not in `content`.

## Comments
1. Call `get_my_profile` and take the post's `id` (this is `feed_id`) and `xsecToken` (this is `xsec_token`).
2. To delete, call `get_feed_detail` and take the comment's `id` (this is `comment_id`).
3. Comments cannot be edited. To change one, ask the user, then delete it and post a new one.
4. A picture comment has its images in `pictures`; download `urlDefault` to look at one.
5. A voice comment has empty `content`. Read `audioInfo.asrText` (RedNote's transcript, which can contain mistakes) and say it was a voice comment.
6. When a comment has fewer `subComments` than its `subCommentCount`, replies are missing. Read again with `load_all_comments` and `click_more_replies` both true.

## Limits
- The server stops itself after 30 minutes without a request (`XHS_IDLE_MINUTES`; `0` keeps it running). If a call is refused, start the server again.
- Edit and delete need the exact title and exactly one matching post.
- Editing the text replaces all of it.
- Calls take 10 seconds to several minutes. If a publish or comment times out, check whether it appeared before sending again.
- Searching other people's posts (`search_feeds`) times out on the international site.

## Check
After a change, confirm it: `list_my_notes` for posts, `get_feed_detail` for comments.

## When something fails
Publishing, comment and profile errors give the paths of a screenshot and a log. Read them before trying again. The screenshot shows the account name, so check it before sharing.
