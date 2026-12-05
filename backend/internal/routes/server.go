package routes

import (
	"context"
	"fmt"
	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws"
	"inspirate-consulting/internal/data/aws/sqsclient"
	"inspirate-consulting/internal/data/cloudflare/embeddingclient"
	"inspirate-consulting/internal/data/postgres"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	go_json "github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/favicon"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

type App struct {
	Server    *fiber.App
	Repo      *data.Repository
	API       huma.API
	SQSClient *sqsclient.SQSClient
}

// Initialize the App union type containing a fiber app and repository.
func InitApp(config config.Config) (*App, error) {
	ctx := context.Background()
	repo := postgres.NewRepository(ctx, config.DB)
	awsRepo := aws.NewRepository(ctx, config.S3)
	sqsClient := sqsclient.NewSQSConnection(ctx, config.SQS)
	accountSQSClient := sqsclient.NewAccountSQSConnection(ctx, config.SQS)

	// Assign the AWS repositories to the main repository
	repo.Video = awsRepo.Video
	repo.Pfp = awsRepo.Pfp

	// Similarity search is optional: without Cloudflare credentials, repo.Embedding stays nil
	embeddingClient, err := embeddingclient.NewEmbeddingClient(config.Cloudflare.AccountID, config.Cloudflare.APIToken)
	if err != nil {
		slog.Warn("similarity search disabled: Cloudflare credentials not set")
	} else {
		repo.Embedding = embeddingClient
	}

	app, humaAPI, err := SetupApp(config, repo, sqsClient, accountSQSClient)
	if err != nil {
		return nil, err
	}
	return &App{
		Server:    app,
		Repo:      repo,
		API:       humaAPI,
		SQSClient: sqsClient,
	}, nil
}

// Setup the fiber app with the specified configuration and database.
func SetupApp(config config.Config, repo *data.Repository, sqsClient *sqsclient.SQSClient, accountSQSClient *sqsclient.SQSClient) (*fiber.App, huma.API, error) {
	app := fiber.New(fiber.Config{
		JSONEncoder:  go_json.Marshal,
		JSONDecoder:  go_json.Unmarshal,
		ErrorHandler: errs.ErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(favicon.New())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))
	app.Use(logger.New())

	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:3000,http://localhost:8080,https://cdn.scalar.com,http://127.0.0.1:8080,http://10.0.2.2:8080,http://localhost:5173,http://localhost"
	}
	splitAllowedOrigins := strings.Split(allowedOrigins, ",")

	app.Use(cors.New(cors.Config{
		AllowOrigins:     splitAllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-User-ID"},
		AllowCredentials: true,
		ExposeHeaders:    []string{"Content-Length", "X-Request-ID"},
	}))

	app.Use("/user/forgot-password", limiter.New(limiter.Config{
		Max:        10,
		Expiration: time.Hour,
		KeyGenerator: func(c fiber.Ctx) string {
			if forwarded := c.Get(fiber.HeaderXForwardedFor); forwarded != "" {
				parts := strings.Split(forwarded, ",")
				return strings.TrimSpace(parts[len(parts)-1])
			}
			return c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return errs.TooManyRequests("too many password reset requests, try again later")
		},
	}))

	app.Use("/user/forgot-password", limiter.New(limiter.Config{
		Max:        3,
		Expiration: time.Hour,
		KeyGenerator: func(c fiber.Ctx) string {
			var body struct {
				Email string `json:"email"`
			}
			_ = go_json.Unmarshal(c.Body(), &body)
			return strings.TrimSpace(body.Email)
		},
		LimitReached: func(c fiber.Ctx) error {
			return errs.TooManyRequests("too many password reset requests, try again later")
		},
	}))

	humaConfig := huma.DefaultConfig("Inspirate Consulting API", "1.0.0")
	humaConfig.Info.Description = "API for the Inspirate Consulting application"
	humaConfig.Info.Contact = &huma.Contact{
		Name: "Inspirate Consulting Team",
	}
	// The docs UI sends requests to the first server entry, so a deployment has
	// to advertise its own URL or the "Send API Request" button always targets
	// the reader's own machine. PUBLIC_API_URL is deliberately unset during spec
	// generation (see cmd/apispec) so the committed openapi.yaml stays
	// deterministic and CI's up-to-date check cannot drift.
	humaConfig.Servers = []*huma.Server{
		{URL: "http://localhost:8080", Description: "Local development server"},
	}
	if publicURL := strings.TrimRight(os.Getenv("PUBLIC_API_URL"), "/"); publicURL != "" {
		humaConfig.Servers = append(
			[]*huma.Server{{URL: publicURL, Description: "This deployment"}},
			humaConfig.Servers...,
		)
	}

	humaAPI := humafiber.New(app, humaConfig)

	// Register public routes BEFORE auth middleware
	SetUpHealthRoutes(humaAPI)

	// Must run before AuthMiddleware so refreshed session cookies are written correctly
	humaAPI.UseMiddleware(auth.SetCookieMiddleware)

	// Apply auth middleware — only affects routes registered after this point
	if config.TestMode {
		humaAPI.UseMiddleware(auth.TestModeUserMiddleware(humaAPI))
	} else {
		verifier, err := auth.NewVerifier(os.Getenv("SUPABASE_URL"))
		if err != nil {
			return nil, nil, fmt.Errorf("failed to load supabase signing keys: %w", err)
		}
		humaAPI.UseMiddleware(auth.AuthMiddleware(humaAPI, verifier, config.Supabase))
		humaAPI.UseMiddleware(auth.ResolveIdentityMiddleware(humaAPI, repo.GetDB()))
	}

	verifyRole := auth.RoleVerifier(auth.VerifyRole)
	if config.TestMode {
		verifyRole = func(api huma.API, roles ...models.Role) func(huma.Context, func(huma.Context)) {
			return func(ctx huma.Context, next func(huma.Context)) { next(ctx) }
		}
	}

	app.Get("/", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).SendString("Welcome to Inspirate Consulting!")
	})

	// Register protected Huma endpoints
	if err := setupProtectedHumaRoutes(humaAPI, repo, sqsClient, accountSQSClient, config, verifyRole); err != nil {
		return nil, nil, err
	}

	return app, humaAPI, nil
}

