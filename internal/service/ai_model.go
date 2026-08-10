package service

import (
	"context"

	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
	"github.com/mgl-ee/mgl-kernel-generator/internal/store"
)

type AIModelService struct {
	Store *store.Store
}

func NewAIModelService(st *store.Store) *AIModelService {
	return &AIModelService{Store: st}
}

func (s *AIModelService) List(ctx context.Context) ([]model.AIModel, error) {
	return s.Store.ListAIModels(ctx)
}

func (s *AIModelService) Get(ctx context.Context, id int64) (*model.AIModel, error) {
	return s.Store.GetAIModel(ctx, id)
}

func (s *AIModelService) Create(ctx context.Context, m *model.AIModel) error {
	if m.Role == "" {
		m.Role = model.AIModelRoleGeneral
	}
	if m.Protocol == "" {
		m.Protocol = model.AIProtocolOpenAI
	}
	return s.Store.InsertAIModel(ctx, m)
}

func (s *AIModelService) Update(ctx context.Context, m *model.AIModel) error {
	if m.Role == "" {
		m.Role = model.AIModelRoleGeneral
	}
	return s.Store.UpdateAIModel(ctx, m)
}

func (s *AIModelService) Delete(ctx context.Context, ids []int64) error {
	return s.Store.DeleteAIModels(ctx, ids)
}

func (s *AIModelService) GetPreference(ctx context.Context) (*model.AIPreference, error) {
	return s.Store.GetAIPreference(ctx)
}

func (s *AIModelService) SavePreference(ctx context.Context, pref *model.AIPreference) error {
	if pref.SelectionMode == model.AISelectionFixed && pref.FixedModelID == nil {
		return errFixedModelRequired
	}
	return s.Store.SaveAIPreference(ctx, pref)
}
