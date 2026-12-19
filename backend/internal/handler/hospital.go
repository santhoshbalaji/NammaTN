package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// HospitalHandler serves the Tamil Nadu government hospitals directory and the
// per-hospital stewardship workflow (managers maintain their hospital's record).
type HospitalHandler struct {
	hospitals *store.HospitalStore
	users     *store.UserStore
	issues    *store.IssueStore
}

func NewHospitalHandler(hospitals *store.HospitalStore, users *store.UserStore, issues *store.IssueStore) *HospitalHandler {
	return &HospitalHandler{hospitals: hospitals, users: users, issues: issues}
}

// List returns hospitals, optionally filtered by district, type, and/or search query.
// Query params: district (int), type (string), q (string).
func (h *HospitalHandler) List(w http.ResponseWriter, r *http.Request) {
	f := store.HospitalFilter{}

	if raw := r.URL.Query().Get("district"); raw != "" {
		id, err := strconv.Atoi(raw)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
			return
		}
		f.DistrictID = id
	}
	f.Type = r.URL.Query().Get("type")
	f.Q = r.URL.Query().Get("q")

	hospitals, err := h.hospitals.List(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hospitals")
		return
	}
	if hospitals == nil {
		hospitals = []store.Hospital{}
	}
	httputil.WriteJSON(w, http.StatusOK, hospitals)
}

