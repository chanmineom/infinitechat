// types 包存放由多个服务共享的payload。
package types

// PageResponse 是列表接口使用的分页封装。
type PageResponse[T any] struct {
	List        []T   `json:"list"`
	Total       int64 `json:"total"`
	PageSize    int64 `json:"pageSize"`
	PageNum     int64 `json:"pageNum"`
	Pages       int64 `json:"pages"`
	HasNext     bool  `json:"hasNext"`
	HasPrevious bool  `json:"hasPrevious"`
}

// NewPage 从已分页的切片构建一个 PageResponse。
func NewPage[T any](list []T, total int64, pageNum, pageSize int) *PageResponse[T] {
	if list == nil {
		list = []T{}
	}
	pages := int64(0)
	if pageSize > 0 {
		pages = (total + int64(pageSize) - 1) / int64(pageSize)
	}
	return &PageResponse[T]{
		List:        list,
		Total:       total,
		PageSize:    int64(pageSize),
		PageNum:     int64(pageNum),
		Pages:       pages,
		HasNext:     int64(pageNum) < pages,
		HasPrevious: pageNum > 1,
	}
}
