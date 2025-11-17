// User and Authentication Types
export type UserRole = 'guest' | 'buyer' | 'seller' | 'admin';

export interface User {
  id: string;
  email: string;
  name?: string;
  role: UserRole;
  avatar?: string;
  createdAt: string;
  updatedAt: string;
}

// Product Types
export interface Product {
  id: string;
  name: string;
  description: string;
  shortDescription?: string;
  price: number; // Price in USD
  priceCrypto?: {
    btc?: number;
    eth?: number;
    usdt?: number;
    [key: string]: number | undefined;
  };
  images: string[];
  category: Category;
  seller: Seller;
  stock: number;
  sku?: string;
  rating?: number;
  reviewCount?: number;
  tags?: string[];
  specifications?: Record<string, string>;
  createdAt: string;
  updatedAt: string;
}

export interface Category {
  id: string;
  name: string;
  slug: string;
  description?: string;
  image?: string;
  parentId?: string;
  productCount?: number;
}

export interface Seller {
  id: string;
  name: string;
  email: string;
  avatar?: string;
  rating?: number;
  reviewCount?: number;
  verified?: boolean;
}

// Cart Types
export interface CartItem {
  id: string;
  product: Product;
  quantity: number;
  price: number; // Price at time of adding to cart
  priceCrypto?: {
    btc?: number;
    eth?: number;
    usdt?: number;
    [key: string]: number | undefined;
  };
}

export interface Cart {
  items: CartItem[];
  subtotal: number;
  shipping: number;
  total: number;
  totalCrypto?: {
    btc?: number;
    eth?: number;
    usdt?: number;
    [key: string]: number | undefined;
  };
}

// Order Types
export type OrderStatus = 
  | 'pending'
  | 'processing'
  | 'confirmed'
  | 'shipped'
  | 'delivered'
  | 'cancelled'
  | 'refunded';

export interface OrderItem {
  id: string;
  product: Product;
  quantity: number;
  price: number;
  subtotal: number;
}

export interface ShippingAddress {
  id?: string;
  firstName: string;
  lastName: string;
  address: string;
  city: string;
  state: string;
  zipCode: string;
  country: string;
  phone: string;
}

export interface Order {
  id: string;
  orderNumber: string;
  userId: string;
  items: OrderItem[];
  shippingAddress: ShippingAddress;
  billingAddress?: ShippingAddress;
  subtotal: number;
  shipping: number;
  total: number;
  paymentMethod: 'crypto' | 'fiat';
  paymentCurrency?: string; // 'BTC', 'ETH', 'USDT', etc.
  paymentTransactionId?: string;
  status: OrderStatus;
  trackingNumber?: string;
  createdAt: string;
  updatedAt: string;
}

// Review Types
export interface Review {
  id: string;
  productId: string;
  userId: string;
  userName: string;
  userAvatar?: string;
  rating: number;
  title?: string;
  comment: string;
  verifiedPurchase?: boolean;
  createdAt: string;
  updatedAt: string;
}

// Filter and Sort Types
export interface ProductFilters {
  category?: string;
  minPrice?: number;
  maxPrice?: number;
  seller?: string;
  inStock?: boolean;
  rating?: number;
  tags?: string[];
}

export type SortOption = 
  | 'price-asc'
  | 'price-desc'
  | 'name-asc'
  | 'name-desc'
  | 'newest'
  | 'oldest'
  | 'rating-desc'
  | 'popular';

// Pagination Types
export interface Pagination {
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}

export interface PaginatedResponse<T> {
  data: T[];
  pagination: Pagination;
}

// Crypto Payment Types
export type Cryptocurrency = 'BTC' | 'ETH' | 'USDT' | 'USDC' | 'BNB';

export interface CryptoPayment {
  currency: Cryptocurrency;
  amount: number;
  address: string;
  qrCode?: string;
  expiresAt: string;
}

// Seller Dashboard Types
export interface SellerStats {
  totalSales: number;
  totalOrders: number;
  totalProducts: number;
  revenue: number;
  revenueCrypto?: {
    btc?: number;
    eth?: number;
    usdt?: number;
    [key: string]: number | undefined;
  };
  period: 'day' | 'week' | 'month' | 'year';
}

export interface SellerProduct extends Product {
  views?: number;
  sales?: number;
  revenue?: number;
}

// Form Types
export interface ContactFormData {
  name: string;
  email: string;
  subject: string;
  message: string;
}

export interface NewsletterFormData {
  email: string;
}

