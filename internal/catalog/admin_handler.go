package catalog

import (
	"encoding/json"
	"net/http"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/httpx"
)

func (h *Handler) registerAdmin(mux *http.ServeMux) {
	ed := h.guard.Require(httpx.CatalogEditors...)
	const p = "/api/v1/admin"

	mux.HandleFunc("GET "+p+"/products", ed(func(w http.ResponseWriter, r *http.Request) { h.listWith(w, r, true) }))
	mux.HandleFunc("POST "+p+"/products", ed(h.createProduct))
	mux.HandleFunc("GET "+p+"/products/{id}", ed(h.adminGetProduct))
	mux.HandleFunc("PUT "+p+"/products/{id}", ed(h.updateProduct))
	mux.HandleFunc("DELETE "+p+"/products/{id}", ed(h.archiveProduct))
	mux.HandleFunc("POST "+p+"/products/{id}/publish", ed(h.publishProduct))
	mux.HandleFunc("POST "+p+"/products/{id}/archive", ed(h.archiveProduct))
	mux.HandleFunc("PUT "+p+"/products/{id}/categories", ed(h.setCategories))
	mux.HandleFunc("PUT "+p+"/products/{id}/tags", ed(h.setTags))
	mux.HandleFunc("PUT "+p+"/products/{id}/highlights", ed(h.setHighlights))
	mux.HandleFunc("PUT "+p+"/products/{id}/content", ed(h.setContent))
	mux.HandleFunc("GET "+p+"/products/{id}/nutrition", ed(h.adminNutrition))
	mux.HandleFunc("PUT "+p+"/products/{id}/nutrition", ed(h.setNutrition))
	mux.HandleFunc("GET "+p+"/products/{id}/relations", ed(h.adminRelations))
	mux.HandleFunc("PUT "+p+"/products/{id}/relations", ed(h.setRelations))

	mux.HandleFunc("GET "+p+"/products/{id}/variants", ed(h.listVariants))
	mux.HandleFunc("POST "+p+"/products/{id}/variants", ed(h.createVariant))
	mux.HandleFunc("PUT "+p+"/variants/{id}", ed(h.updateVariant))
	mux.HandleFunc("DELETE "+p+"/variants/{id}", ed(h.deleteVariant))

	mux.HandleFunc("POST "+p+"/products/{id}/media", ed(h.addMedia))
	mux.HandleFunc("PATCH "+p+"/products/{id}/media/order", ed(h.reorderMedia))
	mux.HandleFunc("DELETE "+p+"/products/{id}/media/{mediaId}", ed(h.deleteMedia))

	mux.HandleFunc("GET "+p+"/brands", ed(h.listBrands))
	mux.HandleFunc("POST "+p+"/brands", ed(h.createBrand))
	mux.HandleFunc("PUT "+p+"/brands/{id}", ed(h.updateBrand))
	mux.HandleFunc("DELETE "+p+"/brands/{id}", ed(h.deleteBrand))

	mux.HandleFunc("GET "+p+"/tags", ed(h.listTags))
	mux.HandleFunc("POST "+p+"/tags", ed(h.createTag))
	mux.HandleFunc("PUT "+p+"/tags/{id}", ed(h.updateTag))
	mux.HandleFunc("DELETE "+p+"/tags/{id}", ed(h.deleteTag))

	mux.HandleFunc("GET "+p+"/option-types", ed(h.listOptionTypes))
	mux.HandleFunc("POST "+p+"/option-types", ed(h.createOptionType))
	mux.HandleFunc("GET "+p+"/option-types/{id}/values", ed(h.listOptionValues))
	mux.HandleFunc("POST "+p+"/option-types/{id}/values", ed(h.createOptionValue))
	mux.HandleFunc("PUT "+p+"/option-values/{id}", ed(h.updateOptionValue))
	mux.HandleFunc("DELETE "+p+"/option-values/{id}", ed(h.deleteOptionValue))
}

// respond writes v as {"data": v} with status, or the error.
func respond[T any](h *Handler, w http.ResponseWriter, r *http.Request, status int, v T, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, status, itemResponse[T]{Data: v})
}

func (h *Handler) noContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ----- products -----

func (h *Handler) adminGetProduct(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.AdminGet(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, p, err)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var in ProductInput
	if !h.decode(w, r, &in) {
		return
	}
	p, err := h.svc.CreateProduct(r.Context(), in)
	if err == nil {
		w.Header().Set("Location", "/api/v1/admin/products/"+p.ID)
	}
	respond(h, w, r, http.StatusCreated, p, err)
}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	var in ProductInput
	if !h.decode(w, r, &in) {
		return
	}
	p, err := h.svc.UpdateProduct(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, p, err)
}

func (h *Handler) publishProduct(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Publish(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, p, err)
}

func (h *Handler) archiveProduct(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Archive(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, p, err)
}

func (h *Handler) setCategories(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CategoryIDs []string `json:"category_ids"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	p, err := h.svc.SetCategories(r.Context(), r.PathValue("id"), in.CategoryIDs)
	respond(h, w, r, http.StatusOK, p, err)
}

func (h *Handler) setTags(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TagIDs []string `json:"tag_ids"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	p, err := h.svc.SetTags(r.Context(), r.PathValue("id"), in.TagIDs)
	respond(h, w, r, http.StatusOK, p, err)
}

// ----- variants -----

