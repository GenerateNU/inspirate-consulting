package counselor

import storage "inspirate-consulting/internal/data"

type Handler struct {
	CounselorRepository storage.CounselorRepository
	PfpRepository       storage.PfpRepository
}

// Here is where we create the handler which has reference to the CounselorRepository
func NewHandler(counselorRepository storage.CounselorRepository, pfpRepository storage.PfpRepository) *Handler {
	return &Handler{
		CounselorRepository: counselorRepository,
		PfpRepository:       pfpRepository,
	}
}
