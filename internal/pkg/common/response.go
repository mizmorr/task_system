package common

import "github.com/google/uuid"

type Paginated[T any] struct {
	Items   T
	Total   int64
	Limit   int32
	Offset  int32
	HasMore bool
}

func NewPaginated[T any](items T, total int64, limit, offset int32) Paginated[T] {
	return Paginated[T]{
		Items:   items,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
		HasMore: int64(offset)+int64(limit) < total,
	}
}

// pageSlice возвращает [start, end) для пагинации по слайсу.
func PageSlice(ids []uuid.UUID, limit, offset int32) (start, end int) {
	total := len(ids)
	start = int(offset)
	if start > total {
		start = total
	}
	end = start + int(limit)
	if end > total {
		end = total
	}
	return
}
