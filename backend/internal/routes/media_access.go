package routes

import (
	"context"
	"net/http"

	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/data"
	mediaaccess "inspirate-consulting/internal/handlers/media_access"
	"inspirate-consulting/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func SetUpMediaAccessRoutes(api huma.API, repository *data.Repository, verifyRole auth.RoleVerifier, authorizer *auth.Authorizer) {
	mediaAccessHandler := mediaaccess.NewHandler(repository.MediaAccess, authorizer)

	//Register POST /media-access handler
	huma.Register(api, huma.Operation{
		OperationID: "create-media-access",
		Middlewares: huma.Middlewares{verifyRole(api, models.CounselorRole)},
		Method:      http.MethodPost,
		Path:        "/media-access",
		Description: "Allow a counselor to give a student access to a video",
		Tags:        []string{"Media Access"},
	}, func(ctx context.Context, input *models.GrantMediaAccessInput) (*models.GrantMediaAccessOutput, error) {
		createdAccess, err := mediaAccessHandler.GrantMediaAccess(ctx, &input.Body)
		if err != nil {
			return nil, err
		}

		return &models.GrantMediaAccessOutput{Body: *createdAccess}, nil
	})

	//Register DELETE media-access/{id} handler
	huma.Register(api, huma.Operation{
		OperationID: "delete-media-access",
		Middlewares: huma.Middlewares{verifyRole(api, models.CounselorRole)},
		Method:      http.MethodDelete,
		Path:        "/media-access/{id}",
		Description: "Allow a counselor to revoke a student access to a video",
		Tags:        []string{"Media Access"},
	}, func(ctx context.Context, input *models.RevokeMediaAccessInput) (*struct{}, error) {
		err := mediaAccessHandler.RevokeMediaAccess(ctx, input.ID)
		if err != nil {
			return nil, err
		}

		return nil, nil
	})

	//Register GET /media-access handler
	huma.Register(api, huma.Operation{
		OperationID: "get-media-access",
		Method:      http.MethodGet,
		Path:        "/media-access",
		Description: "Allow students to fetch only videos they have access to, with their progress and due date",
		Tags:        []string{"Media Access"},
	}, func(ctx context.Context, input *models.ListAccessibleMediaInput) (*models.ListAccessibleMediaOutput, error) {
		fetchedAccessibleMedia, err := mediaAccessHandler.ListAccessibleMedia(ctx, input.Query, input.Limit, input.Offset)
		if err != nil {
			return nil, err
		}

		return &models.ListAccessibleMediaOutput{Body: fetchedAccessibleMedia}, nil
	})

	//Register POST /media/{id}/progress handler
	huma.Register(api, huma.Operation{
		OperationID: "record-media-progress",
		Middlewares: huma.Middlewares{verifyRole(api, models.StudentRole)},
		Method:      http.MethodPost,
		Path:        "/media/{id}/progress",
		Description: "Mark media as started (student opened it), completed (student marked it done) or incomplete (student unmarked it). Completing or unmarking also completes or reopens the student's tasks linked to the media",
		Tags:        []string{"Media Access"},
	}, func(ctx context.Context, input *models.RecordMediaProgressInput) (*models.RecordMediaProgressOutput, error) {
		access, err := mediaAccessHandler.RecordMediaProgress(ctx, input.ID, input.Body.Status)
		if err != nil {
			return nil, err
		}

		return &models.RecordMediaProgressOutput{Body: *access}, nil
	})

}
