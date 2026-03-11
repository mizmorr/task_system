package sqlit

import (
	"database/sql"
	"iter"
)

// Rows — pull-итератор по *sql.Rows (для QueryContext / dynamic SQL).
// rows.Close() вызывается автоматически при завершении итерации.
func Rows[T any](rows *sql.Rows, scan func(*sql.Rows) (T, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			val, err := scan(rows)
			if !yield(val, err) {
				return
			}
		}
		if err := rows.Err(); err != nil {
			var zero T
			yield(zero, err)
		}
	}
}

// Slice — pull-итератор по уже материализованному slice.
func Slice[F any, T any](items []F, convert func(F) (T, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for _, item := range items {
			val, err := convert(item)
			if !yield(val, err) {
				return
			}
		}
	}
}

// Collect собирает итератор в slice, останавливается на первой ошибке.
func Collect[T any](seq iter.Seq2[T, error]) ([]T, error) {
	var result []T
	for val, err := range seq {
		if err != nil {
			return nil, err
		}
		result = append(result, val)
	}
	return result, nil
}
