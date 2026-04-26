package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	AgeRange    string  `json:"ageRange"`
	Image       string  `json:"image"`
	Description string  `json:"description"`
	Featured    bool    `json:"featured"`
}

type CartItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type CartResponseItem struct {
	Product   Product `json:"product"`
	Quantity  int     `json:"quantity"`
	LineTotal float64 `json:"lineTotal"`
}

type CartResponse struct {
	Items    []CartResponseItem `json:"items"`
	Subtotal float64            `json:"subtotal"`
	Count    int                `json:"count"`
}

type OrderRequest struct {
	CustomerName string `json:"customerName"`
	Email        string `json:"email"`
	Address      string `json:"address"`
}

type OrderResponse struct {
	OrderID string       `json:"orderId"`
	Placed  string       `json:"placed"`
	Cart    CartResponse `json:"cart"`
}

type HomeResponse struct {
	Hero       map[string]string `json:"hero"`
	Categories []string          `json:"categories"`
	Featured   []Product         `json:"featured"`
}

type ProductsResponse struct {
	Products   []Product `json:"products"`
	Categories []string  `json:"categories"`
	Total      int       `json:"total"`
	Searchable bool      `json:"searchable"`
}

type Store struct {
	mu       sync.Mutex
	products []Product
	cart     map[string]int
	flags    *FeatureFlagService
}

func main() {
	cfg := LoadConfig()
	store := &Store{
		products: seedProducts(),
		cart:     map[string]int{},
		flags:    NewFeatureFlagService(cfg, http.DefaultClient, log.Default()),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/features", store.handleFeatures)
	mux.HandleFunc("/api/home", store.handleHome)
	mux.HandleFunc("/api/products", store.handleProducts)
	mux.HandleFunc("/api/cart", store.handleCart)
	mux.HandleFunc("/api/cart/items", store.handleCartItems)
	mux.HandleFunc("/api/orders", store.handleOrders)

	log.Printf("Famleys API listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, withCORS(mux)); err != nil {
		log.Fatal(err)
	}
}

func (s *Store) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	flags := s.flags.Snapshot(r.Context())
	if !flags.IsEnabled(featureHomePage) {
		writeFeatureDisabled(w, "home page")
		return
	}

	featured := []Product{}
	if flags.IsEnabled(featureFeaturedToys) {
		featured = featuredProducts(s.products)
	}

	writeJSON(w, http.StatusOK, HomeResponse{
		Hero: map[string]string{
			"title":       "Playrooms full of wonder",
			"subtitle":    "Famleys curates toys that spark imagination, movement, and family time.",
			"ctaLabel":    "Shop toys",
			"ctaCategory": "Pretend Play",
		},
		Categories: uniqueCategories(s.products),
		Featured:   featured,
	})
}

func (s *Store) handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	flags := s.flags.Snapshot(r.Context())
	if !flags.IsEnabled(featureCatalog) {
		writeFeatureDisabled(w, "catalog")
		return
	}

	category := strings.TrimSpace(r.URL.Query().Get("category"))
	search := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("search")))
	if search != "" && !flags.IsEnabled(featureSearch) {
		writeFeatureDisabled(w, "search")
		return
	}
	filtered := make([]Product, 0, len(s.products))

	for _, product := range s.products {
		matchesCategory := category == "" || strings.EqualFold(product.Category, category)
		matchesSearch := search == "" ||
			strings.Contains(strings.ToLower(product.Name), search) ||
			strings.Contains(strings.ToLower(product.Description), search)
		if matchesCategory && matchesSearch {
			filtered = append(filtered, product)
		}
	}

	writeJSON(w, http.StatusOK, ProductsResponse{
		Products:   filtered,
		Categories: uniqueCategories(s.products),
		Total:      len(filtered),
		Searchable: flags.IsEnabled(featureSearch),
	})
}

func (s *Store) handleCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	if !s.flags.IsEnabled(r.Context(), featureCart) {
		writeFeatureDisabled(w, "cart")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	writeJSON(w, http.StatusOK, s.buildCart())
}

func (s *Store) handleCartItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}

	if !s.flags.IsEnabled(r.Context(), featureCart) {
		writeFeatureDisabled(w, "cart")
		return
	}

	var item CartItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cart payload"})
		return
	}

	if item.Quantity < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "quantity must be at least 1"})
		return
	}

	product, ok := s.findProduct(item.ProductID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}

	s.mu.Lock()
	s.cart[product.ID] += item.Quantity
	cart := s.buildCart()
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, cart)
}

