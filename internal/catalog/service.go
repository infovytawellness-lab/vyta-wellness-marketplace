package catalog

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/infovytawellness-lab/vyta-wellness-marketplace-backend-services/internal/platform/storage"
)

// ObjectStore is the part of the image bucket the catalog needs.
type ObjectStore interface {
	Head(ctx context.Context, key string) (storage.ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	PublicURL(key string) (string, bool)
}

// UploadPrefix is where images uploaded through the API are stored. Only objects under it
// are deleted from the bucket when their last product image is removed; images that were
// already in the bucket are never deleted by the API.
const UploadPrefix = "product-images/"

// Service holds the catalog business rules.
type Service struct {
	repo     *Repository
	store    ObjectStore // nil when image storage is not configured
	currency string
	log      *slog.Logger
}

// NewService creates a catalog service. store may be nil; currency is the store currency
// (e.g. AED) given to new variants.
func NewService(repo *Repository, store ObjectStore, currency string, log *slog.Logger) *Service {
	return &Service{repo: repo, store: store, currency: currency, log: log}
}

// Currency returns the store currency.
func (s *Service) Currency() string { return s.currency }

func parseID(id string) (string, error) {
	canonical, ok := normalizeID(id)
	if !ok {
		return "", ErrNotFound
	}
	return canonical, nil
}

// parseIDs validates and de-duplicates a list of ids, keeping order.
func parseIDs(list []string, field string, max int) ([]string, error) {
	if len(list) > max {
		return nil, fieldError(field, fmt.Sprintf("can contain at most %d ids", max))
	}
	out := make([]string, 0, len(list))
	seen := map[string]bool{}
	for _, raw := range list {
		id, ok := normalizeID(raw)
		if !ok {
			return nil, fieldError(field, "must contain valid ids")
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

// ----- public -----

// List returns a page of products and the total count.
func (s *Service) List(ctx context.Context, f ListFilter) ([]ProductSummary, int, error) {
	return s.repo.ListProducts(ctx, f.normalize())
}

// Facets returns filter options with counts for the products matching f.
func (s *Service) Facets(ctx context.Context, f ListFilter) (Facets, error) {
	return s.repo.Facets(ctx, f.normalize())
}

// Get returns a published product by slug or by id.
func (s *Service) Get(ctx context.Context, key string) (Product, error) {
	key = strings.TrimSpace(key)
	if id, ok := normalizeID(key); ok {
		return s.repo.GetProduct(ctx, id, true, false)
	}
	key = strings.ToLower(key)
	if !slugPattern.MatchString(key) {
		return Product{}, ErrNotFound
	}
	return s.repo.GetProduct(ctx, key, false, false)
}

// Suggest returns autocomplete results; queries shorter than 2 characters return nothing.
func (s *Service) Suggest(ctx context.Context, q string) ([]Suggestion, error) {
	q = strings.TrimSpace(q)
	runes := []rune(q)
	if len(runes) < 2 {
		return []Suggestion{}, nil
	}
	if len(runes) > 100 {
		q = string(runes[:100])
	}
	return s.repo.Suggest(ctx, q)
}

// Availability returns the stock state of a variant.
func (s *Service) Availability(ctx context.Context, id string) (Availability, error) {
	id, err := parseID(id)
	if err != nil {
		return Availability{}, err
	}
	return s.repo.VariantAvailability(ctx, id)
}

// ----- admin: products -----

// AdminGet returns any product by id, with stock and image keys.
func (s *Service) AdminGet(ctx context.Context, id string) (Product, error) {
	id, err := parseID(id)
	if err != nil {
		return Product{}, err
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

// CreateProduct validates and stores a new draft product.
func (s *Service) CreateProduct(ctx context.Context, in ProductInput) (Product, error) {
	in.Normalize()
	if err := in.Validate(); err != nil {
		return Product{}, err
	}
	id, err := s.repo.CreateProduct(ctx, in)
	if err != nil {
		return Product{}, slugConflict(err)
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

// UpdateProduct replaces a product's own fields.
func (s *Service) UpdateProduct(ctx context.Context, id string, in ProductInput) (Product, error) {
	id, err := parseID(id)
	if err != nil {
		return Product{}, err
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return Product{}, err
	}
	if err := s.repo.UpdateProduct(ctx, id, in); err != nil {
		return Product{}, slugConflict(err)
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

func slugConflict(err error) error {
	if errors.Is(err, ErrConflict) {
		return fieldError("slug", "is already used by another product")
	}
	return err
}

// Publish makes a product visible in the store.
func (s *Service) Publish(ctx context.Context, id string) (Product, error) {
	id, err := parseID(id)
	if err != nil {
		return Product{}, err
	}
	if err := s.repo.Publish(ctx, id); err != nil {
		return Product{}, err
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

// Archive hides a product from the store.
func (s *Service) Archive(ctx context.Context, id string) (Product, error) {
	id, err := parseID(id)
	if err != nil {
		return Product{}, err
	}
	if err := s.repo.Archive(ctx, id); err != nil {
		return Product{}, err
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

// SetCategories replaces a product's categories.
func (s *Service) SetCategories(ctx context.Context, id string, categoryIDs []string) (Product, error) {
	id, err := parseID(id)
	if err != nil {
		return Product{}, err
	}
	ids, err := parseIDs(categoryIDs, "category_ids", 20)
	if err != nil {
		return Product{}, err
	}
	if err := s.repo.SetProductCategories(ctx, id, ids); err != nil {
		return Product{}, err
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

// SetTags replaces a product's tags.
func (s *Service) SetTags(ctx context.Context, id string, tagIDs []string) (Product, error) {
	id, err := parseID(id)
	if err != nil {
		return Product{}, err
	}
	ids, err := parseIDs(tagIDs, "tag_ids", 50)
	if err != nil {
		return Product{}, err
	}
	if err := s.repo.SetProductTags(ctx, id, ids); err != nil {
		return Product{}, err
	}
	return s.repo.GetProduct(ctx, id, true, true)
}

// ----- admin: variants -----

// ListVariants returns a product's variants with stock.
func (s *Service) ListVariants(ctx context.Context, productID string) ([]Variant, error) {
	productID, err := parseID(productID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListVariants(ctx, productID)
}

// CreateVariant adds a variant priced in the store currency.
func (s *Service) CreateVariant(ctx context.Context, productID string, in VariantInput) (Variant, error) {
	productID, err := parseID(productID)
	if err != nil {
		return Variant{}, err
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return Variant{}, err
	}
	id, err := s.repo.CreateVariant(ctx, productID, in, s.currency)
	if err != nil {
		return Variant{}, err
	}
	return s.repo.GetVariant(ctx, id)
}

// UpdateVariant replaces a variant. Its currency does not change.
func (s *Service) UpdateVariant(ctx context.Context, id string, in VariantInput) (Variant, error) {
	id, err := parseID(id)
	if err != nil {
		return Variant{}, err
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return Variant{}, err
	}
	if err := s.repo.UpdateVariant(ctx, id, in); err != nil {
		return Variant{}, err
	}
	return s.repo.GetVariant(ctx, id)
}

// DeleteVariant removes a variant.
func (s *Service) DeleteVariant(ctx context.Context, id string) error {
	id, err := parseID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteVariant(ctx, id)
}

// ----- admin: media -----

// AddMedia checks that the object exists in the bucket and is an accepted image no larger
// than MaxImageBytes, then attaches it to the product.
func (s *Service) AddMedia(ctx context.Context, productID string, in MediaInput) (Media, error) {
	productID, err := parseID(productID)
	if err != nil {
		return Media{}, err
	}
	in.normalize()
	if err := in.validate(); err != nil {
		return Media{}, err
	}
	if s.store == nil {
		return Media{}, ErrStorageUnavailable
	}
	url, ok := s.store.PublicURL(in.ObjectKey)
	if !ok {
		return Media{}, ErrStorageUnavailable
	}
	info, err := s.store.Head(ctx, in.ObjectKey)
	if errors.Is(err, storage.ErrNotFound) {
		return Media{}, fieldError("object_key", "no uploaded file has this key")
	}
	if err != nil {
		return Media{}, err
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.SplitN(info.ContentType, ";", 2)[0]))
	if _, ok := AllowedImageTypes[contentType]; !ok {
		return Media{}, fieldError("object_key", "must be a JPEG, PNG or WebP image")
	}
	if info.Size <= 0 || info.Size > MaxImageBytes {
		return Media{}, fieldError("object_key", fmt.Sprintf("image must be between 1 byte and %d MB", MaxImageBytes>>20))
	}
	return s.repo.AddMedia(ctx, productID, in, url)
}

// ReorderMedia sets the order of a product's images.
func (s *Service) ReorderMedia(ctx context.Context, productID string, mediaIDs []string) (Product, error) {
	productID, err := parseID(productID)
	if err != nil {
		return Product{}, err
	}
	ids, err := parseIDs(mediaIDs, "media_ids", 100)
	if err != nil {
		return Product{}, err
	}
	if len(ids) != len(mediaIDs) {
		return Product{}, fieldError("media_ids", "must not repeat an id")
	}
	if err := s.repo.ReorderMedia(ctx, productID, ids); err != nil {
		return Product{}, err
	}
	return s.repo.GetProduct(ctx, productID, true, true)
}

// DeleteMedia removes an image from a product. A file uploaded through the API is also
// deleted from the bucket once no product uses it; failures there are only logged.
func (s *Service) DeleteMedia(ctx context.Context, productID, mediaID string) error {
	productID, err := parseID(productID)
	if err != nil {
		return err
	}
	mediaID, err = parseID(mediaID)
	if err != nil {
		return err
	}
	key, stillUsed, err := s.repo.DeleteMedia(ctx, productID, mediaID)
	if err != nil {
		return err
	}
	if !stillUsed && s.store != nil && strings.HasPrefix(key, UploadPrefix) {
		if err := s.store.Delete(ctx, key); err != nil {
			s.log.WarnContext(ctx, "could not delete image from bucket", "key", key, "error", err)
		}
	}
	return nil
}

// ----- admin: brands, tags, options -----

// ListBrands returns every brand.
func (s *Service) ListBrands(ctx context.Context) ([]Brand, error) { return s.repo.ListBrands(ctx) }

// CreateBrand validates and stores a brand.
func (s *Service) CreateBrand(ctx context.Context, in BrandInput) (Brand, error) {
	in.normalize()
	if err := in.validate(); err != nil {
		return Brand{}, err
	}
	return s.repo.CreateBrand(ctx, in)
}

// UpdateBrand validates and replaces a brand.
func (s *Service) UpdateBrand(ctx context.Context, id string, in BrandInput) (Brand, error) {
	id, err := parseID(id)
	if err != nil {
		return Brand{}, err
	}
	in.normalize()
	if err := in.validate(); err != nil {
		return Brand{}, err
	}
	return s.repo.UpdateBrand(ctx, id, in)
}

// DeleteBrand removes a brand.
func (s *Service) DeleteBrand(ctx context.Context, id string) error {
	id, err := parseID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteBrand(ctx, id)
}

// ListTags returns tags, optionally of one type.
func (s *Service) ListTags(ctx context.Context, typ string) ([]Tag, error) {
	typ = strings.ToLower(strings.TrimSpace(typ))
	if typ != "" && !slices.Contains(TagTypes, typ) {
		return nil, fieldError("type", "must be one of "+strings.Join(TagTypes, ", "))
	}
	return s.repo.ListTags(ctx, typ)
}

// CreateTag validates and stores a tag.
func (s *Service) CreateTag(ctx context.Context, in TagInput) (Tag, error) {
	in.normalize()
	if err := in.validate(); err != nil {
		return Tag{}, err
	}
	return s.repo.CreateTag(ctx, in)
}

// UpdateTag validates and replaces a tag.
func (s *Service) UpdateTag(ctx context.Context, id string, in TagInput) (Tag, error) {
	id, err := parseID(id)
	if err != nil {
		return Tag{}, err
	}
	in.normalize()
	if err := in.validate(); err != nil {
		return Tag{}, err
	}
	return s.repo.UpdateTag(ctx, id, in)
}

// DeleteTag removes a tag.
func (s *Service) DeleteTag(ctx context.Context, id string) error {
	id, err := parseID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteTag(ctx, id)
}

// ListOptionTypes returns option types with their values.
func (s *Service) ListOptionTypes(ctx context.Context) ([]OptionType, error) {
	return s.repo.ListOptionTypes(ctx)
}

// CreateOptionType validates and stores an option type.
func (s *Service) CreateOptionType(ctx context.Context, in OptionTypeInput) (OptionType, error) {
	in.normalize()
	if err := in.validate(); err != nil {
		return OptionType{}, err
	}
	return s.repo.CreateOptionType(ctx, in)
}

// ListOptionValues returns the values of an option type.
func (s *Service) ListOptionValues(ctx context.Context, typeID string) ([]OptionValue, error) {
	typeID, err := parseID(typeID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListOptionValues(ctx, typeID)
}

// CreateOptionValue validates and adds a value to an option type.
func (s *Service) CreateOptionValue(ctx context.Context, typeID string, in OptionValueInput) (OptionValue, error) {
	typeID, err := parseID(typeID)
	if err != nil {
		return OptionValue{}, err
	}
	in.normalize()
	if err := in.validate(); err != nil {
		return OptionValue{}, err
	}
	return s.repo.CreateOptionValue(ctx, typeID, in)
}

// UpdateOptionValue validates and replaces an option value.
func (s *Service) UpdateOptionValue(ctx context.Context, id string, in OptionValueInput) (OptionValue, error) {
	id, err := parseID(id)
	if err != nil {
		return OptionValue{}, err
	}
	in.normalize()
	if err := in.validate(); err != nil {
		return OptionValue{}, err
	}
	return s.repo.UpdateOptionValue(ctx, id, in)
}

// DeleteOptionValue removes an option value no variant uses.
func (s *Service) DeleteOptionValue(ctx context.Context, id string) error {
	id, err := parseID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteOptionValue(ctx, id)
}
