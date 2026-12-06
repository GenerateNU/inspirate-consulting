package config

type Jobs struct {
	// Days an essay review can sit open before the batch job auto-refunds it.
	// Change the default here (or set STALE_REVIEW_REFUND_DAYS) to tune the window.
	StaleReviewRefundDays int `env:"STALE_REVIEW_REFUND_DAYS, default=30"`

	// Balance the review replenish job tops each student back up to.
	// Change the default here (or set MAX_REVIEW_BALANCE) to tune the cap.
	MaxReviewBalance int `env:"MAX_REVIEW_BALANCE, default=5"`
}
