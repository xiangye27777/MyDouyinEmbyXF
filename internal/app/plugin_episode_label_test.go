package app

import (
	"testing"

	"douyin/internal/plugin"
)

func TestPluginEpisodeShortUsesUniformCodePrefix(t *testing.T) {
	cases := []struct {
		item plugin.EpisodeItem
		want string
	}{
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
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 1, EpisodeTitle: "E01 事故 · 0%"}, "S01E01 事故 · 0%"},
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 105, EpisodeTitle: "E105 出发前跟你们说些事 · 61%"}, "S01E105 出发前跟你们说些事 · 61%"},
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 1, EpisodeTitle: "E01 第 1 集 · 0%"}, "S01E01 · 0%"},
		{plugin.HistoryEntry{ContentKind: "episode", EpisodeNum: 1, EpisodeTitle: "S01E01 事故 · 23%"}, "S01E01 事故 · 23%"},
		{plugin.HistoryEntry{ContentKind: "series", EpisodeNum: 1, EpisodeTitle: "E01 第 1 集 · 0%"}, "S01E01 · 0%"},
		{plugin.HistoryEntry{ContentKind: "movie", EpisodeNum: 1, EpisodeTitle: "电影"}, "电影"},
	}
	for _, tc := range cases {
		if got := pluginHistoryEpisodeBadge(tc.entry); got != tc.want {
			t.Fatalf("pluginHistoryEpisodeBadge(%+v) = %q, want %q", tc.entry, got, tc.want)
		}
	}
}
