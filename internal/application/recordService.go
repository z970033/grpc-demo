package application

import (
	"context"
	"fmt"
	recordDomain "grpc-demo/internal/domain/record"
	"grpc-demo/internal/interface/application"
	"grpc-demo/internal/interface/repository"
	"grpc-demo/pkg/user"
	"strconv"
	"strings"
	"time"
)

// recordServiceImpl 為 RecordService 的 application layer 實作
type (
	recordServiceImpl struct {
		repo               repository.RecordRepository
		setListProviders   map[uint64][]recordDomain.ConfigItem                   // 各模組的操作記錄設定
		directoriesBackEnd map[uint64]map[string]string                           // 各模組的後端字典檔比對項目
		customNodeBuilders map[recordDomain.SubStyle]recordDomain.NodeBuilderFunc // 客製化的節點建構器
	}
)

// compile time 確保實作 application.RecordService
var _ application.RecordService = (*recordServiceImpl)(nil)

// RecordServiceOption 用於注入處理器的 functional option
type RecordServiceOption func(*recordServiceImpl)

// WithSetListProviders 批量注入多個 SetListProvider 設定列表提供者
func WithSetListProviders(providers ...recordDomain.SetListProvider) RecordServiceOption {
	return func(r *recordServiceImpl) {
		for _, p := range providers {
			r.setListProviders[p.FuncID()] = p.GetSetList()
			r.directoriesBackEnd[p.FuncID()] = p.GetDirectoriesBackEnd()
		}
	}
}

// WithCustomNodeBuilder 注入客製化的 NodeBuilder 以擴充不同 Style 的節點繪製邏輯
func WithCustomNodeBuilder(style recordDomain.SubStyle, builder recordDomain.NodeBuilderFunc) RecordServiceOption {
	return func(r *recordServiceImpl) {
		r.customNodeBuilders[style] = builder
	}
}

// NewRecordService 建立並回傳一個新的 RecordService 實例
// repo 由外部注入，方便測試與替換實作
// opts 可選的處理器注入選項
func NewRecordService(repo repository.RecordRepository, opts ...RecordServiceOption) application.RecordService {
	svc := &recordServiceImpl{
		repo:               repo,
		setListProviders:   make(map[uint64][]recordDomain.ConfigItem),
		directoriesBackEnd: make(map[uint64]map[string]string),
		customNodeBuilders: make(map[recordDomain.SubStyle]recordDomain.NodeBuilderFunc),
	}

	for _, opt := range opts {
		opt(svc)
	}

	return svc
}

// GetBase 取得操作記錄「設定檔層級」的基本資訊
func (r *recordServiceImpl) GetBase(
	_ context.Context,
	translations map[string]string,
) *recordDomain.Base {
	recordFunc := []recordDomain.ConfigItem{}
	for _, recordList := range r.setListProviders {
		recordFunc = append(recordFunc, convertSub(recordList, translations)...)
	}

	return &recordDomain.Base{
		Directories: recordDomain.Directories,                                                  // 功能目錄（左側選單）
		RecordFunc:  recordFunc,                                                                // 操作項設定
		Date:        time.Now().In(recordDomain.GetESTLocation()).Format(recordDomain.DateUse), // 操作記錄建立時間
		CDN:         "",                                                                        // TODO 之後確認domain 後補上
	}
}

// convertSub 遞迴處理 ConfigItem
func convertSub(
	subItems []recordDomain.ConfigItem,
	translations map[string]string,
) []recordDomain.ConfigItem {
	result := make([]recordDomain.ConfigItem, 0, len(subItems))

	for _, s := range subItems {
		result = append(result, recordDomain.ConfigItem{
			Item: s.Item,                          // 操作代碼
			Name: translate(s.Name, translations), // 決定顯示名稱
			Sub:  convertSub(s.Sub, translations), // 遞迴子層
		})
	}

	return result
}

