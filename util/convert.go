package util

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func ConvertIntToPGType(n int) pgtype.Int4 {
	return pgtype.Int4{
		Int32: int32(n),
		Valid: true,
	}
}
func ConvertUUIDToPGUUID(n uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: n,
		Valid: true,
	}
}
