import { FormEvent, useEffect, useState } from "react";
import { Header } from "./components/Header";
import { ProductCard } from "./components/ProductCard";
import { addToCart, fetchCart, fetchFeatures, fetchHome, fetchProducts, placeOrder } from "./lib/api";
import type { CartResponse, FeatureFlags, FeaturesResponse, HomeResponse, OrderResponse, Product } from "./types";

type View = "home" | "shop" | "cart";

const emptyCart: CartResponse = {
  items: [],
  subtotal: 0,
  count: 0,
};

const defaultFeatures: FeatureFlags = {
  home_page: false,
  catalog: false,
  search: false,
  cart: false,
  checkout: false,
  featured_toys: false,
};

export default function App() {
  const [view, setView] = useState<View>("home");
  const [home, setHome] = useState<HomeResponse | null>(null);
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [selectedCategory, setSelectedCategory] = useState("");
  const [search, setSearch] = useState("");
  const [cart, setCart] = useState<CartResponse>(emptyCart);
  const [orderResult, setOrderResult] = useState<OrderResponse | null>(null);
  const [features, setFeatures] = useState<FeatureFlags>(defaultFeatures);
  const [flagMetadata, setFlagMetadata] = useState<Pick<FeaturesResponse, "environment" | "source"> | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const quantitiesByProduct = new Map(cart.items.map((item) => [item.product.id, item.quantity]));

  useEffect(() => {
    async function bootstrap() {
      try {
        setLoading(true);
        const featureData = await fetchFeatures();
        setFeatures(featureData.flags);
        setFlagMetadata({
          environment: featureData.environment,
          source: featureData.source,
        });

        const tasks: Promise<unknown>[] = [];
        if (featureData.flags.home_page) {
          tasks.push(
            fetchHome().then((homeData) => {
              setHome(homeData);
            }),
          );
        }
        if (featureData.flags.catalog) {
          tasks.push(
            fetchProducts("", "").then((productsData) => {
              setProducts(productsData.products);
              setCategories(productsData.categories);
            }),
          );
        }
        if (featureData.flags.cart) {
          tasks.push(
            fetchCart().then((cartData) => {
              setCart(cartData);
            }),
          );
        }

        await Promise.all(tasks);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Unable to load app");
      } finally {
        setLoading(false);
      }
    }

    void bootstrap();
  }, []);

  useEffect(() => {
    if (!features.catalog) {
      setProducts([]);
      setCategories([]);
      return;
    }

    async function loadProducts() {
      try {
        const response = await fetchProducts(selectedCategory, search);
        setProducts(response.products);
        setCategories(response.categories);
        if (!response.searchable && search !== "") {
          setSearch("");
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : "Unable to load products");
      }
    }

    void loadProducts();
  }, [features.catalog, search, selectedCategory]);

  useEffect(() => {
    const allowedViews: View[] = [];
    if (features.home_page) allowedViews.push("home");
    if (features.catalog) allowedViews.push("shop");
    if (features.cart) allowedViews.push("cart");

    if (!allowedViews.includes(view)) {
      setView(allowedViews[0] ?? "home");
    }
  }, [features, view]);

  async function handleAddToCart(productId: string) {
    if (!features.cart) {
      setError("cart is disabled");
      return;
    }

    try {
      setBusy(true);
      setError("");
      setOrderResult(null);
      setCart(await addToCart(productId));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to update cart");
    } finally {
      setBusy(false);
    }
  }

  async function handlePlaceOrder(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!features.checkout) {
      setError("checkout is disabled");
      return;
    }

    const formData = new FormData(event.currentTarget);
    try {
      setBusy(true);
      setError("");
      const response = await placeOrder({
        customerName: String(formData.get("customerName") ?? ""),
        email: String(formData.get("email") ?? ""),
        address: String(formData.get("address") ?? ""),
      });
      setOrderResult(response);
      setCart(emptyCart);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to place order");
    } finally {
      setBusy(false);
    }
  }

  if (loading) {
    return <main className="loading-shell">Loading Famleys...</main>;
  }

  return (
    <div className="page-shell">
      <Header
        cartCount={cart.count}
        currentView={view}
        features={{
          home_page: features.home_page,
          catalog: features.catalog,
          cart: features.cart,
        }}
        onNavigate={setView}
      />

      {error ? <div className="alert">{error}</div> : null}

      {view === "home" && home ? (
        <main className="home-view">
          <section className="hero">
            <div>
              <span className="eyebrow">Toy shop for modern families</span>
              <h1>{home.hero.title}</h1>
              <p>{home.hero.subtitle}</p>
              <div className="hero-actions">
                <button
                  className="primary-button"
                  onClick={() => {
                    setSelectedCategory(home.hero.ctaCategory);
                    if (features.catalog) setView("shop");
                  }}
                  disabled={!features.catalog}
                >
                  {home.hero.ctaLabel}
                </button>
                <button
                  className="secondary-button"
                  onClick={() => setView("cart")}
                  disabled={!features.cart}
                >
                  View cart
                </button>
              </div>
            </div>
            <div className="hero-panel">
              <p>Popular categories</p>
              <div className="pill-row">
                {home.categories.map((category) => (
                  <button
                    key={category}
                    className="pill interactive"
                    onClick={() => {
                      setSelectedCategory(category);
                      setView("shop");
                    }}
                    disabled={!features.catalog}
                  >
                    {category}
                  </button>
                ))}
              </div>
            </div>
          </section>

          <section className="section-header">
            <div>
              <span className="eyebrow">Featured picks</span>
              <h2>Best sellers for curious kids</h2>
            </div>
          </section>

          <section className="product-grid">
            {home.featured.map((product) => (
              <ProductCard
                key={product.id}
                product={product}
                quantityInCart={quantitiesByProduct.get(product.id) ?? 0}
                canAddToCart={features.cart}
                onAdd={handleAddToCart}
              />
            ))}
          </section>
        </main>
      ) : null}

      {!features.home_page && !features.catalog && !features.cart ? (
        <main className="loading-shell">All storefront features are currently disabled.</main>
      ) : null}

      {view === "shop" ? (
        <main className="shop-view">
          <section className="controls">
            {features.search ? (
              <input
                className="search-input"
                placeholder="Search toys"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
              />
            ) : (
              <div className="feature-note">Search is currently disabled for this environment.</div>
            )}
            <div className="pill-row">
              <button
                className={selectedCategory === "" ? "pill interactive active" : "pill interactive"}
                onClick={() => setSelectedCategory("")}
              >
                All
              </button>
              {categories.map((category) => (
                <button
                  key={category}
                  className={selectedCategory === category ? "pill interactive active" : "pill interactive"}
                  onClick={() => setSelectedCategory(category)}
                >
                  {category}
                </button>
              ))}
            </div>
          </section>

          <section className="section-header">
            <div>
              <span className="eyebrow">Browse catalog</span>
              <h2>{products.length} toys ready to ship</h2>
            </div>
          </section>

          <section className="product-grid">
            {products.map((product) => (
              <ProductCard
                key={product.id}
                product={product}
                quantityInCart={quantitiesByProduct.get(product.id) ?? 0}
                canAddToCart={features.cart}
                onAdd={handleAddToCart}
              />
            ))}
          </section>
        </main>
      ) : null}

      {view === "cart" ? (
        <main className="cart-view">
          <section className="cart-panel">
            <div className="section-header">
              <div>
                <span className="eyebrow">Cart</span>
                <h2>{cart.count} items selected</h2>
              </div>
              <strong>${cart.subtotal.toFixed(2)}</strong>
            </div>

            {cart.items.length === 0 ? (
              <p className="empty-state">Your cart is empty. Add a few favorites from the shop.</p>
            ) : (
              <div className="cart-list">
                {cart.items.map((item) => (
                  <article key={item.product.id} className="cart-item">
                    <div>
                      <h3>{item.product.name}</h3>
                      <p>
                        {item.product.category} · Qty {item.quantity}
                      </p>
                    </div>
                    <strong>${item.lineTotal.toFixed(2)}</strong>
                  </article>
                ))}
              </div>
            )}
          </section>

          <section className="checkout-panel">
            <div className="section-header">
              <div>
                <span className="eyebrow">Checkout</span>
                <h2>Place your order</h2>
              </div>
            </div>

            <form className="checkout-form" onSubmit={handlePlaceOrder}>
              <input name="customerName" placeholder="Full name" required />
              <input name="email" type="email" placeholder="Email address" required />
              <textarea name="address" placeholder="Delivery address" rows={4} required />
              <button
                className="primary-button"
                disabled={busy || cart.items.length === 0 || !features.checkout}
              >
                {busy ? "Placing..." : "Place order"}
              </button>
            </form>

            {!features.checkout ? (
              <div className="feature-note">Checkout is currently disabled for this environment.</div>
            ) : null}

            {orderResult ? (
              <div className="success-card">
                <h3>Order confirmed</h3>
                <p>{orderResult.orderId}</p>
                <p>Total charged: ${orderResult.cart.subtotal.toFixed(2)}</p>
              </div>
            ) : null}
          </section>
        </main>
      ) : null}
    </div>
  );
}