// GetRecord 搜尋操作記錄
func (r *recordServiceImpl) GetRecord(
	ctx context.Context,
	in *recordDomain.GetRecordInput,
	translations map[string]string,
) (*recordDomain.GetRecordOutput, error) {
	total, err := r.repo.CountMainRecords(ctx, in)
	if err != nil {
		return nil, err
	}

	output := &recordDomain.GetRecordOutput{
		TotalCount: total,
		List:       []*recordDomain.ListItem{},
	}

	if total == 0 {
		return output, nil
	}

	directoriesBackEnd := r.getDirectoriesBackEnd(in.Func)

	mainListItems, err := r.buildMainRecords(ctx, in, translations, directoriesBackEnd)
	if err != nil {
		return nil, err
	}

	if populateErr := r.populateSubRecords(ctx, mainListItems, translations, directoriesBackEnd); populateErr != nil {
		return nil, populateErr
	}

	// 目前操作者權限與 ID
	operatorLevel, currentOperatorID, err := r.getOperatorLevel(ctx)
	if err != nil {
		return nil, err
	}

	// 收集所有需要判斷最高管理者的 ID (批次處理以優化效能)
	subAccountIDs := make([]uint64, 0)

	// 若目前操作者為子帳號，也一併加入批次查詢
	if operatorLevel == recordDomain.OperatorLevelTypeSubAccount {
		subAccountIDs = append(subAccountIDs, currentOperatorID)
	}

	for _, item := range mainListItems {
		if item.OperatorLevel == recordDomain.OperatorLevelTypeSubAccount {
			subAccountIDs = append(subAccountIDs, item.OperatorID)
		}
	}

	topManagerMap := make(map[uint64]bool)

	if len(subAccountIDs) > 0 {
		topIDs, err := r.repo.GetTopAg(ctx, recordDomain.Unique(subAccountIDs))
		if err != nil {
			return nil, err
		}

		for _, id := range topIDs {
			topManagerMap[id] = true
		}
	}

	// 判斷目前操作者是否為最高管理者權限
	if operatorLevel == recordDomain.OperatorLevelTypeSubAccount && topManagerMap[currentOperatorID] {
		// 如果子帳號是最高管理者權限，等同於廳主權限
		operatorLevel = recordDomain.OperatorLevelTypeHall
	}

	for _, item := range mainListItems {
		// 權限判斷：是否能看到操作者資訊
		if !r.canViewOperator(operatorLevel, currentOperatorID, item.OperatorLevel, item.OperatorID) {
			item.Operator = ""
			item.OperatorIP = "--"
		}

		// 決定顯示名稱的翻譯 Key
		var labelKey string

		switch item.OperatorLevel {
		case recordDomain.OperatorLevelTypeSystem:
			labelKey = "S_SYSTEM_1"
		case recordDomain.OperatorLevelTypeControl:
			labelKey = "S_ADMIN"
		case recordDomain.OperatorLevelTypeHall:
			labelKey = "S_HALL"
		case recordDomain.OperatorLevelTypeSubAccount:
			if topManagerMap[item.OperatorID] {
				labelKey = "S_TOP_MANGER"
			} else {
				labelKey = "S_HALL_SUB"
			}
		}

		if labelKey != "" {
			operatorName := item.Operator
			if operatorName != "" {
				operatorName = " " + item.Operator
			}

			item.Operator = translate(labelKey, translations) + operatorName
		}

		output.List = append(output.List, item)
	}

	return output, nil
}

// canViewOperator 判斷是否能顯示操作者名稱與 IP
func (r *recordServiceImpl) canViewOperator(operatorLevel string, currentOperatorID uint64, itemOperatorLevel string, itemOperatorID uint64) bool {
	switch operatorLevel {
	case recordDomain.OperatorLevelTypeSystem, recordDomain.OperatorLevelTypeControl:
		// 全部顯示
		return true
	case recordDomain.OperatorLevelTypeHall: // 廳主
		// 不能看到上層與其他廳主名稱
		if itemOperatorLevel == recordDomain.OperatorLevelTypeSystem ||
			itemOperatorLevel == recordDomain.OperatorLevelTypeControl {
			return false
		}

		return true
	case recordDomain.OperatorLevelTypeSubAccount: // 子帳號
		// 不能看到上層與其他廳主與其他子帳號
		if itemOperatorLevel == recordDomain.OperatorLevelTypeSystem ||
			itemOperatorLevel == recordDomain.OperatorLevelTypeControl ||
			itemOperatorLevel == recordDomain.OperatorLevelTypeHall ||
			(itemOperatorLevel == recordDomain.OperatorLevelTypeSubAccount && itemOperatorID != currentOperatorID) {
			return false
		}

		return true
	}

	return false
}

func (r *recordServiceImpl) buildMainRecords(
	ctx context.Context,
	in *recordDomain.GetRecordInput,
	translations, directoriesBackEnd map[string]string,
) (map[uint64]*recordDomain.ListItem, error) {
	mainDBData, mainDBDataErr := r.repo.GetRecordMain(ctx, in)
	if mainDBDataErr != nil {
		return nil, mainDBDataErr
	}

	mainListItems := make(map[uint64]*recordDomain.ListItem, len(mainDBData))

	for _, mainData := range mainDBData {
		mainListItems[mainData.ID] = r.buildSingleMainRecord(mainData, translations, directoriesBackEnd)
	}

	return mainListItems, nil
}

