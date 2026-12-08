package data

import (
	"context"
	"time"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	activityRepository "inspirate-consulting/internal/data/postgres/schema/activityStore"
	chatMessageRepository "inspirate-consulting/internal/data/postgres/schema/chatMessageStore"
	counselorRepository "inspirate-consulting/internal/data/postgres/schema/counselorStore"
	essayGroupRepository "inspirate-consulting/internal/data/postgres/schema/essayGroupsStore"
	essayPromptRepository "inspirate-consulting/internal/data/postgres/schema/essayPromptStore"
	essayReviewRepository "inspirate-consulting/internal/data/postgres/schema/essayReviewStore"
	essayRepository "inspirate-consulting/internal/data/postgres/schema/essayStore"
	extracurricularRepository "inspirate-consulting/internal/data/postgres/schema/extracurricularStore"
	globalCollegeRepository "inspirate-consulting/internal/data/postgres/schema/globalCollegeStore"
	greetingRepository "inspirate-consulting/internal/data/postgres/schema/greetingStore"
	mediaAccessRepository "inspirate-consulting/internal/data/postgres/schema/mediaAccessStore"
	mediaRepository "inspirate-consulting/internal/data/postgres/schema/mediaStore"
	notificationLogRepository "inspirate-consulting/internal/data/postgres/schema/notificationLogStore"
	notificationPreferencesRepository "inspirate-consulting/internal/data/postgres/schema/notificationPreferencesStore"
	personalCollegeApplicationRepository "inspirate-consulting/internal/data/postgres/schema/personalCollegeApplicationStore"
	studentRepository "inspirate-consulting/internal/data/postgres/schema/studentStore"
	todoItemRepository "inspirate-consulting/internal/data/postgres/schema/todoItemStore"
	userRepository "inspirate-consulting/internal/data/postgres/schema/userStore"
	vectorRepository "inspirate-consulting/internal/data/postgres/schema/vectorStore"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// For each schema, their interfaces are to be defined here
type ActivityRepository interface {
	CreateActivity(ctx context.Context, studentID uuid.UUID, body models.CreateActivityBody) error
	GetActivitiesForCounselor(ctx context.Context, counselorID uuid.UUID, studentID *uuid.UUID) ([]models.Activity, error)
}

type GreetingRepository interface {
	CreateGreeting(ctx context.Context, greeting models.CreateGreetingInput) (*models.CreateGreetingOutput, error)
}

type ExtracurricularRepository interface {
	CreateExtracurricular(ctx context.Context, studentID string, userID string, extracurricular models.CreateExtracurricularInput) (*models.CreateExtracurricularOutput, error)
	ListExtracurriculars(ctx context.Context, studentID string) ([]models.Extracurricular, error)
	UpdateExtracurricular(ctx context.Context, id int64, extracurricular models.UpdateExtracurricularInput) (*models.Extracurricular, error)
	GetExtracurricularStudentID(ctx context.Context, id int64) (uuid.UUID, error)
	GetExtracurricular(ctx context.Context, id int64) (*models.ExtracurricularDetail, error)
	DeleteExtracurricular(ctx context.Context, id int64, studentID string) error

	CreateExtracurricularNote(ctx context.Context, extracurricularID int64, input models.ExtracurricularNoteRequest) (*models.ExtracurricularNote, error)
	UpdateExtracurricularNote(ctx context.Context, extracurricularID, noteID int64, input models.ExtracurricularNoteRequest) (*models.ExtracurricularNote, error)
	DeleteExtracurricularNote(ctx context.Context, extracurricularID, noteID int64) error

	CreateExtracurricularAchievement(ctx context.Context, extracurricularID int64, input models.CreateExtracurricularAchievementRequest) (*models.ExtracurricularAchievement, error)
	UpdateExtracurricularAchievement(ctx context.Context, extracurricularID, achievementID int64, input models.UpdateExtracurricularAchievementRequest) (*models.ExtracurricularAchievement, error)
	DeleteExtracurricularAchievement(ctx context.Context, extracurricularID, achievementID int64) error
}

// Essay Repository
type EssayRepository interface {
	UpdateStatus(ctx context.Context, essayID uuid.UUID, status models.Status) (*models.Essays, error)
	UpdateEssayGroup(ctx context.Context, essayID uuid.UUID, essayGroupID *uuid.UUID) (*models.Essays, error)
	UpdateEssayDetails(ctx context.Context, essayID uuid.UUID, body models.UpdateEssayDetailsBody) (*models.Essays, error)
	GetEssaysFromStudent(ctx context.Context, studentID uuid.UUID, input models.GetEssaysFromStudentFilter) ([]models.Essays, error)
	GetEssaysByGroup(ctx context.Context, essayGroupID uuid.UUID) ([]models.Essays, error)
	CreateEssay(ctx context.Context, studentID uuid.UUID, essay models.CreateEssayBody) error
	GetEssay(ctx context.Context, essayID uuid.UUID) (*models.Essays, error)
	DeleteEssay(ctx context.Context, essayID uuid.UUID, studentID uuid.UUID) error
	GetEssayStudentID(ctx context.Context, essayID uuid.UUID) (uuid.UUID, error)
	GetEssayStatusSummary(ctx context.Context, studentID uuid.UUID) (*models.EssayStatusSummary, error)
}

// Essay Group Repository
type EssayGroupRepository interface {
	CreateEssayGroup(ctx context.Context, studentID uuid.UUID, group models.CreateEssayGroupBody) (*models.EssayGroups, error)
	ListEssayGroups(ctx context.Context, studentID uuid.UUID) ([]models.EssayGroups, error)
	GetEssayGroupStudentID(ctx context.Context, groupID uuid.UUID) (uuid.UUID, error)
}

// Essay Prompt Repository
type EssayPromptRepository interface {
	CreateEssayPrompt(ctx context.Context, globalCollegeID int64, body models.CreateEssayPromptBody) (*models.EssayPrompt, error)
	ListEssayPromptsByCollege(ctx context.Context, globalCollegeID int64) ([]models.EssayPrompt, error)
	ListGeneralEssayPrompts(ctx context.Context) ([]models.EssayPrompt, error)
	UpdateEssayPrompt(ctx context.Context, id uuid.UUID, body models.UpdateEssayPromptBody) (*models.EssayPrompt, error)
	DeleteEssayPrompt(ctx context.Context, id uuid.UUID) error
}

// To represent Todo Item schema
type TodoItemRepository interface {
	CreateTodoItem(ctx context.Context, studentID string, userID string, item models.CreateTodoItemRequestBody) (*models.TodoItem, error)
	ListTodoItems(ctx context.Context, query models.TodoItemQuery) ([]models.TodoItem, error)
	UpdateTodoItemCompletedAt(ctx context.Context, id string, completedAt *time.Time) (*models.TodoItem, error)
	DeleteTodoItem(ctx context.Context, id string) error
	UpdateTodoItemDescription(ctx context.Context, id string, newDescription string) (*models.TodoItem, error)
	UpdateTodoItemDeadline(ctx context.Context, id string, newDeadline *time.Time) (*models.TodoItem, error)
	GetTodoItemStudentID(ctx context.Context, todoItemID string) (uuid.UUID, error)
	BulkCreateTodoItems(ctx context.Context, p models.BulkCreateTodoItemsParams) (uuid.UUID, []models.TodoItem, error)
	UpdateTodoAssignment(ctx context.Context, p models.UpdateTodoAssignmentParams) ([]models.TodoItem, error)
	UpdateTodoItemTitle(ctx context.Context, id string, title string) (*models.TodoItem, error)
	UpdateTodoItemLink(ctx context.Context, id string, link models.TodoItemLink) (*models.TodoItem, error)
	GetTodoItemStats(ctx context.Context, studentID string) (*models.TodoItemStats, error)
}

// To represent the Notification Log schema
type NotificationLogRepository interface {
	CreateNotificationLog(ctx context.Context, input *models.CreateNotificationLogInput) (*models.NotificationLog, error)
	GetPastDueTasks(ctx context.Context) ([]models.TaskNotification, error)
	GetWithinDueTasks(ctx context.Context) ([]models.TaskNotification, error)
}

// To represent the Global College schema
type GlobalCollegeRepository interface {
	CreateGlobalCollege(ctx context.Context, global_college models.CreateGlobalCollegeRequestBody) (*models.GlobalCollege, error)
	GetGlobalCollege(ctx context.Context, id int64) (*models.GlobalCollege, error)
	ListGlobalColleges(ctx context.Context) ([]models.GlobalCollege, error)
	DeleteGlobalCollege(ctx context.Context, id int64) error
	FindNearDuplicateGlobalColleges(ctx context.Context, name string, location string, threshold float64) ([]models.GlobalCollege, error)
	SearchGlobalColleges(ctx context.Context, query string, threshold float64, limit int) ([]models.GlobalCollege, error)
	UpdateGlobalCollege(ctx context.Context, id int64, input models.UpdateGlobalCollegeRequestBody) (*models.GlobalCollege, error)
}

// To represent the Personal College Application schema
type PersonalCollegeApplicationRepository interface {
	CreatePersonalCollegeApplication(ctx context.Context, studentID uuid.UUID, application models.CreatePersonalCollegeApplicationRequestBody) (*models.PersonalCollegeApplication, error)
	ListPersonalCollegeApplicationsByStudentID(ctx context.Context, studentID uuid.UUID) ([]models.PersonalCollegeApplication, error)
	UpdateApplicationRank(ctx context.Context, studentID uuid.UUID, applicationID int64, newRank *int) ([]models.PersonalCollegeApplication, error)
	UpdatePersonalCollegeApplication(ctx context.Context, studentID uuid.UUID, applicationID int64, input models.UpdatePersonalCollegeApplicationRequestBody) (*models.PersonalCollegeApplication, error)
	DeletePersonalCollegeApplication(ctx context.Context, studentID uuid.UUID, applicationID int64) (int64, error)
}

// To represent the Counselor's view of their students and pending essay reviews
type CounselorRepository interface {
	ListPendingReviews(ctx context.Context, counselorID uuid.UUID) ([]models.PendingReview, error)
	ListStudents(ctx context.Context, counselorID uuid.UUID) ([]models.CounselorStudentRow, error)
	ListFallingBehindStudentIDs(ctx context.Context, counselorID uuid.UUID) ([]uuid.UUID, error)
	GetCounselor(ctx context.Context, id uuid.UUID) (*models.Counselor, error)
	UpdateCounselor(ctx context.Context, id uuid.UUID, input models.UpdateCounselorBody) (*models.Counselor, error)
	ListCounselors(ctx context.Context, name *string, after *pagination.NameIDKey, limit int, threshold float64) ([]models.CounselorListItem, error)
	ListEssaysForCounselor(ctx context.Context, counselorID uuid.UUID, query *string, needsReview bool, after *pagination.NameIDKey, limit int, threshold float64) ([]models.CounselorEssayListItem, error)
}

type UserRepository interface {
	// creates the users row and its student/counselor row in one transaction
	CreateUser(ctx context.Context, user models.CreateUserInput, supabase_id uuid.UUID) (*models.CreateUserOutput, error)
	FetchUser(ctx context.Context, input models.FetchUserInput) (*models.FetchUserOutput, error)
	FetchUserBySupabaseID(ctx context.Context, input models.FetchUserBySupabaseIDInput) (*models.FetchUserOutput, error)
	FetchUserByEmail(ctx context.Context, email string) (*models.FetchUserOutput, error)
	FetchSessionUserBySupabaseID(ctx context.Context, supabaseID uuid.UUID) (*models.SessionUser, error)
	UpdateResetTime(ctx context.Context, id uuid.UUID, resetTime *time.Time) error
	UpdateUser(ctx context.Context, id uuid.UUID, input models.UpdateUserBody) (*models.User, error)
	// sets pfp_key (nil clears it) and returns the updated user and the key it replaced
	SetPfpKey(ctx context.Context, id uuid.UUID, pfpKey *string) (*models.User, *string, error)
}

// To represent the methods for interacting with AWS S3 for presigned URLs for uploading and viewing videos
// Get and List generate fresh presigned URLs to avoid expiration issues
type VideoRepository interface {
	// generates a unique S3 key and a presigned PUT URL for a new video upload.
	PresignUpload(ctx context.Context, input models.PresignUploadRequestBody) (*models.PresignUploadResponse, error)
	GetVideo(ctx context.Context, s3Key string) (*models.Video, error)
	ListVideos(ctx context.Context) ([]models.Video, error)
	DeleteVideo(ctx context.Context, s3Key string) error
}

// To represent the methods for interacting with AWS S3 for profile pictures
// Upload, verify, and delete are scoped to one user's own pfps/{userID}/ keys
type PfpRepository interface {
	// generates a unique key under the user's prefix and a presigned PUT URL for it.
	PresignUpload(ctx context.Context, userID uuid.UUID, input models.PresignPfpUploadRequestBody) (*models.PresignUploadResponse, error)
	VerifyUpload(ctx context.Context, userID uuid.UUID, s3Key string) error
	GetDownloadURL(ctx context.Context, s3Key string) (string, error)
	DeletePfp(ctx context.Context, userID uuid.UUID, s3Key string) error
}

type MediaRepository interface {
	CreateMedia(ctx context.Context, item *models.CreateMediaRequestBody, youtubeVideoID *string) (*models.Media, error)
	GetMedia(ctx context.Context, id string) (*models.Media, error)
	ListAllMedia(ctx context.Context, query string, threshold float64, limit int, offset int) ([]models.Media, error)
	DeleteMedia(ctx context.Context, id string) error
	UpdateMedia(ctx context.Context, id string, fields models.UpdateMediaFields) (*models.Media, error)
}

type MediaAccessRepository interface {
	GrantMediaAccess(ctx context.Context, body *models.GrantMediaAccessRequestBody) (*models.MediaAccess, error)
	RevokeMediaAccess(ctx context.Context, id string) error
	ListAccessibleMedia(ctx context.Context, studentID string, query string, threshold float64, limit int, offset int) ([]models.AccessibleMedia, error)
	HasMediaAccess(ctx context.Context, studentID string, mediaID string) (bool, error)
	HasS3KeyAccess(ctx context.Context, studentID string, s3Key string) (bool, error)
	RecordMediaProgress(ctx context.Context, studentID string, mediaID string, status models.MediaProgressStatus) (*models.MediaAccess, error)
	GetMediaAccessStudentID(ctx context.Context, id string) (uuid.UUID, error)
}

// To represent the Essay Review Transaction schema
type EssayReviewRepository interface {
	WithTx(ctx context.Context, fn func(db dbinterface.QueryInterface) error) error
	DB() dbinterface.QueryInterface

	LockStudent(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID) (*models.Student, error)
	SetStudentBalance(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID, reviewBalance int) error
	AdjustStudentBalance(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID, delta int) error
	ListStudentsDueForReplenish(ctx context.Context, db dbinterface.QueryInterface, intervalDays int) ([]uuid.UUID, error)
	MarkReplenished(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID) error

	LockTransaction(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID) (*models.EssayReviewTransaction, error)
	FindOpenReviewForEssay(ctx context.Context, db dbinterface.QueryInterface, essayID uuid.UUID) (*uuid.UUID, error)
	FindEssayReviewStatus(ctx context.Context, db dbinterface.QueryInterface, essayID uuid.UUID) (*models.EssayReviewStatus, error)
	FindEssayStudentID(ctx context.Context, db dbinterface.QueryInterface, essayID uuid.UUID) (uuid.UUID, error)
	FindStaleOpenReviews(ctx context.Context, staleDays int) ([]uuid.UUID, error)
	InsertSpend(ctx context.Context, db dbinterface.QueryInterface, studentID, essayID uuid.UUID, amount int) (*models.EssayReviewTransaction, error)
	InsertRefund(ctx context.Context, db dbinterface.QueryInterface, charge *models.EssayReviewTransaction) (*models.EssayReviewTransaction, error)
	InsertAdjustment(ctx context.Context, db dbinterface.QueryInterface, studentID uuid.UUID, delta int) error
	LinkRefund(ctx context.Context, db dbinterface.QueryInterface, chargeID, reversalID uuid.UUID) (*models.EssayReviewTransaction, error)
	MarkCompleted(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID, feedback *string) (*models.EssayReviewTransaction, error)
}

type ChatMessageRepository interface {
	CreateChatMessage(ctx context.Context, senderID uuid.UUID, body models.CreateChatMessageRequestBody) (*models.ChatMessage, error)
	ListChats(ctx context.Context, userID uuid.UUID) ([]models.ChatSummary, error)
	ListChatMessages(ctx context.Context, userID uuid.UUID, otherUserID uuid.UUID, before *pagination.TimeIDKey, limit int) ([]models.ChatMessage, error)
	EditChatMessage(ctx context.Context, id uuid.UUID, senderID uuid.UUID, message string) (*models.ChatMessage, error)
	UpdateChatMessageReadAt(ctx context.Context, id uuid.UUID, recipientID uuid.UUID, readAt *time.Time) (*models.ChatMessage, error)
	MarkChatRead(ctx context.Context, userID uuid.UUID, otherUserID uuid.UUID) error
	GetUserRole(ctx context.Context, userID uuid.UUID) (models.Role, error)
	ListChatContacts(ctx context.Context, params models.ListChatContactsParams) ([]models.ChatContact, error)
}

type NotificationPreferencesRepository interface {
	GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*models.NotificationPreferences, error)
	UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, preferences models.UpdateNotificationPreferencesRequestBody) (*models.NotificationPreferences, error)
}

