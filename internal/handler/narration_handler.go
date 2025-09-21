package handler

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "io"
    "mime/multipart"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"

    "backend/internal/service"
    "backend/pkg/response"

    "github.com/go-chi/chi/v5"
)

type NarrationHandler struct {
    svc       service.NarrationService
    uploadDir string
}

func NewNarrationHandler(s service.NarrationService, uploadDir string) *NarrationHandler {
    return &NarrationHandler{svc: s, uploadDir: uploadDir}
}

// Create godoc
// @Summary      Create narration (upload)
// @Description  Accepts a JSON file and an audio file, stores them, and creates a narration record.
// @Tags         narrations
// @Accept       mpfd
// @Produce      json
// @Param        json   formData  file  true  "Narration JSON"
// @Param        audio  formData  file  true  "Narration audio"
// @Success      201    {object}  model.Narration
// @Failure      400    {object}  map[string]string
// @Failure      500    {object}  map[string]string
// @Router       /api/v1/narrations [post]
func (h *NarrationHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Limit in-memory multipart parsing to 32MB; larger parts stream to disk temp files.
    if err := r.ParseMultipartForm(32 << 20); err != nil {
        response.JSONError(w, http.StatusBadRequest, "invalid multipart form")
        return
    }

    if r.MultipartForm == nil || len(r.MultipartForm.File["json"]) == 0 {
        response.JSONError(w, http.StatusBadRequest, "missing json file field 'json'")
        return
    }
    if len(r.MultipartForm.File["audio"]) == 0 {
        response.JSONError(w, http.StatusBadRequest, "missing audio file field 'audio'")
        return
    }

    jsonHeader := r.MultipartForm.File["json"][0]
    audioHeader := r.MultipartForm.File["audio"][0]

    baseDir := filepath.Join(h.uploadDir, "narrations")
    jsonDir := filepath.Join(baseDir, "json")
    audioDir := filepath.Join(baseDir, "audio")
    if err := os.MkdirAll(jsonDir, 0o755); err != nil {
        response.JSONError(w, http.StatusInternalServerError, "failed to prepare storage")
        return
    }
    if err := os.MkdirAll(audioDir, 0o755); err != nil {
        response.JSONError(w, http.StatusInternalServerError, "failed to prepare storage")
        return
    }

    // Save files
    ts := time.Now().UTC().Format("20060102T150405Z")
    jsonPath, err := saveUploadedFile(jsonHeader, jsonDir, fmt.Sprintf("narration-%s-json", ts))
    if err != nil {
        response.JSONError(w, http.StatusInternalServerError, "failed to save json file")
        return
    }
    audioPath, err := saveUploadedFile(audioHeader, audioDir, fmt.Sprintf("narration-%s-audio", ts))
    if err != nil {
        // best-effort cleanup json on error saving audio
        _ = os.Remove(jsonPath)
        response.JSONError(w, http.StatusInternalServerError, "failed to save audio file")
        return
    }

    // Call service with stored paths
    narr, err := h.svc.Create(r.Context(), jsonPath, audioPath)
    if err != nil {
        response.JSONError(w, http.StatusInternalServerError, err.Error())
        return
    }
    response.JSON(w, http.StatusCreated, narr)
}

// GetByID godoc
// @Summary      Get narration by id
// @Tags         narrations
// @Produce      json
// @Param        id   path      int  true  "Narration ID"
// @Success      200  {object}  model.Narration
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/narrations/{id} [get]
func (h *NarrationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    var id uint
    if id64, convErr := parseUint(idStr); convErr == nil {
        id = uint(id64)
    } else {
        response.JSONError(w, http.StatusBadRequest, "invalid id")
        return
    }

    narr, err := h.svc.GetByID(r.Context(), id)
    if err != nil {
        response.JSONError(w, http.StatusNotFound, "narration not found")
        return
    }
    response.JSON(w, http.StatusOK, narr)
}

// List godoc
// @Summary      List narrations
// @Tags         narrations
// @Produce      json
// @Success      200  {array}  model.Narration
// @Failure      500  {object}  map[string]string
// @Router       /api/v1/narrations [get]
func (h *NarrationHandler) List(w http.ResponseWriter, r *http.Request) {
    narrations, err := h.svc.List(r.Context(), 100, 0)
    if err != nil {
        response.JSONError(w, http.StatusInternalServerError, "failed to list narrations")
        return
    }
    response.JSON(w, http.StatusOK, narrations)
}

