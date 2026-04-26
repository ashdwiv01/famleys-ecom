export type Product = {
  id: string;
  name: string;
  category: string;
  price: number;
  ageRange: string;
  image: string;
  description: string;
  featured: boolean;
};

export type HomeResponse = {
  hero: {
    title: string;
    subtitle: string;
    ctaLabel: string;
    ctaCategory: string;
  };
  categories: string[];
  featured: Product[];
};

export type ProductsResponse = {
  products: Product[];
  categories: string[];
  total: number;
  searchable: boolean;
};

export type CartItem = {
  product: Product;
  quantity: number;
  lineTotal: number;
};

export type CartResponse = {
  items: CartItem[];
  subtotal: number;
  count: number;
};

export type OrderRequest = {
  customerName: string;
  email: string;
  address: string;
};

export type OrderResponse = {
  orderId: string;
  placed: string;
  cart: CartResponse;
};

export type FeatureFlags = {
  home_page: boolean;
  catalog: boolean;
  search: boolean;
  cart: boolean;
  checkout: boolean;
  featured_toys: boolean;
};

export type FeaturesResponse = {
  environment: string;
  source: string;
  flags: FeatureFlags;
};
