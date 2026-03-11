package domain

import "github.com/google/uuid"

// TeamStats — статистика команды за последние 7 дней.
type TeamStats struct {
	TeamID        uuid.UUID
	TeamName      string
	MemberCount   int64
	DoneLast7Days int64
}

// LeaderboardEntry — место в лидерборде (top-3 создателей задач за месяц).
type LeaderboardEntry struct {
	Rank         int
	UserID       uuid.UUID
	UserName     string
	TasksCreated int64
}