// Audio godoc
// @Summary      Get narration audio
// @Tags         narrations
// @Produce      octet-stream
// @Param        id   path      int  true  "Narration ID"
// @Success      200  {file}    file
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/narrations/{id}/audio [get]
func (h *NarrationHandler) Audio(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id64, err := parseUint(idStr)
    if err != nil {
        response.JSONError(w, http.StatusBadRequest, "invalid id")
        return
    }
    narr, err := h.svc.GetByID(r.Context(), uint(id64))
    if err != nil {
        response.JSONError(w, http.StatusNotFound, "narration not found")
        return
    }

    filePath, ok := h.safePath(narr.NarrationAudioPath)
    if !ok {
        response.JSONError(w, http.StatusNotFound, "audio not available")
        return
    }
    if _, err := os.Stat(filePath); err != nil {
        response.JSONError(w, http.StatusNotFound, "audio not found")
        return
    }

    // Suggest inline playback
    name := filepath.Base(filePath)
    w.Header().Set("Content-Disposition", "inline; filename=\""+name+"\"")
    ext := strings.ToLower(filepath.Ext(name))
    switch ext {
    case ".mp3":
        w.Header().Set("Content-Type", "audio/mpeg")
    case ".wav":
        w.Header().Set("Content-Type", "audio/wav")
    default:
        w.Header().Set("Content-Type", "application/octet-stream")
    }
    http.ServeFile(w, r, filePath)
}

// Transcript godoc
// @Summary      Get narration transcript JSON
// @Tags         narrations
// @Produce      json
// @Param        id   path      int  true  "Narration ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/narrations/{id}/transcript [get]
func (h *NarrationHandler) Transcript(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id64, err := parseUint(idStr)
    if err != nil {
        response.JSONError(w, http.StatusBadRequest, "invalid id")
        return
    }
    narr, err := h.svc.GetByID(r.Context(), uint(id64))
    if err != nil {
        response.JSONError(w, http.StatusNotFound, "narration not found")
        return
    }

    filePath, ok := h.safePath(narr.NarrationJsonPath)
    if !ok {
        response.JSONError(w, http.StatusNotFound, "transcript not available")
        return
    }
    if _, err := os.Stat(filePath); err != nil {
        response.JSONError(w, http.StatusNotFound, "transcript not found")
        return
    }
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    name := filepath.Base(filePath)
    w.Header().Set("Content-Disposition", "inline; filename=\""+name+"\"")
    http.ServeFile(w, r, filePath)
}

// safePath ensures the provided path resides within the configured upload directory.
func (h *NarrationHandler) safePath(p string) (string, bool) {
    clean := filepath.Clean(p)
    baseAbs, err := filepath.Abs(h.uploadDir)
    if err != nil {
        return "", false
    }
    var pAbs string
    if filepath.IsAbs(clean) {
        pAbs = clean
    } else {
        pAbs, err = filepath.Abs(clean)
        if err != nil {
            return "", false
        }
    }
    rel, err := filepath.Rel(baseAbs, pAbs)
    if err != nil || strings.HasPrefix(rel, "..") {
        return "", false
    }
    return pAbs, true
}

// saveUploadedFile stores the given uploaded file to dstDir using a unique name.
// Returns the full filesystem path.
func saveUploadedFile(fh *multipart.FileHeader, dstDir, prefix string) (string, error) {
    // Open source
    src, err := fh.Open()
    if err != nil {
        return "", err
    }
    defer src.Close()

    // Build unique filename
    ext := filepath.Ext(fh.Filename)
    if ext == "" {
        // attempt to infer json by field name; otherwise default .bin
        nameLower := strings.ToLower(fh.Filename)
        if strings.Contains(nameLower, "json") {
            ext = ".json"
        } else if strings.Contains(nameLower, "wav") {
            ext = ".wav"
        } else if strings.Contains(nameLower, "mp3") {
            ext = ".mp3"
        } else {
            ext = ".bin"
        }
    }
    randSuf, _ := randHex(6)
    filename := fmt.Sprintf("%s-%s%s", prefix, randSuf, ext)
    dstPath := filepath.Join(dstDir, filename)

    // Create destination and copy
    dst, err := os.Create(dstPath)
    if err != nil {
        return "", err
    }
    defer dst.Close()

    if _, err := io.Copy(dst, src); err != nil {
        _ = os.Remove(dstPath)
        return "", err
    }
    return dstPath, nil
}

func randHex(n int) (string, error) {
    b := make([]byte, n)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}

func parseUint(s string) (uint64, error) {
    // local helper avoids extra imports in this file
    var v uint64
    for _, ch := range s {
        if ch < '0' || ch > '9' {
            return 0, fmt.Errorf("not a uint")
        }
        v = v*10 + uint64(ch-'0')
    }
    return v, nil
}