// Setup protected Huma routes (behind auth middleware)
func setupProtectedHumaRoutes(api huma.API, repo *data.Repository, sqsClient *sqsclient.SQSClient, accountSQSClient *sqsclient.SQSClient, config config.Config, verifyRole auth.RoleVerifier) error {
	var authorizer *auth.Authorizer
	if !config.TestMode {
		authorizer = auth.NewAuthorizer(repo.GetDB())
	}

	SetUpGreetingRoutes(api, repo, verifyRole)
	SetUpExtracurricularRoutes(api, repo, verifyRole, authorizer)
	SetUpEssayRoutes(api, repo, verifyRole, authorizer)
	SetUpEssayGroupRoutes(api, repo, authorizer)
	SetUpEssayPromptRoutes(api, repo, verifyRole)
	SetUpGlobalCollegeRoutes(api, repo, verifyRole)
	SetUpTodoItemRoutes(api, repo, verifyRole, authorizer)
	SetUpPersonalCollegeApplicationRoutes(api, repo, verifyRole, authorizer)
	SetupUserRoutes(api, repo, &config, verifyRole, accountSQSClient)
	SetUpVideoRoutes(api, repo, verifyRole)
	SetUpPfpRoutes(api, repo, verifyRole)
	SetUpMediaRoutes(api, repo, verifyRole)
	SetUpMediaAccessRoutes(api, repo, verifyRole, authorizer)
	SetUpEssayReviewRoutes(api, repo, verifyRole, authorizer, sqsClient)
	SetUpStudentRoutes(api, repo, verifyRole, authorizer)
	SetUpChatMessageRoutes(api, repo)
	SetUpNotificationPreferencesRoutes(api, repo)
	SetUpNotificationRoutes(api, sqsClient)
	SetupLoginRoutes(api, repo, &config)
	SetupLogoutRoutes(api, repo, &config)
	SetupResetPasswordRoutes(api, repo, &config, verifyRole, accountSQSClient)
	SetUpCounselorRoutes(api, repo, verifyRole)
	SetUpLLMRoutes(api, repo, &config, verifyRole)
	SetUpActivityRoutes(api, repo, verifyRole)

	return nil
}