type StudentRepository interface {
	GetStudent(ctx context.Context, id uuid.UUID) (*models.Student, error)
	UpdateStudent(ctx context.Context, id uuid.UUID, input models.UpdateStudentBody) (*models.Student, error)
	ListStudents(ctx context.Context, name *string, after *pagination.NameIDKey, limit int, threshold float64, counselorID *uuid.UUID, graduationYear *int) ([]models.StudentListItem, error)
	AssignCounselor(ctx context.Context, studentUserID uuid.UUID, counselorID *uuid.UUID) (*models.Student, error)
	GetStudentIDByUserID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
}

// To represent similarity search over vector_table (vectors are written by the embed-vectors edge function)
type VectorRepository interface {
	SearchChatMessages(ctx context.Context, queryEmbedding []float32, userID uuid.UUID, limit int) ([]models.ChatMessageSearchResult, error)
	SearchTodoItems(ctx context.Context, queryEmbedding []float32, studentIDs []uuid.UUID, limit int) ([]models.TodoItemSearchResult, error)
}

// Cloudflare client
type EmbeddingClient interface {
	// embed stored content for comparison against search prompts
	Embed(ctx context.Context, text string) ([]float32, error)
	// embed search prompts for comparison against stored content
	EmbedQuery(ctx context.Context, query string) ([]float32, error)
}

