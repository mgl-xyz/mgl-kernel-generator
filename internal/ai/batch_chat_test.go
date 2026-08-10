package ai

import "testing"

func TestParseBatchChatResult(t *testing.T) {
	raw := "```json\n{\"reply\":\"已统一模块名\",\"tableChanges\":[{\"tableId\":\"1\",\"fields\":{\"moduleName\":\"system\"}}],\"columnChanges\":[]}\n```"
	got, err := parseBatchChatResult(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Reply != "已统一模块名" {
		t.Fatalf("reply=%q", got.Reply)
	}
	if len(got.TableChanges) != 1 || got.TableChanges[0].TableID != "1" {
		t.Fatalf("tableChanges=%+v", got.TableChanges)
	}
}
