package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"seed-germination-inspection/internal/app"
	"seed-germination-inspection/internal/domain"
)

type Server struct {
	service *app.Service
	mux     *http.ServeMux
}

func NewServer(service *app.Service) *Server {
	s := &Server{service: service, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /batches", s.createBatch)
	s.mux.HandleFunc("GET /batches", s.listBatches)
	s.mux.HandleFunc("GET /crops", s.listCrops)
	s.mux.HandleFunc("GET /batches/{id}", s.getBatch)
	s.mux.HandleFunc("GET /batches/{id}/summary", s.getSummary)
	s.mux.HandleFunc("GET /batches/{id}/audit", s.getAudit)
	s.mux.HandleFunc("POST /batches/{id}/allocate-trays", s.allocateTrays)
	s.mux.HandleFunc("GET /batches/{id}/trays", s.listTrays)
	s.mux.HandleFunc("POST /batches/{id}/rounds/{roundNo}/open", s.openRound)
	s.mux.HandleFunc("POST /batches/{id}/rounds/{roundNo}/environment", s.recordEnvironment)
	s.mux.HandleFunc("POST /batches/{id}/rounds/{roundNo}/observations", s.submitObservation)
	s.mux.HandleFunc("GET /batches/{id}/rounds/{roundNo}/observations", s.listObservations)
	s.mux.HandleFunc("GET /batches/{id}/review-tasks", s.listReviewTasks)
	s.mux.HandleFunc("POST /review-tasks/{id}/lock", s.lockReviewTask)
	s.mux.HandleFunc("POST /review-tasks/{id}/complete", s.completeReviewTask)
	s.mux.HandleFunc("POST /batches/{id}/terminate", s.terminateBatch)
	s.mux.HandleFunc("POST /batches/{id}/conclusion", s.generateConclusion)
	s.mux.HandleFunc("GET /health", s.health)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"}, nil)
}

func (s *Server) listBatches(w http.ResponseWriter, r *http.Request) {
	batches, err := s.service.ListBatches(r.Context())
	writeJSON(w, batches, err)
}

func (s *Server) listCrops(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, domain.PublicCropRules(), nil)
}

func (s *Server) createBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number        string          `json:"number"`
		Crop          domain.CropKind `json:"crop"`
		SubmittedDate string          `json:"submitted_date"`
		TrayCount     int             `json:"tray_count"`
		TrayCapacity  int             `json:"tray_capacity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid json"))
		return
	}
	date, err := time.Parse(time.DateOnly, req.SubmittedDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid submitted_date"))
		return
	}
	batch, err := s.service.CreateBatch(r.Context(), app.CreateBatchInput{
		Number:        req.Number,
		Crop:          req.Crop,
		SubmittedDate: date,
		TrayCount:     req.TrayCount,
		TrayCapacity:  req.TrayCapacity,
	})
	writeJSON(w, batch, err)
}

func (s *Server) getBatch(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid batch id"))
		return
	}
	batch, err := s.service.GetBatch(r.Context(), id)
	writeJSON(w, batch, err)
}

func (s *Server) getSummary(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	summary, err := s.service.BuildFlowSummary(r.Context(), id)
	writeJSON(w, summary, err)
}

func (s *Server) getAudit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	report, err := s.service.BuildAuditReport(r.Context(), id)
	writeJSON(w, report, err)
}

func (s *Server) allocateTrays(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid batch id"))
		return
	}
	trays, err := s.service.AllocateTrays(r.Context(), id)
	writeJSON(w, trays, err)
}

func (s *Server) listTrays(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	trays, err := s.service.ListTrays(r.Context(), id)
	writeJSON(w, trays, err)
}

func (s *Server) openRound(w http.ResponseWriter, r *http.Request) {
	id, roundNo, err := parseBatchRound(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	round, err := s.service.OpenRound(r.Context(), id, roundNo)
	writeJSON(w, round, err)
}

func (s *Server) recordEnvironment(w http.ResponseWriter, r *http.Request) {
	id, roundNo, err := parseBatchRound(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Temperature float64 `json:"temperature"`
		Humidity    float64 `json:"humidity"`
		Recorder    string  `json:"recorder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid json"))
		return
	}
	reading, err := s.service.RecordEnvironment(r.Context(), id, roundNo, req.Temperature, req.Humidity, req.Recorder)
	writeJSON(w, reading, err)
}