// Stats returns aggregate statistics for the hospitals directory.
func (h *HospitalHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.hospitals.Stats(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hospital stats")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}

// Points returns every geotagged hospital as a lean map marker (id/name/type/
// coordinates), for the public facilities layer on the citizen map.
func (h *HospitalHandler) Points(w http.ResponseWriter, r *http.Request) {
	items, err := h.hospitals.ListPoints(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hospital points")
		return
	}
	if items == nil {
		items = []store.HospitalPoint{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Get returns a single hospital with full facilities and staff details.
func (h *HospitalHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}

	detail, err := h.hospitals.Get(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hospital")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// ---- Stewardship: per-hospital managers maintain the record ----------------

type updateHospitalRequest struct {
	Phone         string                        `json:"phone"`
	Website       string                        `json:"website"`
	Address       string                        `json:"address"`
	TalukName     string                        `json:"talukName"`
	BedsTotal     int                           `json:"bedsTotal"`
	BedsAvailable *int                          `json:"bedsAvailable"`
	Is24h         bool                          `json:"is24h"`
	IsEmergency   bool                          `json:"isEmergency"`
	Specialties   []string                      `json:"specialties"`
	Accreditation []string                      `json:"accreditation"`
	Facilities    []store.HospitalFacilityGroup `json:"facilities"`
	Staff         []store.HospitalStaff         `json:"staff"`
	BedWards      []store.HospitalBedWard       `json:"bedWards"`
	Treatments    []string                      `json:"treatments"`
	OpdHours      string                        `json:"opdHours"`
	VisitingHours string                        `json:"visitingHours"`
}

// Update edits a hospital's operational details. Allowed for an admin or a manager
// assigned to this specific hospital. (PUT /hospitals/{id})
func (h *HospitalHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	// Edit rights, widest to narrowest: admin and statewide health_dept may edit any
	// hospital; a hospital_manager may edit one they steward; a district health
	// officer may edit any hospital in their assigned district.
	if !h.canEditHospital(r.Context(), claims, id) {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to manage this hospital")
		return
	}

	var req updateHospitalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.BedsTotal < 0 || (req.BedsAvailable != nil && *req.BedsAvailable < 0) {
		httputil.WriteError(w, http.StatusBadRequest, "bed counts must be non-negative")
		return
	}
	if req.BedsAvailable != nil && *req.BedsAvailable > req.BedsTotal {
		httputil.WriteError(w, http.StatusBadRequest, "available beds cannot exceed total beds")
		return
	}

	detail, err := h.hospitals.Update(r.Context(), id, store.HospitalUpdateInput{
		Phone:         strings.TrimSpace(req.Phone),
		Website:       strings.TrimSpace(req.Website),
		Address:       strings.TrimSpace(req.Address),
		TalukName:     strings.TrimSpace(req.TalukName),
		BedsTotal:     req.BedsTotal,
		BedsAvailable: req.BedsAvailable,
		Is24h:         req.Is24h,
		IsEmergency:   req.IsEmergency,
		Specialties:   req.Specialties,
		Accreditation: req.Accreditation,
		Facilities:    req.Facilities,
		Staff:         req.Staff,
		BedWards:      req.BedWards,
		Treatments:    req.Treatments,
		OpdHours:      strings.TrimSpace(req.OpdHours),
		VisitingHours: strings.TrimSpace(req.VisitingHours),
	}, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update hospital")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// canEditHospital reports whether the caller may edit the given hospital: admin
// and statewide health_dept anywhere; a hospital_manager for one they steward; a
// district health officer for any hospital in their assigned district.
func (h *HospitalHandler) canEditHospital(ctx context.Context, claims *auth.Claims, id int) bool {
	if hasRole(claims.Roles, "admin") || hasRole(claims.Roles, "health_dept") {
		return true
	}
	if can, err := h.hospitals.CanManage(ctx, id, claims.UserID); err == nil && can {
		return true
	}
	if did, err := h.hospitals.HospitalDistrictID(ctx, id); err == nil && did != 0 {
		if can, err := h.hospitals.CanManageDistrict(ctx, claims.UserID, did); err == nil && can {
			return true
		}
	}
	return false
}

// ReportBedStatus handles POST /api/v1/health-portal/hospitals/{id}/bed-status.
// The lightweight operational check-in: report the number of currently
// available beds. Scope-checked like Update. Body: {"bedsAvailable": <int>}.
func (h *HospitalHandler) ReportBedStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if !h.canEditHospital(r.Context(), claims, id) {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to manage this hospital")
		return
	}
	var req struct {
		BedsAvailable int `json:"bedsAvailable"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.BedsAvailable < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "available beds must be non-negative")
		return
	}
	detail, err := h.hospitals.ReportBedStatus(r.Context(), id, req.BedsAvailable, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update bed status")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// ---- Health-department master-list CRUD (role health_dept or admin) ---------

// hospitalWriteRequest is the full editable record for create / full-update.
type hospitalWriteRequest struct {
	Name           string   `json:"name"`
	NameLocal      string   `json:"nameLocal"`
	HospitalType   string   `json:"hospitalType"`
	DistrictID     *int     `json:"districtId"`
	TalukName      string   `json:"talukName"`
	Address        string   `json:"address"`
	Phone          string   `json:"phone"`
	Website        string   `json:"website"`
	BedsTotal      int      `json:"bedsTotal"`
	BedsAvailable  *int     `json:"bedsAvailable"`
	Is24h          bool     `json:"is24h"`
	IsEmergency    bool     `json:"isEmergency"`
	Specialties    []string `json:"specialties"`
	Accreditation  []string `json:"accreditation"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
	IsDistrictHead bool     `json:"isDistrictHead"`
}

var validHospitalTypes = map[string]bool{
	"Medical College": true, "District": true, "Taluk": true, "CHC": true,
	"PHC": true, "ESI": true, "AYUSH": true, "Government Hospital": true,
}

// toWriteInput validates the request and converts it to the store input.
func (req *hospitalWriteRequest) toWriteInput() (store.HospitalWriteInput, string) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return store.HospitalWriteInput{}, "name is required"
	}
	htype := strings.TrimSpace(req.HospitalType)
	if !validHospitalTypes[htype] {
		return store.HospitalWriteInput{}, "invalid hospital type"
	}
	if req.BedsTotal < 0 || (req.BedsAvailable != nil && *req.BedsAvailable < 0) {
		return store.HospitalWriteInput{}, "bed counts must be non-negative"
	}
	if req.BedsAvailable != nil && *req.BedsAvailable > req.BedsTotal {
		return store.HospitalWriteInput{}, "available beds cannot exceed total beds"
	}
	return store.HospitalWriteInput{
		Name: name, NameLocal: strings.TrimSpace(req.NameLocal), HospitalType: htype,
		DistrictID: req.DistrictID, TalukName: strings.TrimSpace(req.TalukName),
		Address: strings.TrimSpace(req.Address), Phone: strings.TrimSpace(req.Phone),
		Website: strings.TrimSpace(req.Website), BedsTotal: req.BedsTotal, BedsAvailable: req.BedsAvailable,
		Is24h: req.Is24h, IsEmergency: req.IsEmergency, Specialties: req.Specialties,
		Accreditation: req.Accreditation, Latitude: req.Latitude, Longitude: req.Longitude,
		IsDistrictHead: req.IsDistrictHead,
	}, ""
}

// CreateHospital adds a hospital to the master list. (POST /health/hospitals)
func (h *HospitalHandler) CreateHospital(w http.ResponseWriter, r *http.Request) {
	var req hospitalWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in, verr := req.toWriteInput()
	if verr != "" {
		httputil.WriteError(w, http.StatusBadRequest, verr)
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	editor := ""
	if claims != nil {
		editor = claims.UserID
	}
	detail, err := h.hospitals.Create(r.Context(), in, editor)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create hospital")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, detail)
}

// UpdateHospitalFull rewrites every field of a hospital. (PUT /health/hospitals/{id})
func (h *HospitalHandler) UpdateHospitalFull(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}
	var req hospitalWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in, verr := req.toWriteInput()
	if verr != "" {
		httputil.WriteError(w, http.StatusBadRequest, verr)
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	editor := ""
	if claims != nil {
		editor = claims.UserID
	}
	detail, err := h.hospitals.UpdateFull(r.Context(), id, in, editor)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update hospital")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// DeleteHospital removes a hospital from the master list. (DELETE /health/hospitals/{id})
func (h *HospitalHandler) DeleteHospital(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}
	ok, err := h.hospitals.Delete(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete hospital")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

// MyHospitals returns the hospitals the signed-in user stewards.
// (GET /hospital-admin/me)
func (h *HospitalHandler) MyHospitals(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	// Scope by role: a district officer sees every hospital in their district(s); a
	// hospital manager sees the ones they steward. (A user can be both; we merge.)
	items := []store.Hospital{}
	seen := map[int]bool{}
	add := func(list []store.Hospital) {
		for _, hh := range list {
			if !seen[hh.ID] {
				seen[hh.ID] = true
				items = append(items, hh)
			}
		}
	}
	scope := "manager"
	if hasRole(claims.Roles, "health_district") {
		dh, err := h.hospitals.ListHospitalsForDistrictOfficer(r.Context(), claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load your hospitals")
			return
		}
		add(dh)
		scope = "district"
	}
	mh, err := h.hospitals.ListManagedByUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your hospitals")
		return
	}
	add(mh)
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"hospitals": items, "scope": scope})
}

// ---- Admin: assign / list / revoke hospital managers -----------------------

type assignManagerRequest struct {
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	DisplayLabel string `json:"displayLabel"`
	// Optional: when the email isn't a registered user yet, create the account.
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

// errUserNeedsPassword signals the email isn't registered and no password was
// given to create the account.
var errUserNeedsPassword = errors.New("no registered user with that email — provide a password to create their account")

// resolveOrCreateUser returns the user id for an email, creating a new 'user'
// account (display name + password) when it doesn't exist yet. This lets a
// ministry / district officer provision a brand-new login while enrolling them.
func (h *HospitalHandler) resolveOrCreateUser(r *http.Request, req *assignManagerRequest) (string, error) {
	if id := strings.TrimSpace(req.UserID); id != "" {
		return id, nil
	}
	email := strings.TrimSpace(req.Email)
	if email == "" {
		return "", errors.New("a userId or email is required")
	}
	u, _, err := h.users.GetByEmail(r.Context(), email)
	if err == nil {
		return u.ID, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	pw := strings.TrimSpace(req.Password)
	if len(pw) < 8 {
		return "", errUserNeedsPassword
	}
	hash, herr := auth.HashPassword(pw)
	if herr != nil {
		return "", herr
	}
	nu, cerr := h.users.CreateUser(r.Context(), email, hash, strings.TrimSpace(req.DisplayName), []string{"user"})
	if cerr != nil {
		return "", cerr
	}
	return nu.ID, nil
}

// canManageHospitalManagers reports whether the actor may manage managers of a
// hospital: admin & ministry (health_dept) anywhere; a district officer only for
// hospitals in their district.
func (h *HospitalHandler) canManageHospitalManagers(r *http.Request, claims *auth.Claims, hospitalID int) bool {
	if claims == nil {
		return false
	}
	if hasRole(claims.Roles, "admin") || hasRole(claims.Roles, "health_dept") {
		return true
	}
	if hasRole(claims.Roles, "health_district") {
		did, err := h.hospitals.HospitalDistrictID(r.Context(), hospitalID)
		if err != nil || did == 0 {
			return false
		}
		can, _ := h.hospitals.CanManageDistrict(r.Context(), claims.UserID, did)
		return can
	}
	return false
}

// AssignManager assigns (or creates-and-assigns) a user to steward a hospital.
// Callable by admin / ministry (any hospital) or a district officer (their
// district only). (POST /admin/hospitals/{id}/managers)
func (h *HospitalHandler) AssignManager(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}
	actor, _ := auth.ClaimsFromContext(r.Context())
	if !h.canManageHospitalManagers(r, actor, id) {
		httputil.WriteError(w, http.StatusForbidden, "you cannot manage managers for this hospital")
		return
	}
	var req assignManagerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	userID, err := h.resolveOrCreateUser(r, &req)
	if err != nil {
		switch {
		case errors.Is(err, errUserNeedsPassword):
			httputil.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, store.ErrEmailTaken):
			httputil.WriteError(w, http.StatusConflict, "that email is already registered")
		default:
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	createdBy := ""
	if actor != nil {
		createdBy = actor.UserID
	}
	m, err := h.hospitals.AssignManager(r.Context(), id, userID, strings.TrimSpace(req.DisplayLabel), createdBy)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrManagerExists):
			httputil.WriteError(w, http.StatusConflict, "that user already manages this hospital")
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "hospital or user not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not assign manager")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, m)
}

// ListManagers returns the stewards of one hospital. (GET /admin/hospitals/{id}/managers)
func (h *HospitalHandler) ListManagers(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid hospital id")
		return
	}
	actor, _ := auth.ClaimsFromContext(r.Context())
	if !h.canManageHospitalManagers(r, actor, id) {
		httputil.WriteError(w, http.StatusForbidden, "you cannot view managers for this hospital")
		return
	}
	items, err := h.hospitals.ListManagers(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load managers")
		return
	}
	if items == nil {
		items = []store.HospitalManager{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// RevokeManager removes a stewardship assignment. (DELETE /admin/hospital-managers/{assignmentId})
func (h *HospitalHandler) RevokeManager(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "assignmentId"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	actor, _ := auth.ClaimsFromContext(r.Context())
	if actor == nil || (!hasRole(actor.Roles, "admin") && !hasRole(actor.Roles, "health_dept")) {
		// A district officer may only revoke managers of hospitals in their district.
		did, derr := h.hospitals.ManagerAssignmentDistrict(r.Context(), id)
		can := false
		if derr == nil && did != 0 && actor != nil {
			can, _ = h.hospitals.CanManageDistrict(r.Context(), actor.UserID, did)
		}
		if !can {
			httputil.WriteError(w, http.StatusForbidden, "you cannot revoke this manager")
			return
		}
	}
	if err := h.hospitals.RevokeManager(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

// ---- Admin: enrol / list / revoke district health officers -----------------

// AssignDistrictOfficer enrols a user (by id or email) as the health officer for a
// district. (POST /admin/health-districts/{districtId}/officers)
func (h *HospitalHandler) AssignDistrictOfficer(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtId"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	var req assignManagerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	userID, err := h.resolveOrCreateUser(r, &req)
	if err != nil {
		switch {
		case errors.Is(err, errUserNeedsPassword):
			httputil.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, store.ErrEmailTaken):
			httputil.WriteError(w, http.StatusConflict, "that email is already registered")
		default:
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	actor, _ := auth.ClaimsFromContext(r.Context())
	createdBy := ""
	if actor != nil {
		createdBy = actor.UserID
	}
	o, err := h.hospitals.AssignDistrictOfficer(r.Context(), districtID, userID, strings.TrimSpace(req.DisplayLabel), createdBy)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrManagerExists):
			httputil.WriteError(w, http.StatusConflict, "that user already covers this district")
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "district or user not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not assign officer")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, o)
}

// ListDistrictOfficers returns the officers covering one district. (GET /admin/health-districts/{districtId}/officers)
func (h *HospitalHandler) ListDistrictOfficers(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtId"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	items, err := h.hospitals.ListDistrictOfficers(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load officers")
		return
	}
	if items == nil {
		items = []store.HospitalDistrictOfficer{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// RevokeDistrictOfficer removes a district officer assignment. (DELETE /admin/health-district-officers/{assignmentId})
func (h *HospitalHandler) RevokeDistrictOfficer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "assignmentId"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	if err := h.hospitals.RevokeDistrictOfficer(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

// ---- Health portal context --------------------------------------------------

// PortalContext summarises the signed-in user's scope inside the health portal.
type PortalContext struct {
	Tier          string              `json:"tier"` // "ministry" | "district" | "hospital"
	ScopeLabel    string              `json:"scopeLabel"`
	Districts     []store.DistrictRef `json:"districts"`
	HospitalCount int                 `json:"hospitalCount"`
	Hospitals     []store.Hospital    `json:"hospitals"`
}

// PortalContextHandler handles GET /api/v1/health-portal/me.
// It returns the caller's portal tier and the districts/hospitals in their scope.
func (h *HospitalHandler) PortalContextHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	var tier string
	switch {
	case hasRole(claims.Roles, "admin") || hasRole(claims.Roles, "health_dept"):
		tier = "ministry"
	case hasRole(claims.Roles, "health_district"):
		tier = "district"
	case hasRole(claims.Roles, "hospital_manager"):
		tier = "hospital"
	default:
		httputil.WriteError(w, http.StatusForbidden, "not a health portal user")
		return
	}

	ctx := r.Context()
	pc := PortalContext{
		Tier:      tier,
		Districts: []store.DistrictRef{},
		Hospitals: []store.Hospital{},
	}

	switch tier {
	case "ministry":
		st, err := h.hospitals.Stats(ctx)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load hospital stats")
			return
		}
		pc.HospitalCount = st.Total
		pc.ScopeLabel = "Tamil Nadu — all districts"

	case "district":
		districts, err := h.hospitals.DistrictsForOfficer(ctx, claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load your districts")
			return
		}
		pc.Districts = districts
		hospList, err := h.hospitals.ListHospitalsForDistrictOfficer(ctx, claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load your hospitals")
			return
		}
		pc.HospitalCount = len(hospList)
		// Build a human label from the district name(s).
		switch len(districts) {
		case 0:
			pc.ScopeLabel = "no districts assigned"
		case 1:
			pc.ScopeLabel = districts[0].Name + " district"
		default:
			pc.ScopeLabel = strconv.Itoa(len(districts)) + " districts"
		}

	case "hospital":
		hospList, err := h.hospitals.ListManagedByUser(ctx, claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load your hospitals")
			return
		}
		pc.Hospitals = hospList
		pc.HospitalCount = len(hospList)
		switch len(hospList) {
		case 0:
			pc.ScopeLabel = "no hospitals assigned"
		case 1:
			pc.ScopeLabel = hospList[0].Name
		default:
			pc.ScopeLabel = strconv.Itoa(len(hospList)) + " hospitals"
		}
	}

	httputil.WriteJSON(w, http.StatusOK, pc)
}

func hasRole(roles []string, want string) bool {
	for _, r := range roles {
		if r == want {
			return true
		}
	}
	return false
}
