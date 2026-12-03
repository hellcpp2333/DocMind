package session

import (
	"testing"

	"DocMind/model"
)

func TestToHistory(t *testing.T) {
	tests := []struct {
		name        string
		messages    []*model.Message
		wantUser    []bool   // 期望输出顺序的 IsUser；nil 表示期望空列表
		wantContent []string // 与 wantUser 一一对应的期望内容
	}{
		{
			name:        "empty",
			messages:    nil,
			wantUser:    []bool{},
			wantContent: []string{},
		},
		{
			name: "alternating",
			messages: []*model.Message{
				{Content: "你好", IsUser: true},
				{Content: "你好，有什么可以帮你", IsUser: false},
			},
			wantUser:    []bool{true, false},
			wantContent: []string{"你好", "你好，有什么可以帮你"},
		},
		{
			name: "consecutive user messages keep real roles",
			messages: []*model.Message{
				{Content: "第一条", IsUser: true},
				{Content: "补充一句", IsUser: true},
				{Content: "收到", IsUser: false},
			},
			wantUser:    []bool{true, true, false},
			wantContent: []string{"第一条", "补充一句", "收到"},
		},
		{
			name:        "nil entries skipped",
			messages:    []*model.Message{nil, {Content: "ok", IsUser: false}},
			wantUser:    []bool{false},
			wantContent: []string{"ok"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := toHistory(tc.messages)
			if len(got) != len(tc.wantUser) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.wantUser))
			}
			for i, h := range got {
				if h.IsUser != tc.wantUser[i] {
					t.Fatalf("history[%d].IsUser = %v, want %v", i, h.IsUser, tc.wantUser[i])
				}
				if h.Content != tc.wantContent[i] {
					t.Fatalf("history[%d].Content = %q, want %q", i, h.Content, tc.wantContent[i])
				}
			}
		})
	}
}
