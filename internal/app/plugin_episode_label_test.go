package app

import (
	"testing"

	"douyin/internal/media"
	"douyin/internal/plugin"
)

func TestPluginEpisodeShortUsesUniformCodePrefix(t *testing.T) {
	cases := []struct {
		item plugin.EpisodeItem
		want string
	}{
		{plugin.EpisodeItem{Number: 1, Title: "第1季 第1集 事故"}, "第1季 第1集"},
		{plugin.EpisodeItem{Number: 3, Title: "第3集 标题"}, "第3集"},
		{plugin.EpisodeItem{Number: 1, Title: "S01E01"}, "S01E01"},
		{plugin.EpisodeItem{Number: 11, Title: "S01E11 发现杜翠雀的秘密"}, "S01E11"},
		{plugin.EpisodeItem{Number: 2, Title: "E02 事故"}, "E02"},
		{plugin.EpisodeItem{Number: 3, Title: "第3集 标题"}, "第3集"},
		{plugin.EpisodeItem{Number: 7, Title: "很长的章节标题超过八个字"}, "7"},
		{plugin.EpisodeItem{Number: 8, Title: "短标题"}, "短标题"},
	}
	for _, tc := range cases {
		if got := pluginEpisodeShort(tc.item, 0); got != tc.want {
			t.Fatalf("pluginEpisodeShort(%+v) = %q, want %q", tc.item, got, tc.want)
		}
	}
}

func TestPluginHistoryEpisodeBadgeNormalizesOldLabels(t *testing.T) {
	cases := []struct {
		entry plugin.HistoryEntry
		want  string
	}{
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 1, EpisodeTitle: "E01 事故 · 0%"}, "第1季 第1集 事故 · 0%"},
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 105, EpisodeTitle: "E105 出发前跟你们说些事 · 61%"}, "第1季 第105集 出发前跟你们说些事 · 61%"},
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 1, EpisodeTitle: "E01 第 1 集 · 0%"}, "第1季 第1集 · 0%"},
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 1, EpisodeTitle: "S01E01 事故 · 23%"}, "第1季 第1集 事故 · 23%"},
		{plugin.HistoryEntry{ContentKind: "tv", EpisodeNum: 1, EpisodeTitle: "第1季 第1集 事故 · 23%"}, "第1季 第1集 事故 · 23%"},
		{plugin.HistoryEntry{ContentKind: "tv", EpisodeNum: 2, EpisodeTitle: "第2集 · 已看"}, "第2集 · 已看"},
		{plugin.HistoryEntry{ContentKind: "series", EpisodeNum: 1, EpisodeTitle: "E01 第 1 集 · 0%"}, "第1季 第1集 · 0%"},
		{plugin.HistoryEntry{ContentKind: "movie", EpisodeNum: 1, EpisodeTitle: "电影"}, "电影"},
	}
	for _, tc := range cases {
		if got := pluginHistoryEpisodeBadge(tc.entry); got != tc.want {
			t.Fatalf("pluginHistoryEpisodeBadge(%+v) = %q, want %q", tc.entry, got, tc.want)
		}
	}
}

func TestPluginKindLabelsForEmbyKinds(t *testing.T) {
	cases := map[string]string{
		"movie":       "电影",
		"anime_movie": "动画电影",
		"documentary": "纪录片",
		"tv":          "电视剧",
		"series":      "电视剧",
		"episode":     "电视剧",
		"anime":       "动漫",
		"variety":     "综艺",
		"boxset":      "合集",
	}
	for kind, want := range cases {
		if got := pluginKindLabel(kind); got != want {
			t.Fatalf("pluginKindLabel(%q) = %q, want %q", kind, got, want)
		}
	}
}

func TestPluginEmbeddedSubtitleMatching(t *testing.T) {
	subs := []media.SubtitleTrack{
		{TrackNum: 1, Language: "de", Label: "Deutsch"},
		{TrackNum: 2, Language: "zh-Hans", Label: "简体中文 · Simplified"},
		{TrackNum: 3, Language: "en-GB", Label: "English · British"},
		{TrackNum: 4, Language: "de", Label: "Deutsch 2"},
	}
	if got := pluginFindEmbeddedSubtitle(subs, plugin.SubtitleTrack{Lang: "chi", Label: "简体中文"}); got != 2 {
		t.Fatalf("Chinese match = %d, want 2", got)
	}
	if got := pluginFindEmbeddedSubtitle(subs, plugin.SubtitleTrack{Lang: "eng", Label: "英语（英国）"}); got != 3 {
		t.Fatalf("English match = %d, want 3", got)
	}
	if got := pluginFindEmbeddedSubtitle(subs, plugin.SubtitleTrack{Lang: "ger", Label: "德语"}); got != 1 && got != 4 {
		t.Fatalf("German match = %d, want 1 or 4", got)
	}
	if got := pluginFindEmbeddedSubtitle(subs, plugin.SubtitleTrack{Lang: "jpn", Label: "日语"}); got != 0 {
		t.Fatalf("unmatched language = %d, want 0", got)
	}
}

func TestPluginPickInitialSubtitleTrustsPluginDefault(t *testing.T) {
	tracks := []plugin.SubtitleTrack{
		{ID: "de", Lang: "ger", Label: "德语", URL: "https://example.test/de.srt"},
		{ID: "en", Lang: "eng", Label: "英语", URL: "https://example.test/en.srt", Default: true},
		{ID: "zh", Lang: "chi", Label: "简体中文", URL: "https://example.test/zh.srt"},
	}
	if got := pluginPickInitialSubtitle(tracks, "zh-Hans"); got != 1 {
		t.Fatalf("plugin default should win over host preference, got %d", got)
	}
	tracks[1].Default = false
	if got := pluginPickInitialSubtitle(tracks, "zh-Hans"); got != -1 {
		t.Fatalf("no language match must leave subtitles off, got %d", got)
	}
	if got := pluginPickInitialSubtitle(tracks, "en"); got != -1 {
		t.Fatalf("host preference must not override plugin language=off, got %d", got)
	}
}
