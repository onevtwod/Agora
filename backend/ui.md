# UI Screen Descriptions

This document describes the UI screens that the frontend should implement to work with this backend API.

## Public Screens

### Home Page
- **Featured Products**: Display products from `/api/products/featured`
- **New Arrivals**: Display products from `/api/products/new-arrivals`
- **Bestsellers**: Display products from `/api/products/bestsellers`
- **Categories**: Display categories from `/api/categories`

### Product Listing Page
- **Filters**: Category, price range, in stock, minimum rating
- **Sorting**: Newest, oldest, price (asc/desc), name (asc/desc), rating, popular
- **Pagination**: Display paginated results from `/api/products`
- **Search**: Search functionality using `/api/products/search`

### Product Detail Page
- **Product Information**: Details from `/api/products/:id`
- **Images**: Display product images
- **Price**: Show USD and crypto prices
- **Specifications**: Display product specifications
- **Reviews**: List reviews from `/api/products/:id/reviews`
- **Add to Cart**: Button to add product to cart (frontend state)

### Category Page
- **Category Info**: Display category details from `/api/categories/:slug`
- **Products**: List products in category from `/api/categories/:slug/products`
- **Filters**: Similar to product listing page

## Authenticated User Screens

### Shopping Cart
- **Cart Items**: Managed on frontend (localStorage/session)
- **Checkout Button**: Navigate to checkout

### Checkout Page
- **Order Summary**: Display cart items and totals
- **Shipping Address Form**: Collect shipping address
- **Billing Address Form**: Optional billing address
- **Payment Method Selection**: Crypto or card
- **Crypto Selection**: If crypto, select currency (BTC, ETH, USDT)
- **Create Order**: POST to `/api/orders`
- **Payment QR Code**: Display if crypto payment selected

### Payment Page
- **Payment Address**: Display address from order
- **QR Code**: Display QR code for payment
- **Amount**: Display payment amount in selected crypto
- **Transaction ID Input**: Form to submit transaction ID
- **Verify Payment**: POST to `/api/orders/:id/confirm-payment`
- **Payment Status**: Display status from `/api/payments/:orderId/status`

### My Orders Page
- **Order List**: Display orders from `/api/orders`
- **Order Status**: Show current status
- **View Details**: Link to order detail page
- **Cancel Order**: Button for pending orders

### Order Detail Page
- **Order Information**: Details from `/api/orders/:id`
- **Items**: List of order items with product details
- **Shipping Address**: Display shipping address
- **Payment Info**: Display payment details if available
- **Tracking**: Display tracking number if shipped

### My Reviews Page
- **Review List**: Display reviews from `/api/reviews/me`
- **Edit/Delete**: Actions for each review
- **Product Link**: Link to reviewed product

## Seller Screens

### Seller Dashboard
- **Statistics**: Display stats from `/api/seller/stats`
- **Recent Orders**: Quick view of recent orders
- **Product Count**: Total products
- **Revenue**: Total revenue in USD and crypto

### Product Management
- **Product List**: Display products from `/api/seller/products`
- **Add Product**: Form to create new product (POST `/api/seller/products`)
- **Edit Product**: Form to update product (PUT `/api/seller/products/:id`)
- **Delete Product**: Delete button (DELETE `/api/seller/products/:id`)
- **Image Upload**: Upload product images using `/api/upload/images`

### Seller Orders
- **Order List**: Display orders from `/api/seller/orders`
- **Filter by Status**: Filter orders by status
- **Update Status**: Form to update order status (PUT `/api/seller/orders/:id/status`)
- **Add Tracking**: Input for tracking number

## Common UI Components

### Product Card
- Product image
- Product name
- Price (USD and crypto)
- Rating and review count
- "Add to Cart" button
- Link to product detail

### Review Card
- User name and avatar
- Rating (stars)
- Review title and comment
- Verified purchase badge
- Date

### Order Status Badge
- Color-coded status indicator
- Status text (pending, confirmed, shipped, delivered, cancelled)

### Payment QR Code
- QR code image
- Payment address (copyable)
- Amount in crypto
- Expiration timer

## API Integration Notes

1. **Authentication**: Store JWT token and include in Authorization header
2. **Error Handling**: Display error messages from API responses
3. **Loading States**: Show loading indicators during API calls
4. **Pagination**: Implement pagination controls for list endpoints
5. **Real-time Updates**: Poll payment status for pending payments
6. **Image Handling**: Display images from cloud storage URLs
7. **Crypto Prices**: Update crypto prices periodically using exchange rates

