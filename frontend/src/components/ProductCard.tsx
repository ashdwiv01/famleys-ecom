import type { Product } from "../types";

type ProductCardProps = {
  product: Product;
  quantityInCart: number;
  canAddToCart?: boolean;
  onAdd: (productId: string) => void;
};

export function ProductCard({ product, quantityInCart, canAddToCart = true, onAdd }: ProductCardProps) {
  return (
    <article className="product-card">
      <img src={product.image} alt={product.name} className="product-image" />
      <div className="product-copy">
        <div className="pill-row">
          <span className="pill">{product.category}</span>
          <span className="pill muted">Ages {product.ageRange}</span>
        </div>
        <h3>{product.name}</h3>
        <p>{product.description}</p>
      </div>
      <div className="product-footer">
        <strong className="product-price">${product.price.toFixed(2)}</strong>
        <div className="product-action">
          <span
            className={quantityInCart > 0 ? "cart-indicator active" : "cart-indicator placeholder"}
            aria-label={quantityInCart > 0 ? `${quantityInCart} in cart` : undefined}
            aria-hidden={quantityInCart > 0 ? undefined : "true"}
          >
            <span aria-hidden="true">🛒</span>
            <span>{quantityInCart}</span>
          </span>
          <button className="primary-button" onClick={() => onAdd(product.id)} disabled={!canAddToCart}>
            Add to cart
          </button>
        </div>
      </div>
    </article>
  );
}
