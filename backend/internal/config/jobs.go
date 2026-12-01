package config

type Jobs struct {
	// Days an essay review can sit open before the batch job auto-refunds it.
	// Change the default here (or set STALE_REVIEW_REFUND_DAYS) to tune the window.
	StaleReviewRefundDays int `env:"STALE_REVIEW_REFUND_DAYS, default=30"`
}
