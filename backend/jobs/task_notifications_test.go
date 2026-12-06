package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
)

// fakeSQS records every message the job sends instead of calling AWS.
type fakeSQS struct {
	inputs []*sqs.SendMessageInput
}

func (f *fakeSQS) SendMessage(ctx context.Context, params *sqs.SendMessageInput, optFns ...func(*sqs.Options)) (*sqs.SendMessageOutput, error) {
	f.inputs = append(f.inputs, params)
	return &sqs.SendMessageOutput{MessageId: aws.String("message-id")}, nil
}

func newTaskNotificationScheduler(t *testing.T, pastDue, withinDue []models.TaskNotification) (*JobScheduler, *mocks.NotificationLogRepository, *fakeSQS) {
	t.Helper()
	repo := mocks.NewNotificationLogRepository(t)
	repo.On("GetPastDueTasks", mock.Anything).Return(pastDue, nil)
	repo.On("GetWithinDueTasks", mock.Anything).Return(withinDue, nil)
	fake := &fakeSQS{}
	scheduler := NewJobScheduler(&data.Repository{NotificationLog: repo}, sqsclient.NewSQSClientWithAPI(fake, "test-queue-url"), config.Jobs{StaleReviewRefundDays: 7})
	return scheduler, repo, fake
}

var (
	overdueTask = models.TaskNotification{
		TaskID:          "task-overdue",
		Deadline:        time.Date(2026, 11, 29, 23, 59, 0, 0, time.UTC),
		TodoDescription: "Revise CMU essay",
		UserID:          "user-ethan",
		Email:           "ethan@example.com",
	}
	upcomingTask = models.TaskNotification{
		TaskID:          "task-upcoming",
		Deadline:        time.Date(2026, 12, 6, 23, 59, 0, 0, time.UTC),
		TodoDescription: "Ask for a recommendation",
		UserID:          "user-priya",
		Email:           "priya@example.com",
	}
)

func TestTaskNotificationsJob_SendsOverdueAndUpcomingReminders(t *testing.T) {
	t.Parallel()
	scheduler, repo, fake := newTaskNotificationScheduler(t, []models.TaskNotification{overdueTask}, []models.TaskNotification{upcomingTask})
	repo.On("CreateNotificationLog", mock.Anything, mock.Anything).Return(&models.NotificationLog{}, nil)

	scheduler.TaskNotificationsJob()

	require.Len(t, fake.inputs, 2)
	assert.JSONEq(t, `{
		"user_email": "ethan@example.com",
		"task_name": "Revise CMU essay",
		"due_date": "2026-11-29T23:59:00Z",
		"is_overdue": true
	}`, aws.ToString(fake.inputs[0].MessageBody))
	assert.JSONEq(t, `{
		"user_email": "priya@example.com",
		"task_name": "Ask for a recommendation",
		"due_date": "2026-12-06T23:59:00Z",
		"is_overdue": false
	}`, aws.ToString(fake.inputs[1].MessageBody))
}

func TestTaskNotificationsJob_LogsEachSentNotification(t *testing.T) {
	t.Parallel()
	scheduler, repo, _ := newTaskNotificationScheduler(t, []models.TaskNotification{overdueTask}, []models.TaskNotification{upcomingTask})

	logFor := func(task models.TaskNotification, notificationType models.NotificationType) any {
		return mock.MatchedBy(func(in *models.CreateNotificationLogInput) bool {
			return in.UserID == task.UserID && in.TaskID == task.TaskID &&
				in.NotificationType == notificationType && !in.SentAt.IsZero()
		})
	}
	repo.On("CreateNotificationLog", mock.Anything, logFor(overdueTask, models.NotificationPastDue)).Return(&models.NotificationLog{}, nil).Once()
	repo.On("CreateNotificationLog", mock.Anything, logFor(upcomingTask, models.NotificationUpcoming)).Return(&models.NotificationLog{}, nil).Once()

	scheduler.TaskNotificationsJob()

	repo.AssertNumberOfCalls(t, "CreateNotificationLog", 2)
}

func TestTaskNotificationsJob_NoTasksSendsNothing(t *testing.T) {
	t.Parallel()
	scheduler, repo, fake := newTaskNotificationScheduler(t, nil, nil)

	scheduler.TaskNotificationsJob()

	assert.Empty(t, fake.inputs)
	repo.AssertNotCalled(t, "CreateNotificationLog", mock.Anything, mock.Anything)
}

func TestTaskNotificationsJob_SkipsTaskWithoutEmail(t *testing.T) {
	t.Parallel()
	noEmail := overdueTask
	noEmail.Email = ""
	scheduler, repo, fake := newTaskNotificationScheduler(t, []models.TaskNotification{noEmail}, nil)

	scheduler.TaskNotificationsJob()

	assert.Empty(t, fake.inputs)
	repo.AssertNotCalled(t, "CreateNotificationLog", mock.Anything, mock.Anything)
}
