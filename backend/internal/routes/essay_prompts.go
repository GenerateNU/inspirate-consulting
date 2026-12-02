package routes

import (
	"context"
	"inspirate-consulting/internal/auth"
	"net/http"

	"inspirate-consulting/internal/data"
	essayprompt "inspirate-consulting/internal/handlers/essay_prompt"
	"inspirate-consulting/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

// SetUpEssayPromptRoutes registers the essay prompt endpoints: list by
// college, create, update, and delete. Prompts aren't student-scoped, so
// there's no authorizer here - same as global colleges.
func SetUpEssayPromptRoutes(api huma.API, repository *data.Repository, verifyRole auth.RoleVerifier) {
	essayPromptHandler := essayprompt.NewHandler(repository.EssayPrompt)

	// Register GET /colleges/{id}/prompts handler.
	huma.Register(api, huma.Operation{
		OperationID: "list-essay-prompts",
		Method:      http.MethodGet,
		Path:        "/colleges/{id}/prompts",
		Description: "List the essay prompts offered by a college.",
		Tags:        []string{"Essay Prompts"},
	}, func(ctx context.Context, input *models.ListEssayPromptsInput) (*models.ListEssayPromptsOutput, error) {
		prompts, err := essayPromptHandler.ListEssayPromptsByCollege(ctx, input.GlobalCollegeID)
		if err != nil {
			return nil, err
		}
		return &models.ListEssayPromptsOutput{Body: prompts}, nil
	})

	// Register GET /prompts/general handler - prompts not scoped to any college (e.g. Common App).
	huma.Register(api, huma.Operation{
		OperationID: "list-general-essay-prompts",
		Method:      http.MethodGet,
		Path:        "/prompts/general",
		Description: "List essay prompts that aren't scoped to a college, e.g. the Common App personal statement.",
		Tags:        []string{"Essay Prompts"},
	}, func(ctx context.Context, input *models.ListGeneralEssayPromptsInput) (*models.ListGeneralEssayPromptsOutput, error) {
		prompts, err := essayPromptHandler.ListGeneralEssayPrompts(ctx)
		if err != nil {
			return nil, err
		}
		return &models.ListGeneralEssayPromptsOutput{Body: prompts}, nil
	})

	// Register POST /colleges/{id}/prompts handler.
	huma.Register(api, huma.Operation{
		OperationID: "create-essay-prompt",
		Middlewares: huma.Middlewares{verifyRole(api, models.CounselorRole)},
		Method:      http.MethodPost,
		Path:        "/colleges/{id}/prompts",
		Description: "Create an essay prompt for a college.",
		Tags:        []string{"Essay Prompts"},
	}, func(ctx context.Context, input *models.CreateEssayPromptInput) (*models.CreateEssayPromptOutput, error) {
		created, err := essayPromptHandler.CreateEssayPrompt(ctx, input.GlobalCollegeID, input.Body)
		if err != nil {
			return nil, err
		}
		return &models.CreateEssayPromptOutput{Body: *created}, nil
	})

	// Register PATCH /prompts/{id} handler.
	huma.Register(api, huma.Operation{
		OperationID: "update-essay-prompt",
		Middlewares: huma.Middlewares{verifyRole(api, models.CounselorRole)},
		Method:      http.MethodPatch,
		Path:        "/prompts/{id}",
		Description: "Partially update an essay prompt - only provided fields are changed.",
		Tags:        []string{"Essay Prompts"},
	}, func(ctx context.Context, input *models.UpdateEssayPromptInput) (*models.UpdateEssayPromptOutput, error) {
		updated, err := essayPromptHandler.UpdateEssayPrompt(ctx, input.ID, input.Body)
		if err != nil {
			return nil, err
		}
		return &models.UpdateEssayPromptOutput{Body: *updated}, nil
	})

	// Register DELETE /prompts/{id} handler.
	huma.Register(api, huma.Operation{
		OperationID: "delete-essay-prompt",
		Middlewares: huma.Middlewares{verifyRole(api, models.CounselorRole)},
		Method:      http.MethodDelete,
		Path:        "/prompts/{id}",
		Description: "Delete an essay prompt.",
		Tags:        []string{"Essay Prompts"},
	}, func(ctx context.Context, input *models.DeleteEssayPromptInput) (*models.DeleteEssayPromptOutput, error) {
		err := essayPromptHandler.DeleteEssayPrompt(ctx, input.ID)
		if err != nil {
			return nil, err
		}
		return &models.DeleteEssayPromptOutput{}, nil
	})
}
