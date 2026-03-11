package mysql

import (
	"database/sql"
	"errors"
	"log/slog"

	"github.com/go-sql-driver/mysql"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
)

// fromSQL — конвертирует ошибки MySQL и database/sql в domain-ошибки.
func fromSQL(err error, entity string, log *slog.Logger) error {
	if err == nil {
		return nil
	}

	// Запись не найдена
	if errors.Is(err, sql.ErrNoRows) {
		return domainerrors.New(domainerrors.CodeNotFound, entity+" not found")
	}

	// MySQL-специфичные коды
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1062: // ER_DUP_ENTRY — нарушение уникального индекса
			// cause логируем здесь — наружу не пробрасываем
			log.Warn("duplicate entry", "entity", entity, "cause", mysqlErr.Message)
			return domainerrors.New(domainerrors.CodeAlreadyExists, entity+" already exists")
		case 1451, 1452: // ER_ROW_IS_REFERENCED, ER_NO_REFERENCED_ROW — FK constraint
			log.Warn("fk constraint violation", "entity", entity, "cause", mysqlErr.Message)
			return domainerrors.New(domainerrors.CodeInvalidArgument, "foreign key constraint violation")
		case 1216, 1217: // ER_CANNOT_ADD_FOREIGN — referenced row not found
			log.Warn("referenced row not found", "entity", entity, "cause", mysqlErr.Message)
			return domainerrors.New(domainerrors.CodeNotFound, "referenced "+entity+" not found")
		}
	}

	// Всё остальное — internal
	log.Error("unexpected store error", "entity", entity, "err", err)
	return domainerrors.New(domainerrors.CodeInternal, "internal storage error")
}
