package link

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/muhinfa/link-shortener/configs"
	"github.com/muhinfa/link-shortener/pkg/middleware"
	"github.com/muhinfa/link-shortener/pkg/req"
	"github.com/muhinfa/link-shortener/pkg/res"
)

type LinkServiceInterface interface {
	CreateLink(url string) (*Link, error)
	GoToLink(hash string) (*Link, error)
	UpdateLink(input UpdateLinkInput) (*Link, error)
	DeleteLink(id uint64) error
	GetLink(limit, offset int) ([]Link, error)
	Count() int64
}

type LinkHandlerDeps struct {
	LinkServiceInterface
	Config *configs.Config
}

type linkHandler struct {
	LinkServiceInterface
}

func NewLinkHandler(r *http.ServeMux, deps LinkHandlerDeps) {
	handler := &linkHandler{
		LinkServiceInterface: deps.LinkServiceInterface,
	}
	r.Handle("POST /link", middleware.IsAuthed(handler.create(), deps.Config.Auth))
	r.Handle("PUT /link/{id}", middleware.IsAuthed(handler.update(), deps.Config.Auth))
	r.Handle("DELETE /link/{id}", middleware.IsAuthed(handler.delete(), deps.Config.Auth))
	r.Handle("GET /{hash}", middleware.IsAuthed(handler.goTo(), deps.Config.Auth))
	r.Handle("GET /link", middleware.IsAuthed(handler.getAll(), deps.Config.Auth))
}

func (h *linkHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LinkCreateRequest](&w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		createdLink, err := h.CreateLink(body.URL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res.JSON(w, http.StatusCreated, createdLink)
	}
}

func (h *linkHandler) update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		if email, ok := r.Context().Value(middleware.ContextEmailKey).(string); ok {
			fmt.Println(email)
		}

		body, err := req.HandleBody[LinkUpdateRequest](&w, r)
		if err != nil {
			return
		}

		updatedLink, err := h.UpdateLink(UpdateLinkInput{
			ID:   id,
			URL:  body.URL,
			Hash: body.Hash,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res.JSON(w, http.StatusOK, updatedLink)
	}
}

func (h *linkHandler) delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		if err = h.DeleteLink(id); err != nil {
			if errors.Is(err, errors.New(ErrNotFound)) {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		res.JSON(w, http.StatusNoContent, nil)
	}
}

func (h *linkHandler) goTo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("hash")
		link, err := h.GoToLink(id)
		if err != nil {
			fmt.Println("Failed to get link by hash:", err)
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Redirect(w, r, link.URL, http.StatusTemporaryRedirect)
	}
}

func (h *linkHandler) getAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, err := getParam("limit", r)
		if err != nil {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}
		offset, err := getParam("offset", r)
		if err != nil {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
		links, err := h.GetLink(limit, offset)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		count := h.Count()

		res.JSON(w, http.StatusOK, getAllLinksResponse{
			Links: links,
			Count: count,
		})
	}
}

func getParam(name string, r *http.Request) (int, error) {
	return strconv.Atoi(r.URL.Query().Get(name))
}