// populateSubRecords 為 mainListItems 中的每筆主記錄填充子記錄
// ⚠️ 會直接修改 mainListItems 的 DTOContentSub
func (r *recordServiceImpl) populateSubRecords(
	ctx context.Context,
	mainListItems map[uint64]*recordDomain.ListItem,
	translations, directoriesBackEnd map[string]string,
) error {
	// mainListItems 拿出 key 當作 mainID
	mainIDs := make([]uint64, 0, len(mainListItems))
	for mainID := range mainListItems {
		mainIDs = append(mainIDs, mainID)
	}

	subDBData, recordSubErr := r.repo.GetRecordSub(ctx, mainIDs)
	if recordSubErr != nil {
		return recordSubErr
	}

	for _, sub := range subDBData {
		title := translateWithBackEnd(directoriesBackEnd, translations, sub.Title)

		// 第一層 RecordSubContentNode 的 title 若有值，則取代 DB 的 sub.Title
		if sub.Content.Style == recordDomain.TitleStyle {
			if name := translateLogValue(sub.Content.Content.GetTitle(), directoriesBackEnd, translations); name != "" {
				title = name
			}
		}

		convertSubContentToNodes, err := r.convertSubContentToNodes(ctx, sub.Content.Sub, directoriesBackEnd, translations)
		if err != nil {
			return err
		}

		if len(convertSubContentToNodes) != 0 {
			// 當 convertSubContentToNodes 內部style 有side 的話，則標題不預設展開
			for _, v := range convertSubContentToNodes {
				if v.Style == recordDomain.SideStyle {
					mainListItems[sub.MainID].IsExpand = true
					break
				}
			}

			mainListItems[sub.MainID].DTOContentSub = append(mainListItems[sub.MainID].DTOContentSub, &recordDomain.DTOContentSub{
				Title: title,
				Sub:   convertSubContentToNodes,
			})
		}
	}

	return nil
}

// buildSingleMainRecord 建立單一主記錄
func (r *recordServiceImpl) buildSingleMainRecord(
	mainData *recordDomain.Main,
	translations, directoriesBackEnd map[string]string,
) *recordDomain.ListItem {
	contentResult := r.mainContent(mainData.Content, directoriesBackEnd, translations)

	listItem := &recordDomain.ListItem{
		DateTime:      mainData.CreateAt.In(recordDomain.GetESTLocation()).Format(recordDomain.DateTimeUse), // 異動為美東時區
		Item:          translateWithBackEnd(directoriesBackEnd, translations, mainData.Item),
		Exist:         true,
		Content:       contentResult,
		DTOContentSub: []*recordDomain.DTOContentSub{},

		OperatorLevel: mainData.OperatorLevel, // 用於後續判斷，不顯示出去
		OperatorID:    mainData.OperatorID,    // 用於後續判斷，不顯示出去
	}

	// 確認權限
	listItem.Operator = mainData.Operator
	listItem.OperatorIP = mainData.OperatorIP

	if mainData.TargetID == 0 {
		listItem.TargetID = "-"
	} else {
		listItem.TargetID = strconv.FormatUint(mainData.TargetID, 10)
	}

	return listItem
}

