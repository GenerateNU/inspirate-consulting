package jobs

import (
	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"
	"log"
	"log/slog"

	"github.com/robfig/cron/v3"
)

type JobScheduler struct {
	cron                  *cron.Cron
	repo                  *data.Repository
	sqsClient             *sqsclient.SQSClient
	staleReviewRefundDays int
	maxReviewBalance      int
}

func NewJobScheduler(repo *data.Repository, sqsClient *sqsclient.SQSClient, cfg config.Jobs) *JobScheduler {
	return &JobScheduler{
		cron:                  cron.New(),
		repo:                  repo,
		sqsClient:             sqsClient,
		staleReviewRefundDays: cfg.StaleReviewRefundDays,
		maxReviewBalance:      cfg.MaxReviewBalance,
	}
}

func (j *JobScheduler) Start() {

	j.cron.Start()
	slog.Info("cron jobs have started")

	_, err := j.cron.AddFunc("0 8 * * *", func() {
		log.Println("Running Task Notifications Job...")
		j.TaskNotificationsJob()
	})

	if err != nil {
		slog.Error("task notifications job failed")
	}

	_, err = j.cron.AddFunc("0 3 * * *", func() {
		slog.Info("running review replenish job")
		j.ReplenishReviewBalancesJob()
	})

	if err != nil {
		slog.Error("failed to register review replenish job", "error", err)
	}

	_, err = j.cron.AddFunc("0 9 * * *", func() {
		log.Println("Running Refund Stale Reviews Job...")
		j.RefundStaleReviewsJob(j.staleReviewRefundDays)
	})

	if err != nil {
		slog.Error("refund stale reviews job failed to schedule")
	}
}

func (j *JobScheduler) Stop() {
	j.cron.Stop()
}