func (h *Handler) listVariants(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListVariants(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) createVariant(w http.ResponseWriter, r *http.Request) {
	var in VariantInput
	if !h.decode(w, r, &in) {
		return
	}
	v, err := h.svc.CreateVariant(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusCreated, v, err)
}

func (h *Handler) updateVariant(w http.ResponseWriter, r *http.Request) {
	var in VariantInput
	if !h.decode(w, r, &in) {
		return
	}
	v, err := h.svc.UpdateVariant(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, v, err)
}

func (h *Handler) deleteVariant(w http.ResponseWriter, r *http.Request) {
	h.noContent(w, r, h.svc.DeleteVariant(r.Context(), r.PathValue("id")))
}

// ----- media -----

func (h *Handler) addMedia(w http.ResponseWriter, r *http.Request) {
	var in MediaInput
	if !h.decode(w, r, &in) {
		return
	}
	m, err := h.svc.AddMedia(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusCreated, m, err)
}

func (h *Handler) reorderMedia(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MediaIDs []string `json:"media_ids"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	p, err := h.svc.ReorderMedia(r.Context(), r.PathValue("id"), in.MediaIDs)
	respond(h, w, r, http.StatusOK, p, err)
}

func (h *Handler) deleteMedia(w http.ResponseWriter, r *http.Request) {
	h.noContent(w, r, h.svc.DeleteMedia(r.Context(), r.PathValue("id"), r.PathValue("mediaId")))
}

// ----- brands -----

func (h *Handler) listBrands(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListBrands(r.Context())
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) createBrand(w http.ResponseWriter, r *http.Request) {
	var in BrandInput
	if !h.decode(w, r, &in) {
		return
	}
	b, err := h.svc.CreateBrand(r.Context(), in)
	respond(h, w, r, http.StatusCreated, b, err)
}

func (h *Handler) updateBrand(w http.ResponseWriter, r *http.Request) {
	var in BrandInput
	if !h.decode(w, r, &in) {
		return
	}
	b, err := h.svc.UpdateBrand(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, b, err)
}

func (h *Handler) deleteBrand(w http.ResponseWriter, r *http.Request) {
	h.noContent(w, r, h.svc.DeleteBrand(r.Context(), r.PathValue("id")))
}

// ----- tags -----

func (h *Handler) listTags(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListTags(r.Context(), r.URL.Query().Get("type"))
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) createTag(w http.ResponseWriter, r *http.Request) {
	var in TagInput
	if !h.decode(w, r, &in) {
		return
	}
	t, err := h.svc.CreateTag(r.Context(), in)
	respond(h, w, r, http.StatusCreated, t, err)
}

func (h *Handler) updateTag(w http.ResponseWriter, r *http.Request) {
	var in TagInput
	if !h.decode(w, r, &in) {
		return
	}
	t, err := h.svc.UpdateTag(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, t, err)
}

func (h *Handler) deleteTag(w http.ResponseWriter, r *http.Request) {
	h.noContent(w, r, h.svc.DeleteTag(r.Context(), r.PathValue("id")))
}

// ----- option types and values -----

func (h *Handler) listOptionTypes(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListOptionTypes(r.Context())
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) createOptionType(w http.ResponseWriter, r *http.Request) {
	var in OptionTypeInput
	if !h.decode(w, r, &in) {
		return
	}
	t, err := h.svc.CreateOptionType(r.Context(), in)
	respond(h, w, r, http.StatusCreated, t, err)
}

func (h *Handler) listOptionValues(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListOptionValues(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) createOptionValue(w http.ResponseWriter, r *http.Request) {
	var in OptionValueInput
	if !h.decode(w, r, &in) {
		return
	}
	v, err := h.svc.CreateOptionValue(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusCreated, v, err)
}

func (h *Handler) updateOptionValue(w http.ResponseWriter, r *http.Request) {
	var in OptionValueInput
	if !h.decode(w, r, &in) {
		return
	}
	v, err := h.svc.UpdateOptionValue(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, v, err)
}

func (h *Handler) deleteOptionValue(w http.ResponseWriter, r *http.Request) {
	h.noContent(w, r, h.svc.DeleteOptionValue(r.Context(), r.PathValue("id")))
}

// ----- product page content -----

func (h *Handler) setHighlights(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Highlights []Highlight `json:"highlights"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	list, err := h.svc.SetHighlights(r.Context(), r.PathValue("id"), in.Highlights)
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) setContent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Content json.RawMessage `json:"content"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	content, err := h.svc.SetContent(r.Context(), r.PathValue("id"), in.Content)
	respond(h, w, r, http.StatusOK, content, err)
}

func (h *Handler) adminNutrition(w http.ResponseWriter, r *http.Request) {
	tables, err := h.svc.AdminNutrition(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, tables, err)
}

func (h *Handler) setNutrition(w http.ResponseWriter, r *http.Request) {
	var in NutritionInput
	if !h.decode(w, r, &in) {
		return
	}
	tables, err := h.svc.SetNutrition(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, tables, err)
}

func (h *Handler) adminRelations(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.AdminRelations(r.Context(), r.PathValue("id"))
	respond(h, w, r, http.StatusOK, list, err)
}

func (h *Handler) setRelations(w http.ResponseWriter, r *http.Request) {
	var in RelationsInput
	if !h.decode(w, r, &in) {
		return
	}
	list, err := h.svc.SetRelations(r.Context(), r.PathValue("id"), in)
	respond(h, w, r, http.StatusOK, list, err)
}