type Repository struct {
	db *pgxpool.Pool

	// For each interface, add a field here
	Activity                   ActivityRepository
	Greeting                   GreetingRepository
	Extracurricular            ExtracurricularRepository
	Essay                      EssayRepository
	EssayGroup                 EssayGroupRepository
	EssayPrompt                EssayPromptRepository
	ChatMessage                ChatMessageRepository
	TodoItem                   TodoItemRepository
	GlobalCollege              GlobalCollegeRepository
	PersonalCollegeApplication PersonalCollegeApplicationRepository
	Counselor                  CounselorRepository
	Media                      MediaRepository
	MediaAccess                MediaAccessRepository
	User                       UserRepository
	Video                      VideoRepository
	Pfp                        PfpRepository
	EssayReview                EssayReviewRepository
	NotificationPreferences    NotificationPreferencesRepository
	NotificationLog            NotificationLogRepository
	Student                    StudentRepository
	Vector                     VectorRepository
	// set in InitApp only when Cloudflare is configured; nil disables similarity search
	Embedding EmbeddingClient
}

// Close closes the database connection pool
func (r *Repository) Close() error {
	r.db.Close()
	return nil
}

// GetDB returns the underlying pgxpool.Pool instance
func (r *Repository) GetDB() *pgxpool.Pool {
	return r.db
}

