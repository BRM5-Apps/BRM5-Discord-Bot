package request

type StatsDailyQuery struct {
	Start string `form:"start" validate:"required,datetime=2006-01-02"`
	End   string `form:"end" validate:"required,datetime=2006-01-02"`
}

type StatsLeaderboardQuery struct {
	Metric string `form:"metric" validate:"required,oneof=messages voice events"`
	Limit  int    `form:"limit" validate:"omitempty,gte=1,lte=100"`
}
