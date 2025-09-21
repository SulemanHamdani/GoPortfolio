package handler

import (
    "encoding/json"
    "net/http"
    "strconv"

    "backend/internal/service"
    "backend/pkg/response"

    "github.com/go-chi/chi/v5"
)

type UserHandler struct {
    svc service.UserService
}

func NewUserHandler(s service.UserService) *UserHandler { return &UserHandler{svc: s} }

type createUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

// Create godoc
// @Summary      Create user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        request  body      createUserRequest  true  "New User"
// @Success      201      {object}  model.User
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/users [post]
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req createUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.JSONError(w, http.StatusBadRequest, "invalid JSON body")
        return
    }
    u, err := h.svc.Create(r.Context(), req.Name, req.Email)
    if err != nil {
        switch err {
        case service.ErrInvalidEmail, service.ErrInvalidName:
            response.JSONError(w, http.StatusBadRequest, err.Error())
        default:
            response.JSONError(w, http.StatusInternalServerError, "failed to create user")
        }
        return
    }
    response.JSON(w, http.StatusCreated, u)
}

// GetByID godoc
// @Summary      Get user by id
// @Tags         users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  model.User
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/users/{id} [get]
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    idU64, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil {
        response.JSONError(w, http.StatusBadRequest, "invalid id")
        return
    }
    u, err := h.svc.GetByID(r.Context(), uint(idU64))
    if err != nil {
        response.JSONError(w, http.StatusNotFound, "user not found")
        return
    }
    response.JSON(w, http.StatusOK, u)
}

// List godoc
// @Summary      List users
// @Tags         users
// @Produce      json
// @Success      200  {array}  model.User
// @Failure      500  {object}  map[string]string
// @Router       /api/v1/users [get]
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    // Simple list without pagination params for brevity
    users, err := h.svc.List(r.Context(), 100, 0)
    if err != nil {
        response.JSONError(w, http.StatusInternalServerError, "failed to list users")
        return
    }
    response.JSON(w, http.StatusOK, users)
}
