package ai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends"
)

type stubModelStore struct {
	models []model.AIModel
	pref   *model.AIPreference
}

func (s *stubModelStore) ListAIModels(context.Context) ([]model.AIModel, error) { return s.models, nil }
func (s *stubModelStore) GetAIModel(_ context.Context, id int64) (*model.AIModel, error) {
	for i := range s.models {
		if s.models[i].ID == id {
			m := s.models[i]
			return &m, nil
		}
	}
	return nil, nil
}
func (s *stubModelStore) GetDefaultAIModel(context.Context) (*model.AIModel, error) {
	for i := range s.models {
		if s.models[i].Enabled {
			m := s.models[i]
			return &m, nil
		}
	}
	return nil, nil
}
func (s *stubModelStore) GetAIModelByRole(_ context.Context, role string) (*model.AIModel, error) {
	for i := range s.models {
		if s.models[i].Enabled && s.models[i].Role == role {
			m := s.models[i]
			return &m, nil
		}
	}
	return nil, nil
}
func (s *stubModelStore) GetAIPreference(context.Context) (*model.AIPreference, error) {
	if s.pref != nil {
		return s.pref, nil
	}
	return &model.AIPreference{SelectionMode: model.AISelectionAuto}, nil
}
func (s *stubModelStore) SaveAIPreference(context.Context, *model.AIPreference) error { return nil }

func TestGenerateColumnCommentsWithStore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{"role": "assistant", "content": `{"items":[{"columnId":"100","columnComment":"用户名"}]}`},
			}},
		})
	}))
	defer srv.Close()

	store := &stubModelStore{models: []model.AIModel{{
		ID: 1, Name: "test", ModelID: "m", Protocol: model.AIProtocolOpenAI, BaseURL: srv.URL, Enabled: true, Role: model.AIModelRoleFast,
	}}}
	svc, err := ai.NewService(ai.Config{Enabled: true, Impl: ai.ImplNative}, store)
	if err != nil {
		t.Fatal(err)
	}
	items, resolved, err := svc.GenerateColumnComments(context.Background(), ai.ResolveContext{}, "t", "c", ai.ColumnCommentModeComment, "zh", []ai.ColumnCommentInput{
		{ColumnID: "100", ColumnName: "user_name"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || resolved == nil {
		t.Fatalf("items=%+v resolved=%+v", items, resolved)
	}
}

func TestTestModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{"role": "assistant", "content": "ok"},
			}},
		})
	}))
	defer srv.Close()

	svc, err := ai.NewService(ai.Config{Impl: ai.ImplNative}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.TestModel(context.Background(), model.AIModel{
		ModelID: "m", Protocol: model.AIProtocolOpenAI, BaseURL: srv.URL,
	}); err != nil {
		t.Fatal(err)
	}
}
