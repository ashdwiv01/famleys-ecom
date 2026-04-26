import type {
  CartResponse,
  FeaturesResponse,
  HomeResponse,
  OrderRequest,
  OrderResponse,
  ProductsResponse,
} from "../types";

const API_BASE = import.meta.env.VITE_API_URL ?? "http://localhost:8081/api";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    headers: {
      "Content-Type": "application/json",
    },
    ...init,
  });

  if (!response.ok) {
    const payload = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(payload?.error ?? "Request failed");
  }

  return response.json() as Promise<T>;
}

export function fetchHome(): Promise<HomeResponse> {
  return request<HomeResponse>("/home");
}

export function fetchFeatures(): Promise<FeaturesResponse> {
  return request<FeaturesResponse>("/features");
}

export function fetchProducts(category: string, search: string): Promise<ProductsResponse> {
  const params = new URLSearchParams();
  if (category) params.set("category", category);
  if (search) params.set("search", search);
  const suffix = params.toString() ? `?${params.toString()}` : "";
  return request<ProductsResponse>(`/products${suffix}`);
}

export function fetchCart(): Promise<CartResponse> {
  return request<CartResponse>("/cart");
}

export function addToCart(productId: string): Promise<CartResponse> {
  return request<CartResponse>("/cart/items", {
    method: "POST",
    body: JSON.stringify({ productId, quantity: 1 }),
  });
}

export function placeOrder(payload: OrderRequest): Promise<OrderResponse> {
  return request<OrderResponse>("/orders", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
