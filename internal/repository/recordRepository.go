package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"grpc-demo/internal/external/acc"
	"grpc-demo/internal/external/bm"
	"grpc-demo/internal/model"

	recordDomain "grpc-demo/internal/domain/record"
	repoInterface "grpc-demo/internal/interface/repository"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// 確保有實作工具包i18nlang.Service
var _ repoInterface.RecordRepository = (*RecordRepository)(nil)

// RecordRepository 操作記錄資料層結構
type RecordRepository struct {
	accAPI          *acc.Client
	bmAPI           *bm.Client
	recordMainModel model.Message2ManagementRecordMainModel
	recordSubModel  model.Message2ManagementRecordSubModel
}

// NewRecordionRepository 建立語系資料層
func NewRecordionRepository(
	accAPI *acc.Client,
	bmAPI *bm.Client,
	recordMainModel model.Message2ManagementRecordMainModel,
	recordSubModel model.Message2ManagementRecordSubModel,
) *RecordRepository {
	// 回傳語系資料層實例
	return &RecordRepository{
		accAPI:          accAPI,
		bmAPI:           bmAPI,
		recordMainModel: recordMainModel,
		recordSubModel:  recordSubModel,
	}
}

// CountMainRecords 計算main數量
func (r *RecordRepository) CountMainRecords(
	ctx context.Context,
	in *recordDomain.GetRecordInput,
) (int64, error) {
	recordCount, err := r.recordMainModel.CountMainRecords(
		ctx,
		&model.CountMessage2ManagementRecordMainRequest{
			HallID:        in.HallID,
			Func:          in.Func,
			Item:          in.Item,
			Operator:      in.Operator,
			OperatorID:    strconv.FormatUint(in.OperatorID, 10),
			OperatorIP:    in.OperatorIP,
			OperatorLevel: in.OperatorLevel,
			StartDate:     in.StartDate,
			EndDate:       in.EndDate,
			TargetID:      in.TargetID,
		},
	)
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) {
		return 0, err
	}

	return recordCount, nil
}

// GetRecordMain 取操作記錄主資料
func (r *RecordRepository) GetRecordMain(
	ctx context.Context,
	in *recordDomain.GetRecordInput,
) ([]*recordDomain.Main, error) {
	records, err := r.recordMainModel.FindMainRecords(
		ctx,
		&model.FindMessage2ManagementRecordMainRequest{
			HallID:        in.HallID,
			Func:          in.Func,
			Item:          in.Item,
			Operator:      in.Operator,
			OperatorID:    strconv.FormatUint(in.OperatorID, 10),
			OperatorIP:    in.OperatorIP,
			OperatorLevel: in.OperatorLevel,
			StartDate:     in.StartDate,
			EndDate:       in.EndDate,
			TargetID:      in.TargetID,
			Limit:         in.PageSize,
			Offset:        (in.Page - 1) * in.PageSize,
		},
	)
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) || records == nil {
		return nil, err
	}

	return toDomainRecordMainList(records)
}

func toDomainRecordMainList(list []*model.Message2ManagementRecordMain) ([]*recordDomain.Main, error) {
	result := make([]*recordDomain.Main, 0, len(list))

	for _, m := range list {
		d, err := toDomainRecordMain(m)
		if err != nil {
			return nil, err
		}

		result = append(result, d)
	}

	return result, nil
}

func toDomainRecordMain(m *model.Message2ManagementRecordMain) (*recordDomain.Main, error) {
	operatorID, err := strconv.ParseUint(m.OperatorId, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("operator_id 轉換失敗: %w", err)
	}

	var content []map[string]string
	if err := json.Unmarshal([]byte(m.Content), &content); err != nil {
		return nil, fmt.Errorf("content 解析失敗: %w", err)
	}

	return &recordDomain.Main{
		ID:            m.Id,
		HallID:        m.HallId,
		Func:          m.Func,
		TargetID:      m.TargetId,
		Item:          m.Item,
		Content:       content,
		Operator:      m.Operator,
		OperatorID:    operatorID,
		OperatorIP:    m.OperatorIp,
		OperatorTier:  m.OperatorTier,
		OperatorLevel: m.OperatorLevel,
		CreateAt:      m.CreatedAt,
	}, nil
}

// GetRecordSub 取操作記錄子資料
func (r *RecordRepository) GetRecordSub(
	ctx context.Context,
	mainIDs []uint64,
) ([]*recordDomain.Sub, error) {
	recordSubs, err := r.recordSubModel.FindByMainIDs(ctx, mainIDs)
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) || recordSubs == nil {
		return nil, err
	}

	return toDomainRecordSubList(recordSubs)
}

