package essayPromptRepository

import (
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EssayPromptRepository struct {
	db *pgxpool.Pool
}

//go:embed sql/*.sql
var SqlEssayPromptFiles embed.FS

func NewEssayPromptRepository(db *pgxpool.Pool) *EssayPromptRepository {
	return &EssayPromptRepository{db: db}
}
