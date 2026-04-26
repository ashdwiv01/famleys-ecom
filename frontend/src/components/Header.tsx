type HeaderProps = {
  cartCount: number;
  currentView: "home" | "shop" | "cart";
  features: {
    home_page: boolean;
    catalog: boolean;
    cart: boolean;
  };
  onNavigate: (view: "home" | "shop" | "cart") => void;
};

export function Header({ cartCount, currentView, features, onNavigate }: HeaderProps) {
  return (
    <header className="site-header">
      <button className="brand" onClick={() => onNavigate("home")}>
        Famleys
      </button>
      <nav className="nav">
        {features.home_page ? (
          <button
            className={currentView === "home" ? "nav-link active" : "nav-link"}
            onClick={() => onNavigate("home")}
          >
            Home
          </button>
        ) : null}
        {features.catalog ? (
          <button
            className={currentView === "shop" ? "nav-link active" : "nav-link"}
            onClick={() => onNavigate("shop")}
          >
            Shop
          </button>
        ) : null}
        {features.cart ? (
          <button
            className={currentView === "cart" ? "nav-link active" : "nav-link"}
            onClick={() => onNavigate("cart")}
          >
            Cart ({cartCount})
          </button>
        ) : null}
      </nav>
    </header>
  );
}