// NewRepository creates a new Repository instance with the given database pool
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db:                         db,
		Activity:                   activityRepository.NewActivityRepository(db),
		Greeting:                   greetingRepository.NewGreetingRepository(db),
		Extracurricular:            extracurricularRepository.NewExtracurricularRepository(db),
		Essay:                      essayRepository.NewEssayRepository(db),
		EssayGroup:                 essayGroupRepository.NewEssayGroupRepository(db),
		EssayPrompt:                essayPromptRepository.NewEssayPromptRepository(db),
		ChatMessage:                chatMessageRepository.NewChatMessageRepository(db),
		TodoItem:                   todoItemRepository.NewTodoItemRepository(db),
		GlobalCollege:              globalCollegeRepository.NewGlobalCollegeRepository(db),
		PersonalCollegeApplication: personalCollegeApplicationRepository.NewPersonalCollegeApplicationRepository(db),
		Media:                      mediaRepository.NewMediaRepository(db),
		MediaAccess:                mediaAccessRepository.NewMediaAccessRepository(db),
		User:                       userRepository.NewUserRepository(db),
		EssayReview:                essayReviewRepository.NewEssayReviewRepository(db),
		NotificationPreferences:    notificationPreferencesRepository.NewNotificationPreferencesRepository(db),
		NotificationLog:            notificationLogRepository.NewNotificationLogRepository(db),
		Counselor:                  counselorRepository.NewCounselorRepository(db),
		Student:                    studentRepository.NewStudentRepository(db),
		Vector:                     vectorRepository.NewVectorRepository(db),
	}
}