// toDomainRecordSubList 轉換為 domain
func toDomainRecordSubList(list []*model.Message2ManagementRecordSub) ([]*recordDomain.Sub, error) {
	result := make([]*recordDomain.Sub, 0, len(list))

	for _, m := range list {
		d, err := toDomainRecordSub(m)
		if err != nil {
			return nil, err
		}

		result = append(result, d)
	}

	return result, nil
}

// toDomainRecordSub 轉換為 domain
func toDomainRecordSub(m *model.Message2ManagementRecordSub) (*recordDomain.Sub, error) {
	contentMap, err := parseNullableJSONMap(m.Content)
	if err != nil {
		return nil, fmt.Errorf("content 解析失敗: %w", err)
	}

	return &recordDomain.Sub{
		ID:        m.Id,
		MainID:    m.MainId,
		Title:     m.Title,
		Content:   contentMap,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}, nil
}

func parseNullableJSONMap(ns sql.NullString) (*recordDomain.SubContentNode, error) {
	if !ns.Valid || ns.String == "" {
		return nil, nil
	}

	var m recordDomain.SubContentNode
	if err := json.Unmarshal([]byte(ns.String), &m); err != nil {
		return nil, err
	}

	return &m, nil
}

// SetRecordMain 寫入操作記錄資料
func (r *RecordRepository) SetRecordMain(
	ctx context.Context,
	recordData *recordDomain.Main,
) (uint64, error) {
	content, err := json.Marshal(recordData.Content)
	if err != nil {
		return 0, err
	}

	record, err := r.recordMainModel.InsertRecordMain(ctx, &model.CountMessage2ManagementRecordMainRequest{
		HallID:        recordData.HallID,
		Func:          recordData.Func,
		Item:          recordData.Item,
		Content:       string(content),
		Operator:      recordData.Operator,
		OperatorID:    strconv.FormatUint(recordData.OperatorID, 10),
		OperatorIP:    recordData.OperatorIP,
		OperatorTier:  recordData.OperatorTier,
		OperatorLevel: recordData.OperatorLevel,
		TargetID:      recordData.TargetID,
	})
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) || record == nil {
		return 0, err
	}

	recordID, err := record.LastInsertId()
	if err != nil {
		return 0, err
	}

	if recordID < 0 {
		return 0, fmt.Errorf("invalid recordID: %d", recordID)
	}

	return uint64(recordID), nil
}

// SetRecordSub 寫入操作記錄資料
func (r *RecordRepository) SetRecordSub(
	ctx context.Context,
	recordData *recordDomain.Sub,
) error {
	data := model.Message2ManagementRecordSub{
		Id:      recordData.ID,
		MainId:  recordData.MainID,
		Title:   recordData.Title,
		Content: mapToNullString(recordData.Content),
	}

	record, err := r.recordSubModel.Insert(ctx, &data)
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, sqlx.ErrNotFound) || record == nil {
		return err
	}

	return nil
}

// mapToNullString 將 SubContentNode 轉換為 JSON 字串再存入 sql.NullString
func mapToNullString(m *recordDomain.SubContentNode) sql.NullString {
	if m == nil {
		return sql.NullString{Valid: false}
	}

	// 將 struct 序列化為 JSON
	jsonBytes, err := json.Marshal(m)
	if err != nil {
		// JSON 序列化失敗，返回 invalid
		return sql.NullString{Valid: false}
	}

	jsonStr := string(jsonBytes)

	// 檢查是否為空字串 (理論上不會，但保險起見)
	if jsonStr == "" || jsonStr == "{}" {
		return sql.NullString{Valid: false}
	}

	return sql.NullString{
		String: jsonStr,
		Valid:  true,
	}
}

// GetUser 取會員賬號
func (r *RecordRepository) GetUser(
	ctx context.Context,
	id uint64,
) (acc.UserInfo, error) {
	user, err := r.accAPI.GetUser(ctx, acc.UserQuery{
		UserID: id,
		Fields: []string{"sub"},
	})
	if err != nil {
		return acc.UserInfo{}, err
	}

	if len(user) == 0 {
		return acc.UserInfo{}, model.ErrNotFound
	}

	return user[0], nil
}

// GetUsers 取會員賬號
func (r *RecordRepository) GetUsers(
	ctx context.Context,
	ids []uint64,
) ([]acc.UserInfo, error) {
	user, err := r.accAPI.GetUsers(ctx, acc.UsersQuery{
		UserIDs: ids,
		Fields:  []string{"username"},
	})
	if err != nil {
		return []acc.UserInfo{}, err
	}

	return user, nil
}

// GetTopAg 取最高管理者
func (r *RecordRepository) GetTopAg(
	ctx context.Context,
	ids []uint64,
) ([]uint64, error) {
	user, err := r.bmAPI.GetTopAg(ctx, ids)
	if err != nil {
		return []uint64{}, err
	}

	return user, nil
}
