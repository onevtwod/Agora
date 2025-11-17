# Requirements

## Functional Requirements

### Products
- List products with pagination, filtering, and sorting
- Get product details by ID
- Search products by name/description
- Get featured, new arrivals, and bestseller products
- Filter by category, price range, stock availability, and rating

### Categories
- List all categories
- Get category by slug
- Get products in a category

### Orders
- Create orders with multiple items
- List user's orders
- Get order details
- Confirm payment for orders
- Cancel orders
- Support crypto and card payments

### Reviews
- Create product reviews
- Update and delete own reviews
- List reviews for a product
- Get user's reviews
- Calculate average ratings

### Seller Features
- Manage products (CRUD)
- View orders for seller's products
- Update order status and tracking
- View seller statistics

### Payments
- Generate payment addresses for crypto payments
- Verify payment transactions
- Get payment status
- Support BTC, ETH, USDT currencies

### File Upload
- Upload single or multiple images
- Validate file types and sizes
- Delete uploaded images

## Non-Functional Requirements

### Performance
- API response time < 200ms for most endpoints
- Support concurrent requests
- Database query optimization with indexes

### Security
- JWT-based authentication
- Role-based access control
- Input validation
- SQL injection prevention (using GORM)
- CORS configuration

### Scalability
- Stateless API design
- Database connection pooling
- Caching for exchange rates

### Reliability
- Error handling and logging
- Database migrations
- Graceful shutdown

## Technical Requirements

### Database
- PostgreSQL 12+
- Support for JSONB fields
- UUID primary keys
- Soft deletes

### External Services
- CoinGecko API for exchange rates
- AWS S3 for image storage
- Blockchain RPC nodes for payment verification

### API Standards
- RESTful API design
- JSON request/response format
- Standard HTTP status codes
- Consistent error response format

