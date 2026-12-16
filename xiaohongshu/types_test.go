package xiaohongshu

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOnlyNotes 固定「搜索与列表只返回笔记」这条约束。
//
// 取值取自真机走查：搜「露营」+ 图文，23 条里混着 3 条 live_v2 和 2 条 hot_query；
// 换成视频筛选，20 条笔记的 modelType 同样是 note，只是 noteCard.type 变成 video。
func TestOnlyNotes(t *testing.T) {
	t.Run("滤掉直播卡片与搜索热词", func(t *testing.T) {
		feeds := []Feed{
			{ID: "1", ModelType: "note", NoteCard: NoteCard{Type: "normal", DisplayTitle: "山顶露营"}},
			{ID: "2", ModelType: "live_v2"},
			{ID: "3", ModelType: "hot_query"},
			{ID: "4", ModelType: "note", NoteCard: NoteCard{Type: "normal", DisplayTitle: "露营日记"}},
		}

		got := onlyNotes(feeds)

		assert.Len(t, got, 2)
		assert.Equal(t, "1", got[0].ID)
		assert.Equal(t, "4", got[1].ID)
	})

	t.Run("视频笔记不被误伤", func(t *testing.T) {
		feeds := []Feed{
			{ID: "1", ModelType: "note", NoteCard: NoteCard{Type: "video"}},
			{ID: "2", ModelType: "note", NoteCard: NoteCard{Type: "normal"}},
		}

		assert.Len(t, onlyNotes(feeds), 2, "视频与图文的 modelType 同为 note，都要保留")
	})

	t.Run("无标题的笔记要保留", func(t *testing.T) {
		// 平台允许笔记没有标题，这类条目 displayTitle 为空但确实是笔记，
		// 不能跟着非笔记条目一起滤掉
		feeds := []Feed{{ID: "1", ModelType: "note", NoteCard: NoteCard{Type: "normal"}}}

		assert.Len(t, onlyNotes(feeds), 1)
	})

	t.Run("全是非笔记时返回空而不是 nil", func(t *testing.T) {
		got := onlyNotes([]Feed{{ModelType: "hot_query"}})

		assert.NotNil(t, got, "返回空切片，避免调用方拿到 nil 再判空")
		assert.Empty(t, got)
	})
}

// TestCommentVoiceAndReplyFields 固定语音评论和回复关系的解析。
//
// 字段取自真机走查：语音评论的 content 为空，内容在 audioInfo 里（asrText 是
// 平台自带的转写）；回复带 targetComment 指向被回复的评论。
func TestCommentVoiceAndReplyFields(t *testing.T) {
	raw := `{
		"id": "c1", "content": "", "subCommentCount": "2",
		"audioInfo": {"audioId": "a1", "duration": 4610, "asrText": "hello there",
			"playInfo": {"url": "http://example.com/a.mp4"}},
		"subComments": [{"id": "c2", "content": "well said",
			"targetComment": {"id": "c1", "userInfo": {"userId": "u1", "nickname": "Mandy"}}}]
	}`

	var c Comment
	require.NoError(t, json.Unmarshal([]byte(raw), &c))

	require.NotNil(t, c.AudioInfo, "语音评论必须带出 audioInfo，否则看起来像空评论")
	assert.Equal(t, "hello there", c.AudioInfo.AsrText)
	assert.Equal(t, 4610, c.AudioInfo.Duration)
	assert.Equal(t, "http://example.com/a.mp4", c.AudioInfo.PlayInfo.URL)

	require.Len(t, c.SubComments, 1)
	require.NotNil(t, c.SubComments[0].TargetComment)
	assert.Equal(t, "c1", c.SubComments[0].TargetComment.ID)
	assert.Equal(t, "Mandy", c.SubComments[0].TargetComment.UserInfo.Nickname)

	t.Run("图片评论带出图片地址", func(t *testing.T) {
		var pic Comment
		require.NoError(t, json.Unmarshal([]byte(`{"id": "c4", "content": "",
			"pictures": [{"width": 910, "height": 1415, "urlDefault": "http://example.com/d", "urlPre": "http://example.com/p"}]}`), &pic))
		require.Len(t, pic.Pictures, 1)
		assert.Equal(t, "http://example.com/d", pic.Pictures[0].URLDefault)
		assert.Equal(t, 910, pic.Pictures[0].Width)
	})

	t.Run("文字评论不输出空的语音字段", func(t *testing.T) {
		out, err := json.Marshal(Comment{ID: "c3", Content: "hi"})
		require.NoError(t, err)
		assert.NotContains(t, string(out), "audioInfo")
		assert.NotContains(t, string(out), "targetComment")
		assert.NotContains(t, string(out), "pictures")
	})
}
