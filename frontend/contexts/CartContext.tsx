'use client';

import React, { createContext, useCallback, useEffect, useState } from 'react';
import { Cart, CartItem, Product } from '@/types';

interface CartContextValue {
  cart: Cart;
  loading: boolean;
  addItem: (product: Product, quantity?: number) => void;
  removeItem: (itemId: string) => void;
  updateQuantity: (itemId: string, quantity: number) => void;
  clearCart: () => void;
  getItemCount: () => number;
  getTotalPrice: () => number;
}

export const CartContext = createContext<CartContextValue | undefined>(undefined);

const CART_STORAGE_KEY = 'agora-cart';

function loadCartFromStorage(): Cart {
  if (typeof window === 'undefined') {
    return { items: [], subtotal: 0, shipping: 0, total: 0 };
  }

  try {
    const stored = localStorage.getItem(CART_STORAGE_KEY);
    if (stored) {
      const parsed = JSON.parse(stored);
      return {
        items: parsed.items || [],
        subtotal: parsed.subtotal || 0,
        shipping: parsed.shipping || 0,
        total: parsed.total || 0,
      };
    }
  } catch (error) {
    console.error('Failed to load cart from storage:', error);
  }

  return { items: [], subtotal: 0, shipping: 0, total: 0 };
}

function saveCartToStorage(cart: Cart) {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(cart));
  } catch (error) {
    console.error('Failed to save cart to storage:', error);
  }
}

function calculateCartTotals(items: CartItem[]): { subtotal: number; shipping: number; total: number } {
  const subtotal = items.reduce((sum, item) => sum + item.price * item.quantity, 0);
  const shipping = subtotal > 0 ? 10 : 0; // Fixed shipping for now, can be made dynamic
  const total = subtotal + shipping;

  return { subtotal, shipping, total };
}

export const CartProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [cart, setCart] = useState<Cart>(loadCartFromStorage);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(false);
  }, []);

  // Save cart to localStorage whenever it changes
  useEffect(() => {
    if (!loading) {
      saveCartToStorage(cart);
    }
  }, [cart, loading]);

  const addItem = useCallback((product: Product, quantity: number = 1) => {
    setCart((prevCart) => {
      const existingItemIndex = prevCart.items.findIndex(
        (item) => item.product.id === product.id
      );

      let newItems: CartItem[];

      if (existingItemIndex >= 0) {
        // Update existing item quantity
        newItems = prevCart.items.map((item, index) =>
          index === existingItemIndex
            ? { ...item, quantity: item.quantity + quantity }
            : item
        );
      } else {
        // Add new item
        const newItem: CartItem = {
          id: `${product.id}-${Date.now()}`,
          product,
          quantity,
          price: product.price,
          priceCrypto: product.priceCrypto,
        };
        newItems = [...prevCart.items, newItem];
      }

      const { subtotal, shipping, total } = calculateCartTotals(newItems);

      return {
        items: newItems,
        subtotal,
        shipping,
        total,
      };
    });
  }, []);

  const removeItem = useCallback((itemId: string) => {
    setCart((prevCart) => {
      const newItems = prevCart.items.filter((item) => item.id !== itemId);
      const { subtotal, shipping, total } = calculateCartTotals(newItems);

      return {
        items: newItems,
        subtotal,
        shipping,
        total,
      };
    });
  }, []);

  const updateQuantity = useCallback((itemId: string, quantity: number) => {
    if (quantity <= 0) {
      removeItem(itemId);
      return;
    }

    setCart((prevCart) => {
      const newItems = prevCart.items.map((item) =>
        item.id === itemId ? { ...item, quantity } : item
      );
      const { subtotal, shipping, total } = calculateCartTotals(newItems);

      return {
        items: newItems,
        subtotal,
        shipping,
        total,
      };
    });
  }, [removeItem]);

  const clearCart = useCallback(() => {
    setCart({ items: [], subtotal: 0, shipping: 0, total: 0 });
  }, []);

  const getItemCount = useCallback(() => {
    return cart.items.reduce((sum, item) => sum + item.quantity, 0);
  }, [cart.items]);

  const getTotalPrice = useCallback(() => {
    return cart.total;
  }, [cart.total]);

  return (
    <CartContext.Provider
      value={{
        cart,
        loading,
        addItem,
        removeItem,
        updateQuantity,
        clearCart,
        getItemCount,
        getTotalPrice,
      }}
    >
      {children}
    </CartContext.Provider>
  );
};

export default CartProvider;

