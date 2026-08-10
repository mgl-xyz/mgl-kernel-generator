package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
)

// BatchAIChatResult 批量 AI 对话执行结果。
type BatchAIChatResult struct {
	Reply          string `json:"reply"`
	TablesPatched  int    `json:"tablesPatched"`
	ColumnsPatched int    `json:"columnsPatched"`
	ModelName      string `json:"modelName,omitempty"`
	ModelID        string `json:"modelId,omitempty"`
}

// BatchAIChat 加载表上下文、调用 AI、应用补丁。
func (s *GenService) BatchAIChat(ctx context.Context, aiSvc *ai.Service, tableIDs []int64, history []ai.BatchChatMessage) (*BatchAIChatResult, error) {
	if err := ValidateTableIDs(tableIDs); err != nil {
		return nil, err
	}
	if aiSvc == nil || !aiSvc.Enabled() {
		return nil, fmt.Errorf("AI 未启用，请在 config.yaml 设置 ai.enabled=true")
	}

	allowedTables := map[int64]struct{}{}
	allowedColumns := map[int64]int64{}
	var contexts []ai.BatchTableContext

	for _, tid := range tableIDs {
		table, err := s.Store.GetGenTableByID(ctx, tid)
		if err != nil {
			return nil, err
		}
		if table == nil {
			return nil, fmt.Errorf("表 %d 不存在", tid)
		}
		allowedTables[tid] = struct{}{}
		table.ApplyOptionsFromJSON()
		cols, err := s.Store.ListColumnsByTableID(ctx, tid)
		if err != nil {
			return nil, err
		}
		ctxItem := ai.BatchTableContext{
			TableID:        strconv.FormatInt(tid, 10),
			TableName:      table.TableName,
			TableComment:   table.TableComment,
			ClassName:      table.ClassName,
			PackageName:    table.PackageName,
			ModuleName:     table.ModuleName,
			BusinessName:   table.BusinessName,
			FunctionName:   table.FunctionName,
			FunctionAuthor: table.FunctionAuthor,
			ParentMenuID:   table.ParentMenuID,
			TplCategory:    table.TplCategory,
		}
		for _, c := range cols {
			allowedColumns[c.ColumnID] = tid
			ctxItem.Columns = append(ctxItem.Columns, ai.BatchColumnContext{
				ColumnID:      strconv.FormatInt(c.ColumnID, 10),
				ColumnName:    c.ColumnName,
				ColumnComment: c.ColumnComment,
				ColumnType:    c.ColumnType,
				JavaType:      c.JavaType,
				JavaField:     c.JavaField,
				IsInsert:      c.IsInsert,
				IsEdit:        c.IsEdit,
				IsList:        c.IsList,
				IsQuery:       c.IsQuery,
				HTMLType:      c.HTMLType,
				DictType:      c.DictType,
			})
		}
		contexts = append(contexts, ctxItem)
	}

	chatResult, resolved, err := aiSvc.BatchChat(ctx, contexts, history)
	if err != nil {
		return nil, err
	}

	tablePatches := toPatchMaps(chatResult.TableChanges)
	columnPatches := toColumnPatchMaps(chatResult.ColumnChanges)
	tablesPatched, columnsPatched, err := s.Store.ApplyAIBatchPatch(ctx, tablePatches, columnPatches, allowedTables, allowedColumns)
	if err != nil {
		return nil, err
	}

	out := &BatchAIChatResult{
		Reply:          chatResult.Reply,
		TablesPatched:  tablesPatched,
		ColumnsPatched: columnsPatched,
	}
	if resolved != nil {
		out.ModelName = resolved.Model.Name
		out.ModelID = resolved.Model.ModelID
	}
	return out, nil
}

func toPatchMaps(items []ai.BatchTableFieldPatch) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if item.TableID == "" || len(item.Fields) == 0 {
			continue
		}
		fields := map[string]any{}
		for k, v := range item.Fields {
			fields[k] = v
		}
		out = append(out, map[string]any{
			"tableId": item.TableID,
			"fields":  fields,
		})
	}
	return out
}

func toColumnPatchMaps(items []ai.BatchColumnFieldPatch) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if item.TableID == "" || item.ColumnID == "" || len(item.Fields) == 0 {
			continue
		}
		fields := map[string]any{}
		for k, v := range item.Fields {
			fields[k] = v
		}
		out = append(out, map[string]any{
			"tableId":  item.TableID,
			"columnId": item.ColumnID,
			"fields":   fields,
		})
	}
	return out
}