// convertSubContentToNodes 將 []*SubContentNode 遞迴轉換為回應用的 DTOContentNode 陣列
func (r *recordServiceImpl) convertSubContentToNodes(
	ctx context.Context,
	subs []*recordDomain.SubContentNode,
	directoriesBackEnd, translations map[string]string,
) ([]*recordDomain.DTOContentNode, error) {
	if len(subs) == 0 {
		return nil, nil
	}

	nodes := make([]*recordDomain.DTOContentNode, 0, len(subs))

	for _, sub := range subs {
		node := &recordDomain.DTOContentNode{}
		switch sub.Style {
		case recordDomain.SideStyle:
			node.Style = sub.Style
			node.Name = translateLogValue(sub.Content.GetTitle(), directoriesBackEnd, translations)

			for _, other := range sub.Content.GetOther() {
				subNode := &recordDomain.DTOContentNode{}

				// 走查詢 user API 判斷帳號是否存在
				if other.IsAccount {
					userIDs := []uint64{}

					for _, segmentGroup := range other.Value {
						for _, segment := range segmentGroup {
							uid, err := strconv.ParseUint(segment.Text, 10, 64)
							if err != nil {
								return nil, err
							}

							userIDs = append(userIDs, uid)
						}
					}

					// 取得操作者資訊
					userInfos, err := r.repo.GetUsers(ctx, userIDs)
					if err != nil {
						// TODO 要記錄Log
						return nil, err
					}

					subNode.Name = string(recordDomain.ExistSub)

					for _, userInfo := range userInfos {
						subNode.Other = append(subNode.Other, userInfo.UserName)
					}
				} else {
					subNode.Name = other.Key
					for _, otherValue := range other.Value {
						subNode.Other = append(subNode.Other, translateLogValue(otherValue, directoriesBackEnd, translations))
					}
				}

				node.Sub = append(node.Sub, subNode)
			}
		default:
			// 優先查詢外部登記的 custom style 節點建構器
			if builder, ok := r.customNodeBuilders[sub.Style]; ok {
				bNode, bErr := builder(ctx, sub.Content, directoriesBackEnd, translations, translateLogValue)
				if bErr != nil {
					return nil, bErr
				}

				node = bNode
				nodes = append(nodes, node)

				continue
			}

			// 通用 fallback：標準 title / before / after 渲染
			node.Style = sub.Style
			node.Name = translateLogValue(sub.Content.GetTitle(), directoriesBackEnd, translations)
			node.Before = translateLogValue(sub.Content.GetBefore(), directoriesBackEnd, translations)
			node.After = translateLogValue(sub.Content.GetAfter(), directoriesBackEnd, translations)

			subNodes, subErr := r.convertSubContentToNodes(ctx, sub.Sub, directoriesBackEnd, translations)
			if subErr != nil {
				return nil, subErr
			}

			node.Sub = subNodes
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}

// translateLogValue 將 []LogSegment 翻譯為顯示文字
func translateLogValue(recordSubContent []recordDomain.LogSegment, directoriesBackEnd, translations map[string]string) string {
	// 多段模式：優先處理 Segments
	if len(recordSubContent) == 0 {
		return ""
	}

	var strBuilder strings.Builder

	isFirst := true

	for _, seg := range recordSubContent {
		translated := translateWithBackEnd(directoriesBackEnd, translations, seg.Text)

		// 替換 %s 佔位符
		if len(seg.Variables) > 0 {
			if strings.Contains(translated, "%s") {
				translated = fmt.Sprintf(translated, seg.Variables...)
			} else {
				translated = seg.Text
			}
		}

		if translated == "" {
			continue
		}

		if !isFirst && seg.Separator != "" {
			strBuilder.WriteString(seg.Separator)
		}

		strBuilder.WriteString(translated)

		// Note: isFirst 僅在寫入非空段後才設為 false，
		// 跳過空段不會消耗 separator 的位置。
		isFirst = false
	}

	return strBuilder.String()
}

// translateWithBackEnd  先透過 directoriesBackEnd 將原始 key 轉為 i18n key，再交給 translate 翻譯，
// 若 directoriesBackEnd 中找不到對應項目，則直接以原始 key 做翻譯（fallback）
func translateWithBackEnd(directoriesBackEnd, translations map[string]string, key string) string {
	if mapped, ok := directoriesBackEnd[key]; ok {
		return translate(mapped, translations)
	}

	return translate(key, translations)
}

// mainContent 解析 main record 的 content 欄位
func (r *recordServiceImpl) mainContent(
	recordContent []map[string]string,
	directoriesBackEnd, translations map[string]string,
) string {
	contentResult := ""

	for _, contentMap := range recordContent {
		for key, value := range contentMap {
			displayKey := key

			// key 要根據 directoriesBackEnd 查 i18n key，再翻譯後寫入
			if keyI18n, ok := directoriesBackEnd[key]; ok {
				displayKey = translate(keyI18n, translations)
			}

			if value != "" {
				if strings.Contains(displayKey, "%s") {
					displayKey = fmt.Sprintf(displayKey, value)
				} else {
					displayKey = value
				}
			}

			contentResult = appendContent(contentResult, displayKey)
		}
	}

	return contentResult
}

func appendContent(current, val string) string {
	if current == "" {
		return val
	}

	return current + "," + val
}

// SetRecordByUser 寫入操作記錄（含操作者資訊）
func (r *recordServiceImpl) SetRecordByUser(
	ctx context.Context,
	recordInput *recordDomain.SetRecordMain,
	recordSub []*recordDomain.SetRecordSub,
) error {
	recordMain := &recordDomain.Main{
		HallID:     recordInput.HallID,
		Func:       recordInput.Func,
		TargetID:   recordInput.TargetID,
		Item:       recordInput.Item,
		ActionType: recordInput.ActionType,
		Content:    recordInput.Content,
	}

	if err := r.SetRecordProfileByUser(ctx, recordMain); err != nil {
		return err
	}

	subs := make([]*recordDomain.Sub, 0, len(recordSub))
	for _, s := range recordSub {
		subs = append(subs, &recordDomain.Sub{
			Title:   string(s.Title),
			Content: s.Content,
		})
	}

	return r.SetRecord(ctx, recordMain, subs)
}

// SetRecordProfileByUser 操作記錄寫入操作人
func (r *recordServiceImpl) SetRecordProfileByUser(
	ctx context.Context,
	recordMain *recordDomain.Main,
) error {
	userService, err := user.GetFromContext(ctx)
	if err != nil {
		return err
	}

	recordMain.Operator = userService.Name()

	recordMain.OperatorIP = userService.IP()

	operatorID, err := strconv.ParseUint(userService.ID(), 10, 64)
	if err != nil {
		return err
	}

	recordMain.OperatorID = operatorID

	operatorLevel, operatorTier, err := r.setOperatorLevelAndTier(ctx, userService.Level(), operatorID)
	if err != nil {
		return err
	}

	recordMain.OperatorLevel = operatorLevel
	recordMain.OperatorTier = operatorTier

	return nil
}

// SetRecord 寫入操作記錄
func (r *recordServiceImpl) SetRecord(
	ctx context.Context,
	recordMain *recordDomain.Main,
	recordSub []*recordDomain.Sub,
) error {
	recordMainID, err := r.repo.SetRecordMain(ctx, recordMain)
	if err != nil {
		return err
	}

	for _, s := range recordSub {
		s.MainID = recordMainID
		if err := r.repo.SetRecordSub(ctx, s); err != nil {
			return err
		}
	}

	return nil
}

// getOperatorLevel 從 context 取得當前操作者等級與 ID
func (r *recordServiceImpl) getOperatorLevel(ctx context.Context) (string, uint64, error) {
	userService, err := user.GetFromContext(ctx)
	if err != nil {
		return "", 0, err
	}

	operatorID, err := strconv.ParseUint(userService.ID(), 10, 64)
	if err != nil {
		return "", 0, err
	}

	operatorLevel, _, err := r.setOperatorLevelAndTier(ctx, userService.Level(), operatorID)
	if err != nil {
		return "", 0, err
	}

	return operatorLevel, operatorID, nil
}

// setOperatorLevelAndTier 依據使用者等級取得 OperatorLevel 與 OperatorTier
// OperatorLevel 操作者等級(D:系統, C:控端, Ｈ:廳主端, S:廳主子帳號)
func (r *recordServiceImpl) setOperatorLevelAndTier(
	ctx context.Context,
	level string,
	operatorID uint64,
) (operatorLevel string, operatorTier uint64, err error) {
	switch level {
	case recordDomain.ServiceTypeCtl:
		return recordDomain.OperatorLevelTypeControl, 0, nil // 控端都是控端層級
	case recordDomain.ServiceTypeAg:
		// 取得操作人層級
		userInfo, err := r.repo.GetUser(ctx, operatorID)
		if err != nil {
			return "", 0, err
		}

		// 廳主子帳號
		if userInfo.Sub {
			return recordDomain.OperatorLevelTypeSubAccount, 1, nil
		}

		return recordDomain.OperatorLevelTypeHall, 1, nil // 廳主層級
	default:
		return recordDomain.OperatorLevelTypeSystem, 0, nil
	}
}

// ValidateFuncID 驗證功能頁籤 ID 是否有效（已註冊）
func (r *recordServiceImpl) ValidateFuncID(funcID uint64) bool {
	_, ok := r.setListProviders[funcID]
	return ok
}

// getDirectoriesBackEnd 取得指定 FuncID 的後端字典檔比對項目
func (r *recordServiceImpl) getDirectoriesBackEnd(funcID uint64) map[string]string {
	if dirs, ok := r.directoriesBackEnd[funcID]; ok {
		return dirs
	}

	return map[string]string{}
}

// GetAllDirectories 取得所有已註冊模組的字典檔清單（去重後合併）
func (r *recordServiceImpl) GetAllDirectories() []string {
	seen := make(map[string]struct{})
	result := []string{}

	for _, dirs := range r.directoriesBackEnd {
		for _, d := range dirs {
			if _, exists := seen[d]; !exists {
				seen[d] = struct{}{}
				result = append(result, d)
			}
		}
	}

	return result
}

// translate  i18n key → 顯示文字，若找不到對應翻譯，回傳 key 本身（避免畫面顯示空白）
func translate(key string, m map[string]string) string {
	if v, ok := m[key]; ok {
		return v
	}

	return key
}