func (s *Server) submitObservation(w http.ResponseWriter, r *http.Request) {
	id, roundNo, err := parseBatchRound(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		TrayID         int64  `json:"tray_id"`
		Observer       string `json:"observer"`
		Germinated     int    `json:"germinated"`
		Molded         int    `json:"molded"`
		Damaged        int    `json:"damaged"`
		Abnormal       bool   `json:"abnormal"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid json"))
		return
	}
	record, err := s.service.SubmitObservation(r.Context(), id, app.ObservationInput{
		RoundNo:        roundNo,
		TrayID:         req.TrayID,
		Observer:       req.Observer,
		Germinated:     req.Germinated,
		Molded:         req.Molded,
		Damaged:        req.Damaged,
		Abnormal:       req.Abnormal,
		IdempotencyKey: req.IdempotencyKey,
	})
	writeJSON(w, record, err)
}

func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	id, roundNo, err := parseBatchRound(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	records, err := s.service.ListObservations(r.Context(), id, roundNo)
	writeJSON(w, records, err)
}

func (s *Server) listReviewTasks(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	tasks, err := s.service.ListReviewTasks(r.Context(), id)
	writeJSON(w, tasks, err)
}

func (s *Server) lockReviewTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Reviewer   string `json:"reviewer"`
		TTLSeconds int    `json:"ttl_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid json"))
		return
	}
	if req.TTLSeconds <= 0 {
		req.TTLSeconds = 900
	}
	task, err := s.service.LockReviewTask(r.Context(), id, req.Reviewer, time.Duration(req.TTLSeconds)*time.Second)
	writeJSON(w, task, err)
}

func (s *Server) completeReviewTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Reviewer string                `json:"reviewer"`
		Decision domain.ReviewDecision `json:"decision"`
		Note     string                `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid json"))
		return
	}
	task, err := s.service.CompleteReviewTask(r.Context(), id, req.Reviewer, req.Decision, req.Note)
	writeJSON(w, task, err)
}

func (s *Server) terminateBatch(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, domain.NewError(domain.ErrInvalidObservation, "invalid json"))
		return
	}
	err = s.service.TerminateBatch(r.Context(), id, req.Reason)
	writeJSON(w, map[string]string{"status": "terminated"}, err)
}

func (s *Server) generateConclusion(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	conclusion, err := s.service.GenerateConclusion(r.Context(), id)
	writeJSON(w, conclusion, err)
}

func parseBatchRound(r *http.Request) (int64, int, error) {
	id, err := parseID(r, "id")
	if err != nil {
		return 0, 0, err
	}
	roundNo, err := strconv.Atoi(r.PathValue("roundNo"))
	if err != nil {
		return 0, 0, domain.NewError(domain.ErrInvalidObservation, "invalid round number")
	}
	return id, roundNo, nil
}

func parseID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return 0, domain.NewError(domain.ErrInvalidObservation, "invalid id")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, value any, err error) {
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":    string(domain.CodeOf(err)),
		"message": strings.TrimSpace(err.Error()),
	})
}

func statusFor(err error) int {
	switch domain.CodeOf(err) {
	case domain.ErrNotFound:
		return http.StatusNotFound
	case domain.ErrDuplicateSubmit, domain.ErrReviewLockConflict, domain.ErrInvalidState:
		return http.StatusConflict
	case domain.ErrEnvironmentMissing, domain.ErrEnvironmentInvalid, domain.ErrInvalidCrop, domain.ErrInvalidObservation, domain.ErrConditionNotMet:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
