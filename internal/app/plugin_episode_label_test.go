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
