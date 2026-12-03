package loggy

import (
	"errors"
	"fmt"
)

type AppErr string

type Error struct {
	Op   string
	Type AppErr
	Err  error
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

func (e *Error) Unwrap() error {
	return e.Err
}

const (
	ErrInvalidInput AppErr = "invalid_input"
	ErrNotFound     AppErr = "notFound"
	ErrPermission   AppErr = "permission"
	ErrUnavailable  AppErr = "unavailable"
	ErrRateLimited  AppErr = "rateLimited"
	ErrCanceled     AppErr = "canceled"
	ErrInternal     AppErr = "internal"

	ErrDbConnection        AppErr = "dbConnection"
	ErrDbQuery             AppErr = "dbQuery"
	ErrNoRecord            AppErr = "noRecord"
	ErrDuplicate           AppErr = "duplicateRecord"
	ErrMigration           AppErr = "migrationFailed"
	ErrDuplicateRecord     AppErr = "DUPLICATE_RECORD"
	ErrForeignKeyViolation AppErr = "FOREIGN_KEY_VIOLATION"
	ErrNotNullViolation    AppErr = "NOT_NULL_VIOLATION"
	ErrCheckViolation      AppErr = "CHECK_VIOLATION"
	ErrValueTooLong        AppErr = "VALUE_TOO_LONG"
	ErrTransactionConflict AppErr = "TRANSACTION_CONFLICT"
	ErrDeadlockDetected    AppErr = "DEADLOCK_DETECTED"
	ErrQueryTimeout        AppErr = "QUERY_TIMEOUT"
	ErrDatabaseUnavailable AppErr = "DATABASE_UNAVAILABLE"

	ErrUnauthorized AppErr = "unauthorized"
	ErrForbidden    AppErr = "forbidden"
	ErrInvalidToken AppErr = "invalidToken"
	ErrExpiredToken AppErr = "expiredToken"

	ErrBadRequest       AppErr = "badRequest"
	ErrValidationFailed AppErr = "validationFailed"
	ErrConflict         AppErr = "conflict"
	ErrPayloadTooLarge  AppErr = "payloadTooLarge"
	ErrTimeout          AppErr = "timeout"
	ErrExternalApi      AppErr = "externalApiFailed"
	ErrWsHandshake      AppErr = "wsHandshakeFailed"
	ErrWsClosed         AppErr = "wsClosed"

	ErrInternalServer AppErr = "internalServer"
	ErrNotImplemented AppErr = "notImplemented"
	ErrFileIO         AppErr = "fileSystemError"

	ErrUnexpected AppErr = "unexpectedError"
)

func ErsContains(ers []AppErr, target error) (bool, AppErr) {
	if rec, ok := errors.AsType[*Error](target); ok {
		for _, tp := range ers {
			if tp == rec.Type {
				return true, rec.Type
			}
		}
	}
	return false, ""
}
