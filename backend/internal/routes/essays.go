package routes

import (
	"context"
	"inspirate-consulting/internal/auth"
	"net/http"

	"inspirate-consulting/internal/data"
	"inspirate-consulting/internal/handlers/essays"
	"inspirate-consulting/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func SetUpEssayRoutes(api huma.API, repository *data.Repository, verifyRole auth.RoleVerifier, authorizer *auth.Authorizer) {
	essayHandler := essays.NewHandler(repository.Essay, authorizer, repository.EssayGroup, repository.Activity)

	// GET route that shows all of a students essay
	huma.Register(api, huma.Operation{
		OperationID: "get-essays-from-student",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole, models.CounselorRole)},
		Method:      http.MethodGet,
		Path:        "/students/{student_id}/essays",
		Description: "Shows all essays of a student",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.GetEssaysFromStudentInput) (*models.GetEssaysFromStudentOutput, error) {
		return essayHandler.GetEssaysFromStudent(ctx, input)
	})

	// GET route that shows a student's essay status counts
	huma.Register(api, huma.Operation{
		OperationID: "get-essay-status-summary",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole, models.CounselorRole)},
		Method:      http.MethodGet,
		Path:        "/students/{student_id}/essays/summary",
		Description: "Counts a student's non-archived essays per status",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.GetEssayStatusSummaryInput) (*models.GetEssayStatusSummaryOutput, error) {
		return essayHandler.GetEssayStatusSummary(ctx, input)
	})

	// POST route that inserts a row into the essays table
	huma.Register(api, huma.Operation{
		OperationID: "create-essay",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole)},
		Method:      http.MethodPost,
		Path:        "/essays",
		Description: "Creates an essay with the logged in student",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.CreateEssayInput) (*models.CreateEssayOutput, error) {
		return essayHandler.CreateEssay(ctx, input)
	})

	// PATCH route that updates a students essay status
	huma.Register(api, huma.Operation{
		OperationID: "update-essay-status",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole, models.CounselorRole)},
		Method:      http.MethodPatch,
		Path:        "/essays/{essay_id}/status",
		Description: "updates the status of a students essay. Completing it also completes the student's tasks linked to it; moving a completed essay back to not_started, drafting or in_review reopens them",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.UpdateStatusInput) (*models.UpdateStatusOutput, error) {
		return essayHandler.UpdateStatus(ctx, input)
	})

	// PATCH route that updates an essay's display name and/or word count
	huma.Register(api, huma.Operation{
		OperationID: "update-essay-details",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole, models.CounselorRole)},
		Method:      http.MethodPatch,
		Path:        "/essays/{essay_id}",
		Description: "Partially updates an essay's display name and/or word count",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.UpdateEssayDetailsInput) (*models.UpdateEssayDetailsOutput, error) {
		return essayHandler.UpdateEssayDetails(ctx, input)
	})

	// GET route that shows all essays in a group
	huma.Register(api, huma.Operation{
		OperationID: "get-essays-by-group",
		Method:      http.MethodGet,
		Path:        "/essay-groups/{essay_group_id}/essays",
		Description: "Shows all essays belonging to an essay group",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.GetEssaysByGroupInput) (*models.GetEssaysByGroupOutput, error) {
		return essayHandler.GetEssaysByGroup(ctx, input)
	})

	// PATCH route that adds an essay to a group or moves it between groups
	huma.Register(api, huma.Operation{
		OperationID: "update-essay-group",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole, models.CounselorRole)},
		Method:      http.MethodPatch,
		Path:        "/essays/{essay_id}/group",
		Description: "Adds an essay to a group, moves it to another group, or removes it from its group",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.UpdateEssayGroupInput) (*models.UpdateEssayGroupOutput, error) {
		return essayHandler.UpdateEssayGroup(ctx, input)
	})

	// Register DELETE route that lets a student delete their own essay, or a counselor delete an assigned student's essay
	huma.Register(api, huma.Operation{
		OperationID: "delete-essay",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole, models.CounselorRole)},
		Method:      http.MethodDelete,
		Path:        "/essays/{essay_id}",
		Description: "Deletes an essay given an essayID",
		Tags:        []string{"Essays"},
	}, func(ctx context.Context, input *models.DeleteEssayInput) (*struct{}, error) {
		err := essayHandler.DeleteEssay(ctx, input.EssayID)
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
}
