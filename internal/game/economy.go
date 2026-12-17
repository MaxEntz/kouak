package game

import "time"

// Starting kit for new players.
const (
	StartPlumes   = 250
	StartBooster  = "mare"
	StartGraines  = 5
	StartNestSize = 3
	MaxNestSize   = 5
)

// NestSlotPrice returns the price of unlocking the next nest slot,
// given the current size, or 0 when the nest is already at max size.
func NestSlotPrice(current int) int {
	switch current {
	case 3:
		return 1500
	case 4:
		return 4000
	}
	return 0
}

// Daily reward tuning.
const (
	DailyBase         = 100
	DailyPerStreak    = 20
	DailyStreakCap    = 7              // bonus stops growing after this streak
	DailyCooldown     = 20 * time.Hour // minimum time between two claims
	DailyStreakBreak  = 48 * time.Hour // missing this long resets the streak
	DailyBoosterEvery = 7              // a free Booster Mare every N days of streak
)

// DailyResult is the outcome of claiming the daily reward.
type DailyResult struct {
	Plumes  int
	Streak  int
	Booster string // booster id given, "" if none
}

// ClaimDaily computes the daily reward. ok is false while on cooldown;
// next is then the earliest time of the next claim.
func ClaimDaily(lastClaim time.Time, streak int, now time.Time) (res DailyResult, next time.Time, ok bool) {
	if !lastClaim.IsZero() && now.Sub(lastClaim) < DailyCooldown {
		return DailyResult{}, lastClaim.Add(DailyCooldown), false
	}
	if lastClaim.IsZero() || now.Sub(lastClaim) > DailyStreakBreak {
		streak = 0
	}
	streak++
	bonus := min(streak, DailyStreakCap) - 1
	res = DailyResult{Plumes: DailyBase + DailyPerStreak*bonus, Streak: streak}
	if streak%DailyBoosterEvery == 0 {
		res.Booster = "mare"
	}
	return res, now.Add(DailyCooldown), true
}

// Social tuning.
const (
	CoucouReward      = 10 // plumes for the visitor
	CoucouHappiness   = 10 // happiness given to the visited nest
	DuelsPerDay       = 10
	DuelWinPlumes     = 40
	DuelHappinessCost = 8
	StartTrophies     = 1000
	MaxNicknameLen    = 20
)