func (s *Store) handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}

	flags := s.flags.Snapshot(r.Context())
	if !flags.IsEnabled(featureCart) || !flags.IsEnabled(featureCheckout) {
		writeFeatureDisabled(w, "checkout")
		return
	}

	var order OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order payload"})
		return
	}

	if strings.TrimSpace(order.CustomerName) == "" || strings.TrimSpace(order.Email) == "" || strings.TrimSpace(order.Address) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "customerName, email, and address are required"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	cart := s.buildCart()
	if len(cart.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "cart is empty"})
		return
	}

	s.cart = map[string]int{}

	writeJSON(w, http.StatusCreated, OrderResponse{
		OrderID: "FAM-" + strconv.FormatInt(time.Now().Unix(), 10),
		Placed:  time.Now().Format(time.RFC3339),
		Cart:    cart,
	})
}

func (s *Store) handleFeatures(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	snapshot := s.flags.Snapshot(r.Context())
	writeJSON(w, http.StatusOK, FeatureFlagsResponse{
		Environment: snapshot.Environment,
		Source:      snapshot.Source,
		Flags:       snapshot.Flags,
	})
}

func (s *Store) buildCart() CartResponse {
	items := make([]CartResponseItem, 0, len(s.cart))
	subtotal := 0.0
	count := 0

	for productID, quantity := range s.cart {
		product, ok := s.findProduct(productID)
		if !ok {
			continue
		}
		lineTotal := roundPrice(product.Price * float64(quantity))
		subtotal += lineTotal
		count += quantity
		items = append(items, CartResponseItem{
			Product:   product,
			Quantity:  quantity,
			LineTotal: lineTotal,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Product.Name < items[j].Product.Name
	})

	return CartResponse{
		Items:    items,
		Subtotal: roundPrice(subtotal),
		Count:    count,
	}
}

func (s *Store) findProduct(id string) (Product, bool) {
	for _, product := range s.products {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}

func uniqueCategories(products []Product) []string {
	set := map[string]struct{}{}
	for _, product := range products {
		set[product.Category] = struct{}{}
	}
	categories := make([]string, 0, len(set))
	for category := range set {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	return categories
}

func featuredProducts(products []Product) []Product {
	featured := []Product{}
	for _, product := range products {
		if product.Featured {
			featured = append(featured, product)
		}
	}
	return featured
}

func seedProducts() []Product {
	return []Product{
		{ID: "toy-1", Name: "Rocket Builder Kit", Category: "STEM", Price: 34.99, AgeRange: "6+", Image: "https://images.unsplash.com/photo-1515488042361-ee00e0ddd4e4?auto=format&fit=crop&w=800&q=80", Description: "Snap-together rocket pieces for little engineers.", Featured: true},
		{ID: "toy-2", Name: "Woodland Tea Set", Category: "Pretend Play", Price: 27.50, AgeRange: "3+", Image: "https://images.unsplash.com/photo-1596462502278-27bfdc403348?auto=format&fit=crop&w=800&q=80", Description: "A cozy wooden tea party set for imaginative afternoons.", Featured: true},
		{ID: "toy-3", Name: "Rainbow Stacker", Category: "Baby & Toddler", Price: 18.00, AgeRange: "1+", Image: "https://images.unsplash.com/photo-1566576912321-d58ddd7a6088?auto=format&fit=crop&w=800&q=80", Description: "Colorful stacking arches that build coordination.", Featured: false},
		{ID: "toy-4", Name: "Dino Explorer Puzzle", Category: "Puzzles", Price: 22.00, AgeRange: "5+", Image: "https://images.unsplash.com/photo-1587654780291-39c9404d746b?auto=format&fit=crop&w=800&q=80", Description: "A floor puzzle with adventurous dinosaur scenes.", Featured: false},
		{ID: "toy-5", Name: "Mini Market Stand", Category: "Pretend Play", Price: 41.25, AgeRange: "4+", Image: "https://images.unsplash.com/photo-1516627145497-ae6968895b74?auto=format&fit=crop&w=800&q=80", Description: "Turn any room into a playful farmers market.", Featured: true},
		{ID: "toy-6", Name: "Magnetic City Tiles", Category: "Building", Price: 39.00, AgeRange: "5+", Image: "https://images.unsplash.com/photo-1587654780426-9e7dd89cfbe0?auto=format&fit=crop&w=800&q=80", Description: "Build bright skylines and strong fine-motor skills.", Featured: false},
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func writeFeatureDisabled(w http.ResponseWriter, feature string) {
	writeJSON(w, http.StatusForbidden, map[string]string{"error": feature + " is disabled"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func roundPrice(value float64) float64 {
	return math.Round(value*100) / 100
}
