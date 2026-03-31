package demorecord

import (
	"grpc-demo/internal/domain/record"
	"strconv"
)

// RecordConfigProvider 實作 record.SetListProvider
// 用於注入操作記錄設定
type RecordConfigProvider struct{}

// FuncID 回傳功能頁籤 ID
func (p *RecordConfigProvider) FuncID() uint64 {
	return record.FuncIDDemo
}

// GetSetList 回傳操作記錄設定列表
func (p *RecordConfigProvider) GetSetList() []record.ConfigItem {
	return GetSetList()
}

// GetDirectoriesBackEnd 回傳後端字典檔比對項目
func (p *RecordConfigProvider) GetDirectoriesBackEnd() map[string]string {
	return DirectoriesBackEnd
}

// GetSetList 取得設定列表
func GetSetList() []record.ConfigItem {
	return []record.ConfigItem{
		{
			Item: strconv.FormatUint(record.FuncIDDemo, 10),
			Name: "S_ANNOUNCEMENT_NEW",
			Sub: []record.ConfigItem{
				{
					Item: ItemAdd,
					Name: "S_ADD", // 新增
					Sub: []record.ConfigItem{
						{
							// Item: ItemShowList,
							Name: "S_SHOW_LIST",
						},
						{
							// Item: ItemShowListPass,
							Name: "S_SHOW_LIST_PASS",
						},
					},
				},
				// 自定義 ...
			},
		},
	}
}
