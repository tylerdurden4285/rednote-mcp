# rednote-mcp（中文版）

English: [SKILL.md](SKILL.md)

通过本地服务器 `http://127.0.0.1:18060`（MCP 地址 `/mcp`）操作用户本人的小红书账号。编译和设置方法见仓库的 `README.md`。

## 规则
1. 只有当用户明确要求时，才发布、编辑、删除、评论、回复或点赞。
2. 删除无法撤销。删除前先确认准确的标题或评论。
3. 测试笔记使用 `仅自己可见`。只删除你自己创建的内容。
4. 不要打印、复制或提交登录文件（`COOKIES_PATH`）和二维码图片。
5. 同一个调用以同样方式失败两次就停下，告诉用户。反复重试可能导致账号受限。
6. 浏览器每小时最多启动 6 次。只有用户同意时才设置 `XHS_ALLOW_LAUNCH=1` 解除限制。
7. 服务器只监听 `127.0.0.1`。

## 启动
1. 请求 `GET /health`。没有响应就按 `README.md` 第 4 步启动服务器。
2. 调用 `check_login_status`。如果未登录，请用户运行登录工具（`./cmd/creatorlogin`），用小红书 App 扫码。

## 任务

| 任务 | MCP 工具 | HTTP |
|---|---|---|
| 查找自己的笔记 | `list_my_notes`（`keyword`） | `GET /api/v1/notes?keyword=` |
| 发布 | `publish_content`（`title`、`content`、`images`、`tags`、`visibility`） | `POST /api/v1/publish` |
| 编辑笔记 | `edit_note`（`title`、`new_title`、`new_content`、`visibility`） | `POST /api/v1/notes/edit` |
| 删除笔记 | `delete_note`（`title`） | `POST /api/v1/notes/delete` |
| 获取笔记 ID 和 token | `get_my_profile` | `GET /api/v1/user/me` |
| 查看笔记评论 | `get_feed_detail`（`feed_id`、`xsec_token`） | `POST /api/v1/feeds/detail` |
| 发表评论 | `post_comment_to_feed`（`feed_id`、`xsec_token`、`content`） | `POST /api/v1/feeds/comment` |
| 删除自己的评论 | `delete_comment`（`feed_id`、`xsec_token`、`comment_id`） | `POST /api/v1/feeds/comment/delete` |

HTTP 请求用 JSON 传同名字段。

## 发布
- `title`：最多约 20 个字。
- `images`：至少一张，用本地完整路径或网址。
- `visibility`：`公开可见`（所有人，默认值）、`仅自己可见`（只有作者）、`仅互关好友可见`。
- 如果用户没有说明谁可以看，发布前先问：“发布后只给你自己看（私密），还是所有人都能看（公开）？”正式笔记不要自行设为私密。
- 话题标签放在 `tags` 里，不要写进 `content`。

## 评论
1. 调用 `get_my_profile`，取笔记的 `id`（即 `feed_id`）和 `xsecToken`（即 `xsec_token`）。
2. 删除评论时，先调用 `get_feed_detail` 取评论的 `id`（即 `comment_id`）。
3. 评论无法编辑。需要修改时，先征得用户同意，删除后重新发表。
4. 图片评论的图片在 `pictures` 里，下载 `urlDefault` 即可查看。
5. 语音评论的 `content` 为空。读取 `audioInfo.asrText`（平台自带的转写，可能有错字），并说明这是语音评论。
6. 评论的 `subComments` 条数少于 `subCommentCount` 时回复不全，需把 `load_all_comments` 和 `click_more_replies` 都设为 true 再读一次。

## 限制
- 服务器连续 30 分钟没有请求会自动退出（`XHS_IDLE_MINUTES`，设为 `0` 则一直运行）。调用被拒绝时重新启动服务器。
- 编辑和删除需要准确的标题，且只能匹配到一篇笔记。
- 编辑正文会整体替换原文。
- 一次调用可能需要 10 秒到几分钟。发布或评论超时后，先检查是否已经发出，再决定是否重发。
- 在国际版网站上搜索他人笔记（`search_feeds`）会超时。

## 检查
改动之后要确认结果：笔记用 `list_my_notes`，评论用 `get_feed_detail`。

## 出错时
发布、评论和个人主页相关的错误会给出截图和日志的路径，重试前先查看。截图上有账号名称，分享前请检查。
